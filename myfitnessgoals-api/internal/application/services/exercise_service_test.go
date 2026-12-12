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
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

// --- Mocks/Stubs ---

type exerciseSvcRepoStub struct {
	exercise   *entities.Exercise
	getErr     error
	createErr  error
	updateErr  error
	deleteErr  error
	created    *entities.Exercise
	updated    *entities.Exercise
	deletedID  uuid.UUID
	lastGetID  uuid.UUID
	lastCreate *entities.Exercise
	lastUpdate *entities.Exercise
}

func (e *exerciseSvcRepoStub) CreateExercise(_ context.Context, exercise *entities.Exercise) error {
	e.created = exercise
	e.lastCreate = exercise
	return e.createErr
}

func (e *exerciseSvcRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID, _ string) ([]entities.Exercise, error) {
	return nil, nil
}

func (e *exerciseSvcRepoStub) GetExercise(_ context.Context, id uuid.UUID) (*entities.Exercise, error) {
	e.lastGetID = id
	if e.getErr != nil {
		return nil, e.getErr
	}
	return e.exercise, nil
}

func (e *exerciseSvcRepoStub) UpdateExercise(_ context.Context, exercise *entities.Exercise) error {
	e.updated = exercise
	e.lastUpdate = exercise
	return e.updateErr
}

func (e *exerciseSvcRepoStub) DeleteExercise(_ context.Context, id uuid.UUID) error {
	e.deletedID = id
	return e.deleteErr
}

type exerciseSvcWorkoutRepoStub struct {
	workout   *entities.Workout
	getErr    error
	lastGetID uuid.UUID
}

func (w *exerciseSvcWorkoutRepoStub) CreateWorkout(_ context.Context, workout *entities.Workout) error {
	return nil
}

func (w *exerciseSvcWorkoutRepoStub) CreateWorkoutAndCompleteSession(_ context.Context, _ *entities.Workout, _ *entities.ScheduledSession) error {
	return nil
}

func (w *exerciseSvcWorkoutRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID, _ string) ([]entities.Workout, error) {
	return nil, nil
}

func (w *exerciseSvcWorkoutRepoStub) GetWorkout(_ context.Context, id uuid.UUID) (*entities.Workout, error) {
	w.lastGetID = id
	if w.getErr != nil {
		return nil, w.getErr
	}
	return w.workout, nil
}

func (w *exerciseSvcWorkoutRepoStub) UpdateWorkout(_ context.Context, _ *entities.Workout) error {
	return nil
}

func (w *exerciseSvcWorkoutRepoStub) DeleteWorkout(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

func (w *exerciseSvcWorkoutRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _, _ int, _ string, _, _ *time.Time) ([]entities.Workout, int64, error) {
	return nil, 0, nil
}

func (w *exerciseSvcWorkoutRepoStub) BulkCreateWorkouts(_ context.Context, _ []*entities.Workout) error {
	return nil
}

func (w *exerciseSvcWorkoutRepoStub) ExistsByUserAndStartTime(_ context.Context, _ uuid.UUID, _ []time.Time) (map[time.Time]bool, error) {
	return map[time.Time]bool{}, nil
}

func (w *exerciseSvcWorkoutRepoStub) GetLastByRoutineAndUser(_ context.Context, _, _ uuid.UUID) (*entities.Workout, error) {
	return nil, nil
}

type exerciseSvcNotifStub struct {
	silentSyncCalled bool
	silentSyncUsers  uuid.UUIDs
	silentSyncTypes  []string
}

func (n *exerciseSvcNotifStub) SilentSync(_ context.Context, users uuid.UUIDs, types ...string) error {
	n.silentSyncCalled = true
	n.silentSyncUsers = users
	n.silentSyncTypes = types
	return nil
}

func (n *exerciseSvcNotifStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (n *exerciseSvcNotifStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *exerciseSvcNotifStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (n *exerciseSvcNotifStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *exerciseSvcNotifStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

type exerciseSvcTemplateRepoStub struct {
	template *entities.ExerciseTemplate
	getErr   error
}

func (e *exerciseSvcTemplateRepoStub) CreateTemplate(_ context.Context, _ *entities.ExerciseTemplate) error {
	return nil
}

func (e *exerciseSvcTemplateRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, error) {
	return nil, nil
}

func (e *exerciseSvcTemplateRepoStub) GetTemplate(_ context.Context, _ uuid.UUID) (*entities.ExerciseTemplate, error) {
	if e.getErr != nil {
		return nil, e.getErr
	}
	return e.template, nil
}

func (e *exerciseSvcTemplateRepoStub) UpdateTemplate(_ context.Context, _ *entities.ExerciseTemplate) error {
	return nil
}

func (e *exerciseSvcTemplateRepoStub) DeleteTemplate(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (e *exerciseSvcTemplateRepoStub) UpdateTemplateImage(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (e *exerciseSvcTemplateRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (e *exerciseSvcTemplateRepoStub) GetPaginatedAdmin(_ context.Context, _, _ int, _, _, _ string) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (e *exerciseSvcTemplateRepoStub) FindByNamesEn(_ context.Context, _ []string, _ uuid.UUID) (map[string]*entities.ExerciseTemplate, error) {
	return map[string]*entities.ExerciseTemplate{}, nil
}

func (e *exerciseSvcTemplateRepoStub) FindByIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	return map[uuid.UUID]*entities.ExerciseTemplate{}, nil
}

// --- Helper Functions ---

func createTestTemplateForExercise(modality valueobjects.ExerciseModality) *entities.ExerciseTemplate {
	primaryMuscleGroups, _ := valueobjects.NewMuscleGroup("chest")
	secondaryMuscleGroups1, _ := valueobjects.NewMuscleGroup("triceps")
	secondaryMuscleGroups2, _ := valueobjects.NewMuscleGroup("front_delt")
	equipment1, _ := valueobjects.NewEquipment("barbell")
	equipment2, _ := valueobjects.NewEquipment("bench")

	return &entities.ExerciseTemplate{
		Id:                    uuid.New(),
		NameEn:                "Bench Press",
		DescriptionEn:         "Classic chest exercise",
		Modality:              modality,
		Link:                  "https://example.com/bench-press",
		PrimaryMuscleGroups:   []valueobjects.MuscleGroup{primaryMuscleGroups},
		SecondaryMuscleGroups: []valueobjects.MuscleGroup{secondaryMuscleGroups1, secondaryMuscleGroups2},
		Equipments:            []valueobjects.Equipment{equipment1, equipment2},
		CreatedAt:             time.Now().UTC(),
		UpdatedAt:             time.Now().UTC(),
	}
}

func createTestWorkoutForExercise(userID uuid.UUID) *entities.Workout {
	return &entities.Workout{
		Id:          uuid.New(),
		UserId:      userID,
		Title:       "Morning Workout",
		Description: "Test workout",
		StartTime:   time.Now().UTC(),
		EndTime:     time.Now().UTC().Add(time.Hour),
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

func createTestRoutineForExercise(createdBy uuid.UUID) *entities.Routine {
	return &entities.Routine{
		Id:        uuid.New(),
		Title:     "Strength A",
		CreatedBy: createdBy,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

// --- Tests for Create ---

func TestExerciseService_Create_Success_ClientWithOwnRoutine(t *testing.T) {
	clientID := uuid.New()
	routineID := uuid.New()
	templateID := uuid.New()
	restSeconds := 90

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID

	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	template := createTestTemplateForExercise(valueobjects.ModalityWeightAndReps)
	template.Id = templateID

	templateRepo := &exerciseSvcTemplateRepoStub{template: template}

	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}
	spy := &spyActivityRecorder{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	loadGrams := 100000
	reps := 10

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Bench Press",
		Notes:              "4x10",
		RestSeconds:        &restSeconds,
		RoutineId:          &routineID,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index:     0,
				Type:      string(valueobjects.Normal),
				LoadGrams: &loadGrams,
				Reps:      &reps,
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Bench Press", result.Title)
	assert.Equal(t, 0, result.Index)
	assert.Equal(t, &restSeconds, result.RestSeconds)
	assert.NotNil(t, result.ID)
	assert.Equal(t, routineID, *result.RoutineID)
	assert.Nil(t, result.WorkoutID)
	assert.NotNil(t, exerciseRepo.created)
	assert.True(t, notif.silentSyncCalled)
	assert.Equal(t, uuid.UUIDs{clientID}, notif.silentSyncUsers)

	require.Len(t, spy.recorded, 1)
	assert.Equal(t, valueobjects.ActivityActionCreated, spy.recorded[0].Action)
	assert.Equal(t, valueobjects.ActivityResourceExercise, spy.recorded[0].ResourceType)
	assert.Equal(t, clientID, spy.recorded[0].SubjectUserId) // exercise's parent routine is owned by the client
	assert.Equal(t, result.ID, spy.recorded[0].ResourceId)
	assert.Equal(t, "Bench Press", spy.recorded[0].Summary)
}

func TestExerciseService_Create_Success_TrainerWithOwnRoutine(t *testing.T) {
	trainerID := uuid.New()
	routineID := uuid.New()
	templateID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   trainerID,
			Type: entities.TrainerAccount,
		},
	}

	routine := createTestRoutineForExercise(trainerID)
	routine.Id = routineID

	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	template := createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)
	template.Id = templateID
	templateRepo := &exerciseSvcTemplateRepoStub{template: template}

	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	reps := 15

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Push-ups",
		Notes:              "3x15",
		RoutineId:          &routineID,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index: 0,
				Type:  string(valueobjects.Normal),
				Reps:  &reps,
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Push-ups", result.Title)
	assert.True(t, notif.silentSyncCalled)
}

func TestExerciseService_Create_Success_ClientWithOwnWorkout(t *testing.T) {
	clientID := uuid.New()
	workoutID := uuid.New()
	templateID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	workout := createTestWorkoutForExercise(clientID)
	workout.Id = workoutID

	workoutRepo := &exerciseSvcWorkoutRepoStub{workout: workout}
	routineRepo := &routineRepoStub{}
	contractRepo := &contractRepoStub{}

	template := createTestTemplateForExercise(valueobjects.ModalityDuration)
	template.Id = templateID
	templateRepo := &exerciseSvcTemplateRepoStub{template: template}

	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	duration := 60

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Plank",
		Notes:              "3x60s",
		RoutineId:          nil,
		WorkoutId:          &workoutID,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index:           0,
				Type:            string(valueobjects.Normal),
				DurationSeconds: &duration,
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, workoutID, *result.WorkoutID)
	assert.Nil(t, result.RoutineID)
	assert.True(t, notif.silentSyncCalled)
}

func TestExerciseService_Create_ReturnsError_WhenGetCurrentUserFails(t *testing.T) {
	templateID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		getErr: errors.New("authentication failed"),
	}

	routineRepo := &routineRepoStub{}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	templateRepo := &exerciseSvcTemplateRepoStub{}
	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Test",
		RoutineId:          &routineID,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets:               []commands.CreateSetCommand{},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "authentication failed")
}

func TestExerciseService_Create_ReturnsError_WhenTemplateNotFound(t *testing.T) {
	clientID := uuid.New()
	templateID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	templateRepo := &exerciseSvcTemplateRepoStub{
		getErr: apperrors.NewNotFoundError(apperrors.ErrExerciseNotFound, "exercise_template_not_found"),
	}

	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Test",
		RoutineId:          &routineID,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets:               []commands.CreateSetCommand{},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
}

func TestExerciseService_Create_ReturnsError_WhenSetFieldsDontMatchModality(t *testing.T) {
	clientID := uuid.New()
	templateID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	template := createTestTemplateForExercise(valueobjects.ModalityWeightAndReps)
	template.Id = templateID
	templateRepo := &exerciseSvcTemplateRepoStub{template: template}

	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	duration := 60

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Invalid Exercise",
		RoutineId:          &routineID,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index:           0,
				Type:            string(valueobjects.Normal),
				DurationSeconds: &duration, // Modality requires load and reps, not duration
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func TestExerciseService_Create_ReturnsError_WhenClientCreatesExerciseInAnotherClientsRoutine(t *testing.T) {
	clientID := uuid.New()
	otherClientID := uuid.New()
	routineID := uuid.New()
	templateID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(otherClientID)
	routine.Id = routineID
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	template := createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)
	template.Id = templateID
	templateRepo := &exerciseSvcTemplateRepoStub{template: template}

	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	reps := 10

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Test",
		RoutineId:          &routineID,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index: 0,
				Type:  string(valueobjects.Normal),
				Reps:  &reps,
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
}

func TestExerciseService_Create_ReturnsError_WhenTrainerCreatesExerciseInAnotherTrainersRoutine(t *testing.T) {
	trainerID := uuid.New()
	otherTrainerID := uuid.New()
	routineID := uuid.New()
	templateID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   trainerID,
			Type: entities.TrainerAccount,
		},
	}

	routine := createTestRoutineForExercise(otherTrainerID)
	routine.Id = routineID
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	template := createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)
	template.Id = templateID
	templateRepo := &exerciseSvcTemplateRepoStub{template: template}

	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	reps := 10

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Test",
		RoutineId:          &routineID,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index: 0,
				Type:  string(valueobjects.Normal),
				Reps:  &reps,
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
}

func TestExerciseService_Create_ReturnsError_WhenClientCreatesExerciseInAnotherClientsWorkout(t *testing.T) {
	clientID := uuid.New()
	otherClientID := uuid.New()
	workoutID := uuid.New()
	templateID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	workout := createTestWorkoutForExercise(otherClientID)
	workout.Id = workoutID
	workoutRepo := &exerciseSvcWorkoutRepoStub{workout: workout}
	routineRepo := &routineRepoStub{}
	contractRepo := &contractRepoStub{}

	template := createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)
	template.Id = templateID
	templateRepo := &exerciseSvcTemplateRepoStub{template: template}

	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	reps := 10

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Test",
		RoutineId:          nil,
		WorkoutId:          &workoutID,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index: 0,
				Type:  string(valueobjects.Normal),
				Reps:  &reps,
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
}

func TestExerciseService_Create_ReturnsError_WhenRepositoryFails(t *testing.T) {
	clientID := uuid.New()
	routineID := uuid.New()
	templateID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	template := createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)
	template.Id = templateID
	templateRepo := &exerciseSvcTemplateRepoStub{template: template}

	dbErr := errors.New("database connection failed")
	exerciseRepo := &exerciseSvcRepoStub{createErr: dbErr}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	reps := 10

	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Test",
		RoutineId:          &routineID,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index: 0,
				Type:  string(valueobjects.Normal),
				Reps:  &reps,
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	assert.Equal(t, dbErr, err)
}

// --- Tests for Get ---

func TestExerciseService_Get_Success_ClientGetsOwnExercise(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Test Exercise",
		Notes:     "Notes",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      &exerciseSvcNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), exerciseID)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, exerciseID, result.ID)
	assert.Equal(t, "Test Exercise", result.Title)
	assert.Equal(t, routineID, *result.RoutineID)
}

func TestExerciseService_Get_Success_TrainerGetsOwnExercise(t *testing.T) {
	trainerID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   trainerID,
			Type: entities.TrainerAccount,
		},
	}

	routine := createTestRoutineForExercise(trainerID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Test Exercise",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      &exerciseSvcNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), exerciseID)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, exerciseID, result.ID)
}

func TestExerciseService_Get_ReturnsError_WhenExerciseNotFound(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	notFoundErr := apperrors.NewNotFoundError(apperrors.ErrExerciseNotFound, "exercise_not_found")
	exerciseRepo := &exerciseSvcRepoStub{getErr: notFoundErr}
	routineRepo := &routineRepoStub{}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      &exerciseSvcNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), exerciseID)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrExerciseNotFound, appErr.Code)
}

func TestExerciseService_Get_ReturnsError_WhenClientTriesToAccessAnotherClientsExercise(t *testing.T) {
	clientID := uuid.New()
	otherClientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(otherClientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Test Exercise",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      &exerciseSvcNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), exerciseID)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
}

func TestExerciseService_Get_Success_TrainerWithActiveContractCanReadClientWorkoutExercise(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	exerciseID := uuid.New()
	workoutID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   trainerID,
			Type: entities.TrainerAccount,
		},
	}

	workout := createTestWorkoutForExercise(clientID)
	workout.Id = workoutID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Test Exercise",
		WorkoutId: &workoutID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	workoutRepo := &exerciseSvcWorkoutRepoStub{workout: workout}
	routineRepo := &routineRepoStub{}
	contractRepo := &contractRepoStub{hasActiveContract: true}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      &exerciseSvcNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), exerciseID)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, exerciseID, result.ID)
}

func TestExerciseService_Get_ReturnsError_WhenTrainerWithoutContractTriesToReadClientWorkoutExercise(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	exerciseID := uuid.New()
	workoutID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   trainerID,
			Type: entities.TrainerAccount,
		},
	}

	workout := createTestWorkoutForExercise(clientID)
	workout.Id = workoutID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Test Exercise",
		WorkoutId: &workoutID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	workoutRepo := &exerciseSvcWorkoutRepoStub{workout: workout}
	routineRepo := &routineRepoStub{}
	contractRepo := &contractRepoStub{hasActiveContract: false}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      &exerciseSvcNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), exerciseID)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
}

// --- Tests for Update ---

func TestExerciseService_Update_Success_ClientUpdatesOwnExercise(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Old Title",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}
	spy := &spyActivityRecorder{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	newTitle := "Updated Title"
	cmd := &commands.UpdateExerciseCommand{
		Id:    exerciseID,
		Title: &newTitle,
	}

	result, err := svc.Update(context.Background(), cmd)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Updated Title", result.Title)
	assert.NotNil(t, exerciseRepo.updated)
	assert.True(t, notif.silentSyncCalled)
	assert.Equal(t, uuid.UUIDs{clientID}, notif.silentSyncUsers)

	require.Len(t, spy.recorded, 1)
	assert.Equal(t, valueobjects.ActivityActionUpdated, spy.recorded[0].Action)
	assert.Equal(t, valueobjects.ActivityResourceExercise, spy.recorded[0].ResourceType)
	assert.Equal(t, clientID, spy.recorded[0].SubjectUserId)
	assert.Equal(t, exerciseID, spy.recorded[0].ResourceId)
}

func TestExerciseService_Update_ReturnsError_WhenTitleIsEmpty(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Old Title",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	emptyTitle := ""
	cmd := &commands.UpdateExerciseCommand{
		Id:    exerciseID,
		Title: &emptyTitle,
	}

	result, err := svc.Update(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrRequiredField, appErr.Code)
}

func TestExerciseService_Update_ReturnsError_WhenExerciseNotFound(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	notFoundErr := apperrors.NewNotFoundError(apperrors.ErrExerciseNotFound, "exercise_not_found")
	exerciseRepo := &exerciseSvcRepoStub{getErr: notFoundErr}
	routineRepo := &routineRepoStub{}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	newTitle := "Updated Title"
	cmd := &commands.UpdateExerciseCommand{
		Id:    exerciseID,
		Title: &newTitle,
	}

	result, err := svc.Update(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
}

func TestExerciseService_Update_ReturnsError_WhenClientTriesToUpdateAnotherClientsExercise(t *testing.T) {
	clientID := uuid.New()
	otherClientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(otherClientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Old Title",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	newTitle := "Updated Title"
	cmd := &commands.UpdateExerciseCommand{
		Id:    exerciseID,
		Title: &newTitle,
	}

	result, err := svc.Update(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
}

func TestExerciseService_Update_ReturnsError_WhenRepositoryUpdateFails(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Old Title",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	dbErr := errors.New("database update failed")
	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise, updateErr: dbErr}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	newTitle := "Updated Title"
	cmd := &commands.UpdateExerciseCommand{
		Id:    exerciseID,
		Title: &newTitle,
	}

	result, err := svc.Update(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	assert.Equal(t, dbErr, err)
}

// --- Tests for Delete ---

func TestExerciseService_Delete_Success_ClientDeletesOwnExercise(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Test Exercise",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}
	spy := &spyActivityRecorder{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), exerciseID)

	require.NoError(t, err)
	assert.Equal(t, exerciseID, exerciseRepo.deletedID)
	assert.True(t, notif.silentSyncCalled)
	assert.Equal(t, uuid.UUIDs{clientID}, notif.silentSyncUsers)

	require.Len(t, spy.recorded, 1)
	assert.Equal(t, valueobjects.ActivityActionDeleted, spy.recorded[0].Action)
	assert.Equal(t, valueobjects.ActivityResourceExercise, spy.recorded[0].ResourceType)
	assert.Equal(t, clientID, spy.recorded[0].SubjectUserId)
	assert.Equal(t, exerciseID, spy.recorded[0].ResourceId)
}

func TestExerciseService_Delete_ReturnsError_WhenExerciseNotFound(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	notFoundErr := apperrors.NewNotFoundError(apperrors.ErrExerciseNotFound, "exercise_not_found")
	exerciseRepo := &exerciseSvcRepoStub{getErr: notFoundErr}
	routineRepo := &routineRepoStub{}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), exerciseID)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrExerciseNotFound, appErr.Code)
}

func TestExerciseService_Delete_ReturnsError_WhenClientTriesToDeleteAnotherClientsExercise(t *testing.T) {
	clientID := uuid.New()
	otherClientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(otherClientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Test Exercise",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), exerciseID)

	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
}

func TestExerciseService_Delete_ReturnsError_WhenRepositoryDeleteFails(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()
	routineID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID

	exercise := &entities.Exercise{
		Id:        exerciseID,
		Index:     0,
		Title:     "Test Exercise",
		RoutineId: &routineID,
		Sets:      []entities.Set{},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	exercise.ExerciseTemplate = *createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)

	dbErr := errors.New("database delete failed")
	exerciseRepo := &exerciseSvcRepoStub{exercise: exercise, deleteErr: dbErr}
	routineRepo := &routineRepoStub{routine: routine}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: &exerciseSvcTemplateRepoStub{},
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), exerciseID)

	require.Error(t, err)
	assert.Equal(t, dbErr, err)
}

// --- Table-driven tests for edge cases ---

func TestExerciseService_Create_ValidatesAllModalities(t *testing.T) {
	templateID := uuid.New()
	routineID := uuid.New()
	clientID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	routine := createTestRoutineForExercise(clientID)
	routine.Id = routineID

	tests := []struct {
		name      string
		modality  valueobjects.ExerciseModality
		setFields commands.CreateSetCommand
		wantErr   bool
		errCode   string
	}{
		{
			name:     "weight_and_reps with valid fields",
			modality: valueobjects.ModalityWeightAndReps,
			setFields: commands.CreateSetCommand{
				Index:     0,
				Type:      string(valueobjects.Normal),
				LoadGrams: intPtrForExercise(100000),
				Reps:      intPtrForExercise(10),
			},
			wantErr: false,
		},
		{
			name:     "weight_and_reps missing load",
			modality: valueobjects.ModalityWeightAndReps,
			setFields: commands.CreateSetCommand{
				Index: 0,
				Type:  string(valueobjects.Normal),
				Reps:  intPtrForExercise(10),
			},
			wantErr: true,
			errCode: apperrors.ErrInvalidRequestFormat,
		},
		{
			name:     "bodyweight_reps with valid fields",
			modality: valueobjects.ModalityBodyweightReps,
			setFields: commands.CreateSetCommand{
				Index: 0,
				Type:  string(valueobjects.Normal),
				Reps:  intPtrForExercise(15),
			},
			wantErr: false,
		},
		{
			name:     "duration with valid fields",
			modality: valueobjects.ModalityDuration,
			setFields: commands.CreateSetCommand{
				Index:           0,
				Type:            string(valueobjects.Normal),
				DurationSeconds: intPtrForExercise(60),
			},
			wantErr: false,
		},
		{
			name:     "distance_and_duration with valid fields",
			modality: valueobjects.ModalityDistanceAndDuration,
			setFields: commands.CreateSetCommand{
				Index:               0,
				Type:                string(valueobjects.Normal),
				DistanceMillimeters: intPtrForExercise(1000),
				DurationSeconds:     intPtrForExercise(60),
			},
			wantErr: false,
		},
		{
			name:     "duration_and_weight with valid fields",
			modality: valueobjects.ModalityDurationAndWeight,
			setFields: commands.CreateSetCommand{
				Index:           0,
				Type:            string(valueobjects.Normal),
				DurationSeconds: intPtrForExercise(30),
				LoadGrams:       intPtrForExercise(50000),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := createTestTemplateForExercise(tt.modality)
			template.Id = templateID

			routineRepo := &routineRepoStub{routine: routine}
			workoutRepo := &exerciseSvcWorkoutRepoStub{}
			contractRepo := &contractRepoStub{}
			templateRepo := &exerciseSvcTemplateRepoStub{template: template}
			exerciseRepo := &exerciseSvcRepoStub{}
			notif := &exerciseSvcNotifStub{}

			svc := &ExerciseService{
				dashboardCache:       &noopDashboardCache{},
				exerciseRepo:         exerciseRepo,
				exerciseTemplateRepo: templateRepo,
				workoutRepo:          workoutRepo,
				routineRepo:          routineRepo,
				contractRepo:         contractRepo,
				notificationSvc:      notif,
				current:              current,
				logger:               &testLogger{},
			}

			cmd := &commands.CreateExerciseCommand{
				Index:              0,
				Title:              "Test",
				RoutineId:          &routineID,
				WorkoutId:          nil,
				ExerciseTemplateId: templateID,
				Sets:               []commands.CreateSetCommand{tt.setFields},
			}

			result, err := svc.Create(context.Background(), cmd)

			if tt.wantErr {
				require.Nil(t, result)
				require.Error(t, err)
				var appErr *apperrors.AppError
				require.ErrorAs(t, err, &appErr)
				assert.Equal(t, tt.errCode, appErr.Code)
			} else {
				require.NoError(t, err)
				require.NotNil(t, result)
			}
		})
	}
}

func TestExerciseService_Create_RequiresRoutineOrWorkout(t *testing.T) {
	templateID := uuid.New()
	clientID := uuid.New()

	current := &currentUserStub{
		user: &shared.CurrentUser{
			Id:   clientID,
			Type: entities.ClientAccount,
		},
	}

	template := createTestTemplateForExercise(valueobjects.ModalityBodyweightReps)
	template.Id = templateID

	routineRepo := &routineRepoStub{}
	workoutRepo := &exerciseSvcWorkoutRepoStub{}
	contractRepo := &contractRepoStub{}
	templateRepo := &exerciseSvcTemplateRepoStub{template: template}
	exerciseRepo := &exerciseSvcRepoStub{}
	notif := &exerciseSvcNotifStub{}

	svc := &ExerciseService{
		dashboardCache:       &noopDashboardCache{},
		exerciseRepo:         exerciseRepo,
		exerciseTemplateRepo: templateRepo,
		workoutRepo:          workoutRepo,
		routineRepo:          routineRepo,
		contractRepo:         contractRepo,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	reps := 10
	cmd := &commands.CreateExerciseCommand{
		Index:              0,
		Title:              "Test",
		RoutineId:          nil,
		WorkoutId:          nil,
		ExerciseTemplateId: templateID,
		Sets: []commands.CreateSetCommand{
			{
				Index: 0,
				Type:  string(valueobjects.Normal),
				Reps:  &reps,
			},
		},
	}

	result, err := svc.Create(context.Background(), cmd)

	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrRequiredField, appErr.Code)
}

// Helper function
func intPtrForExercise(i int) *int {
	return &i
}

// Compile-time interface checks
var _ repositories.ExerciseRepository = (*exerciseSvcRepoStub)(nil)
var _ repositories.WorkoutRepository = (*exerciseSvcWorkoutRepoStub)(nil)
var _ repositories.ExerciseTemplateRepository = (*exerciseSvcTemplateRepoStub)(nil)

func (n *exerciseSvcNotifStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *exerciseSvcNotifStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}
