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

type planReadersStub struct {
	programs map[uuid.UUID]*entities.Program
	routines map[uuid.UUID]*entities.Routine
	trainers map[uuid.UUID]*entities.Trainer
}

func (p *planReadersStub) GetByTrainerId(_ context.Context, id uuid.UUID) (*entities.Trainer, error) {
	if trainer, ok := p.trainers[id]; ok {
		return trainer, nil
	}
	return nil, errFake
}

func (p *planReadersStub) Get(_ context.Context, id uuid.UUID) (*entities.Program, error) {
	if program, ok := p.programs[id]; ok {
		return program, nil
	}
	return nil, errFake
}

func (p *planReadersStub) GetRoutine(_ context.Context, id uuid.UUID) (*entities.Routine, error) {
	if routine, ok := p.routines[id]; ok {
		return routine, nil
	}
	return nil, errFake
}

type planClock struct{ now time.Time }

func (c *planClock) Now() time.Time { return c.now }

func newPlanNotificationService(readers *planReadersStub) (*PlanNotificationService, *memoryNotificationStore, *pushRecorder, *planClock) {
	store := newMemoryNotificationStore()
	notif := &pushRecorder{}
	clock := &planClock{now: time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC)}
	svc := NewPlanNotificationService(store, readers, readers, readers, notif, &testLogger{})
	svc.now = clock.Now
	return svc, store, notif, clock
}

func TestPlanNotifications_QuickEditsProduceOnePush(t *testing.T) {
	programId, clientId, trainerId := uuid.New(), uuid.New(), uuid.New()
	readers := &planReadersStub{programs: map[uuid.UUID]*entities.Program{programId: {Id: programId, Title: "Hypertrophy block"}}}
	svc, _, notif, clock := newPlanNotificationService(readers)
	ctx := context.Background()

	change := PlanChange{ClientId: clientId, TrainerId: trainerId, Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectProgram, SubjectId: programId}
	for i := 0; i < 5; i++ {
		svc.QueuePlanChange(ctx, &change)
		clock.now = clock.now.Add(30 * time.Second)
	}

	// Still inside the quiet period after the last edit: nothing goes out yet.
	result, err := svc.Flush(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Due)

	clock.now = clock.now.Add(planNotificationQuietPeriod)
	result, err = svc.Flush(ctx)
	require.NoError(t, err)
	assert.Equal(t, &PlanFlushResult{Due: 1, Notified: 1}, result)

	require.Len(t, notif.pushes, 1)
	msg := notif.pushes[0]
	assert.Equal(t, uuid.UUIDs{clientId}, msg.AccountIds)
	assert.Equal(t, valueobjects.NotificationPlanUpdated, msg.Type)
	assert.Equal(t, localization.KeyPlanUpdatedTitle, msg.TitleKey)
	assert.Equal(t, localization.KeyPlanUpdatedBody, msg.BodyKey)
	assert.Equal(t, []interface{}{"Hypertrophy block"}, msg.BodyArgs)
	assert.Equal(t, ActionOpenProgram, msg.Action)
	assert.Equal(t, programId, *msg.Id)
	assert.ElementsMatch(t, []string{SyncPrograms, SyncRoutines, SyncExercises, SyncSets}, msg.SyncTargets)

	again, err := svc.Flush(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, again.Due, "flushed entries are gone")
}

func TestPlanNotifications_LongEditingSessionIsCappedAtMaxWait(t *testing.T) {
	programId := uuid.New()
	readers := &planReadersStub{programs: map[uuid.UUID]*entities.Program{programId: {Id: programId, Title: "P"}}}
	svc, store, _, clock := newPlanNotificationService(readers)
	ctx := context.Background()
	clientId := uuid.New()
	start := clock.now

	for i := 0; i < 30; i++ {
		svc.QueuePlanChange(ctx, &PlanChange{ClientId: clientId, TrainerId: uuid.New(), Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectProgram, SubjectId: programId})
		clock.now = clock.now.Add(time.Minute)
	}

	assert.Equal(t, start.Add(planNotificationMaxWait), store.pending[clientId].DueAt)
}

func TestPlanNotifications_AssignedThenEditedStaysAssigned(t *testing.T) {
	routineId, otherRoutine, clientId := uuid.New(), uuid.New(), uuid.New()
	readers := &planReadersStub{routines: map[uuid.UUID]*entities.Routine{
		routineId:    {Id: routineId, Title: "Push day"},
		otherRoutine: {Id: otherRoutine, Title: "Pull day"},
	}}
	svc, _, notif, clock := newPlanNotificationService(readers)
	ctx := context.Background()

	svc.QueuePlanChange(ctx, &PlanChange{ClientId: clientId, Variant: repositories.PlanChangeAssigned, SubjectType: repositories.PlanSubjectRoutine, SubjectId: routineId})
	svc.QueuePlanChange(ctx, &PlanChange{ClientId: clientId, Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectRoutine, SubjectId: otherRoutine})

	clock.now = clock.now.Add(planNotificationQuietPeriod)
	_, err := svc.Flush(ctx)
	require.NoError(t, err)

	require.Len(t, notif.pushes, 1)
	msg := notif.pushes[0]
	assert.Equal(t, localization.KeyPlanAssignedTitle, msg.TitleKey)
	assert.Equal(t, localization.KeyPlanAssignedBody, msg.BodyKey)
	assert.Equal(t, []interface{}{"Push day"}, msg.BodyArgs)
	assert.Equal(t, ActionOpenRoutine, msg.Action)
	assert.Equal(t, routineId, *msg.Id)
}

func TestPlanNotifications_ProgramRoutineOpensTheProgram(t *testing.T) {
	programId, routineId := uuid.New(), uuid.New()
	readers := &planReadersStub{
		programs: map[uuid.UUID]*entities.Program{programId: {Id: programId, Title: ""}},
		routines: map[uuid.UUID]*entities.Routine{routineId: {Id: routineId, Title: "Day 1", ProgramId: &programId}},
	}
	svc, _, notif, clock := newPlanNotificationService(readers)

	svc.QueuePlanChange(context.Background(), &PlanChange{ClientId: uuid.New(), Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectRoutine, SubjectId: routineId})
	clock.now = clock.now.Add(planNotificationQuietPeriod)
	_, err := svc.Flush(context.Background())
	require.NoError(t, err)

	require.Len(t, notif.pushes, 1)
	assert.Equal(t, ActionOpenProgram, notif.pushes[0].Action)
	assert.Equal(t, programId, *notif.pushes[0].Id)
	assert.Equal(t, localization.KeyPlanUpdatedBodyGeneric, notif.pushes[0].BodyKey, "untitled program falls back to generic copy")
}

func TestPlanNotifications_AssignedWithoutTitleUsesGenericCopy(t *testing.T) {
	programId := uuid.New()
	readers := &planReadersStub{programs: map[uuid.UUID]*entities.Program{programId: {Id: programId}}}
	svc, _, notif, clock := newPlanNotificationService(readers)

	svc.QueuePlanChange(context.Background(), &PlanChange{ClientId: uuid.New(), Variant: repositories.PlanChangeAssigned, SubjectType: repositories.PlanSubjectProgram, SubjectId: programId})
	clock.now = clock.now.Add(planNotificationQuietPeriod)
	_, err := svc.Flush(context.Background())
	require.NoError(t, err)

	require.Len(t, notif.pushes, 1)
	assert.Equal(t, localization.KeyPlanAssignedBodyGeneric, notif.pushes[0].BodyKey)
	assert.Nil(t, notif.pushes[0].BodyArgs)
}

func TestPlanNotifications_DeletedSubjectIsSkipped(t *testing.T) {
	deletedAt := time.Now()
	deletedRoutine, deletedProgram, missing := uuid.New(), uuid.New(), uuid.New()
	readers := &planReadersStub{
		routines: map[uuid.UUID]*entities.Routine{deletedRoutine: {Id: deletedRoutine, DeletedAt: &deletedAt}},
		programs: map[uuid.UUID]*entities.Program{deletedProgram: {Id: deletedProgram, DeletedAt: &deletedAt}},
	}
	svc, _, notif, clock := newPlanNotificationService(readers)
	ctx := context.Background()

	svc.QueuePlanChange(ctx, &PlanChange{ClientId: uuid.New(), Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectRoutine, SubjectId: deletedRoutine})
	svc.QueuePlanChange(ctx, &PlanChange{ClientId: uuid.New(), Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectProgram, SubjectId: deletedProgram})
	svc.QueuePlanChange(ctx, &PlanChange{ClientId: uuid.New(), Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectRoutine, SubjectId: missing})

	clock.now = clock.now.Add(planNotificationQuietPeriod)
	result, err := svc.Flush(ctx)
	require.NoError(t, err)
	assert.Equal(t, &PlanFlushResult{Due: 3, Notified: 0}, result)
	assert.Empty(t, notif.pushes)
}

func TestPlanNotifications_Errors(t *testing.T) {
	programId := uuid.New()
	readers := &planReadersStub{programs: map[uuid.UUID]*entities.Program{programId: {Id: programId, Title: "P"}}}
	svc, store, notif, clock := newPlanNotificationService(readers)
	ctx := context.Background()

	svc.QueuePlanChange(ctx, &PlanChange{ClientId: uuid.New(), Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectProgram, SubjectId: programId})
	clock.now = clock.now.Add(planNotificationQuietPeriod)
	notif.pushErr = errFake
	result, err := svc.Flush(ctx)
	require.NoError(t, err)
	assert.Equal(t, &PlanFlushResult{Due: 1, Notified: 0, Retrying: 1}, result)

	store.err = errFake
	svc.QueuePlanChange(ctx, &PlanChange{ClientId: uuid.New()}) // logged, not returned
	_, err = svc.Flush(ctx)
	require.ErrorIs(t, err, errFake)
}

// ---- hook helpers ----

type recordingPlanQueuer struct{ changes []PlanChange }

func (r *recordingPlanQueuer) QueuePlanChange(_ context.Context, change *PlanChange) {
	r.changes = append(r.changes, *change)
}

func TestQueuePlanChangeIfCoachEdit(t *testing.T) {
	trainerId, clientId, subject := uuid.New(), uuid.New(), uuid.New()
	ctx := context.Background()

	q := &recordingPlanQueuer{}
	queuePlanChangeIfCoachEdit(ctx, q, trainerId, &clientId, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, subject)
	require.Len(t, q.changes, 1)
	assert.Equal(t, PlanChange{ClientId: clientId, TrainerId: trainerId, Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectProgram, SubjectId: subject}, q.changes[0])

	queuePlanChangeIfCoachEdit(ctx, q, clientId, &clientId, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, subject)
	queuePlanChangeIfCoachEdit(ctx, q, trainerId, nil, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, subject)
	nilId := uuid.Nil
	queuePlanChangeIfCoachEdit(ctx, q, trainerId, &nilId, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, subject)
	queuePlanChangeIfCoachEdit(ctx, nil, trainerId, &clientId, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, subject)
	assert.Len(t, q.changes, 1, "client self-edits, template edits and an unwired queuer are ignored")
}

func TestNotifyClientOfRoutineEdit(t *testing.T) {
	trainerId, clientId, routineId := uuid.New(), uuid.New(), uuid.New()
	ctx := context.Background()
	q := &recordingPlanQueuer{}
	notif := &pushRecorder{}

	notifyClientOfRoutineEdit(ctx, notif, q, trainerId, &entities.Exercise{RoutineId: &routineId}, clientId, SyncSets)
	notifyClientOfRoutineEdit(ctx, notif, q, trainerId, &entities.Exercise{WorkoutId: &routineId}, clientId, SyncSets)
	notifyClientOfRoutineEdit(ctx, notif, q, trainerId, nil, clientId, SyncSets)
	notifyClientOfRoutineEdit(ctx, notif, q, trainerId, &entities.Exercise{RoutineId: &routineId}, trainerId, SyncSets)

	require.Len(t, q.changes, 1)
	assert.Equal(t, repositories.PlanSubjectRoutine, q.changes[0].SubjectType)
	assert.Equal(t, routineId, q.changes[0].SubjectId)
	require.Len(t, notif.silent, 1, "the client syncs even if they turned plan pushes off")
	assert.Equal(t, uuid.UUIDs{clientId}, notif.silent[0].accountIds)
	assert.Equal(t, []string{SyncSets}, notif.silent[0].targets)
}

func TestRoutineService_Update_ByCoachQueuesPlanNotification(t *testing.T) {
	trainerID, clientID, routineID := uuid.New(), uuid.New(), uuid.New()
	repo := &routineRepoStub{routine: &entities.Routine{
		Id: routineID, Title: "Old", CreatedBy: trainerID, UserId: &clientID, Exercises: []entities.Exercise{},
	}}
	queuer := &recordingPlanQueuer{}
	svc := (&RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{hasActiveContract: true},
		notificationSvc:      &routineNotifStub{},
		current:              &currentUserStub{user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount}},
		logger:               &testLogger{},
	}).WithPlanNotifier(queuer)

	_, err := svc.Update(context.Background(), &commands.UpdateRotuineCommand{Id: routineID, Title: "New", Exercises: []commands.CreateExerciseCommand{}})
	require.NoError(t, err)

	require.Len(t, queuer.changes, 1)
	assert.Equal(t, clientID, queuer.changes[0].ClientId)
	assert.Equal(t, repositories.PlanChangeUpdated, queuer.changes[0].Variant)
	assert.Equal(t, routineID, queuer.changes[0].SubjectId)
}

func TestRoutineService_AssignToClient_WithPlanNotifierQueuesInsteadOfPushing(t *testing.T) {
	trainerID, clientID, originalID := uuid.New(), uuid.New(), uuid.New()
	repo := &routineRepoStub{routine: &entities.Routine{Id: originalID, Title: "Strength A", CreatedBy: trainerID, Exercises: []entities.Exercise{}}}
	notif := &routineNotifStub{}
	queuer := &recordingPlanQueuer{}
	svc := (&RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{hasActiveContract: true},
		notificationSvc:      notif,
		activityRec:          &spyActivityRecorder{},
		current: &currentUserStub{
			trainer: &entities.Trainer{Id: trainerID, FirstName: "John", LastName: "Doe"},
			user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}).WithPlanNotifier(queuer)

	_, err := svc.AssignToClient(context.Background(), &commands.AssignRoutineToClientCommand{RoutineId: originalID, ClientId: clientID})
	require.NoError(t, err)

	assert.False(t, notif.templateCalled)
	assert.False(t, notif.genericCalled)
	require.Len(t, queuer.changes, 1)
	assert.Equal(t, repositories.PlanChangeAssigned, queuer.changes[0].Variant)
	assert.Equal(t, clientID, queuer.changes[0].ClientId)
	assert.Equal(t, repo.created.Id, queuer.changes[0].SubjectId)
}

func TestProgramService_AssignToClient_QueuesNewPlanForClient(t *testing.T) {
	trainer, client, r1 := uuid.New(), uuid.New(), uuid.New()
	source, err := entities.NewProgram("PPL", nil, nil, trainer, 4, []commands.ProgramWeekCommand{weekCmd(routineDayCmd(time.Monday, r1))})
	require.NoError(t, err)
	sourceRoutine, err := entities.NewRoutine("Push", nil, trainer, nil)
	require.NoError(t, err)

	repo := &programRepoStub{getResult: source}
	queuer := &recordingPlanQueuer{}
	svc := NewProgramService(
		repo,
		&routineRepoStub{routine: sourceRoutine},
		&trainingContractRepoStub{hasContract: true},
		&routineNotifStub{},
		noopActivityRecorder{},
		&noopDashboardCache{},
		&currentUserStub{trainer: &entities.Trainer{Id: trainer}},
		&testLogger{},
	).WithPlanNotifier(queuer)

	_, err = svc.AssignToClient(context.Background(), &commands.AssignProgramToClientCommand{ProgramId: source.Id, ClientId: client})
	require.NoError(t, err)

	require.Len(t, queuer.changes, 1)
	change := queuer.changes[0]
	assert.Equal(t, client, change.ClientId)
	assert.Equal(t, trainer, change.TrainerId)
	assert.Equal(t, repositories.PlanChangeAssigned, change.Variant)
	assert.Equal(t, repositories.PlanSubjectProgram, change.SubjectType)
	assert.Equal(t, repo.assignedProgram.Id, change.SubjectId, "links the client's copy, not the trainer's master")
}

func TestProgramService_SetTrainingMaxes_QueuesPlanUpdate(t *testing.T) {
	client, trainer, programId := uuid.New(), uuid.New(), uuid.New()
	assignment := &entities.ProgramAssignment{Id: uuid.New(), ProgramId: programId, ClientId: client, TrainerId: trainer}
	repo := &programRepoStub{assignmentResult: assignment}
	queuer := &recordingPlanQueuer{}
	svc := NewProgramService(repo, nil, &trainingContractRepoStub{hasContract: true}, &routineNotifStub{}, nil, &noopDashboardCache{}, &currentUserStub{user: trainerUser(trainer)}, &testLogger{}).
		WithPlanNotifier(queuer)

	_, err := svc.SetTrainingMaxes(context.Background(), &commands.SetTrainingMaxesCommand{
		AssignmentId:  assignment.Id,
		TrainingMaxes: []commands.TrainingMaxCommand{{RoutineId: uuid.New(), ExerciseTemplateId: uuid.New(), LoadInGrams: 60000}},
	})
	require.NoError(t, err)

	require.Len(t, queuer.changes, 1)
	assert.Equal(t, repositories.PlanChangeUpdated, queuer.changes[0].Variant)
	assert.Equal(t, programId, queuer.changes[0].SubjectId)
}

func TestPlanNotifications_FailedPushIsRetriedThenDroppedWhenStale(t *testing.T) {
	programId, clientId := uuid.New(), uuid.New()
	readers := &planReadersStub{programs: map[uuid.UUID]*entities.Program{programId: {Id: programId, Title: "P"}}}
	svc, store, notif, clock := newPlanNotificationService(readers)
	ctx := context.Background()

	svc.QueuePlanChange(ctx, &PlanChange{ClientId: clientId, Variant: repositories.PlanChangeAssigned, SubjectType: repositories.PlanSubjectProgram, SubjectId: programId})
	clock.now = clock.now.Add(planNotificationQuietPeriod)

	notif.pushErr = errFake
	_, err := svc.Flush(ctx)
	require.NoError(t, err)
	require.Contains(t, store.pending, clientId, "failed push is put back")
	assert.Equal(t, clock.now.Add(planNotificationRetryDelay), store.pending[clientId].DueAt)
	assert.Equal(t, repositories.PlanChangeAssigned, store.pending[clientId].Variant)

	// FCM recovers: the retry goes out.
	notif.pushErr = nil
	clock.now = clock.now.Add(planNotificationRetryDelay)
	result, err := svc.Flush(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Notified)
	assert.Len(t, notif.pushes, 1)

	// A change that keeps failing for over an hour is dropped.
	svc.QueuePlanChange(ctx, &PlanChange{ClientId: clientId, Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectProgram, SubjectId: programId})
	notif.pushErr = errFake
	clock.now = clock.now.Add(planNotificationGiveUpAfter + planNotificationQuietPeriod)
	result, err = svc.Flush(ctx)
	require.NoError(t, err)
	assert.Equal(t, 0, result.Retrying)
	assert.NotContains(t, store.pending, clientId)
}

func TestPlanNotifications_DeviceNotReachedIsNotCounted(t *testing.T) {
	programId := uuid.New()
	readers := &planReadersStub{programs: map[uuid.UUID]*entities.Program{programId: {Id: programId, Title: "P"}}}
	svc, _, notif, clock := newPlanNotificationService(readers)
	notif.noDevice = true

	svc.QueuePlanChange(context.Background(), &PlanChange{ClientId: uuid.New(), Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectProgram, SubjectId: programId})
	clock.now = clock.now.Add(planNotificationQuietPeriod)
	result, err := svc.Flush(context.Background())
	require.NoError(t, err)
	assert.Equal(t, &PlanFlushResult{Due: 1}, result)
}

func TestPlanNotifications_IncludesTrainerName(t *testing.T) {
	programId, clientId, trainerId := uuid.New(), uuid.New(), uuid.New()
	readers := &planReadersStub{
		programs: map[uuid.UUID]*entities.Program{programId: {Id: programId, Title: "Hypertrophy block"}},
		trainers: map[uuid.UUID]*entities.Trainer{trainerId: {Id: trainerId, FirstName: "Marta", LastName: "Kos"}},
	}
	svc, _, notif, clock := newPlanNotificationService(readers)

	svc.QueuePlanChange(context.Background(), &PlanChange{ClientId: clientId, TrainerId: trainerId, Variant: repositories.PlanChangeAssigned, SubjectType: repositories.PlanSubjectProgram, SubjectId: programId})
	clock.now = clock.now.Add(planNotificationQuietPeriod)
	_, err := svc.Flush(context.Background())
	require.NoError(t, err)

	require.Len(t, notif.pushes, 1)
	assert.Equal(t, localization.KeyPlanAssignedBodyTrainer, notif.pushes[0].BodyKey)
	assert.Equal(t, []interface{}{"Marta Kos", "Hypertrophy block"}, notif.pushes[0].BodyArgs)
}

func TestPlanCopy(t *testing.T) {
	cases := []struct {
		assigned       bool
		trainer, title string
		wantTitle      string
		wantBody       string
		wantArgs       []interface{}
	}{
		{true, "Marta", "P", localization.KeyPlanAssignedTitle, localization.KeyPlanAssignedBodyTrainer, []interface{}{"Marta", "P"}},
		{true, "Marta", "", localization.KeyPlanAssignedTitle, localization.KeyPlanAssignedBodyTrainerGeneric, []interface{}{"Marta"}},
		{true, "", "P", localization.KeyPlanAssignedTitle, localization.KeyPlanAssignedBody, []interface{}{"P"}},
		{true, "", "", localization.KeyPlanAssignedTitle, localization.KeyPlanAssignedBodyGeneric, nil},
		{false, "Marta", "P", localization.KeyPlanUpdatedTitle, localization.KeyPlanUpdatedBodyTrainer, []interface{}{"Marta", "P"}},
		{false, "Marta", "", localization.KeyPlanUpdatedTitle, localization.KeyPlanUpdatedBodyTrainerGeneric, []interface{}{"Marta"}},
		{false, "", "P", localization.KeyPlanUpdatedTitle, localization.KeyPlanUpdatedBody, []interface{}{"P"}},
		{false, "", "", localization.KeyPlanUpdatedTitle, localization.KeyPlanUpdatedBodyGeneric, nil},
	}
	for _, c := range cases {
		title, body, args := planCopy(c.assigned, c.trainer, c.title)
		assert.Equal(t, c.wantTitle, title)
		assert.Equal(t, c.wantBody, body)
		assert.Equal(t, c.wantArgs, args)
	}
}

func TestPlanCopy_TranslatesWithReorderedArgs(t *testing.T) {
	require.NoError(t, localization.InitTranslations())
	args := []interface{}{"Marta Kos", "Leg day"}
	assert.Equal(t, "\u201cLeg day\u201d from Marta Kos is ready. Tap to take a look.",
		translateWithArgs("en", localization.KeyPlanAssignedBodyTrainer, args))
	assert.Equal(t, "Plan \u201eLeg day\u201d od trenera Marta Kos je spreman. Dodirnite za pregled.",
		translateWithArgs("hr", localization.KeyPlanAssignedBodyTrainer, args))
	assert.Equal(t, "Novo u planu \u201eLeg day\u201d od trenera Marta Kos. Dodirnite da vidite \u0161to je novo.",
		translateWithArgs("hr", localization.KeyPlanUpdatedBodyTrainer, args))
}

func TestRoutineService_AssignToClient_WithPlanNotifierStillSyncsClient(t *testing.T) {
	trainerID, clientID, originalID := uuid.New(), uuid.New(), uuid.New()
	repo := &routineRepoStub{routine: &entities.Routine{Id: originalID, Title: "Strength A", CreatedBy: trainerID, Exercises: []entities.Exercise{}}}
	notif := &pushRecorder{}
	svc := (&RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{hasActiveContract: true},
		notificationSvc:      notif,
		activityRec:          &spyActivityRecorder{},
		current: &currentUserStub{
			trainer: &entities.Trainer{Id: trainerID},
			user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}).WithPlanNotifier(&recordingPlanQueuer{})

	_, err := svc.AssignToClient(context.Background(), &commands.AssignRoutineToClientCommand{RoutineId: originalID, ClientId: clientID})
	require.NoError(t, err)

	var clientSynced bool
	for _, call := range notif.silent {
		if len(call.accountIds) == 1 && call.accountIds[0] == clientID && call.targets[0] == SyncRoutines {
			clientSynced = true
		}
	}
	assert.True(t, clientSynced, "client devices sync immediately; only the visible push is debounced")
}
