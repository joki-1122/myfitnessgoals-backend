package services

import (
	"context"
	"fmt"
	"myfitnessgoals-api/internal/application/interfaces"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
)

type analyticsRepoStub struct {
	workouts            []repositories.ClientWorkoutRow
	exercises           []repositories.ClientExerciseRow
	sets                []repositories.ClientSetRow
	bodyMeasurements    []entities.ClientBodyMeasurement
	readinessEntries    []entities.ClientReadinessEntry
	goalPhases          []entities.ClientGoalPhase
	createdBody         *entities.ClientBodyMeasurement
	createdReadiness    *entities.ClientReadinessEntry
	createdGoal         *entities.ClientGoalPhase
	historySummaryStats repositories.ClientHistorySummaryStats
	// historySummaryFrom/To capture the range GetClientHistorySummaryStats
	// was called with, so tests can assert period-range computation without
	// needing a real DB.
	historySummaryFrom time.Time
	historySummaryTo   time.Time
	err                error
}

func (r *analyticsRepoStub) GetClientWorkouts(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time) ([]repositories.ClientWorkoutRow, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.workouts, nil
}

func (r *analyticsRepoStub) GetClientHistorySummaryStats(_ context.Context, _ uuid.UUID, from, to time.Time) (repositories.ClientHistorySummaryStats, error) {
	if r.err != nil {
		return repositories.ClientHistorySummaryStats{}, r.err
	}
	r.historySummaryFrom = from
	r.historySummaryTo = to
	return r.historySummaryStats, nil
}

func (r *analyticsRepoStub) GetClientExerciseRows(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time, _ []uuid.UUID) ([]repositories.ClientExerciseRow, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.exercises, nil
}

func (r *analyticsRepoStub) GetClientSetRows(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _, _ time.Time, _ []uuid.UUID) ([]repositories.ClientSetRow, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.sets, nil
}

func (r *analyticsRepoStub) ListActiveContractClientIDsMissingBodyMeasurementSince(_ context.Context, _ time.Time) ([]uuid.UUID, error) {
	if r.err != nil {
		return nil, r.err
	}
	return nil, nil
}

func (r *analyticsRepoStub) MarkMeasurementReminderSent(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

func (r *analyticsRepoStub) CreateClientBodyMeasurement(_ context.Context, measurement *entities.ClientBodyMeasurement) error {
	if r.err != nil {
		return r.err
	}
	r.createdBody = measurement
	return nil
}

func (r *analyticsRepoStub) ListClientBodyMeasurements(_ context.Context, _ uuid.UUID, _, _ *time.Time, _ int) ([]entities.ClientBodyMeasurement, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.bodyMeasurements, nil
}

func (r *analyticsRepoStub) CreateClientReadinessEntry(_ context.Context, readiness *entities.ClientReadinessEntry) error {
	if r.err != nil {
		return r.err
	}
	r.createdReadiness = readiness
	return nil
}

func (r *analyticsRepoStub) ListClientReadinessEntries(_ context.Context, _ uuid.UUID, _, _ *time.Time, _ int) ([]entities.ClientReadinessEntry, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.readinessEntries, nil
}

func (r *analyticsRepoStub) CreateClientGoalPhase(_ context.Context, goalPhase *entities.ClientGoalPhase) error {
	if r.err != nil {
		return r.err
	}
	r.createdGoal = goalPhase
	return nil
}

func (r *analyticsRepoStub) ListClientGoalPhases(_ context.Context, _ uuid.UUID, _ *time.Time) ([]entities.ClientGoalPhase, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.goalPhases, nil
}

type trainingContractRepoStub struct {
	hasContract bool
	err         error
}

func (r *trainingContractRepoStub) Create(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}
func (r *trainingContractRepoStub) SyncTrainerTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}
func (r *trainingContractRepoStub) SyncClientTrainingContracts(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.TrainingContract, error) {
	return nil, nil
}
func (r *trainingContractRepoStub) GetById(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}
func (r *trainingContractRepoStub) Update(_ context.Context, _ *entities.TrainingContract) error {
	return nil
}
func (r *trainingContractRepoStub) GetPaginated(_ context.Context, _ uuid.UUID, _ string, _, _ int, _, _ string) ([]entities.TrainingContract, int64, error) {
	return nil, 0, nil
}
func (r *trainingContractRepoStub) ExistsByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (bool, error) {
	if r.err != nil {
		return false, r.err
	}
	return r.hasContract, nil
}
func (r *trainingContractRepoStub) HasActiveContract(_ context.Context, _, _ uuid.UUID) (bool, error) {
	if r.err != nil {
		return false, r.err
	}
	return r.hasContract, nil
}

func (r *trainingContractRepoStub) GetExpiredActiveContracts(_ context.Context) ([]entities.TrainingContract, error) {
	return nil, nil
}

func (r *trainingContractRepoStub) CountActiveByTrainerID(_ context.Context, _ uuid.UUID) (int, error) {
	return 0, nil
}

type analyticsClientRepoStub struct {
	client        *entities.Client
	updatedClient *entities.Client
	err           error
	updateErr     error
}

func (r *analyticsClientRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Client, error) {
	return nil, nil
}

func (r *analyticsClientRepoStub) Create(_ context.Context, _ *entities.Client) error {
	return nil
}

func (r *analyticsClientRepoStub) GetClientById(_ context.Context, id uuid.UUID) (*entities.Client, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.client != nil {
		return r.client, nil
	}
	c, _ := entities.NewClient("Test", "Client", "male", 80000, 1800, "01-01-1990")
	c.Id = id
	return c, nil
}

func (r *analyticsClientRepoStub) GetClientByEmail(_ context.Context, _ string) (*entities.Client, error) {
	return nil, nil
}

func (r *analyticsClientRepoStub) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (r *analyticsClientRepoStub) Update(_ context.Context, cl *entities.Client) error {
	r.updatedClient = cl
	return r.updateErr
}

func (r *analyticsClientRepoStub) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}

func (r *analyticsClientRepoStub) GetPaginatedAdmin(_ context.Context, _, _ int, _ string, _ *uuid.UUID, _ bool, _ string) ([]repositories.AdminClientRow, int64, error) {
	return nil, 0, nil
}

func (r *analyticsClientRepoStub) GetClientStats(_ context.Context, _ int) (repositories.AdminClientStats, error) {
	return repositories.AdminClientStats{}, nil
}

type analyticsNotificationSvcStub struct {
	silentSyncCalled bool
	silentSyncErr    error
}

func (n *analyticsNotificationSvcStub) SilentSync(_ context.Context, _ uuid.UUIDs, _ ...string) error {
	n.silentSyncCalled = true
	return n.silentSyncErr
}

func (n *analyticsNotificationSvcStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (n *analyticsNotificationSvcStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *analyticsNotificationSvcStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (n *analyticsNotificationSvcStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *analyticsNotificationSvcStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

func TestGetClientTrends_TrainerGetsTrendSections(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	exerciseID := uuid.New()
	w1ID := uuid.New()
	w2ID := uuid.New()

	w1Start := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	w1End := w1Start.Add(45 * time.Minute)
	w2Start := time.Date(2026, 3, 8, 9, 0, 0, 0, time.UTC)
	w2End := w2Start.Add(50 * time.Minute)

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			workouts: []repositories.ClientWorkoutRow{
				{WorkoutID: w1ID, RoutineID: &exerciseID, WorkoutStartAt: w1Start, WorkoutEndAt: w1End, WorkoutCreatedAt: w1Start, HasActiveExercise: true},
				{WorkoutID: w2ID, RoutineID: nil, WorkoutStartAt: w2Start, WorkoutEndAt: w2End, WorkoutCreatedAt: w2Start, HasActiveExercise: true},
			},
			exercises: []repositories.ClientExerciseRow{
				{
					WorkoutID:              w1ID,
					WorkoutStartAt:         w1Start,
					WorkoutCreatedAt:       w1Start,
					ExerciseID:             uuid.New(),
					ExerciseTemplateID:     exerciseID,
					ExerciseTemplateNameEn: "Back Squat",
					Modality:               "weight_and_reps",
					PrimaryMuscleGroups:    []string{"quadriceps", "glutes"},
				},
				{
					WorkoutID:              w2ID,
					WorkoutStartAt:         w2Start,
					WorkoutCreatedAt:       w2Start,
					ExerciseID:             uuid.New(),
					ExerciseTemplateID:     exerciseID,
					ExerciseTemplateNameEn: "Back Squat",
					Modality:               "weight_and_reps",
					PrimaryMuscleGroups:    []string{"quadriceps", "glutes"},
				},
			},
			sets: []repositories.ClientSetRow{
				{
					WorkoutID:            w1ID,
					WorkoutStartAt:       w1Start,
					WorkoutEndAt:         w1End,
					WorkoutCreatedAt:     w1Start,
					ExerciseTemplateID:   exerciseID,
					ExerciseTemplateName: "Back Squat",
					Modality:             "weight_and_reps",
					LoadInGrams:          intPtr(100000),
					Reps:                 intPtr(5),
					RPE:                  intPtr(8),
				},
				{
					WorkoutID:            w2ID,
					WorkoutStartAt:       w2Start,
					WorkoutEndAt:         w2End,
					WorkoutCreatedAt:     w2Start,
					ExerciseTemplateID:   exerciseID,
					ExerciseTemplateName: "Back Squat",
					Modality:             "weight_and_reps",
					LoadInGrams:          intPtr(105000),
					Reps:                 intPtr(5),
					RPE:                  intPtr(9),
				},
			},
		},
		contractRepo: &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	from := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	result, err := svc.GetClientTrends(context.Background(), &commands.GetClientTrendsCommand{
		ClientID:    clientID,
		From:        &from,
		To:          &to,
		Granularity: "week",
		Timezone:    "UTC",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, clientID.String(), result.ClientID)
	assert.NotEmpty(t, result.Consistency)
	assert.NotEmpty(t, result.Workload)
	assert.NotEmpty(t, result.ModalitySplit)
	assert.NotEmpty(t, result.Intensity)
	assert.NotEmpty(t, result.Variation)
	assert.NotEmpty(t, result.RoutineExecution)
	assert.Len(t, result.StrengthProgress, 1)
	assert.NotEmpty(t, result.MuscleGroupDistribution)
	assert.NotEmpty(t, result.MovementSplit)
	assert.NotEmpty(t, result.ModalityDistribution)
	assert.Len(t, result.TopExercises, 1)
	assert.NotEmpty(t, result.Signals)
}

func TestGetClientTrends_ClientAccountForbidden(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		contractRepo:   &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.GetClientTrends(context.Background(), &commands.GetClientTrendsCommand{ClientID: uuid.New()})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 403, appErr.HTTPStatus)
	assert.Equal(t, apperrors.ErrTrainerOnlyAction, appErr.Code)
}

func TestAddClientBodyMeasurement_PersistsEntity(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	repo := &analyticsRepoStub{}

	svc := &AnalyticsService{
		dashboardCache:  &noopDashboardCache{},
		analyticsRepo:   repo,
		contractRepo:    &trainingContractRepoStub{hasContract: true},
		clients:         &analyticsClientRepoStub{},
		notificationSvc: &analyticsNotificationSvcStub{},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	cmd := &commands.CreateClientBodyMeasurementCommand{
		ClientID:         clientID,
		WeightInGrams:    intPtr(82000),
		WaistMillimeters: intPtr(860),
	}

	dto, err := svc.AddClientBodyMeasurement(context.Background(), cmd)
	require.NoError(t, err)
	require.NotNil(t, dto)
	require.NotNil(t, repo.createdBody)
	assert.Equal(t, clientID, repo.createdBody.ClientID)
	assert.Equal(t, trainerID, repo.createdBody.RecordedBy)
}

func TestAddClientBodyMeasurement_SyncsWeightToProfile(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	repo := &analyticsRepoStub{}
	clientRepo := &analyticsClientRepoStub{}
	notifSvc := &analyticsNotificationSvcStub{}

	svc := &AnalyticsService{
		dashboardCache:  &noopDashboardCache{},
		analyticsRepo:   repo,
		contractRepo:    &trainingContractRepoStub{hasContract: true},
		clients:         clientRepo,
		notificationSvc: notifSvc,
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	cmd := &commands.CreateClientBodyMeasurementCommand{
		ClientID:      clientID,
		WeightInGrams: intPtr(82000),
	}

	_, err := svc.AddClientBodyMeasurement(context.Background(), cmd)
	require.NoError(t, err)

	require.NotNil(t, clientRepo.updatedClient)
	assert.Equal(t, 82000, int(clientRepo.updatedClient.WeightInGrams))
	assert.True(t, notifSvc.silentSyncCalled)
}

func TestAddClientBodyMeasurement_NilWeightDoesNotSyncToProfile(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	repo := &analyticsRepoStub{}
	clientRepo := &analyticsClientRepoStub{}
	notifSvc := &analyticsNotificationSvcStub{}

	svc := &AnalyticsService{
		dashboardCache:  &noopDashboardCache{},
		analyticsRepo:   repo,
		contractRepo:    &trainingContractRepoStub{hasContract: true},
		clients:         clientRepo,
		notificationSvc: notifSvc,
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	cmd := &commands.CreateClientBodyMeasurementCommand{
		ClientID:      clientID,
		WeightInGrams: nil,
	}

	_, err := svc.AddClientBodyMeasurement(context.Background(), cmd)
	require.NoError(t, err)

	assert.Nil(t, clientRepo.updatedClient)
	assert.False(t, notifSvc.silentSyncCalled)
}

func TestAddClientReadinessEntry_InvalidScoreFails(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		contractRepo:   &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.AddClientReadinessEntry(context.Background(), &commands.CreateClientReadinessEntryCommand{
		ClientID:      uuid.New(),
		SleepQuality:  0,
		SorenessLevel: 3,
		StressLevel:   3,
		EnergyLevel:   3,
	})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
}

func intPtr(v int) *int {
	return &v
}

func floatPtr(v float64) *float64 {
	return &v
}

func TestGetSelfTrends_ClientIncludesAllOwnWorkouts(t *testing.T) {
	clientID := uuid.New()
	exerciseID := uuid.New()

	w1Start := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	w2Start := time.Date(2026, 3, 8, 9, 0, 0, 0, time.UTC) // manual workout

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			workouts: []repositories.ClientWorkoutRow{
				{WorkoutID: uuid.New(), RoutineID: &exerciseID, WorkoutStartAt: w1Start, WorkoutCreatedAt: w1Start, HasActiveExercise: true},
				{WorkoutID: uuid.New(), RoutineID: nil, WorkoutStartAt: w2Start, WorkoutCreatedAt: w2Start, HasActiveExercise: true},
			},
		},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.GetSelfTrends(context.Background(), &commands.GetSelfTrendsCommand{
		Granularity: "week",
		Timezone:    "UTC",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, clientID.String(), result.AccountID)
	// Both workouts should be counted (consistency)
	assert.Equal(t, 2, getTotalWorkouts(result.Consistency))
}

func TestGetSelfTrends_ExcludesWorkoutsWithoutActiveExercises(t *testing.T) {
	clientID := uuid.New()

	// Three sessions in the same week: two with active exercises, one empty
	// (e.g. all exercises deleted afterwards, or never logged). The empty
	// session must not contribute to workout or active-day counts -- #293.
	w1Start := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC) // Monday, real
	w2Start := time.Date(2026, 3, 3, 9, 0, 0, 0, time.UTC) // Tuesday, real
	w3Start := time.Date(2026, 3, 4, 9, 0, 0, 0, time.UTC) // Wednesday, empty

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			workouts: []repositories.ClientWorkoutRow{
				{WorkoutID: uuid.New(), WorkoutStartAt: w1Start, WorkoutCreatedAt: w1Start, HasActiveExercise: true},
				{WorkoutID: uuid.New(), WorkoutStartAt: w2Start, WorkoutCreatedAt: w2Start, HasActiveExercise: true},
				{WorkoutID: uuid.New(), WorkoutStartAt: w3Start, WorkoutCreatedAt: w3Start, HasActiveExercise: false},
			},
		},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.GetSelfTrends(context.Background(), &commands.GetSelfTrendsCommand{
		Granularity: "week",
		Timezone:    "UTC",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	// Only the two sessions with active exercises count.
	assert.Equal(t, 2, getTotalWorkouts(result.Consistency))
	assert.Equal(t, 2, getTotalActiveDays(result.Consistency))
}

func TestGetSelfTrends_TrainerIncludesAllOwnWorkouts(t *testing.T) {
	trainerID := uuid.New()

	w1Start := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			workouts: []repositories.ClientWorkoutRow{
				{WorkoutID: uuid.New(), RoutineID: nil, WorkoutStartAt: w1Start, WorkoutCreatedAt: w1Start, HasActiveExercise: true},
			},
		},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.GetSelfTrends(context.Background(), &commands.GetSelfTrendsCommand{
		Granularity: "week",
		Timezone:    "UTC",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, trainerID.String(), result.AccountID)
	assert.Equal(t, 1, getTotalWorkouts(result.Consistency))
}

func TestGetSelfTrends_ReturnsExerciseDistributionAnalytics(t *testing.T) {
	clientID := uuid.New()
	w1ID := uuid.New()
	w2ID := uuid.New()
	benchID := uuid.New()
	rowID := uuid.New()
	runID := uuid.New()
	unknownID := uuid.New()

	w1Start := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	w2Start := time.Date(2026, 4, 8, 10, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			workouts: []repositories.ClientWorkoutRow{
				{WorkoutID: w1ID, WorkoutStartAt: w1Start, WorkoutCreatedAt: w1Start, HasActiveExercise: true},
				{WorkoutID: w2ID, WorkoutStartAt: w2Start, WorkoutCreatedAt: w2Start, HasActiveExercise: true},
			},
			exercises: []repositories.ClientExerciseRow{
				{
					WorkoutID:              w1ID,
					WorkoutStartAt:         w1Start,
					WorkoutCreatedAt:       w1Start,
					ExerciseID:             uuid.New(),
					ExerciseTemplateID:     benchID,
					ExerciseTemplateNameEn: "Bench Press",
					ExerciseTemplateNameHr: "Potisak s klupe",
					Modality:               "weight_and_reps",
					PrimaryMuscleGroups:    []string{"chest", "triceps"},
				},
				{
					WorkoutID:              w2ID,
					WorkoutStartAt:         w2Start,
					WorkoutCreatedAt:       w2Start,
					ExerciseID:             uuid.New(),
					ExerciseTemplateID:     benchID,
					ExerciseTemplateNameEn: "Bench Press",
					ExerciseTemplateNameHr: "Potisak s klupe",
					Modality:               "weight_and_reps",
					PrimaryMuscleGroups:    []string{"chest", "triceps"},
				},
				{
					WorkoutID:              w2ID,
					WorkoutStartAt:         w2Start,
					WorkoutCreatedAt:       w2Start,
					ExerciseID:             uuid.New(),
					ExerciseTemplateID:     rowID,
					ExerciseTemplateNameEn: "Barbell Row",
					ExerciseTemplateNameHr: "Veslanje sipkom",
					Modality:               "weight_and_reps",
					PrimaryMuscleGroups:    []string{"lats"},
				},
				{
					WorkoutID:              w2ID,
					WorkoutStartAt:         w2Start,
					WorkoutCreatedAt:       w2Start,
					ExerciseID:             uuid.New(),
					ExerciseTemplateID:     runID,
					ExerciseTemplateNameEn: "Run",
					ExerciseTemplateNameHr: "Trcanje",
					Modality:               "distance_and_duration",
					PrimaryMuscleGroups:    []string{"cardio"},
				},
				{
					WorkoutID:              w2ID,
					WorkoutStartAt:         w2Start,
					WorkoutCreatedAt:       w2Start,
					ExerciseID:             uuid.New(),
					ExerciseTemplateID:     unknownID,
					ExerciseTemplateNameEn: "Mystery Drill",
				},
			},
		},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.GetSelfTrends(context.Background(), &commands.GetSelfTrendsCommand{
		From:        &w1Start,
		To:          &to,
		Granularity: "week",
		Timezone:    "UTC",
		Language:    "hr",
	})

	require.NoError(t, err)
	require.NotNil(t, result)

	chest, ok := findMuscleGroupDistribution(result.MuscleGroupDistribution, "chest")
	require.True(t, ok)
	assert.Equal(t, 2, chest.ExerciseOccurrences)
	assert.Equal(t, 2, chest.Sessions)
	assert.Equal(t, 0.3333, chest.Share)

	triceps, ok := findMuscleGroupDistribution(result.MuscleGroupDistribution, "triceps")
	require.True(t, ok)
	assert.Equal(t, 2, triceps.ExerciseOccurrences)
	assert.Equal(t, 2, triceps.Sessions)

	push, ok := findMovementSplit(result.MovementSplit, "push")
	require.True(t, ok)
	assert.Equal(t, 2, push.ExerciseOccurrences)
	assert.Equal(t, 2, push.Sessions)
	assert.Equal(t, 0.4, push.Share)

	other, ok := findMovementSplit(result.MovementSplit, "other")
	require.True(t, ok)
	assert.Equal(t, 1, other.ExerciseOccurrences)

	weighted, ok := findModalityDistribution(result.ModalityDistribution, "weight_and_reps")
	require.True(t, ok)
	assert.Equal(t, 3, weighted.ExerciseOccurrences)
	assert.Equal(t, 2, weighted.Sessions)
	assert.Equal(t, 0.75, weighted.Share)

	require.Len(t, result.TopExercises, 4)
	assert.Equal(t, benchID.String(), result.TopExercises[0].ExerciseTemplateID)
	assert.Equal(t, "Potisak s klupe", result.TopExercises[0].ExerciseName)
	assert.Equal(t, 2, result.TopExercises[0].Sessions)
	assert.Equal(t, 2, result.TopExercises[0].ExerciseOccurrences)
	assert.Equal(t, w2Start, result.TopExercises[0].LastPerformedAt)
	assert.Equal(t, 1, result.UncategorizedCount)
}

func getTotalWorkouts(points []dtos.ConsistencyPointDTO) int {
	total := 0
	for _, p := range points {
		total += p.Workouts
	}
	return total
}

func getTotalActiveDays(points []dtos.ConsistencyPointDTO) int {
	total := 0
	for _, p := range points {
		total += p.ActiveDays
	}
	return total
}

func findMuscleGroupDistribution(items []dtos.MuscleGroupDistributionDTO, group string) (dtos.MuscleGroupDistributionDTO, bool) {
	for _, item := range items {
		if item.MuscleGroup == group {
			return item, true
		}
	}
	return dtos.MuscleGroupDistributionDTO{}, false
}

func findMovementSplit(items []dtos.MovementSplitDTO, movement string) (dtos.MovementSplitDTO, bool) {
	for _, item := range items {
		if item.Movement == movement {
			return item, true
		}
	}
	return dtos.MovementSplitDTO{}, false
}

func findModalityDistribution(items []dtos.ModalityDistributionDTO, modality string) (dtos.ModalityDistributionDTO, bool) {
	for _, item := range items {
		if item.Modality == modality {
			return item, true
		}
	}
	return dtos.ModalityDistributionDTO{}, false
}

func TestClassifyAnalyticsMovement(t *testing.T) {
	tests := []struct {
		name     string
		groups   []string
		modality string
		want     string
	}{
		{name: "push groups", groups: []string{"chest", "triceps"}, modality: "weight_and_reps", want: "push"},
		{name: "pull groups", groups: []string{"lats", "biceps"}, modality: "weight_and_reps", want: "pull"},
		{name: "legs groups", groups: []string{"quadriceps", "glutes"}, modality: "weight_and_reps", want: "legs"},
		{name: "core group", groups: []string{"abdominals"}, modality: "duration", want: "core"},
		{name: "cardio group", groups: []string{"cardio"}, modality: "distance_and_duration", want: "cardio"},
		{name: "full body group", groups: []string{"full_body"}, modality: "weight_and_reps", want: "full_body"},
		{name: "mixed movement groups", groups: []string{"chest", "quadriceps"}, modality: "weight_and_reps", want: "full_body"},
		{name: "cardio fallback modality", groups: nil, modality: "distance_and_duration", want: "cardio"},
		{name: "unknown metadata", groups: nil, modality: "weight_and_reps", want: "other"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, classifyAnalyticsMovement(tt.groups, tt.modality))
		})
	}
}

func TestGetClientTrends_TrainerUnauthorized_Fails(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		contractRepo:   &trainingContractRepoStub{hasContract: false},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.GetClientTrends(context.Background(), &commands.GetClientTrendsCommand{ClientID: clientID})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 403, appErr.HTTPStatus)
	assert.Equal(t, "trainer_can_access_only_own_clients", appErr.Message)
}

func TestBuildSignals_ReturnsPrioritizedInsights(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	signals := buildSignals(
		"week",
		[]dtos.ConsistencyPointDTO{
			{Workouts: 5},
			{Workouts: 2},
		},
		[]dtos.WorkloadPointDTO{
			{SessionLoad: 100, RollingBase: 0, Monotony: 1.2},
			{SessionLoad: 200, RollingBase: 120, Monotony: 2.1},
		},
		[]dtos.StrengthProgressSeriesDTO{{
			ExerciseTemplateID: uuid.NewString(),
			Points: []dtos.StrengthProgressPointDTO{
				{TopLoadKg: floatPtr(100), TopReps: intPtr(5)},
				{TopLoadKg: floatPtr(100), TopReps: intPtr(5)},
				{TopLoadKg: floatPtr(100), TopReps: intPtr(5)},
			},
		}},
		[]dtos.IntensityPointDTO{{MeanRPE: 8.2, HighIntensityShare: 50}},
		"en",
	)

	require.NotEmpty(t, signals)
	assert.Equal(t, "consistency_drop", signals[0].Type)
	assert.Equal(t, "high", signals[0].Severity)

	types := make(map[string]bool)
	for _, s := range signals {
		types[s.Type] = true
	}
	assert.True(t, types["load_spike"])
	assert.True(t, types["high_monotony"])
	assert.True(t, types["intensity_drift"])
	assert.True(t, types["progression_plateau"])
}

func TestBuildSignals_LocalizesCroatianSignalCopy(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	signals := buildSignals(
		"week",
		[]dtos.ConsistencyPointDTO{
			{Workouts: 5},
			{Workouts: 1},
		},
		nil,
		[]dtos.StrengthProgressSeriesDTO{{
			ExerciseTemplateID: uuid.NewString(),
			Points: []dtos.StrengthProgressPointDTO{
				{TopLoadKg: floatPtr(100), TopReps: intPtr(5)},
				{TopLoadKg: floatPtr(100), TopReps: intPtr(5)},
				{TopLoadKg: floatPtr(100), TopReps: intPtr(5)},
			},
		}},
		nil,
		"hr",
	)

	require.Len(t, signals, 2)
	assert.Equal(t, "Pad konzistentnosti", signals[0].Title)
	assert.Equal(t, "Broj treninga pao je s 5 na 1 u posljednjem tjednu.", signals[0].Detail)
	assert.Equal(t, "Mogući zastoj u napretku", signals[1].Title)
	assert.Equal(t, "1 ključni trend u vježbama pokazuje ograničen napredak u posljednjim razdobljima.", signals[1].Detail)
}

var _ repositories.AnalyticsRepository = (*analyticsRepoStub)(nil)
var _ repositories.TrainingContractRepository = (*trainingContractRepoStub)(nil)

// --- Tests for 0% coverage functions ---

func TestAddClientReadinessEntry_TrainerSuccess(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	repo := &analyticsRepoStub{}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  repo,
		contractRepo:   &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	dto, err := svc.AddClientReadinessEntry(context.Background(), &commands.CreateClientReadinessEntryCommand{
		ClientID:      clientID,
		SleepQuality:  4,
		SorenessLevel: 3,
		StressLevel:   2,
		EnergyLevel:   5,
		Notes:         "Good session",
	})

	require.NoError(t, err)
	require.NotNil(t, dto)
	require.NotNil(t, repo.createdReadiness)
	assert.Equal(t, clientID, repo.createdReadiness.ClientID)
	assert.Equal(t, trainerID, repo.createdReadiness.RecordedBy)
}

func TestAddClientReadinessEntry_TrainerUnauthorized(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		contractRepo:   &trainingContractRepoStub{hasContract: false},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.AddClientReadinessEntry(context.Background(), &commands.CreateClientReadinessEntryCommand{
		ClientID:      uuid.New(),
		SleepQuality:  4,
		SorenessLevel: 3,
		StressLevel:   2,
		EnergyLevel:   5,
	})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 403, appErr.HTTPStatus)
}

func TestListClientReadinessEntries_Success(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	entries := []entities.ClientReadinessEntry{
		{
			ID: uuid.New(), ClientID: clientID, RecordedBy: trainerID,
			SleepQuality: 4, SorenessLevel: 3, StressLevel: 2, EnergyLevel: 5, RecordedAt: time.Now().UTC(),
		},
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{readinessEntries: entries},
		contractRepo:   &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.ListClientReadinessEntries(context.Background(), clientID, nil, nil, 10)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, 4, result[0].SleepQuality)
}

func TestListClientReadinessEntriesLocalized_Success(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	entries := []entities.ClientReadinessEntry{
		{
			ID: uuid.New(), ClientID: clientID, RecordedBy: trainerID,
			SleepQuality: 4, SorenessLevel: 3, StressLevel: 2, EnergyLevel: 5, RecordedAt: time.Now().UTC(),
		},
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{readinessEntries: entries},
		contractRepo:   &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.ListClientReadinessEntriesLocalized(context.Background(), clientID, nil, nil, 10, "en")

	require.NoError(t, err)
	require.Len(t, result, 1)
}

func TestListSelfReadinessEntriesLocalized_ClientSuccess(t *testing.T) {
	clientID := uuid.New()
	entries := []entities.ClientReadinessEntry{
		{
			ID: uuid.New(), ClientID: clientID, RecordedBy: clientID,
			SleepQuality: 4, SorenessLevel: 3, StressLevel: 2, EnergyLevel: 5, RecordedAt: time.Now().UTC(),
		},
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{readinessEntries: entries},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.ListSelfReadinessEntriesLocalized(context.Background(), nil, nil, 10, "en")

	require.NoError(t, err)
	require.Len(t, result, 1)
}

func TestAddClientGoalPhase_TrainerSuccess(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()
	repo := &analyticsRepoStub{}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  repo,
		contractRepo:   &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	dto, err := svc.AddClientGoalPhase(context.Background(), &commands.CreateClientGoalPhaseCommand{
		ClientID:  clientID,
		Phase:     "fat_loss",
		StartDate: time.Now().UTC(),
		Notes:     "Cutting for summer",
	})

	require.NoError(t, err)
	require.NotNil(t, dto)
	require.NotNil(t, repo.createdGoal)
	assert.Equal(t, clientID, repo.createdGoal.ClientID)
	assert.Equal(t, trainerID, repo.createdGoal.CreatedBy)
}

func TestAddClientGoalPhase_TrainerUnauthorized(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		contractRepo:   &trainingContractRepoStub{hasContract: false},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.AddClientGoalPhase(context.Background(), &commands.CreateClientGoalPhaseCommand{
		ClientID: uuid.New(), Phase: "fat_loss", StartDate: time.Now(),
	})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 403, appErr.HTTPStatus)
}

func TestListClientGoalPhases_Success(t *testing.T) {
	trainerID := uuid.New()
	phases := []entities.ClientGoalPhase{
		{ID: uuid.New(), ClientID: uuid.New(), CreatedBy: trainerID, Phase: "fat_loss", StartDate: time.Now()},
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{goalPhases: phases},
		contractRepo:   &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.ListClientGoalPhases(context.Background(), uuid.New(), nil)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "fat_loss", result[0].Phase)
}

func TestListClientBodyMeasurements_Success(t *testing.T) {
	trainerID := uuid.New()
	weight := 75000
	measurements := []entities.ClientBodyMeasurement{
		{ID: uuid.New(), ClientID: uuid.New(), RecordedBy: trainerID, WeightInGrams: &weight},
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{bodyMeasurements: measurements},
		contractRepo:   &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.ListClientBodyMeasurements(context.Background(), uuid.New(), nil, nil, 10)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, weight, *result[0].WeightInGrams)
}

func TestAddSelfReadinessEntry_ClientSuccess(t *testing.T) {
	clientID := uuid.New()

	repo := &analyticsRepoStub{}
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  repo,
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.AddSelfReadinessEntry(context.Background(), &commands.CreateSelfReadinessEntryCommand{
		ClientID:      clientID,
		SleepQuality:  4,
		SorenessLevel: 3,
		StressLevel:   2,
		EnergyLevel:   5,
		Notes:         "Feeling great today!",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, repo.createdReadiness)
	assert.Equal(t, clientID, repo.createdReadiness.ClientID)
	assert.Equal(t, clientID, repo.createdReadiness.RecordedBy)
	assert.Equal(t, 4, repo.createdReadiness.SleepQuality)
}

func TestAddSelfReadinessEntry_TrainerForbidden(t *testing.T) {
	trainerID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.AddSelfReadinessEntry(context.Background(), &commands.CreateSelfReadinessEntryCommand{
		ClientID:      uuid.New(),
		SleepQuality:  4,
		SorenessLevel: 3,
		StressLevel:   2,
		EnergyLevel:   5,
	})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrClientOnlyAction, appErr.Code)
}

func TestListSelfReadinessEntries_ClientSuccess(t *testing.T) {
	clientID := uuid.New()

	entries := []entities.ClientReadinessEntry{
		{
			ID:            uuid.New(),
			ClientID:      clientID,
			RecordedBy:    clientID,
			SleepQuality:  4,
			SorenessLevel: 3,
			StressLevel:   2,
			EnergyLevel:   5,
			RecordedAt:    time.Now().UTC(),
		},
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{readinessEntries: entries},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.ListSelfReadinessEntries(context.Background(), nil, nil, 10)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, 4, result[0].SleepQuality)
}

func TestListSelfReadinessEntries_TrainerForbidden(t *testing.T) {
	trainerID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.ListSelfReadinessEntries(context.Background(), nil, nil, 10)

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrClientOnlyAction, appErr.Code)
}

func TestAddSelfBodyMeasurement_ClientSuccess(t *testing.T) {
	clientID := uuid.New()
	weight := 75000
	waist := 850

	repo := &analyticsRepoStub{}
	clientRepo := &analyticsClientRepoStub{}
	notifSvc := &analyticsNotificationSvcStub{}
	svc := &AnalyticsService{
		dashboardCache:  &noopDashboardCache{},
		analyticsRepo:   repo,
		clients:         clientRepo,
		notificationSvc: notifSvc,
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.AddSelfBodyMeasurement(context.Background(), &commands.CreateSelfBodyMeasurementCommand{
		ClientID:         clientID,
		WeightInGrams:    &weight,
		WaistMillimeters: &waist,
		Notes:            "Morning measurement",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, repo.createdBody)
	assert.Equal(t, clientID, repo.createdBody.ClientID)
	assert.Equal(t, clientID, repo.createdBody.RecordedBy)
	assert.Equal(t, weight, *repo.createdBody.WeightInGrams)
	assert.Equal(t, waist, *repo.createdBody.WaistMillimeters)
	require.NotNil(t, clientRepo.updatedClient)
	assert.Equal(t, weight, int(clientRepo.updatedClient.WeightInGrams))
	assert.True(t, notifSvc.silentSyncCalled)
}

func TestAddSelfBodyMeasurement_NilWeightDoesNotSyncToProfile(t *testing.T) {
	clientID := uuid.New()
	waist := 850

	repo := &analyticsRepoStub{}
	clientRepo := &analyticsClientRepoStub{}
	notifSvc := &analyticsNotificationSvcStub{}
	svc := &AnalyticsService{
		dashboardCache:  &noopDashboardCache{},
		analyticsRepo:   repo,
		clients:         clientRepo,
		notificationSvc: notifSvc,
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.AddSelfBodyMeasurement(context.Background(), &commands.CreateSelfBodyMeasurementCommand{
		ClientID:         clientID,
		WeightInGrams:    nil,
		WaistMillimeters: &waist,
	})

	require.NoError(t, err)
	assert.Nil(t, clientRepo.updatedClient)
	assert.False(t, notifSvc.silentSyncCalled)
}

func TestAddSelfBodyMeasurement_TrainerForbidden(t *testing.T) {
	trainerID := uuid.New()
	weight := 75000

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.AddSelfBodyMeasurement(context.Background(), &commands.CreateSelfBodyMeasurementCommand{
		ClientID:      uuid.New(),
		WeightInGrams: &weight,
	})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrClientOnlyAction, appErr.Code)
}

func TestListSelfBodyMeasurements_ClientSuccess(t *testing.T) {
	clientID := uuid.New()
	weight := 75000

	entries := []entities.ClientBodyMeasurement{
		{
			ID:            uuid.New(),
			ClientID:      clientID,
			RecordedBy:    clientID,
			WeightInGrams: &weight,
		},
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{bodyMeasurements: entries},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.ListSelfBodyMeasurements(context.Background(), nil, nil, 10)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, weight, *result[0].WeightInGrams)
}

func TestListSelfBodyMeasurements_TrainerForbidden(t *testing.T) {
	trainerID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.ListSelfBodyMeasurements(context.Background(), nil, nil, 10)

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrClientOnlyAction, appErr.Code)
}

func TestAddSelfGoalPhase_ClientSuccess(t *testing.T) {
	clientID := uuid.New()

	repo := &analyticsRepoStub{}
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  repo,
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.AddSelfGoalPhase(context.Background(), &commands.CreateSelfGoalPhaseCommand{
		ClientID:  clientID,
		Phase:     "fat_loss",
		StartDate: "2024-01-01",
		Notes:     "Cutting for summer",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, repo.createdGoal)
	assert.Equal(t, clientID, repo.createdGoal.ClientID)
	assert.Equal(t, clientID, repo.createdGoal.CreatedBy)
	assert.Equal(t, "fat_loss", repo.createdGoal.Phase)
}

func TestAddSelfGoalPhase_TrainerForbidden(t *testing.T) {
	trainerID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.AddSelfGoalPhase(context.Background(), &commands.CreateSelfGoalPhaseCommand{
		ClientID:  uuid.New(),
		Phase:     "fat_loss",
		StartDate: "2024-01-01",
	})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrClientOnlyAction, appErr.Code)
}

func TestListSelfGoalPhases_ClientSuccess(t *testing.T) {
	clientID := uuid.New()

	phases := []entities.ClientGoalPhase{
		{
			ID:        uuid.New(),
			ClientID:  clientID,
			CreatedBy: clientID,
			Phase:     "fat_loss",
			StartDate: time.Now(),
		},
	}

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{goalPhases: phases},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.ListSelfGoalPhases(context.Background(), nil)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "fat_loss", result[0].Phase)
}

func TestListSelfGoalPhases_TrainerForbidden(t *testing.T) {
	trainerID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.ListSelfGoalPhases(context.Background(), nil)

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrClientOnlyAction, appErr.Code)
}

func TestParseGoalPhaseDate_ValidRFC3339(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantYear  int
		wantMonth int
		wantDay   int
		wantHour  int
		wantMin   int
		wantSec   int
	}{
		{
			name:      "RFC3339 with UTC timezone",
			input:     "2024-01-15T10:30:00Z",
			wantYear:  2024,
			wantMonth: 1,
			wantDay:   15,
			wantHour:  10,
			wantMin:   30,
			wantSec:   0,
		},
		{
			name:      "RFC3339 with offset timezone",
			input:     "2024-01-15T10:30:00+02:00",
			wantYear:  2024,
			wantMonth: 1,
			wantDay:   15,
			wantHour:  8,
			wantMin:   30,
			wantSec:   0,
		},
		{
			name:      "RFC3339 with negative offset timezone",
			input:     "2024-01-15T10:30:00-05:00",
			wantYear:  2024,
			wantMonth: 1,
			wantDay:   15,
			wantHour:  15,
			wantMin:   30,
			wantSec:   0,
		},
		{
			name:      "RFC3339 with milliseconds",
			input:     "2024-01-15T10:30:00.123Z",
			wantYear:  2024,
			wantMonth: 1,
			wantDay:   15,
			wantHour:  10,
			wantMin:   30,
			wantSec:   0,
		},
		{
			name:      "RFC3339 midnight UTC",
			input:     "2024-01-15T00:00:00Z",
			wantYear:  2024,
			wantMonth: 1,
			wantDay:   15,
			wantHour:  0,
			wantMin:   0,
			wantSec:   0,
		},
		{
			name:      "RFC3339 end of day",
			input:     "2024-01-15T23:59:59Z",
			wantYear:  2024,
			wantMonth: 1,
			wantDay:   15,
			wantHour:  23,
			wantMin:   59,
			wantSec:   59,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseGoalPhaseDate(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.wantYear, result.Year())
			assert.Equal(t, tt.wantMonth, int(result.Month()))
			assert.Equal(t, tt.wantDay, result.Day())
			assert.Equal(t, tt.wantHour, result.Hour())
			assert.Equal(t, tt.wantMin, result.Minute())
			assert.Equal(t, tt.wantSec, result.Second())
			// Verify result is in UTC
			assert.Equal(t, time.UTC, result.Location())
		})
	}
}

func TestParseGoalPhaseDate_ValidDateOnly(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantYear  int
		wantMonth int
		wantDay   int
	}{
		{
			name:      "standard date format",
			input:     "2024-01-15",
			wantYear:  2024,
			wantMonth: 1,
			wantDay:   15,
		},
		{
			name:      "first day of year",
			input:     "2024-01-01",
			wantYear:  2024,
			wantMonth: 1,
			wantDay:   1,
		},
		{
			name:      "last day of year",
			input:     "2024-12-31",
			wantYear:  2024,
			wantMonth: 12,
			wantDay:   31,
		},
		{
			name:      "leap year date",
			input:     "2024-02-29",
			wantYear:  2024,
			wantMonth: 2,
			wantDay:   29,
		},
		{
			name:      "non-leap year Feb 28",
			input:     "2023-02-28",
			wantYear:  2023,
			wantMonth: 2,
			wantDay:   28,
		},
		{
			name:      "minimum valid date",
			input:     "0001-01-01",
			wantYear:  1,
			wantMonth: 1,
			wantDay:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseGoalPhaseDate(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.wantYear, result.Year())
			assert.Equal(t, tt.wantMonth, int(result.Month()))
			assert.Equal(t, tt.wantDay, result.Day())
			// Verify time is midnight UTC
			assert.Equal(t, 0, result.Hour())
			assert.Equal(t, 0, result.Minute())
			assert.Equal(t, 0, result.Second())
			// Verify result is in UTC
			assert.Equal(t, time.UTC, result.Location())
		})
	}
}

func TestParseGoalPhaseDate_InvalidFormats(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "wrong date format - slashes",
			input: "2024/01/15",
		},
		{
			name:  "wrong date format - day first",
			input: "15-01-2024",
		},
		{
			name:  "missing year",
			input: "01-15",
		},
		{
			name:  "invalid month",
			input: "2024-13-01",
		},
		{
			name:  "invalid day",
			input: "2024-01-32",
		},
		{
			name:  "invalid day for month",
			input: "2024-02-30",
		},
		{
			name:  "non-leap year Feb 29",
			input: "2023-02-29",
		},
		{
			name:  "garbage text",
			input: "not-a-date",
		},
		{
			name:  "partial date",
			input: "2024-01",
		},
		{
			name:  "time only",
			input: "10:30:00",
		},
		{
			name:  "RFC3339 without timezone",
			input: "2024-01-15T10:30:00",
		},
		{
			name:  "invalid RFC3339 format",
			input: "2024/01/15T10:30:00Z",
		},
		{
			name:  "whitespace only",
			input: "   ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseGoalPhaseDate(tt.input)
			require.Error(t, err)
			assert.True(t, result.IsZero(), "result should be zero time on error")
		})
	}
}

func TestParseGoalPhaseDate_TimezoneHandling(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		wantUTCOffset int // hours offset from UTC
	}{
		{
			name:          "UTC +00:00",
			input:         "2024-01-15T10:30:00Z",
			wantUTCOffset: 0,
		},
		{
			name:          "UTC +01:00",
			input:         "2024-01-15T10:30:00+01:00",
			wantUTCOffset: -1,
		},
		{
			name:          "UTC -08:00",
			input:         "2024-01-15T10:30:00-08:00",
			wantUTCOffset: 8,
		},
		{
			name:          "UTC +12:00 (far ahead)",
			input:         "2024-01-15T10:30:00+12:00",
			wantUTCOffset: -12,
		},
		{
			name:          "UTC -11:00 (far behind)",
			input:         "2024-01-15T10:30:00-11:00",
			wantUTCOffset: 11,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseGoalPhaseDate(tt.input)
			require.NoError(t, err)
			// Verify result is in UTC
			assert.Equal(t, time.UTC, result.Location())
			// Verify the UTC offset was correctly applied
			// Original time 10:30 with offset should result in 10:30 + offset hours
			expectedHour := (10 + tt.wantUTCOffset + 24) % 24
			assert.Equal(t, expectedHour, result.Hour())
		})
	}
}

func TestParseGoalPhaseDate_EdgeCases(t *testing.T) {
	t.Run("RFC3339 date-only format should work", func(t *testing.T) {
		// RFC3339 allows date-only format: YYYY-MM-DD
		result, err := parseGoalPhaseDate("2024-01-15")
		require.NoError(t, err)
		assert.Equal(t, 2024, result.Year())
		assert.Equal(t, time.January, result.Month())
		assert.Equal(t, 15, result.Day())
	})

	t.Run("date format and RFC3339 with same date should produce same UTC date", func(t *testing.T) {
		dateOnly := "2024-01-15"
		rfc3339 := "2024-01-15T00:00:00Z"

		result1, err1 := parseGoalPhaseDate(dateOnly)
		result2, err2 := parseGoalPhaseDate(rfc3339)

		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.True(t, result1.Equal(result2), "both formats should produce same time")
	})
}

func TestBuildStrengthProgress_MoreThanThreeExercises(t *testing.T) {
	loc, _ := time.LoadLocation("UTC")
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
	to := time.Date(2024, 1, 31, 23, 59, 59, 0, loc)
	periods := buildAnalyticsPeriods(from, to, "week", loc)

	sets := make([]repositories.ClientSetRow, 5)
	exercises := []string{"Squat", "Bench Press", "Deadlift", "Overhead Press", "Barbell Row"}
	for i, exName := range exercises {
		sets[i] = repositories.ClientSetRow{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse(fmt.Sprintf("00000000-0000-0000-0000-%012d", i+1)),
			ExerciseTemplateName: exName,
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(100000 * (i + 1)),
			Reps:                 intPtr(10),
		}
	}

	result := buildStrengthProgress(periods, sets, "week", loc, nil, "en")

	if len(result) != 5 {
		t.Errorf("Expected 5 exercises, got %d", len(result))
	}

	exerciseNames := make(map[string]bool)
	for _, series := range result {
		exerciseNames[series.ExerciseName] = true
	}
	for _, expected := range exercises {
		if !exerciseNames[expected] {
			t.Errorf("Expected exercise %s not found in results", expected)
		}
	}
}

func TestBuildStrengthProgress_SortsByCount(t *testing.T) {
	loc, _ := time.LoadLocation("UTC")
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, loc)
	to := time.Date(2024, 1, 31, 23, 59, 59, 0, loc)
	periods := buildAnalyticsPeriods(from, to, "week", loc)

	// Create exercises with different counts (number of sets)
	// Deadlift: 5 sets, Squat: 3 sets, Bench: 1 set
	sets := []repositories.ClientSetRow{
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000003"),
			ExerciseTemplateName: "Deadlift",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(200000),
			Reps:                 intPtr(5),
		},
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000003"),
			ExerciseTemplateName: "Deadlift",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(200000),
			Reps:                 intPtr(5),
		},
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000003"),
			ExerciseTemplateName: "Deadlift",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(200000),
			Reps:                 intPtr(5),
		},
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000003"),
			ExerciseTemplateName: "Deadlift",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(200000),
			Reps:                 intPtr(5),
		},
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000003"),
			ExerciseTemplateName: "Deadlift",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(200000),
			Reps:                 intPtr(5),
		},
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000001"),
			ExerciseTemplateName: "Squat",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(150000),
			Reps:                 intPtr(8),
		},
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000001"),
			ExerciseTemplateName: "Squat",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(150000),
			Reps:                 intPtr(8),
		},
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000001"),
			ExerciseTemplateName: "Squat",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(150000),
			Reps:                 intPtr(8),
		},
		{
			WorkoutCreatedAt:     from,
			ExerciseTemplateID:   uuid.MustParse("00000000-0000-0000-0000-000000000002"),
			ExerciseTemplateName: "Bench Press",
			Modality:             "weight_and_reps",
			LoadInGrams:          intPtr(100000),
			Reps:                 intPtr(10),
		},
	}

	result := buildStrengthProgress(periods, sets, "week", loc, nil, "en")

	// Should return all 3 exercises
	if len(result) != 3 {
		t.Errorf("Expected 3 exercises, got %d", len(result))
	}

	// Should be sorted by count (descending): Deadlift (5), Squat (3), Bench (1)
	expectedOrder := []string{"Deadlift", "Squat", "Bench Press"}
	for i, series := range result {
		if series.ExerciseName != expectedOrder[i] {
			t.Errorf("Position %d: expected %s, got %s", i, expectedOrder[i], series.ExerciseName)
		}
	}
}

func TestGetSelfHistorySummary_AllTime_UsesAggregateStats(t *testing.T) {
	clientID := uuid.New()

	repoStub := &analyticsRepoStub{
		historySummaryStats: repositories.ClientHistorySummaryStats{
			TotalWorkouts:        2,
			TotalExercises:       5,
			TotalDurationMinutes: 100,
			DurationSampleCount:  2,
			CompletedSets:        9,
			PlannedSets:          12,
		},
	}
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  repoStub,
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.GetSelfHistorySummary(context.Background(), &commands.GetSelfHistorySummaryCommand{
		Period:   "all_time",
		Timezone: "UTC",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "all_time", result.Period)
	assert.Nil(t, result.From, "all_time with no data start has no lower bound, so From must be omitted rather than the Go zero time")
	require.NotNil(t, result.To)
	assert.Equal(t, 2, result.TotalWorkouts)
	assert.Equal(t, 5, result.TotalExercises)
	assert.Equal(t, 50.0, result.AverageDurationMinutes) // 100/2
	assert.Equal(t, 75.0, result.CompletionPercentage)   // 9/12
	// all_time must pass an unbounded (zero) lower bound to the repository.
	assert.True(t, repoStub.historySummaryFrom.IsZero())
}

func TestGetSelfHistorySummary_NoPlannedSets_CompletionPercentageZero(t *testing.T) {
	clientID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			historySummaryStats: repositories.ClientHistorySummaryStats{
				TotalWorkouts:        1,
				TotalExercises:       1,
				TotalDurationMinutes: 30,
				DurationSampleCount:  1,
				CompletedSets:        3,
				PlannedSets:          0, // freeform, or a routine that currently prescribes zero sets
			},
		},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.GetSelfHistorySummary(context.Background(), &commands.GetSelfHistorySummaryCommand{
		Period:   "all_time",
		Timezone: "UTC",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.TotalWorkouts)
	assert.Equal(t, 0.0, result.CompletionPercentage)
}

func TestGetSelfHistorySummary_CompletedExceedsPlanned_ClampedTo100(t *testing.T) {
	clientID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			// Extra sets logged beyond what the routine prescribes (AMRAP,
			// added exercises) would otherwise push the ratio to 150%.
			historySummaryStats: repositories.ClientHistorySummaryStats{
				TotalWorkouts: 1,
				CompletedSets: 15,
				PlannedSets:   10,
			},
		},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: clientID, Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.GetSelfHistorySummary(context.Background(), &commands.GetSelfHistorySummaryCommand{
		Period:   "all_time",
		Timezone: "UTC",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 100.0, result.CompletionPercentage, "completion percentage must never exceed 100")
}

func TestGetSelfHistorySummary_InvalidTimezone_ReturnsValidationError(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.GetSelfHistorySummary(context.Background(), &commands.GetSelfHistorySummaryCommand{
		Timezone: "Not/AZone",
	})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
	assert.Equal(t, "invalid_analytics_timezone", appErr.Message)
}

func TestGetSelfHistorySummary_PeriodRanges(t *testing.T) {
	// Wednesday, so week/month boundaries are unambiguous.
	now := time.Date(2026, 3, 18, 15, 0, 0, 0, time.UTC)
	weekStart := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC) // Monday
	monthStart := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	customFrom := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	customTo := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		period   string
		from     *time.Time
		to       *time.Time
		wantFrom time.Time // zero means "unbounded / omitted"
		wantErr  bool
	}{
		{name: "week defaults to calendar week start", period: "week", to: &now, wantFrom: weekStart},
		{name: "month defaults to calendar month start", period: "month", to: &now, wantFrom: monthStart},
		{name: "custom uses explicit from/to", period: "custom", from: &customFrom, to: &customTo, wantFrom: customFrom},
		{name: "custom with no from is unbounded", period: "custom", to: &now, wantFrom: time.Time{}},
		{name: "unrecognized period falls back to all_time", period: "banana", to: &now, wantFrom: time.Time{}},
		{name: "custom from after to is rejected", period: "custom", from: &now, to: &customFrom, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoStub := &analyticsRepoStub{}
			svc := &AnalyticsService{
				dashboardCache: &noopDashboardCache{},
				analyticsRepo:  repoStub,
				current: &currentUserStub{
					user: &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount},
				},
				logger: &testLogger{},
			}

			result, err := svc.GetSelfHistorySummary(context.Background(), &commands.GetSelfHistorySummaryCommand{
				Period:   tt.period,
				Timezone: "UTC",
				From:     tt.from,
				To:       tt.to,
			})

			if tt.wantErr {
				var appErr *apperrors.AppError
				require.Error(t, err)
				require.ErrorAs(t, err, &appErr)
				assert.Equal(t, "invalid_analytics_date_range", appErr.Message)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.True(t, repoStub.historySummaryFrom.Equal(tt.wantFrom),
				"got from=%v, want %v", repoStub.historySummaryFrom, tt.wantFrom)
			if tt.wantFrom.IsZero() {
				assert.Nil(t, result.From)
			} else {
				require.NotNil(t, result.From)
				assert.True(t, result.From.Equal(tt.wantFrom))
			}
		})
	}
}

func TestGetClientHistorySummary_TrainerAuthorizedForContractClient(t *testing.T) {
	trainerID := uuid.New()
	clientID := uuid.New()

	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo: &analyticsRepoStub{
			historySummaryStats: repositories.ClientHistorySummaryStats{
				TotalWorkouts: 1,
				CompletedSets: 10,
				PlannedSets:   10,
			},
		},
		contractRepo: &trainingContractRepoStub{hasContract: true},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: trainerID, Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	result, err := svc.GetClientHistorySummary(context.Background(), &commands.GetClientHistorySummaryCommand{
		ClientID: clientID,
		Period:   "all_time",
		Timezone: "UTC",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, result.TotalWorkouts)
	assert.Equal(t, 100.0, result.CompletionPercentage)
}

func TestGetClientHistorySummary_TrainerWithoutContract_Forbidden(t *testing.T) {
	svc := &AnalyticsService{
		dashboardCache: &noopDashboardCache{},
		analyticsRepo:  &analyticsRepoStub{},
		contractRepo:   &trainingContractRepoStub{hasContract: false},
		current: &currentUserStub{
			user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount},
		},
		logger: &testLogger{},
	}

	_, err := svc.GetClientHistorySummary(context.Background(), &commands.GetClientHistorySummaryCommand{ClientID: uuid.New()})

	var appErr *apperrors.AppError
	require.Error(t, err)
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 403, appErr.HTTPStatus)
	assert.Equal(t, apperrors.ErrUnauthorizedContractAccess, appErr.Code)
}

func (n *analyticsNotificationSvcStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *analyticsNotificationSvcStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

func (r *trainingContractRepoStub) GetOpenRenewal(_ context.Context, _ uuid.UUID) (*entities.TrainingContract, error) {
	return nil, nil
}

func (r *trainingContractRepoStub) GetOpenRenewals(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.TrainingContract, error) {
	return nil, nil
}

func (r *trainingContractRepoStub) UpdateAll(_ context.Context, _ ...*entities.TrainingContract) error {
	return nil
}
