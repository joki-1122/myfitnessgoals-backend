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
	"myfitnessgoals-api/internal/infrastructure/localization"
)

type routineRepoStub struct {
	routine       *entities.Routine
	getRoutineErr error
	createErr     error
	created       *entities.Routine
	deleteErr     error
	deletedId     *uuid.UUID
}

func (r *routineRepoStub) CreateRoutine(_ context.Context, routine *entities.Routine) error {
	r.created = routine
	return r.createErr
}

func (r *routineRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID, _ string) ([]entities.Routine, error) {
	return nil, nil
}

func (r *routineRepoStub) GetRoutine(_ context.Context, _ uuid.UUID) (*entities.Routine, error) {
	if r.getRoutineErr != nil {
		return nil, r.getRoutineErr
	}
	return r.routine, nil
}

func (r *routineRepoStub) GetRoutines(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.Routine, error) {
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

func (r *routineRepoStub) UpdateRoutine(_ context.Context, _ *entities.Routine) error {
	return nil
}

func (r *routineRepoStub) DeleteRoutine(_ context.Context, id uuid.UUID) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	r.deletedId = &id
	return nil
}

func (r *routineRepoStub) GetRoutineCreatorId(_ context.Context, _ uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, nil
}

func (r *routineRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _ string, _ *string, _, _ *uuid.UUID) ([]entities.Routine, int64, error) {
	return nil, 0, nil
}

func (r *routineRepoStub) IsRoutineAssignedToClient(_ context.Context, _, _ uuid.UUID, _ string) (bool, error) {
	return false, nil
}

type currentUserStub struct {
	trainer       *entities.Trainer
	client        *entities.Client
	user          *shared.CurrentUser
	getErr        error
	getTrainerErr error
	getClientErr  error
}

func (c *currentUserStub) Get(_ context.Context) (*shared.CurrentUser, error) {
	if c.getErr != nil {
		return nil, c.getErr
	}
	return c.user, nil
}

func (c *currentUserStub) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	if c.getTrainerErr != nil {
		return nil, c.getTrainerErr
	}
	return c.trainer, nil
}

func (c *currentUserStub) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	if c.getClientErr != nil {
		return nil, c.getClientErr
	}
	return c.client, nil
}

type routineNotifStub struct {
	templateCalled       bool
	genericCalled        bool
	titleKey             string
	bodyKey              string
	templateArgs         []interface{}
	silentSyncCalled     bool
	silentSyncAccountIds uuid.UUIDs
}

func (n *routineNotifStub) SilentSync(_ context.Context, accountIds uuid.UUIDs, _ ...string) error {
	n.silentSyncCalled = true
	n.silentSyncAccountIds = accountIds
	return nil
}

func (n *routineNotifStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (n *routineNotifStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, titleKey, bodyKey string, _ uuid.UUID, _ string) error {
	n.genericCalled = true
	n.titleKey = titleKey
	n.bodyKey = bodyKey
	return nil
}

func (n *routineNotifStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, titleKey, bodyKey string, _ uuid.UUID, _ string, bodyArgs ...interface{}) error {
	n.templateCalled = true
	n.titleKey = titleKey
	n.bodyKey = bodyKey
	n.templateArgs = bodyArgs
	return nil
}

func (n *routineNotifStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *routineNotifStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

type exerciseTemplateRepoStub struct{}

func (e *exerciseTemplateRepoStub) CreateTemplate(_ context.Context, _ *entities.ExerciseTemplate) error {
	return nil
}

func (e *exerciseTemplateRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, error) {
	return nil, nil
}

func (e *exerciseTemplateRepoStub) GetTemplate(_ context.Context, _ uuid.UUID) (*entities.ExerciseTemplate, error) {
	return nil, errors.New("not implemented")
}

func (e *exerciseTemplateRepoStub) UpdateTemplate(_ context.Context, _ *entities.ExerciseTemplate) error {
	return nil
}

func (e *exerciseTemplateRepoStub) DeleteTemplate(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (e *exerciseTemplateRepoStub) UpdateTemplateImage(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (e *exerciseTemplateRepoStub) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ *bool, _ uuid.UUID) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (e *exerciseTemplateRepoStub) GetPaginatedAdmin(_ context.Context, _, _ int, _, _, _ string) ([]entities.ExerciseTemplate, int64, error) {
	return nil, 0, nil
}

func (e *exerciseTemplateRepoStub) FindByNamesEn(_ context.Context, _ []string, _ uuid.UUID) (map[string]*entities.ExerciseTemplate, error) {
	return map[string]*entities.ExerciseTemplate{}, nil
}

func (e *exerciseTemplateRepoStub) FindByIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]*entities.ExerciseTemplate, error) {
	return map[uuid.UUID]*entities.ExerciseTemplate{}, nil
}

type contractRepoStub struct {
	hasActiveContract bool
	err               error
}

func (c *contractRepoStub) Create(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}

func (c *contractRepoStub) SyncTrainerTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (c *contractRepoStub) SyncClientTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (c *contractRepoStub) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (c *contractRepoStub) Update(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}

func (c *contractRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _, _ string) ([]entities.TrainingContract, int64, error) {
	return nil, 0, nil
}

func (c *contractRepoStub) ExistsByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (c *contractRepoStub) HasActiveContract(_ context.Context, _, _ uuid.UUID) (bool, error) {
	if c.err != nil {
		return false, c.err
	}
	return c.hasActiveContract, nil
}

func (c *contractRepoStub) GetExpiredActiveContracts(_ context.Context) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (c *contractRepoStub) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

func TestAssignToClient_ReturnsError_WhenNoActiveContract(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	originalRoutineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id:        originalRoutineID,
			Title:     "Strength A",
			CreatedBy: trainerID,
			Exercises: []entities.Exercise{},
		},
	}

	current := &currentUserStub{
		trainer: &entities.Trainer{Id: trainerID, FirstName: "John", LastName: "Doe"},
		user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	contract := &contractRepoStub{hasActiveContract: false}
	notif := &routineNotifStub{}
	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         contract,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.AssignToClient(context.Background(), &commands.AssignRoutineToClientCommand{
		RoutineId: originalRoutineID,
		ClientId:  clientID,
	})
	require.Nil(t, result)
	require.Error(t, err)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
	assert.Equal(t, 403, appErr.HTTPStatus)
}

func TestAssignToClient_ReturnsError_WhenContractCheckFails(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	originalRoutineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id:        originalRoutineID,
			Title:     "Strength A",
			CreatedBy: trainerID,
			Exercises: []entities.Exercise{},
		},
	}

	current := &currentUserStub{
		trainer: &entities.Trainer{Id: trainerID, FirstName: "John", LastName: "Doe"},
		user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	dbErr := errors.New("database connection error")
	contract := &contractRepoStub{err: dbErr}
	notif := &routineNotifStub{}
	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         contract,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.AssignToClient(context.Background(), &commands.AssignRoutineToClientCommand{
		RoutineId: originalRoutineID,
		ClientId:  clientID,
	})
	require.Nil(t, result)
	require.Error(t, err)
	assert.Equal(t, dbErr, err)
}

func TestAssignToClient_Succeeds_WhenActiveContractExists(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	originalRoutineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id:        originalRoutineID,
			Title:     "Strength A",
			CreatedBy: trainerID,
			Exercises: []entities.Exercise{},
		},
	}

	current := &currentUserStub{
		trainer: &entities.Trainer{Id: trainerID, FirstName: "John", LastName: "Doe"},
		user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	contract := &contractRepoStub{hasActiveContract: true}
	notif := &routineNotifStub{}
	spy := &spyActivityRecorder{}
	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         contract,
		notificationSvc:      notif,
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.AssignToClient(context.Background(), &commands.AssignRoutineToClientCommand{
		RoutineId: originalRoutineID,
		ClientId:  clientID,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, repo.created)
	require.NotNil(t, repo.created.UserId)
	assert.Equal(t, clientID, *repo.created.UserId)
	require.Len(t, spy.recorded, 1)
	assert.Equal(t, valueobjects.ActivityActionCreated, spy.recorded[0].Action)
	assert.Equal(t, valueobjects.ActivityResourceRoutine, spy.recorded[0].ResourceType)
	assert.Equal(t, clientID, spy.recorded[0].SubjectUserId) // assigned routine → client is the subject
	assert.True(t, notif.templateCalled)
	assert.False(t, notif.genericCalled)
	assert.Equal(t, localization.KeyRoutineAssignedTitle, notif.titleKey)
	assert.Equal(t, localization.KeyRoutineAssignedBodyWithTrainerName, notif.bodyKey)
	require.Len(t, notif.templateArgs, 1)
	assert.Equal(t, "John Doe", notif.templateArgs[0])
}

func TestAssignToClient_UsesTemplatedNotificationWithTrainerName(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	originalRoutineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id:        originalRoutineID,
			Title:     "Strength A",
			CreatedBy: trainerID,
			Exercises: []entities.Exercise{},
		},
	}

	current := &currentUserStub{
		trainer: &entities.Trainer{Id: trainerID, FirstName: "John", LastName: "Doe"},
		user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	contract := &contractRepoStub{hasActiveContract: true}
	notif := &routineNotifStub{}
	spy := &spyActivityRecorder{}
	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         contract,
		notificationSvc:      notif,
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.AssignToClient(context.Background(), &commands.AssignRoutineToClientCommand{
		RoutineId: originalRoutineID,
		ClientId:  clientID,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, repo.created)
	require.NotNil(t, repo.created.UserId)
	assert.Equal(t, clientID, *repo.created.UserId)
	require.Len(t, spy.recorded, 1)
	assert.Equal(t, valueobjects.ActivityActionCreated, spy.recorded[0].Action)
	assert.Equal(t, valueobjects.ActivityResourceRoutine, spy.recorded[0].ResourceType)
	assert.Equal(t, clientID, spy.recorded[0].SubjectUserId) // assigned routine → client is the subject
	assert.True(t, notif.templateCalled)
	assert.False(t, notif.genericCalled)
	assert.Equal(t, localization.KeyRoutineAssignedTitle, notif.titleKey)
	assert.Equal(t, localization.KeyRoutineAssignedBodyWithTrainerName, notif.bodyKey)
	require.Len(t, notif.templateArgs, 1)
	assert.Equal(t, "John Doe", notif.templateArgs[0])
}

func TestAssignToClient_FallsBackToGenericNotificationWhenTrainerNameEmpty(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	originalRoutineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id:        originalRoutineID,
			Title:     "Strength A",
			CreatedBy: trainerID,
			Exercises: []entities.Exercise{},
		},
	}

	current := &currentUserStub{
		trainer: &entities.Trainer{Id: trainerID, FirstName: "", LastName: ""},
		user:    &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	contract := &contractRepoStub{hasActiveContract: true}
	notif := &routineNotifStub{}
	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         contract,
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.AssignToClient(context.Background(), &commands.AssignRoutineToClientCommand{
		RoutineId: originalRoutineID,
		ClientId:  clientID,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, notif.templateCalled)
	assert.True(t, notif.genericCalled)
	assert.Equal(t, localization.KeyRoutineAssignedTitle, notif.titleKey)
	assert.Equal(t, localization.KeyRoutineAssignedBody, notif.bodyKey)
}

// --- Tests for Create ---

func TestRoutineService_Create_Success(t *testing.T) {
	trainerID := uuid.New()

	repo := &routineRepoStub{}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	spy := &spyActivityRecorder{}
	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Create(context.Background(), &commands.CreateRoutineCommand{
		Title:     "Strength A",
		ClientId:  nil,
		Exercises: []commands.CreateExerciseCommand{},
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Strength A", result.Title)
	assert.NotNil(t, repo.created)

	require.Len(t, spy.recorded, 1)
	assert.Equal(t, valueobjects.ActivityActionCreated, spy.recorded[0].Action)
	assert.Equal(t, valueobjects.ActivityResourceRoutine, spy.recorded[0].ResourceType)
	assert.Equal(t, trainerID, spy.recorded[0].SubjectUserId) // unassigned routine → creator is the subject
	assert.Equal(t, repo.created.Id, spy.recorded[0].ResourceId)
	assert.Equal(t, "Strength A", spy.recorded[0].Summary)
}

func TestRoutineService_Create_GetCurrentUserFails(t *testing.T) {
	repo := &routineRepoStub{}
	current := &currentUserStub{getErr: errors.New("unauthorized")}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Create(context.Background(), &commands.CreateRoutineCommand{
		Title: "Strength A", Exercises: []commands.CreateExerciseCommand{},
	})

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestRoutineService_Create_RepoCreateFails(t *testing.T) {
	trainerID := uuid.New()
	repo := &routineRepoStub{createErr: errors.New("db error")}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Create(context.Background(), &commands.CreateRoutineCommand{
		Title: "Strength A", Exercises: []commands.CreateExerciseCommand{},
	})

	assert.Error(t, err)
	assert.Nil(t, result)
}

// TestRoutineService_Create_SyncsAssignedClient ensures that when a trainer creates a
// routine directly for a client, the client's devices are told to re-sync.
func TestRoutineService_Create_SyncsAssignedClient(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()

	repo := &routineRepoStub{}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}
	notif := &routineNotifStub{}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Create(context.Background(), &commands.CreateRoutineCommand{
		Title:     "Strength A",
		ClientId:  &clientID,
		Exercises: []commands.CreateExerciseCommand{},
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, notif.silentSyncCalled)
	assert.Contains(t, notif.silentSyncAccountIds, clientID, "assigned client must be synced when a routine is created for them")
	assert.Contains(t, notif.silentSyncAccountIds, trainerID)
}

// --- Tests for Get ---

func TestRoutineService_Get_Success(t *testing.T) {
	trainerID := uuid.New()
	routineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: routineID, Title: "Strength A", CreatedBy: trainerID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), routineID)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Strength A", result.Title)
}

func TestRoutineService_Get_NotFound(t *testing.T) {
	trainerID := uuid.New()
	repo := &routineRepoStub{getRoutineErr: errors.New("not found")}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), uuid.New())

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestRoutineService_Get_Forbidden_OwnerMismatch(t *testing.T) {
	ownerID := uuid.New()
	otherID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: uuid.New(), Title: "Strength A", CreatedBy: ownerID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: otherID, Type: entities.TrainerAccount},
	}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{hasActiveContract: false},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Get(context.Background(), uuid.New())

	assert.Error(t, err)
	assert.Nil(t, result)
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 403, appErr.HTTPStatus)
}

// --- Tests for Update ---

func TestRoutineService_Update_Success(t *testing.T) {
	trainerID := uuid.New()
	routineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: routineID, Title: "Old Title", CreatedBy: trainerID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	spy := &spyActivityRecorder{}
	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Update(context.Background(), &commands.UpdateRotuineCommand{
		Id: routineID, Title: "New Title", Exercises: []commands.CreateExerciseCommand{},
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "New Title", result.Title)

	require.Len(t, spy.recorded, 1)
	assert.Equal(t, valueobjects.ActivityActionUpdated, spy.recorded[0].Action)
	assert.Equal(t, valueobjects.ActivityResourceRoutine, spy.recorded[0].ResourceType)
	assert.Equal(t, trainerID, spy.recorded[0].SubjectUserId)
	assert.Equal(t, routineID, spy.recorded[0].ResourceId)
}

// TestRoutineService_Update_SyncsAssignedClient is a regression test for the bug
// where a trainer's edit to an assigned routine only reached the client after they
// closed and reopened the app — because the silent sync only targeted the trainer.
func TestRoutineService_Update_SyncsAssignedClient(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	routineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: routineID, Title: "Old Title", CreatedBy: trainerID, UserId: &clientID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}
	notif := &routineNotifStub{}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{hasActiveContract: true},
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Update(context.Background(), &commands.UpdateRotuineCommand{
		Id: routineID, Title: "New Title", Exercises: []commands.CreateExerciseCommand{},
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, notif.silentSyncCalled)
	assert.Contains(t, notif.silentSyncAccountIds, clientID, "assigned client must be synced after trainer edits the routine")
	assert.Contains(t, notif.silentSyncAccountIds, trainerID)
}

func TestRoutineService_Update_Forbidden(t *testing.T) {
	ownerID := uuid.New()
	otherID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: uuid.New(), Title: "Strength A", CreatedBy: ownerID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: otherID, Type: entities.TrainerAccount},
	}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{hasActiveContract: false},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.Update(context.Background(), &commands.UpdateRotuineCommand{
		Id: uuid.New(), Title: "New Title", Exercises: []commands.CreateExerciseCommand{},
	})

	assert.Error(t, err)
	assert.Nil(t, result)
}

// --- Tests for Delete ---

func TestRoutineService_Delete_Success(t *testing.T) {
	trainerID := uuid.New()
	routineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: routineID, Title: "Strength A", CreatedBy: trainerID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	spy := &spyActivityRecorder{}
	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), routineID)

	require.NoError(t, err)

	require.Len(t, spy.recorded, 1)
	assert.Equal(t, valueobjects.ActivityActionDeleted, spy.recorded[0].Action)
	assert.Equal(t, valueobjects.ActivityResourceRoutine, spy.recorded[0].ResourceType)
	assert.Equal(t, trainerID, spy.recorded[0].SubjectUserId)
	assert.Equal(t, routineID, spy.recorded[0].ResourceId)
}

// TestRoutineService_Delete_SyncsAssignedClient ensures the assigned client is told
// to re-sync when a trainer deletes a routine, not just the trainer's own devices.
func TestRoutineService_Delete_SyncsAssignedClient(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	routineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: routineID, Title: "Strength A", CreatedBy: trainerID, UserId: &clientID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}
	notif := &routineNotifStub{}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{hasActiveContract: true},
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), routineID)

	require.NoError(t, err)
	assert.True(t, notif.silentSyncCalled)
	assert.Contains(t, notif.silentSyncAccountIds, clientID, "assigned client must be synced after trainer deletes the routine")
	assert.Contains(t, notif.silentSyncAccountIds, trainerID)
}

func TestRoutineService_Delete_Forbidden(t *testing.T) {
	ownerID := uuid.New()
	otherID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: uuid.New(), Title: "Strength A", CreatedBy: ownerID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: otherID, Type: entities.TrainerAccount},
	}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{hasActiveContract: false},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), uuid.New())

	assert.Error(t, err)
}

func TestRoutineService_Delete_NotFound(t *testing.T) {
	trainerID := uuid.New()
	repo := &routineRepoStub{getRoutineErr: errors.New("not found")}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), uuid.New())

	assert.Error(t, err)
}

// TestRoutineService_Delete_DoesNotDependOnWorkoutHistory guards #338: a routine
// that already has performed workouts must still be deletable. The repository
// soft-deletes it so those workouts keep their routine_id reference.
func TestRoutineService_Delete_DoesNotDependOnWorkoutHistory(t *testing.T) {
	clientID := uuid.New()
	routineID := uuid.New()

	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: routineID, Title: "Strength A", CreatedBy: clientID, UserId: &clientID, Exercises: []entities.Exercise{},
		},
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
	}
	notif := &routineNotifStub{}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      notif,
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), routineID)

	require.NoError(t, err)
	require.NotNil(t, repo.deletedId)
	assert.Equal(t, routineID, *repo.deletedId)
	assert.True(t, notif.silentSyncCalled)
}

func TestRoutineService_Delete_RepositoryError(t *testing.T) {
	trainerID := uuid.New()
	routineID := uuid.New()

	dbErr := errors.New("database error")
	repo := &routineRepoStub{
		routine: &entities.Routine{
			Id: routineID, Title: "Strength A", CreatedBy: trainerID, Exercises: []entities.Exercise{},
		},
		deleteErr: dbErr,
	}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}
	notif := &routineNotifStub{}
	spy := &spyActivityRecorder{}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      notif,
		activityRec:          spy,
		current:              current,
		logger:               &testLogger{},
	}

	err := svc.Delete(context.Background(), routineID)

	require.ErrorIs(t, err, dbErr)
	assert.False(t, notif.silentSyncCalled, "no sync must be sent when the delete failed")
	assert.Empty(t, spy.recorded, "no activity must be recorded when the delete failed")
}

// --- Tests for GetPaginated ---

func TestRoutineService_GetPaginated_Success(t *testing.T) {
	trainerID := uuid.New()

	repo := &routineRepoStub{}
	current := &currentUserStub{
		user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
	}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	result, err := svc.GetPaginated(context.Background(), 1, 20, "", nil, nil, nil)

	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.PageSize)
}

func TestRoutineService_GetPaginated_GetUserFails(t *testing.T) {
	repo := &routineRepoStub{}
	current := &currentUserStub{getErr: errors.New("unauthorized")}

	svc := &RoutineService{
		dashboardCache:       &noopDashboardCache{},
		routineRepo:          repo,
		exerciseTemplateRepo: &exerciseTemplateRepoStub{},
		contractRepo:         &contractRepoStub{},
		notificationSvc:      &routineNotifStub{},
		current:              current,
		logger:               &testLogger{},
	}

	_, err := svc.GetPaginated(context.Background(), 1, 20, "", nil, nil, nil)

	assert.Error(t, err)
}

// --- Tests for routineSyncAccountIds helper ---

func TestRoutineSyncAccountIds_IncludesActorTrainerAndClient(t *testing.T) {
	actorID := uuid.New()
	trainerID := uuid.New()
	clientID := uuid.New()

	ids := routineSyncAccountIds(actorID, &entities.Routine{CreatedBy: trainerID, UserId: &clientID})

	assert.Contains(t, ids, actorID)
	assert.Contains(t, ids, trainerID)
	assert.Contains(t, ids, clientID)
	assert.Len(t, ids, 3)
}

func TestRoutineSyncAccountIds_Deduplicates(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()

	// Actor is the trainer who created the routine — should appear once.
	ids := routineSyncAccountIds(trainerID, &entities.Routine{CreatedBy: trainerID, UserId: &clientID})

	assert.Len(t, ids, 2)
	assert.Contains(t, ids, trainerID)
	assert.Contains(t, ids, clientID)
}

func TestRoutineSyncAccountIds_UnassignedRoutine(t *testing.T) {
	trainerID := uuid.New()

	// No client assigned yet (UserId nil) — only the trainer is synced.
	ids := routineSyncAccountIds(trainerID, &entities.Routine{CreatedBy: trainerID, UserId: nil})

	assert.Equal(t, uuid.UUIDs{trainerID}, ids)
}

func TestRoutineSyncAccountIds_SkipsNilActor(t *testing.T) {
	clientID := uuid.New()

	ids := routineSyncAccountIds(uuid.Nil, &entities.Routine{CreatedBy: uuid.Nil, UserId: &clientID})

	assert.Equal(t, uuid.UUIDs{clientID}, ids)
}

var _ repositories.RoutineRepository = (*routineRepoStub)(nil)
var _ repositories.ExerciseTemplateRepository = (*exerciseTemplateRepoStub)(nil)
var _ repositories.TrainingContractRepository = (*contractRepoStub)(nil)

func (n *routineNotifStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *routineNotifStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

func (r *contractRepoStub) GetOpenRenewal(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (r *contractRepoStub) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (r *contractRepoStub) UpdateAll(_ context.Context, _ ...*entities.TrainingContract) error {
	return nil
}
