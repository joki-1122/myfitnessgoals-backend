package services

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

var trainerAlertNow = time.Date(2026, 11, 14, 8, 0, 0, 0, time.UTC)

func newTrainerActivityService(retention *fakeRetentionRepo, inactive *fakeInactiveClients) (*TrainerActivityNotificationService, *memoryNotificationStore, *pushRecorder) {
	store := newMemoryNotificationStore()
	notif := &pushRecorder{}
	if inactive == nil {
		inactive = &fakeInactiveClients{}
	}
	svc := NewTrainerActivityNotificationService(retention, store, store, inactive, notif, &testLogger{})
	svc.now = fixedNow(trainerAlertNow)
	return svc, store, notif
}

// ---- NotifyWorkoutCompleted ----

func TestNotifyWorkoutCompleted_PushesToEveryActiveTrainer(t *testing.T) {
	t1, t2, clientId := uuid.New(), uuid.New(), uuid.New()
	svc, _, notif := newTrainerActivityService(&fakeRetentionRepo{trainers: []repositories.ClientTrainerRow{
		{TrainerId: t1, ClientFirstName: "Ana", ClientLastName: "Horvat"},
		{TrainerId: t2, ClientFirstName: "Ana", ClientLastName: "Horvat"},
	}}, nil)

	svc.NotifyWorkoutCompleted(context.Background(), &entities.Workout{
		Id: uuid.New(), UserId: clientId, Title: "Leg day", StartTime: trainerAlertNow.Add(-time.Hour),
	})

	require.Len(t, notif.pushes, 1)
	msg := notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{t1, t2}, msg.AccountIds)
	assert.Equal(t, valueobjects.NotificationClientWorkoutCompleted, msg.Type)
	assert.Equal(t, localization.KeyClientWorkoutCompletedTitle, msg.TitleKey)
	assert.Equal(t, []interface{}{"Ana Horvat"}, msg.TitleArgs)
	assert.Equal(t, []interface{}{"Leg day"}, msg.BodyArgs)
	assert.Equal(t, ActionOpenClient, msg.Action)
	require.NotNil(t, msg.Id)
	assert.Equal(t, clientId, *msg.Id)
}

func TestNotifyWorkoutCompleted_SkipsWithoutTrainersOldWorkoutsAndErrors(t *testing.T) {
	recent := &entities.Workout{UserId: uuid.New(), StartTime: trainerAlertNow}

	svc, _, notif := newTrainerActivityService(&fakeRetentionRepo{}, nil)
	svc.NotifyWorkoutCompleted(context.Background(), recent)
	assert.Empty(t, notif.pushes, "no trainer")

	svc, _, notif = newTrainerActivityService(&fakeRetentionRepo{err: errFake}, nil)
	svc.NotifyWorkoutCompleted(context.Background(), recent)
	assert.Empty(t, notif.pushes, "lookup error")

	svc, _, notif = newTrainerActivityService(&fakeRetentionRepo{trainers: []repositories.ClientTrainerRow{{TrainerId: uuid.New()}}}, nil)
	svc.NotifyWorkoutCompleted(context.Background(), &entities.Workout{UserId: uuid.New(), StartTime: trainerAlertNow.Add(-72 * time.Hour)})
	assert.Empty(t, notif.pushes, "backfilled workout")

	svc.NotifyWorkoutCompleted(context.Background(), nil)
	assert.Empty(t, notif.pushes)

	notif.pushErr = errFake
	svc.NotifyWorkoutCompleted(context.Background(), recent) // logged, not panicking
}

// ---- SendMissedSessionAlerts ----

func TestSendMissedSessionAlerts_OneClientNamesThemAndLinksToThem(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	retention := &fakeRetentionRepo{missed: []repositories.MissedSessionRow{
		{SessionId: uuid.New(), TrainerId: trainerId, ClientId: clientId, ClientFirstName: "Ana", ClientLastName: "Horvat"},
		{SessionId: uuid.New(), TrainerId: trainerId, ClientId: clientId, ClientFirstName: "Ana", ClientLastName: "Horvat"},
	}}
	svc, _, notif := newTrainerActivityService(retention, nil)

	result, err := svc.SendMissedSessionAlerts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, &TrainerAlertResult{Scanned: 2, Notified: 1}, result)

	require.Len(t, notif.pushes, 1)
	msg := notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{trainerId}, msg.AccountIds)
	assert.Equal(t, valueobjects.NotificationClientMissedSession, msg.Type)
	assert.Equal(t, localization.KeyClientMissedSessionBody, msg.BodyKey)
	assert.Equal(t, []interface{}{"Ana Horvat"}, msg.BodyArgs)
	assert.Equal(t, ActionOpenClient, msg.Action)
	assert.Equal(t, clientId, *msg.Id)
}

func TestSendMissedSessionAlerts_SeveralClientsCollapseIntoOne(t *testing.T) {
	trainerA, trainerB := uuid.New(), uuid.New()
	retention := &fakeRetentionRepo{missed: []repositories.MissedSessionRow{
		{SessionId: uuid.New(), TrainerId: trainerA, ClientId: uuid.New()},
		{SessionId: uuid.New(), TrainerId: trainerA, ClientId: uuid.New()},
		{SessionId: uuid.New(), TrainerId: trainerA, ClientId: uuid.New()},
		{SessionId: uuid.New(), TrainerId: trainerB, ClientId: uuid.New()},
	}}
	svc, _, notif := newTrainerActivityService(retention, nil)

	result, err := svc.SendMissedSessionAlerts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, result.Notified)

	require.Len(t, notif.pushes, 2)
	summary := notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{trainerA}, summary.AccountIds)
	assert.Equal(t, localization.KeyClientMissedSessionsBody, summary.BodyKey)
	assert.Equal(t, []interface{}{3}, summary.BodyArgs)
	assert.Equal(t, ActionOpenClients, summary.Action)
	assert.Nil(t, summary.Id)
	assert.Equal(t, ActionOpenClient, notif.pushes[1].Action)
}

func TestSendMissedSessionAlerts_NeverNotifiesTwiceForTheSameSession(t *testing.T) {
	retention := &fakeRetentionRepo{missed: []repositories.MissedSessionRow{
		{SessionId: uuid.New(), TrainerId: uuid.New(), ClientId: uuid.New()},
	}}
	svc, _, notif := newTrainerActivityService(retention, nil)

	_, err := svc.SendMissedSessionAlerts(context.Background())
	require.NoError(t, err)
	second, err := svc.SendMissedSessionAlerts(context.Background())
	require.NoError(t, err)

	assert.Len(t, notif.pushes, 1)
	assert.Equal(t, 0, second.Notified)
}

func TestSendMissedSessionAlerts_Errors(t *testing.T) {
	svc, _, _ := newTrainerActivityService(&fakeRetentionRepo{err: errFake}, nil)
	_, err := svc.SendMissedSessionAlerts(context.Background())
	require.ErrorIs(t, err, errFake)

	svc, _, notif := newTrainerActivityService(&fakeRetentionRepo{missed: []repositories.MissedSessionRow{
		{SessionId: uuid.New(), TrainerId: uuid.New(), ClientId: uuid.New()},
	}}, nil)
	notif.pushErr = errFake
	result, err := svc.SendMissedSessionAlerts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)
}

// ---- SendInactiveClientsSummaries ----

func TestSendInactiveClientsSummaries_OnlyOptedInTrainersOncePerDay(t *testing.T) {
	optedIn, optedOut := uuid.New(), uuid.New()
	quietA, quietB := uuid.New(), uuid.New()
	inactive := &fakeInactiveClients{byTrainer: map[uuid.UUID][]repositories.InactiveClientRow{
		optedIn: {
			{ClientID: quietA, FirstName: "Ana", LastName: "Horvat", InactiveDays: 9},
			{ClientID: quietB, FirstName: "Ivo", LastName: "Kovač", InactiveDays: 6},
		},
		optedOut: {{ClientID: uuid.New(), InactiveDays: 7}},
	}}
	svc, store, notif := newTrainerActivityService(&fakeRetentionRepo{}, inactive)
	store.prefs[optedIn] = map[valueobjects.NotificationType]bool{valueobjects.NotificationInactiveClientsSummary: true}
	store.prefs[optedOut] = map[valueobjects.NotificationType]bool{valueobjects.NotificationInactiveClientsSummary: false}

	result, err := svc.SendInactiveClientsSummaries(context.Background())
	require.NoError(t, err)
	assert.Equal(t, &TrainerAlertResult{Scanned: 1, Notified: 1}, result)

	require.Len(t, notif.pushes, 1)
	msg := notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{optedIn}, msg.AccountIds)
	assert.Equal(t, localization.KeyInactiveClientsSummaryBodyMany, msg.BodyKey)
	assert.Equal(t, []interface{}{2, "Ana Horvat"}, msg.BodyArgs)
	assert.Equal(t, ActionOpenClients, msg.Action)

	again, err := svc.SendInactiveClientsSummaries(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, again.Notified)
	assert.Len(t, notif.pushes, 1)
}

func TestSendInactiveClientsSummaries_SingleClientLinksToThem(t *testing.T) {
	trainerId, clientId := uuid.New(), uuid.New()
	inactive := &fakeInactiveClients{byTrainer: map[uuid.UUID][]repositories.InactiveClientRow{
		trainerId: {{ClientID: clientId, FirstName: "Ana", LastName: "Horvat", InactiveDays: 6}},
	}}
	svc, store, notif := newTrainerActivityService(&fakeRetentionRepo{}, inactive)
	store.prefs[trainerId] = map[valueobjects.NotificationType]bool{valueobjects.NotificationInactiveClientsSummary: true}

	_, err := svc.SendInactiveClientsSummaries(context.Background())
	require.NoError(t, err)

	require.Len(t, notif.pushes, 1)
	assert.Equal(t, localization.KeyInactiveClientsSummaryBodyOne, notif.pushes[0].BodyKey)
	assert.Equal(t, []interface{}{"Ana Horvat", 6}, notif.pushes[0].BodyArgs)
	assert.Equal(t, clientId, *notif.pushes[0].Id)
}

func TestSendInactiveClientsSummaries_NoQuietClientsAndErrors(t *testing.T) {
	trainerId := uuid.New()
	svc, store, notif := newTrainerActivityService(&fakeRetentionRepo{}, &fakeInactiveClients{})
	store.prefs[trainerId] = map[valueobjects.NotificationType]bool{valueobjects.NotificationInactiveClientsSummary: true}

	result, err := svc.SendInactiveClientsSummaries(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)
	assert.Empty(t, notif.pushes)

	svc, store, _ = newTrainerActivityService(&fakeRetentionRepo{}, &fakeInactiveClients{err: errFake})
	store.prefs[trainerId] = map[valueobjects.NotificationType]bool{valueobjects.NotificationInactiveClientsSummary: true}
	result, err = svc.SendInactiveClientsSummaries(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)

	svc, store, _ = newTrainerActivityService(&fakeRetentionRepo{}, nil)
	store.err = errFake
	_, err = svc.SendInactiveClientsSummaries(context.Background())
	require.ErrorIs(t, err, errFake)
}

func TestFullName(t *testing.T) {
	assert.Equal(t, "Ana Horvat", fullName(" Ana ", "Horvat "))
	assert.Equal(t, "Ana", fullName("Ana", ""))
	assert.Equal(t, "", fullName("", ""))
}

// recordingCompletionNotifier receives the background notification; done is
// signalled each time it runs.
type recordingCompletionNotifier struct {
	workouts []*entities.Workout
	ctxErr   error
	done     chan struct{}
}

func (r *recordingCompletionNotifier) NotifyWorkoutCompleted(ctx context.Context, workout *entities.Workout) {
	r.workouts = append(r.workouts, workout)
	r.ctxErr = ctx.Err()
	r.done <- struct{}{}
}

func TestWorkoutService_Create_NotifiesTrainersOnlyForClientWorkouts(t *testing.T) {
	templateId := uuid.New()
	template := createTestExerciseTemplate(templateId)
	start := time.Now().UTC()
	cmd := &commands.CreateWorkoutCommand{
		Title:       "Leg day",
		Description: "Heavy",
		StartTime:   start,
		EndTime:     start.Add(time.Hour),
		Exercises: []commands.CreateExerciseCommand{{
			Index: 0, Title: "Squat", ExerciseTemplateId: templateId,
			Sets: []commands.CreateSetCommand{{Type: string(valueobjects.Normal), LoadGrams: intPtr(100000), Reps: intPtr(5)}},
		}},
	}

	for _, tc := range []struct {
		userType string
		want     int
	}{{entities.ClientAccount, 1}, {entities.TrainerAccount, 0}} {
		t.Run(tc.userType, func(t *testing.T) {
			current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: uuid.New(), Type: tc.userType}}
			templateRepo := &workoutExerciseTemplateRepoStub{template: template}
			notifier := &recordingCompletionNotifier{done: make(chan struct{}, 1)}
			svc := NewWorkoutService(&workoutRepoStub{}, templateRepo, &workoutContractRepoStub{}, &workoutRoutineRepoStub{}, nil, &noopPersonalRecordRepo{}, &notifServiceStub{}, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{}).
				WithCompletionNotifier(notifier)

			reqCtx, cancel := context.WithCancel(context.Background())
			_, err := svc.Create(reqCtx, cmd)
			require.NoError(t, err)
			cancel() // the request ends; the background push must not be cancelled

			if tc.want == 1 {
				select {
				case <-notifier.done:
				case <-time.After(2 * time.Second):
					t.Fatal("trainer notification never ran")
				}
				assert.NoError(t, notifier.ctxErr, "background context is detached from the request")
			}
			require.Len(t, notifier.workouts, tc.want)
			if tc.want == 1 {
				assert.Equal(t, "Leg day", notifier.workouts[0].Title)
				assert.Equal(t, current.user.Id, notifier.workouts[0].UserId)
			}
		})
	}
}

func TestSendMissedSessionAlerts_FailedPushIsRetriedNextRun(t *testing.T) {
	trainerId := uuid.New()
	retention := &fakeRetentionRepo{missed: []repositories.MissedSessionRow{
		{SessionId: uuid.New(), TrainerId: trainerId, ClientId: uuid.New()},
		{SessionId: uuid.New(), TrainerId: trainerId, ClientId: uuid.New()},
	}}
	svc, store, notif := newTrainerActivityService(retention, nil)
	notif.pushErr = errFake

	result, err := svc.SendMissedSessionAlerts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)
	assert.Empty(t, store.deliveries, "both session claims released")

	notif.pushErr = nil
	result, err = svc.SendMissedSessionAlerts(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 1, result.Notified)
}

func TestSendInactiveClientsSummaries_FailedPushIsRetriedAndNoDeviceNotCounted(t *testing.T) {
	trainerId := uuid.New()
	inactive := &fakeInactiveClients{byTrainer: map[uuid.UUID][]repositories.InactiveClientRow{
		trainerId: {{ClientID: uuid.New(), FirstName: "Ana", InactiveDays: 6}},
	}}
	svc, store, notif := newTrainerActivityService(&fakeRetentionRepo{}, inactive)
	store.prefs[trainerId] = map[valueobjects.NotificationType]bool{valueobjects.NotificationInactiveClientsSummary: true}

	notif.pushErr = errFake
	result, err := svc.SendInactiveClientsSummaries(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified)

	notif.pushErr = nil
	notif.noDevice = true
	result, err = svc.SendInactiveClientsSummaries(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, result.Notified, "sent, but no device reached")
	assert.Len(t, notif.pushes, 1, "the retry after the failure did go out")
}

func TestReleaseClaim_FailureIsLoggedNotPanicking(t *testing.T) {
	store := newMemoryNotificationStore()
	store.err = errFake
	releaseClaim(context.Background(), store, &testLogger{}, uuid.New(), valueobjects.NotificationContractEnding, "k")
}

func TestNotificationDeliveryCleanup(t *testing.T) {
	store := newMemoryNotificationStore()
	store.deliveries["a"] = true
	store.deliveries["b"] = true
	svc := NewNotificationDeliveryCleanupService(store, &testLogger{})

	deleted, err := svc.Run(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(2), deleted)

	deleted, err = svc.Run(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(0), deleted)

	store.err = errFake
	_, err = svc.Run(context.Background())
	require.ErrorIs(t, err, errFake)
}
