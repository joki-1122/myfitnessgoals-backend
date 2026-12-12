package services

import (
	"context"
	"errors"
	"myfitnessgoals-api/internal/application/interfaces"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

// --- Test Stubs ---

type workoutRepoStub struct {
	workout          *entities.Workout
	workouts         []entities.Workout
	totalCount       int64
	getWorkoutErr    error
	createWorkoutErr error
	updateWorkoutErr error
	deleteWorkoutErr error
	reopenedSessions int
	lastCreated      *entities.Workout
	lastUpdated      *entities.Workout
	lastByRoutine    *entities.Workout
	lastByRoutineErr error

	lastCompletedWorkout *entities.Workout
	lastCompletedSession *entities.ScheduledSession
	completeSessionErr   error
}

func (w *workoutRepoStub) CreateWorkout(_ context.Context, workout *entities.Workout) error {
	w.lastCreated = workout
	return w.createWorkoutErr
}

func (w *workoutRepoStub) CreateWorkoutAndCompleteSession(_ context.Context, workout *entities.Workout, session *entities.ScheduledSession) error {
	w.lastCompletedWorkout = workout
	w.lastCompletedSession = session
	return w.completeSessionErr
}

func (w *workoutRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID, _ string) ([]entities.Workout, error) {
	return nil, nil
}

func (w *workoutRepoStub) GetWorkout(_ context.Context, _ uuid.UUID) (*entities.Workout, error) {
	if w.getWorkoutErr != nil {
		return nil, w.getWorkoutErr
	}
	return w.workout, nil
}

func (w *workoutRepoStub) UpdateWorkout(_ context.Context, workout *entities.Workout) error {
	w.lastUpdated = workout
	return w.updateWorkoutErr
}

func (w *workoutRepoStub) DeleteWorkout(_ context.Context, _ uuid.UUID) (int, error) {
	return w.reopenedSessions, w.deleteWorkoutErr
}

func (w *workoutRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _, _ int, _ string, _, _ *time.Time) ([]entities.Workout, int64, error) {
	if w.workouts != nil {
		return w.workouts, w.totalCount, nil
	}
	return nil, 0, nil
}

func (w *workoutRepoStub) BulkCreateWorkouts(_ context.Context, _ []*entities.Workout) error {
	return nil
}

func (w *workoutRepoStub) ExistsByUserAndStartTime(_ context.Context, _ uuid.UUID, _ []time.Time) (map[time.Time]bool, error) {
	return map[time.Time]bool{}, nil
}

func (w *workoutRepoStub) GetLastByRoutineAndUser(_ context.Context, _, _ uuid.UUID) (*entities.Workout, error) {
	return w.lastByRoutine, w.lastByRoutineErr
}

type workoutRoutineRepoStub struct {
	routine       *entities.Routine
	getRoutineErr error
}

func (r *workoutRoutineRepoStub) CreateRoutine(_ context.Context, _ *entities.Routine) error {
	return nil
}

func (r *workoutRoutineRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID, _ string) ([]entities.Routine, error) {
	return nil, nil
}

func (r *workoutRoutineRepoStub) GetRoutine(_ context.Context, _ uuid.UUID) (*entities.Routine, error) {
	if r.getRoutineErr != nil {
		return nil, r.getRoutineErr
	}
	return r.routine, nil
}

func (r *workoutRoutineRepoStub) GetRoutines(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.Routine, error) {
	if r.getRoutineErr != nil {
		return nil, r.getRoutineErr
	}
	result := make(map[uuid.UUID]*entities.Routine, len(ids))
	if r.routine != nil {
		for _, id := range ids {
			result[id] = r.routine
		}
	}
	return result, nil
}

func (r *workoutRoutineRepoStub) UpdateRoutine(_ context.Context, _ *entities.Routine) error {
	return nil
}

func (r *workoutRoutineRepoStub) DeleteRoutine(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (r *workoutRoutineRepoStub) GetRoutineCreatorId(_ context.Context, _ uuid.UUID) (uuid.UUID, error) {
	if r.getRoutineErr != nil {
		return uuid.Nil, r.getRoutineErr
	}
	if r.routine == nil {
		return uuid.Nil, nil
	}
	return r.routine.CreatedBy, nil
}

func (r *workoutRoutineRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _ string, _ *string, _, _ *uuid.UUID) ([]entities.Routine, int64, error) {
	return nil, 0, nil
}

func (r *workoutRoutineRepoStub) IsRoutineAssignedToClient(_ context.Context, _, _ uuid.UUID, _ string) (bool, error) {
	return false, nil
}

type workoutContractRepoStub struct {
	hasActiveContract bool
	err               error
}

func (c *workoutContractRepoStub) Create(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}

func (c *workoutContractRepoStub) SyncTrainerTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (c *workoutContractRepoStub) SyncClientTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (c *workoutContractRepoStub) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (c *workoutContractRepoStub) Update(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}

func (c *workoutContractRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _, _ string) ([]entities.TrainingContract, int64, error) {
	return nil, 0, nil
}

func (c *workoutContractRepoStub) ExistsByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (c *workoutContractRepoStub) HasActiveContract(_ context.Context, _, _ uuid.UUID) (bool, error) {
	if c.err != nil {
		return false, c.err
	}
	return c.hasActiveContract, nil
}

func (c *workoutContractRepoStub) GetExpiredActiveContracts(_ context.Context) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (c *workoutContractRepoStub) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

type workoutCurrentUserStub struct {
	user   *shared.CurrentUser
	getErr error
}

func (c *workoutCurrentUserStub) Get(_ context.Context) (*shared.CurrentUser, error) {
	if c.getErr != nil {
		return nil, c.getErr
	}
	return c.user, nil
}

func (c *workoutCurrentUserStub) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return nil, nil
}

func (c *workoutCurrentUserStub) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, nil
}

type notifServiceStub struct {
	silentSyncCalled bool
	syncAccountIds   uuid.UUIDs
	syncTargets      []string
}

func (n *notifServiceStub) SilentSync(_ context.Context, accountIds uuid.UUIDs, syncTargets ...string) error {
	n.silentSyncCalled = true
	n.syncAccountIds = accountIds
	n.syncTargets = syncTargets
	return nil
}

func (n *notifServiceStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (n *notifServiceStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *notifServiceStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (n *notifServiceStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *notifServiceStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

type workoutExerciseTemplateRepoStub struct {
	template       *entities.ExerciseTemplate
	getTemplateErr error
}

func (e *workoutExerciseTemplateRepoStub) CreateTemplate(_ context.Context, _ *entities.ExerciseTemplate) error {
	return nil
}

func (e *workoutExerciseTemplateRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, error) {
	return nil, nil
}

func (e *workoutExerciseTemplateRepoStub) GetTemplate(_ context.Context, _ uuid.UUID) (*entities.ExerciseTemplate, error) {
	if e.getTemplateErr != nil {
		return nil, e.getTemplateErr
	}
	return e.template, nil
}

func (e *workoutExerciseTemplateRepoStub) UpdateTemplate(_ context.Context, _ *entities.ExerciseTemplate) error {
	return nil
}

func (e *workoutExerciseTemplateRepoStub) DeleteTemplate(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (e *workoutExerciseTemplateRepoStub) UpdateTemplateImage(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (e *workoutExerciseTemplateRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (e *workoutExerciseTemplateRepoStub) GetPaginatedAdmin(_ context.Context, _, _ int, _, _, _ string) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (e *workoutExerciseTemplateRepoStub) FindByNamesEn(_ context.Context, _ []string, _ uuid.UUID) (map[string]*entities.ExerciseTemplate, error) {
	return map[string]*entities.ExerciseTemplate{}, nil
}

func (e *workoutExerciseTemplateRepoStub) FindByIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	return map[uuid.UUID]*entities.ExerciseTemplate{}, nil
}

// --- Test Helpers ---

func createTestWorkout(id, userId uuid.UUID, title string) *entities.Workout {
	now := time.Now().UTC()
	return &entities.Workout{
		Id:          id,
		Title:       title,
		Description: "Test description",
		UserId:      userId,
		RoutineId:   nil,
		StartTime:   now,
		EndTime:     now.Add(1 * time.Hour),
		Exercises:   []entities.Exercise{},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func createTestExerciseTemplate(id uuid.UUID) *entities.ExerciseTemplate {
	return &entities.ExerciseTemplate{
		Id:       id,
		NameEn:   "Test Exercise",
		Modality: valueobjects.ModalityWeightAndReps,
	}
}

// --- Tests ---

func TestWorkoutService_Create_RecordsActivity(t *testing.T) {
	ctx := context.Background()
	userId := uuid.New()
	templateId := uuid.New()
	startTime := time.Now().UTC()
	endTime := startTime.Add(1 * time.Hour)

	template := createTestExerciseTemplate(templateId)

	activity := &spyActivityRecorder{}
	svc := NewWorkoutService(
		&workoutRepoStub{},
		&workoutExerciseTemplateRepoStub{template: template},
		&workoutContractRepoStub{},
		&workoutRoutineRepoStub{},
		nil,
		&noopPersonalRecordRepo{},
		&notifServiceStub{},
		activity,
		&noopDashboardCache{},
		&workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}},
		&testLogger{},
	)

	cmd := &commands.CreateWorkoutCommand{
		Title:       "Leg day",
		Description: "Test description",
		StartTime:   startTime,
		EndTime:     endTime,
		Exercises: []commands.CreateExerciseCommand{
			{
				Index:              0,
				Title:              "Squat",
				ExerciseTemplateId: templateId,
				Sets:               []commands.CreateSetCommand{{Type: string(valueobjects.Normal), LoadGrams: intPtr(10000), Reps: intPtr(10)}},
			},
		},
	}

	result, err := svc.Create(ctx, cmd)

	require.NoError(t, err)
	require.Len(t, activity.recorded, 1)
	rec := activity.recorded[0]
	assert.Equal(t, valueobjects.ActivityActionCreated, rec.Action)
	assert.Equal(t, valueobjects.ActivityResourceWorkout, rec.ResourceType)
	assert.Equal(t, userId, rec.SubjectUserId)
	assert.Equal(t, userId, rec.ActorId)
	assert.Equal(t, entities.ClientAccount, rec.ActorType)
	assert.Equal(t, result.ID, rec.ResourceId)
	assert.Equal(t, "Leg day", rec.Summary)
}

// prDetectionTemplateRepoStub overrides FindByIds (used only by personal
// record detection) while reusing workoutExerciseTemplateRepoStub for the
// other ExerciseTemplateRepository methods.
type prDetectionTemplateRepoStub struct {
	*workoutExerciseTemplateRepoStub
	byId map[uuid.UUID]*entities.ExerciseTemplate
}

func (r *prDetectionTemplateRepoStub) FindByIds(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	result := make(map[uuid.UUID]*entities.ExerciseTemplate)
	for _, id := range ids {
		if t, ok := r.byId[id]; ok {
			result[id] = t
		}
	}
	return result, nil
}

func TestWorkoutService_Create_DetectsAndPersistsNewPersonalRecords(t *testing.T) {
	ctx := context.Background()
	userId := uuid.New()
	templateId := uuid.New()
	startTime := time.Now().UTC()
	endTime := startTime.Add(1 * time.Hour)

	template := createTestExerciseTemplate(templateId)
	templateRepo := &prDetectionTemplateRepoStub{
		workoutExerciseTemplateRepoStub: &workoutExerciseTemplateRepoStub{template: template},
		byId:                            map[uuid.UUID]*entities.ExerciseTemplate{templateId: template},
	}
	prRepo := &personalRecordRepoStub{}
	notif := &notifServiceStub{}
	current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}

	svc := NewWorkoutService(&workoutRepoStub{}, templateRepo, &workoutContractRepoStub{}, &workoutRoutineRepoStub{}, nil, prRepo, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

	cmd := &commands.CreateWorkoutCommand{
		Title:       "Leg day",
		Description: "Test description",
		StartTime:   startTime,
		EndTime:     endTime,
		Exercises: []commands.CreateExerciseCommand{
			{
				Index:              0,
				Title:              "Squat",
				ExerciseTemplateId: templateId,
				Sets:               []commands.CreateSetCommand{{Type: string(valueobjects.Normal), LoadGrams: intPtr(100000), Reps: intPtr(5)}},
			},
		},
	}

	result, err := svc.Create(ctx, cmd)

	require.NoError(t, err)
	require.NotEmpty(t, result.NewRecords, "a fresh 100kg heaviest-load set with no prior bests must be reported as a new record")
	assert.Equal(t, 1, prRepo.createManyCall)
	assert.NotEmpty(t, prRepo.lastCreated)
	assert.True(t, notif.silentSyncCalled)
	assert.Contains(t, notif.syncTargets, SyncPersonalRecords)
}

func TestWorkoutService_Create_NoNewPersonalRecords_NoSyncOrPersist(t *testing.T) {
	ctx := context.Background()
	userId := uuid.New()
	templateId := uuid.New()
	startTime := time.Now().UTC()
	endTime := startTime.Add(1 * time.Hour)

	template := createTestExerciseTemplate(templateId)
	templateRepo := &prDetectionTemplateRepoStub{
		workoutExerciseTemplateRepoStub: &workoutExerciseTemplateRepoStub{template: template},
		byId:                            map[uuid.UUID]*entities.ExerciseTemplate{templateId: template},
	}
	// Existing best already beats anything the new workout could set.
	prRepo := &personalRecordRepoStub{
		currentBests: []entities.PersonalRecord{
			{ExerciseTemplateId: templateId, RecordType: valueobjects.RecordHeaviestLoad, LoadInGrams: intPtr(200000)},
			{ExerciseTemplateId: templateId, RecordType: valueobjects.RecordBestSetVolume, LoadInGrams: intPtr(2000000)},
			{ExerciseTemplateId: templateId, RecordType: valueobjects.RecordBestSessionVolume, LoadInGrams: intPtr(2000000)},
			{ExerciseTemplateId: templateId, RecordType: valueobjects.RecordEstimatedOneRepMax, LoadInGrams: intPtr(2000000)},
		},
	}
	notif := &notifServiceStub{}
	current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}

	svc := NewWorkoutService(&workoutRepoStub{}, templateRepo, &workoutContractRepoStub{}, &workoutRoutineRepoStub{}, nil, prRepo, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

	cmd := &commands.CreateWorkoutCommand{
		Title:       "Leg day",
		Description: "Test description",
		StartTime:   startTime,
		EndTime:     endTime,
		Exercises: []commands.CreateExerciseCommand{
			{
				Index:              0,
				Title:              "Squat",
				ExerciseTemplateId: templateId,
				Sets:               []commands.CreateSetCommand{{Type: string(valueobjects.Normal), LoadGrams: intPtr(100000), Reps: intPtr(5)}},
			},
		},
	}

	result, err := svc.Create(ctx, cmd)

	require.NoError(t, err)
	assert.Empty(t, result.NewRecords)
	assert.Equal(t, 0, prRepo.createManyCall)
	assert.NotContains(t, notif.syncTargets, SyncPersonalRecords)
}

func TestWorkoutService_Create_Success(t *testing.T) {
	t.Run("creates workout successfully without routine", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		templateId := uuid.New()
		startTime := time.Now().UTC()
		endTime := startTime.Add(1 * time.Hour)

		template := createTestExerciseTemplate(templateId)

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{template: template}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := &commands.CreateWorkoutCommand{
			Title:       "Morning Workout",
			Description: "Test description",
			RoutineId:   nil,
			StartTime:   startTime,
			EndTime:     endTime,
			Exercises: []commands.CreateExerciseCommand{
				{
					Index:              0,
					Title:              "Bench Press",
					ExerciseTemplateId: templateId,
					Sets: []commands.CreateSetCommand{
						{Type: string(valueobjects.Normal), LoadGrams: intPtr(10000), Reps: intPtr(10)},
					},
				},
			},
		}

		result, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, "Morning Workout", result.Title)
		assert.Equal(t, userId, result.UserId)
		assert.Nil(t, result.RoutineId)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, userId, notif.syncAccountIds[0])
		assert.Len(t, notif.syncAccountIds, 1)
	})

	t.Run("creates workout successfully with routine and syncs both client and trainer", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		trainerId := uuid.New()
		routineId := uuid.New()
		templateId := uuid.New()
		startTime := time.Now().UTC()
		endTime := startTime.Add(1 * time.Hour)

		template := createTestExerciseTemplate(templateId)
		routine := &entities.Routine{
			Id:        routineId,
			CreatedBy: trainerId,
		}

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{template: template}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{routine: routine}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := &commands.CreateWorkoutCommand{
			Title:       "Morning Workout",
			Description: "Test description",
			RoutineId:   &routineId,
			StartTime:   startTime,
			EndTime:     endTime,
			Exercises: []commands.CreateExerciseCommand{
				{
					Index:              0,
					Title:              "Bench Press",
					ExerciseTemplateId: templateId,
					Sets: []commands.CreateSetCommand{
						{Type: string(valueobjects.Normal), LoadGrams: intPtr(10000), Reps: intPtr(10)},
					},
				},
			},
		}

		result, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, routineId, *result.RoutineId)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, 2, len(notif.syncAccountIds))
		assert.Contains(t, notif.syncAccountIds, clientId)
		assert.Contains(t, notif.syncAccountIds, trainerId)
	})
}

func TestWorkoutService_Create_CompletesScheduledSession(t *testing.T) {
	newCmd := func(routineId uuid.UUID, sessionId *uuid.UUID) *commands.CreateWorkoutCommand {
		templateId := uuid.New()
		startTime := time.Now().UTC()
		return &commands.CreateWorkoutCommand{
			Title:              "Push Day",
			Description:        "Catch-up session",
			RoutineId:          &routineId,
			StartTime:          startTime,
			EndTime:            startTime.Add(time.Hour),
			ScheduledSessionId: sessionId,
			Exercises: []commands.CreateExerciseCommand{{
				Index:              0,
				Title:              "Bench Press",
				ExerciseTemplateId: templateId,
				Sets:               []commands.CreateSetCommand{{Type: string(valueobjects.Normal), LoadGrams: intPtr(20000), Reps: intPtr(8)}},
			}},
		}
	}

	setup := func(clientId, trainerId, routineId uuid.UUID, sessionStatus entities.ScheduledSessionStatus) (*workoutRepoStub, *programRepoStub, *entities.ScheduledSession) {
		session := &entities.ScheduledSession{
			Id:            uuid.New(),
			AssignmentId:  uuid.New(),
			ClientId:      clientId,
			TrainerId:     trainerId,
			RoutineId:     routineId,
			ScheduledDate: time.Now().UTC().AddDate(0, 0, -14), // overdue, tests catch-up
			Status:        sessionStatus,
		}
		workoutRepo := &workoutRepoStub{}
		programRepo := &programRepoStub{sessionResult: session}
		return workoutRepo, programRepo, session
	}

	t.Run("links a new workout to an overdue (catch-up) planned session", func(t *testing.T) {
		ctx := context.Background()
		clientId, trainerId, routineId := uuid.New(), uuid.New(), uuid.New()
		templateId := uuid.New()

		workoutRepo, programRepo, session := setup(clientId, trainerId, routineId, entities.ScheduledSessionPlanned)
		templateRepo := &workoutExerciseTemplateRepoStub{template: createTestExerciseTemplate(templateId)}
		routineRepo := &workoutRoutineRepoStub{routine: &entities.Routine{Id: routineId, CreatedBy: trainerId}}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, &workoutContractRepoStub{}, routineRepo, programRepo, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := newCmd(routineId, &session.Id)
		cmd.Exercises[0].ExerciseTemplateId = templateId

		result, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		require.NotNil(t, result)
		// The atomic path was used, not the plain create.
		assert.Nil(t, workoutRepo.lastCreated)
		require.NotNil(t, workoutRepo.lastCompletedWorkout)
		require.NotNil(t, workoutRepo.lastCompletedSession)
		assert.Equal(t, result.ID, workoutRepo.lastCompletedWorkout.Id)
		assert.Equal(t, entities.ScheduledSessionDone, workoutRepo.lastCompletedSession.Status)
		require.NotNil(t, workoutRepo.lastCompletedSession.CompletedWorkoutId)
		assert.Equal(t, result.ID, *workoutRepo.lastCompletedSession.CompletedWorkoutId)
	})

	t.Run("rejects completing another client's session", func(t *testing.T) {
		ctx := context.Background()
		clientId, otherClientId, trainerId, routineId := uuid.New(), uuid.New(), uuid.New(), uuid.New()
		templateId := uuid.New()

		workoutRepo, programRepo, session := setup(otherClientId, trainerId, routineId, entities.ScheduledSessionPlanned)
		templateRepo := &workoutExerciseTemplateRepoStub{template: createTestExerciseTemplate(templateId)}
		routineRepo := &workoutRoutineRepoStub{routine: &entities.Routine{Id: routineId, CreatedBy: trainerId}}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}

		svc := NewWorkoutService(workoutRepo, templateRepo, &workoutContractRepoStub{}, routineRepo, programRepo, &noopPersonalRecordRepo{}, &notifServiceStub{}, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := newCmd(routineId, &session.Id)
		cmd.Exercises[0].ExerciseTemplateId = templateId

		_, err := svc.Create(ctx, cmd)
		require.Error(t, err)
		assert.Nil(t, workoutRepo.lastCompletedWorkout)
	})

	t.Run("rejects a workout whose routine doesn't match the session's routine", func(t *testing.T) {
		ctx := context.Background()
		clientId, trainerId, routineId, otherRoutineId := uuid.New(), uuid.New(), uuid.New(), uuid.New()
		templateId := uuid.New()

		workoutRepo, programRepo, session := setup(clientId, trainerId, routineId, entities.ScheduledSessionPlanned)
		templateRepo := &workoutExerciseTemplateRepoStub{template: createTestExerciseTemplate(templateId)}
		routineRepo := &workoutRoutineRepoStub{routine: &entities.Routine{Id: otherRoutineId, CreatedBy: trainerId}}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}

		svc := NewWorkoutService(workoutRepo, templateRepo, &workoutContractRepoStub{}, routineRepo, programRepo, &noopPersonalRecordRepo{}, &notifServiceStub{}, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := newCmd(otherRoutineId, &session.Id) // workout for a different routine than the session
		cmd.Exercises[0].ExerciseTemplateId = templateId

		_, err := svc.Create(ctx, cmd)
		require.Error(t, err)
		assert.Nil(t, workoutRepo.lastCompletedWorkout)
	})

	t.Run("rejects completing an already-done session", func(t *testing.T) {
		ctx := context.Background()
		clientId, trainerId, routineId := uuid.New(), uuid.New(), uuid.New()
		templateId := uuid.New()

		workoutRepo, programRepo, session := setup(clientId, trainerId, routineId, entities.ScheduledSessionDone)
		templateRepo := &workoutExerciseTemplateRepoStub{template: createTestExerciseTemplate(templateId)}
		routineRepo := &workoutRoutineRepoStub{routine: &entities.Routine{Id: routineId, CreatedBy: trainerId}}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}

		svc := NewWorkoutService(workoutRepo, templateRepo, &workoutContractRepoStub{}, routineRepo, programRepo, &noopPersonalRecordRepo{}, &notifServiceStub{}, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := newCmd(routineId, &session.Id)
		cmd.Exercises[0].ExerciseTemplateId = templateId

		_, err := svc.Create(ctx, cmd)
		require.Error(t, err)
		assert.Nil(t, workoutRepo.lastCompletedWorkout)
	})

	t.Run("suppresses personal records when the completed session is a deload week", func(t *testing.T) {
		ctx := context.Background()
		clientId, trainerId, routineId := uuid.New(), uuid.New(), uuid.New()
		templateId := uuid.New()

		session := &entities.ScheduledSession{
			Id:            uuid.New(),
			AssignmentId:  uuid.New(),
			ClientId:      clientId,
			TrainerId:     trainerId,
			RoutineId:     routineId,
			ScheduledDate: time.Now().UTC(),
			Status:        entities.ScheduledSessionPlanned,
			IsDeload:      true,
		}
		workoutRepo := &workoutRepoStub{}
		programRepo := &programRepoStub{sessionResult: session}
		template := createTestExerciseTemplate(templateId)
		templateRepo := &prDetectionTemplateRepoStub{
			workoutExerciseTemplateRepoStub: &workoutExerciseTemplateRepoStub{template: template},
			byId:                            map[uuid.UUID]*entities.ExerciseTemplate{templateId: template},
		}
		routineRepo := &workoutRoutineRepoStub{routine: &entities.Routine{Id: routineId, CreatedBy: trainerId}}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}
		prRepo := &personalRecordRepoStub{}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, &workoutContractRepoStub{}, routineRepo, programRepo, prRepo, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := newCmd(routineId, &session.Id)
		cmd.Exercises[0].ExerciseTemplateId = templateId
		// A heavy set that would clearly set a heaviest-load/1RM record outside a deload week.
		cmd.Exercises[0].Sets = []commands.CreateSetCommand{{Type: string(valueobjects.Normal), LoadGrams: intPtr(100000), Reps: intPtr(5)}}

		result, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		assert.Empty(t, result.NewRecords, "a deload-flagged session must never surface a new personal record")
		assert.Equal(t, 0, prRepo.createManyCall)
		assert.NotContains(t, notif.syncTargets, SyncPersonalRecords)
	})
}

func TestWorkoutService_Create_ValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		cmd         *commands.CreateWorkoutCommand
		expectError string
	}{
		{
			name: "empty title",
			cmd: &commands.CreateWorkoutCommand{
				Title:       "",
				Description: "Description",
				StartTime:   time.Now().UTC(),
				EndTime:     time.Now().UTC().Add(1 * time.Hour),
				Exercises:   []commands.CreateExerciseCommand{},
			},
			expectError: "title_char_exceded",
		},
		{
			name: "end time before start time",
			cmd: &commands.CreateWorkoutCommand{
				Title:       "Workout",
				Description: "Description",
				StartTime:   time.Now().UTC().Add(1 * time.Hour),
				EndTime:     time.Now().UTC(),
				Exercises:   []commands.CreateExerciseCommand{},
			},
			expectError: "end_time_before_start_time",
		},
		{
			name: "workout duration exceeds 8 hours",
			cmd: &commands.CreateWorkoutCommand{
				Title:       "Workout",
				Description: "Description",
				StartTime:   time.Now().UTC(),
				EndTime:     time.Now().UTC().Add(9 * time.Hour),
				Exercises:   []commands.CreateExerciseCommand{},
			},
			expectError: "workout_duration_too_long",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			userId := uuid.New()

			workoutRepo := &workoutRepoStub{}
			templateRepo := &workoutExerciseTemplateRepoStub{}
			contractRepo := &workoutContractRepoStub{}
			routineRepo := &workoutRoutineRepoStub{}
			current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
			notif := &notifServiceStub{}

			svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

			result, err := svc.Create(ctx, tt.cmd)

			assert.Error(t, err)
			assert.Nil(t, result)
			var appErr *apperrors.AppError
			require.ErrorAs(t, err, &appErr)
			// Check that it's a validation error (the specific code may be translated)
			assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
		})
	}
}

func TestWorkoutService_Create_ExerciseModalityValidation(t *testing.T) {
	t.Run("returns error when exercise template fetch fails", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		templateId := uuid.New()
		startTime := time.Now().UTC()
		endTime := startTime.Add(1 * time.Hour)

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{getTemplateErr: errors.New("template not found")}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := &commands.CreateWorkoutCommand{
			Title:       "Workout",
			Description: "Description",
			RoutineId:   nil,
			StartTime:   startTime,
			EndTime:     endTime,
			Exercises: []commands.CreateExerciseCommand{
				{
					Index:              0,
					Title:              "Bench Press",
					ExerciseTemplateId: templateId,
					Sets:               []commands.CreateSetCommand{},
				},
			},
		}

		result, err := svc.Create(ctx, cmd)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "template not found")
	})

	t.Run("returns error when set fields don't match modality", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		templateId := uuid.New()
		startTime := time.Now().UTC()
		endTime := startTime.Add(1 * time.Hour)

		template := createTestExerciseTemplate(templateId)

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{template: template}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := &commands.CreateWorkoutCommand{
			Title:       "Workout",
			Description: "Description",
			RoutineId:   nil,
			StartTime:   startTime,
			EndTime:     endTime,
			Exercises: []commands.CreateExerciseCommand{
				{
					Index:              0,
					Title:              "Bench Press",
					ExerciseTemplateId: templateId,
					Sets: []commands.CreateSetCommand{
						// Weighted exercise but no LoadGrams provided
						{Reps: intPtr(10)},
					},
				},
			},
		}

		result, err := svc.Create(ctx, cmd)

		assert.Error(t, err)
		assert.Nil(t, result)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
	})
}

func TestWorkoutService_Update_Success(t *testing.T) {
	t.Run("updates workout successfully", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		workoutId := uuid.New()
		templateId := uuid.New()

		template := createTestExerciseTemplate(templateId)
		workout := createTestWorkout(workoutId, userId, "Old Title")

		workoutRepo := &workoutRepoStub{workout: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{template: template}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := &commands.UpdateWorkoutCommand{
			Id:    workoutId,
			Title: "New Title",
			Exercises: []commands.CreateExerciseCommand{
				{
					Index:              0,
					Title:              "Bench Press",
					ExerciseTemplateId: templateId,
					Sets: []commands.CreateSetCommand{
						{Type: string(valueobjects.Normal), LoadGrams: intPtr(10000), Reps: intPtr(10)},
					},
				},
			},
		}

		result, err := svc.Update(ctx, cmd)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, "New Title", result.Title)
		assert.True(t, notif.silentSyncCalled)
		assert.NotNil(t, workoutRepo.lastUpdated)
	})
}

func TestWorkoutService_Update_OwnershipCheck(t *testing.T) {
	t.Run("returns forbidden error when user doesn't own workout", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		otherUserId := uuid.New()
		workoutId := uuid.New()
		templateId := uuid.New()

		template := createTestExerciseTemplate(templateId)
		workout := createTestWorkout(workoutId, otherUserId, "Workout")

		workoutRepo := &workoutRepoStub{workout: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{template: template}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		cmd := &commands.UpdateWorkoutCommand{
			Id:    workoutId,
			Title: "New Title",
			Exercises: []commands.CreateExerciseCommand{
				{
					Index:              0,
					Title:              "Bench Press",
					ExerciseTemplateId: templateId,
					Sets: []commands.CreateSetCommand{
						{Type: string(valueobjects.Normal), LoadGrams: intPtr(10000), Reps: intPtr(10)},
					},
				},
			},
		}

		result, err := svc.Update(ctx, cmd)

		assert.Error(t, err)
		assert.Nil(t, result)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
		assert.Equal(t, 403, appErr.HTTPStatus)
	})
}

func TestWorkoutService_Delete_Success(t *testing.T) {
	t.Run("deletes workout successfully", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		workoutId := uuid.New()

		workout := createTestWorkout(workoutId, userId, "Workout")

		workoutRepo := &workoutRepoStub{workout: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		err := svc.Delete(ctx, workoutId)

		assert.NoError(t, err)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, userId, notif.syncAccountIds[0])
		assert.Len(t, notif.syncAccountIds, 1)
	})
}

func TestWorkoutService_Delete_OwnershipCheck(t *testing.T) {
	t.Run("returns forbidden error when user doesn't own workout", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		otherUserId := uuid.New()
		workoutId := uuid.New()

		workout := createTestWorkout(workoutId, otherUserId, "Workout")

		workoutRepo := &workoutRepoStub{workout: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		err := svc.Delete(ctx, workoutId)

		assert.Error(t, err)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
		assert.Equal(t, 403, appErr.HTTPStatus)
	})
}

func TestWorkoutService_Get_Success(t *testing.T) {
	t.Run("returns workout when user owns it", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		workoutId := uuid.New()

		workout := createTestWorkout(workoutId, userId, "Workout")

		workoutRepo := &workoutRepoStub{workout: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.Get(ctx, workoutId)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, workoutId, result.ID)
		assert.Equal(t, userId, result.UserId)
	})

	t.Run("returns workout when trainer has active contract with client", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		trainerId := uuid.New()
		workoutId := uuid.New()

		workout := createTestWorkout(workoutId, clientId, "Workout")

		workoutRepo := &workoutRepoStub{workout: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{hasActiveContract: true}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.Get(ctx, workoutId)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, workoutId, result.ID)
	})
}

func TestWorkoutService_Get_NotFound(t *testing.T) {
	t.Run("returns error when workout not found", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		workoutId := uuid.New()

		workoutRepo := &workoutRepoStub{getWorkoutErr: errors.New("workout not found")}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.Get(ctx, workoutId)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "workout not found")
	})
}

func TestWorkoutService_Get_AuthorizationErrors(t *testing.T) {
	t.Run("returns forbidden when non-owner tries to access workout", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		otherClientId := uuid.New()
		workoutId := uuid.New()

		workout := createTestWorkout(workoutId, clientId, "Workout")

		workoutRepo := &workoutRepoStub{workout: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: otherClientId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.Get(ctx, workoutId)

		assert.Error(t, err)
		assert.Nil(t, result)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
		assert.Equal(t, 403, appErr.HTTPStatus)
	})

	t.Run("returns forbidden when trainer has no active contract", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		trainerId := uuid.New()
		workoutId := uuid.New()

		workout := createTestWorkout(workoutId, clientId, "Workout")

		workoutRepo := &workoutRepoStub{workout: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{hasActiveContract: false}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.Get(ctx, workoutId)

		assert.Error(t, err)
		assert.Nil(t, result)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
		assert.Equal(t, 403, appErr.HTTPStatus)
	})
}

func TestWorkoutService_GetPaginated_Success(t *testing.T) {
	t.Run("returns paginated workouts for own user", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()

		workouts := []entities.Workout{
			*createTestWorkout(uuid.New(), userId, "Workout 1"),
			*createTestWorkout(uuid.New(), userId, "Workout 2"),
		}

		workoutRepo := &workoutRepoStub{workouts: workouts, totalCount: 2}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: userId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetPaginated(ctx, 1, 20, "", nil, nil, nil)

		assert.NoError(t, err)
		assert.Equal(t, 2, len(result.Items))
		assert.Equal(t, int64(2), result.TotalItems)
		assert.Equal(t, 1, result.Page)
		assert.Equal(t, 20, result.PageSize)
	})

	t.Run("returns paginated workouts for trainer with active contract", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		trainerId := uuid.New()

		workouts := []entities.Workout{
			*createTestWorkout(uuid.New(), clientId, "Workout 1"),
		}

		workoutRepo := &workoutRepoStub{workouts: workouts, totalCount: 1}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{hasActiveContract: true}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetPaginated(ctx, 1, 20, "search", &clientId, nil, nil)

		assert.NoError(t, err)
		assert.Equal(t, 1, len(result.Items))
	})
}

func TestWorkoutService_GetPaginated_AuthorizationErrors(t *testing.T) {
	t.Run("returns forbidden when non-trainer tries to access other user's workouts", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		otherClientId := uuid.New()

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetPaginated(ctx, 1, 20, "", &otherClientId, nil, nil)

		assert.Error(t, err)
		assert.Empty(t, result.Items)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
	})

	t.Run("returns forbidden when trainer has no active contract", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		trainerId := uuid.New()

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{hasActiveContract: false}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetPaginated(ctx, 1, 20, "", &clientId, nil, nil)

		assert.Error(t, err)
		assert.Empty(t, result.Items)
		var appErr *apperrors.AppError
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
	})
}

func TestWorkoutService_getSyncAccountIds(t *testing.T) {
	t.Run("returns only client ID when no routine assigned", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result := svc.getSyncAccountIds(ctx, clientId, nil)

		assert.Equal(t, uuid.UUIDs{clientId}, result)
	})

	t.Run("returns client and trainer IDs when routine exists and created by trainer", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		trainerId := uuid.New()
		routineId := uuid.New()

		routine := &entities.Routine{
			Id:        routineId,
			CreatedBy: trainerId,
		}

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{routine: routine}
		current := &workoutCurrentUserStub{}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result := svc.getSyncAccountIds(ctx, clientId, &routineId)

		assert.Equal(t, uuid.UUIDs{clientId, trainerId}, result)
	})

	t.Run("returns only client ID when routine created by same client", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		routineId := uuid.New()

		routine := &entities.Routine{
			Id:        routineId,
			CreatedBy: clientId,
		}

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{routine: routine}
		current := &workoutCurrentUserStub{}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result := svc.getSyncAccountIds(ctx, clientId, &routineId)

		assert.Equal(t, uuid.UUIDs{clientId}, result)
	})

	t.Run("returns only client ID when routine fetch fails", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		routineId := uuid.New()

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{getRoutineErr: errors.New("routine not found")}
		current := &workoutCurrentUserStub{}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result := svc.getSyncAccountIds(ctx, clientId, &routineId)

		// Should gracefully degrade to just client ID on error
		assert.Equal(t, uuid.UUIDs{clientId}, result)
	})
}

func TestWorkoutService_GetLastForRoutine(t *testing.T) {
	t.Run("returns workout when trainer has active contract", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()
		routineId := uuid.New()

		workout := createTestWorkout(uuid.New(), clientId, "Leg Day")
		workout.RoutineId = &routineId

		workoutRepo := &workoutRepoStub{lastByRoutine: workout}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{hasActiveContract: true}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetLastForRoutine(ctx, routineId, clientId)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, workout.Id, result.ID)
		assert.Equal(t, clientId, result.UserId)
	})

	t.Run("returns nil when no prior workout exists for routine", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()
		routineId := uuid.New()

		workoutRepo := &workoutRepoStub{lastByRoutine: nil}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{hasActiveContract: true}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetLastForRoutine(ctx, routineId, clientId)

		require.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("returns forbidden when caller is not a trainer", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		routineId := uuid.New()

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetLastForRoutine(ctx, routineId, clientId)

		require.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("returns forbidden when trainer has no active contract with client", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()
		routineId := uuid.New()

		workoutRepo := &workoutRepoStub{}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{hasActiveContract: false}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetLastForRoutine(ctx, routineId, clientId)

		require.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("propagates repository error", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()
		routineId := uuid.New()
		repoErr := errors.New("db connection lost")

		workoutRepo := &workoutRepoStub{lastByRoutineErr: repoErr}
		templateRepo := &workoutExerciseTemplateRepoStub{}
		contractRepo := &workoutContractRepoStub{hasActiveContract: true}
		routineRepo := &workoutRoutineRepoStub{}
		current := &workoutCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}
		notif := &notifServiceStub{}

		svc := NewWorkoutService(workoutRepo, templateRepo, contractRepo, routineRepo, nil, &noopPersonalRecordRepo{}, notif, &noopActivityRecorder{}, &noopDashboardCache{}, current, &testLogger{})

		result, err := svc.GetLastForRoutine(ctx, routineId, clientId)

		require.Error(t, err)
		assert.Nil(t, result)
	})
}

func (n *notifServiceStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *notifServiceStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

func (r *workoutContractRepoStub) GetOpenRenewal(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (r *workoutContractRepoStub) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (r *workoutContractRepoStub) UpdateAll(_ context.Context, _ ...*entities.TrainingContract) error {
	return nil
}
