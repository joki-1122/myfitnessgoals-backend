package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

// --- Mocks & Stubs ---

type mockDashboardRepo struct {
	stats             *repositories.TrainerStats
	statsComparison   *repositories.StatsComparison
	recentActivity    []repositories.RecentActivityRow
	performanceData   *repositories.PerformanceData
	topClients        []repositories.TopClientRow
	workoutDates      []repositories.ClientWorkoutDate
	expiringContracts []repositories.ExpiringContractRow
	pendingContracts  []repositories.PendingContractRow
	inactiveClients   []repositories.InactiveClientRow
	unassignedClients []repositories.UnassignedClientRow
	milestones        []repositories.ClientMilestoneRow
	todayStats        *repositories.TodayStats
	clientOverviews   []repositories.ClientOverviewRow
	dailyWorkouts     []repositories.DailyWorkoutCount
	readinessAlerts   []repositories.ReadinessAlertRow
	churnData         *repositories.ChurnData
	err               error
}

func (m *mockDashboardRepo) GetTrainerStats(ctx context.Context, trainerID uuid.UUID) (*repositories.TrainerStats, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.stats, nil
}

func (m *mockDashboardRepo) GetStatsComparison(ctx context.Context, trainerID uuid.UUID, currentStart, currentEnd, prevStart, prevEnd time.Time) (*repositories.StatsComparison, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.statsComparison, nil
}

func (m *mockDashboardRepo) GetRecentActivity(ctx context.Context, trainerID uuid.UUID, limit int) ([]repositories.RecentActivityRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.recentActivity, nil
}

func (m *mockDashboardRepo) GetPerformanceData(ctx context.Context, trainerID uuid.UUID, periodStart, periodEnd, prevStart, prevEnd time.Time) (*repositories.PerformanceData, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.performanceData, nil
}

func (m *mockDashboardRepo) GetTopClients(ctx context.Context, trainerID uuid.UUID, monthStart time.Time, limit int) ([]repositories.TopClientRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.topClients, nil
}

func (m *mockDashboardRepo) GetClientWorkoutDates(ctx context.Context, clientIDs []uuid.UUID, since time.Time) ([]repositories.ClientWorkoutDate, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.workoutDates, nil
}

func (m *mockDashboardRepo) GetExpiringContracts(ctx context.Context, trainerID uuid.UUID, withinDays int) ([]repositories.ExpiringContractRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.expiringContracts, nil
}

func (m *mockDashboardRepo) GetPendingContracts(ctx context.Context, trainerID uuid.UUID, limit int) ([]repositories.PendingContractRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.pendingContracts, nil
}

func (m *mockDashboardRepo) GetInactiveClients(ctx context.Context, trainerID uuid.UUID, inactiveDays int) ([]repositories.InactiveClientRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.inactiveClients, nil
}

func (m *mockDashboardRepo) GetUnassignedClients(ctx context.Context, trainerID uuid.UUID) ([]repositories.UnassignedClientRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.unassignedClients, nil
}

func (m *mockDashboardRepo) GetClientMilestones(ctx context.Context, trainerID uuid.UUID, thresholds []int) ([]repositories.ClientMilestoneRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.milestones, nil
}

func (m *mockDashboardRepo) GetTodayStats(ctx context.Context, trainerID uuid.UUID, todayStart time.Time) (*repositories.TodayStats, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.todayStats, nil
}

func (m *mockDashboardRepo) GetClientOverviews(ctx context.Context, trainerID uuid.UUID, weekStart, monthStart time.Time) ([]repositories.ClientOverviewRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.clientOverviews, nil
}

func (m *mockDashboardRepo) GetWorkoutActivity(ctx context.Context, trainerID uuid.UUID, since time.Time) ([]repositories.DailyWorkoutCount, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.dailyWorkouts, nil
}

func (m *mockDashboardRepo) GetReadinessAlerts(ctx context.Context, trainerID uuid.UUID, since time.Time, maxScore int) ([]repositories.ReadinessAlertRow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.readinessAlerts, nil
}

func (m *mockDashboardRepo) GetChurnData(ctx context.Context, trainerID uuid.UUID, periodStart, periodEnd time.Time) (*repositories.ChurnData, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.churnData, nil
}

type mockDashboardCurrentUserService struct {
	trainer *entities.Trainer
	err     error
}

func (m *mockDashboardCurrentUserService) Get(ctx context.Context) (*shared.CurrentUser, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.trainer != nil {
		return &shared.CurrentUser{
			Id:            m.trainer.Id,
			Type:          entities.TrainerAccount,
			HasFreeAccess: false,
		}, nil
	}
	return nil, errors.New("no trainer")
}

func (m *mockDashboardCurrentUserService) GetCurrentTrainer(ctx context.Context) (*entities.Trainer, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.trainer, nil
}

func (m *mockDashboardCurrentUserService) GetCurrentClient(ctx context.Context) (*entities.Client, error) {
	return nil, nil
}

type mockDashboardCache struct {
	getData string
	getErr  error
	setErr  error
	setKey  string
	setVal  string
	setTTL  time.Duration
}

func (m *mockDashboardCache) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	m.setKey = key
	m.setTTL = expiration
	switch v := value.(type) {
	case string:
		m.setVal = v
	case []byte:
		m.setVal = string(v)
	}
	return m.setErr
}

func (m *mockDashboardCache) Get(ctx context.Context, key string) (string, error) {
	if m.getErr != nil {
		return "", m.getErr
	}
	return m.getData, nil
}

func (m *mockDashboardCache) Remove(ctx context.Context, key string) error {
	return nil
}

type dashboardTestLogger struct{}

func (l *dashboardTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *dashboardTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *dashboardTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *dashboardTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *dashboardTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *dashboardTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *dashboardTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *dashboardTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *dashboardTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Helper Functions ---

func dashboardMakeTrainer(id uuid.UUID, assets []entities.AccountAsset) *entities.Trainer {
	return &entities.Trainer{
		Id:        id,
		FirstName: "John",
		LastName:  "Doe",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Account: &entities.Account{
			Id:     uuid.New(),
			Assets: assets,
		},
	}
}

func dashboardMakeAccountAsset(assetType valueobjects.AccountAssetType, url string) entities.AccountAsset {
	return entities.AccountAsset{
		Id:        uuid.New(),
		Type:      assetType,
		Url:       url,
		CreatedAt: time.Now().UTC(),
	}
}

func dashboardTimePtr(t time.Time) *time.Time {
	return &t
}

func dashboardStrPtr(s string) *string {
	return &s
}

func newFullMockRepo() *mockDashboardRepo {
	return &mockDashboardRepo{
		stats: &repositories.TrainerStats{
			TotalClients:        10,
			ActiveRoutines:      5,
			ExercisesCreated:    20,
			PendingContracts:    2,
			TotalWorkoutsLogged: 100,
		},
		statsComparison: &repositories.StatsComparison{
			ClientsCurrent:   10,
			ClientsPrevious:  8,
			RoutinesCurrent:  5,
			RoutinesPrevious: 4,
			WorkoutsCurrent:  50,
			WorkoutsPrevious: 40,
		},
		churnData: &repositories.ChurnData{
			NewClients:     3,
			ChurnedClients: 1,
		},
		todayStats: &repositories.TodayStats{
			WorkoutsToday:      4,
			ClientsActiveToday: 3,
			ReadinessLogsToday: 2,
		},
		recentActivity: []repositories.RecentActivityRow{
			{
				ID:        uuid.New(),
				Type:      "routine_created",
				Title:     "Push Day",
				ActorName: "",
				CreatedAt: time.Now().UTC(),
			},
		},
		performanceData: &repositories.PerformanceData{
			TotalClientsWithContract:  10,
			ClientsWithWorkoutCurrent: 8,
			ActiveContractsCurrent:    9,
			ActiveContractsPrevious:   8,
			AssignedRoutines:          5,
			RoutinesWithWorkout:       4,
		},
		topClients: []repositories.TopClientRow{
			{
				ClientID:          uuid.New(),
				FirstName:         "Jane",
				LastName:          "Smith",
				WorkoutsThisMonth: 12,
				LastWorkoutAt:     dashboardTimePtr(time.Now().UTC()),
			},
		},
		clientOverviews: []repositories.ClientOverviewRow{
			{
				ClientID:          uuid.New(),
				FirstName:         "Jane",
				LastName:          "Smith",
				WorkoutsThisWeek:  3,
				WorkoutsThisMonth: 12,
				LastWorkoutAt:     dashboardTimePtr(time.Now().UTC()),
				HasRoutine:        true,
				GoalPhase:         dashboardStrPtr("bulking"),
			},
		},
		workoutDates: []repositories.ClientWorkoutDate{
			{
				ClientID:    uuid.New(),
				WorkoutDate: time.Now().UTC(),
			},
		},
		dailyWorkouts: []repositories.DailyWorkoutCount{
			{Date: time.Now().UTC().AddDate(0, 0, -1), WorkoutCount: 5},
			{Date: time.Now().UTC(), WorkoutCount: 3},
		},
		readinessAlerts: []repositories.ReadinessAlertRow{
			{
				ClientID:     uuid.New(),
				FirstName:    "Ana",
				LastName:     "K",
				RecordedAt:   time.Now().UTC(),
				SleepQuality: 1,
				Soreness:     3,
				StressLevel:  4,
				EnergyLevel:  2,
			},
		},
		expiringContracts: []repositories.ExpiringContractRow{
			{ContractID: uuid.New(), ClientID: uuid.New(), FirstName: "Alice", LastName: "Johnson", EndDate: time.Now().UTC().AddDate(0, 0, 3), DaysLeft: 3},
		},
		pendingContracts: []repositories.PendingContractRow{
			{ContractID: uuid.New(), ClientID: uuid.New(), FirstName: "Bob", LastName: "Brown", CreatedAt: time.Now().UTC()},
		},
		inactiveClients: []repositories.InactiveClientRow{
			{ClientID: uuid.New(), FirstName: "Charlie", LastName: "Davis", LastWorkoutAt: dashboardTimePtr(time.Now().UTC().AddDate(0, 0, -15)), InactiveDays: 15},
		},
		unassignedClients: []repositories.UnassignedClientRow{
			{ClientID: uuid.New(), FirstName: "Diana", LastName: "Evans"},
		},
		milestones: []repositories.ClientMilestoneRow{
			{ClientID: uuid.New(), FirstName: "Frank", LastName: "Garcia", TotalWorkouts: 100, Milestone: 100},
		},
	}
}

// --- Tests ---

func TestDashboardService_GetDashboard_Success(t *testing.T) {
	trainerID := uuid.New()
	profileImageURL := "https://example.com/profile.jpg"

	trainer := dashboardMakeTrainer(trainerID, []entities.AccountAsset{
		dashboardMakeAccountAsset(valueobjects.AccountAssetTypeProfileImage, profileImageURL),
	})

	repo := newFullMockRepo()
	currentUser := &mockDashboardCurrentUserService{trainer: trainer}
	mockCache := &mockDashboardCache{}
	logger := &dashboardTestLogger{}

	service := NewDashboardService(repo, currentUser, mockCache, logger)

	ctx := context.Background()
	ctx = contextutils.SetLanguage(ctx, "en")

	result, err := service.GetDashboard(ctx, "month")

	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify trainer section
	assert.Equal(t, "John", result.Trainer.FirstName)
	assert.Equal(t, "Doe", result.Trainer.LastName)
	require.NotNil(t, result.Trainer.ProfileImageURL)
	assert.Equal(t, profileImageURL, *result.Trainer.ProfileImageURL)

	// Verify today stats
	assert.Equal(t, int64(4), result.Today.WorkoutsToday)
	assert.Equal(t, int64(3), result.Today.ClientsActiveToday)
	assert.Equal(t, int64(2), result.Today.ReadinessLogsToday)

	// Verify stats
	assert.Equal(t, int64(10), result.Stats.TotalClients)
	assert.Equal(t, int64(5), result.Stats.ActiveRoutines)
	assert.Equal(t, int64(20), result.Stats.ExercisesCreated)
	assert.Equal(t, int64(2), result.Stats.PendingContracts)
	assert.Equal(t, int64(100), result.Stats.TotalWorkoutsLogged)

	// Verify stats comparison
	assert.Equal(t, int64(2), result.StatsComparison.ClientsChange)
	assert.Equal(t, "month", result.StatsComparison.Period)
	assert.Equal(t, int64(3), result.StatsComparison.NewClients)
	assert.Equal(t, int64(1), result.StatsComparison.ChurnedClients)
	assert.Equal(t, 5.0, result.StatsComparison.AvgWorkoutsPerClient)
	assert.Equal(t, 5.0, result.StatsComparison.AvgWorkoutsPerClientPrevious)

	// Verify clients overview
	assert.Len(t, result.Clients, 1)
	assert.Equal(t, "Jane", result.Clients[0].FirstName)
	assert.Equal(t, "active", result.Clients[0].Status)
	assert.Equal(t, int64(3), result.Clients[0].WorkoutsThisWeek)
	assert.True(t, result.Clients[0].HasRoutine)
	require.NotNil(t, result.Clients[0].GoalPhase)
	assert.Equal(t, "bulking", *result.Clients[0].GoalPhase)

	// Verify workout activity
	assert.Equal(t, int64(8), result.WorkoutActivity.TotalWorkouts)
	assert.Len(t, result.WorkoutActivity.DailyBreakdown, 2)

	// Verify readiness alerts
	assert.Len(t, result.ReadinessAlerts, 1)
	assert.Equal(t, "Ana K", result.ReadinessAlerts[0].ClientName)
	assert.Contains(t, result.ReadinessAlerts[0].LowFactors, "sleep_quality")
	assert.Contains(t, result.ReadinessAlerts[0].LowFactors, "energy_level")

	// Verify recent activity
	assert.Len(t, result.RecentActivity, 1)
	assert.Equal(t, "routine_created", result.RecentActivity[0].Type)

	// Verify performance metrics
	assert.Equal(t, "month", result.Performance.Period)
	assert.Greater(t, result.Performance.ClientEngagement.Value, 0)

	// Verify upcoming items are sorted by priority
	assert.Equal(t, 5, result.Upcoming.TotalCount)
	assert.Len(t, result.Upcoming.Items, 5)
	assert.Equal(t, "high", result.Upcoming.Items[0].Priority)

	// Verify cache was called
	assert.Equal(t, 5*time.Minute, mockCache.setTTL)
}

func TestDashboardService_GetDashboard_CacheHit(t *testing.T) {
	trainerID := uuid.New()
	trainer := dashboardMakeTrainer(trainerID, nil)

	cachedDTO := &dtos.DashboardDTO{
		Trainer: dtos.DashboardTrainerDTO{
			FirstName:   "Cached",
			LastName:    "User",
			MemberSince: time.Now().Format(time.RFC3339),
		},
		Stats: dtos.DashboardStatsDTO{
			TotalClients: 999,
		},
	}
	cachedJSON, _ := json.Marshal(cachedDTO)

	repo := &mockDashboardRepo{} // No data, shouldn't be called
	currentUser := &mockDashboardCurrentUserService{trainer: trainer}
	mockCache := &mockDashboardCache{getData: string(cachedJSON)}
	logger := &dashboardTestLogger{}

	service := NewDashboardService(repo, currentUser, mockCache, logger)

	ctx := context.Background()
	result, err := service.GetDashboard(ctx, "month")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Cached", result.Trainer.FirstName)
	assert.Equal(t, int64(999), result.Stats.TotalClients)
}

func TestDashboardService_GetDashboard_PeriodDefaultsToMonth(t *testing.T) {
	trainerID := uuid.New()
	trainer := dashboardMakeTrainer(trainerID, nil)

	repo := &mockDashboardRepo{
		stats:           &repositories.TrainerStats{},
		statsComparison: &repositories.StatsComparison{},
		performanceData: &repositories.PerformanceData{},
		todayStats:      &repositories.TodayStats{},
		churnData:       &repositories.ChurnData{},
	}
	currentUser := &mockDashboardCurrentUserService{trainer: trainer}
	mockCache := &mockDashboardCache{}
	logger := &dashboardTestLogger{}

	service := NewDashboardService(repo, currentUser, mockCache, logger)

	tests := []struct {
		name     string
		period   string
		expected string
	}{
		{"empty period defaults to month", "", "month"},
		{"invalid period defaults to month", "invalid", "month"},
		{"week is preserved", "week", "week"},
		{"month is preserved", "month", "month"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			result, err := service.GetDashboard(ctx, tt.period)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, result.StatsComparison.Period)
		})
	}
}

func TestDashboardService_GetDashboard_CurrentUserError(t *testing.T) {
	expectedErr := errors.New("authentication failed")

	repo := &mockDashboardRepo{}
	currentUser := &mockDashboardCurrentUserService{err: expectedErr}
	mockCache := &mockDashboardCache{}
	logger := &dashboardTestLogger{}

	service := NewDashboardService(repo, currentUser, mockCache, logger)

	ctx := context.Background()
	result, err := service.GetDashboard(ctx, "month")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, expectedErr, err)
}

func TestDashboardService_GetDashboard_RepositoryError(t *testing.T) {
	trainerID := uuid.New()
	trainer := dashboardMakeTrainer(trainerID, nil)

	expectedErr := errors.New("database connection failed")
	repo := &mockDashboardRepo{err: expectedErr}
	currentUser := &mockDashboardCurrentUserService{trainer: trainer}
	mockCache := &mockDashboardCache{}
	logger := &dashboardTestLogger{}

	service := NewDashboardService(repo, currentUser, mockCache, logger)

	ctx := context.Background()
	result, err := service.GetDashboard(ctx, "month")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to fetch dashboard data")
}

func TestDashboardService_GetDashboard_NilStats(t *testing.T) {
	trainerID := uuid.New()
	trainer := dashboardMakeTrainer(trainerID, nil)

	repo := &mockDashboardRepo{
		stats:           nil,
		statsComparison: nil,
		performanceData: nil,
		todayStats:      nil,
		churnData:       nil,
	}
	currentUser := &mockDashboardCurrentUserService{trainer: trainer}
	mockCache := &mockDashboardCache{}
	logger := &dashboardTestLogger{}

	service := NewDashboardService(repo, currentUser, mockCache, logger)

	ctx := context.Background()
	result, err := service.GetDashboard(ctx, "month")

	require.NoError(t, err)
	assert.Equal(t, int64(0), result.Stats.TotalClients)
	assert.Equal(t, int64(0), result.Today.WorkoutsToday)
	assert.Equal(t, "month", result.StatsComparison.Period)
	assert.Equal(t, "month", result.Performance.Period)
}

func TestDashboardService_GetDashboard_TrainerWithoutProfileImage(t *testing.T) {
	trainerID := uuid.New()
	trainer := dashboardMakeTrainer(trainerID, nil)

	repo := &mockDashboardRepo{
		stats:           &repositories.TrainerStats{},
		statsComparison: &repositories.StatsComparison{},
		performanceData: &repositories.PerformanceData{},
		todayStats:      &repositories.TodayStats{},
		churnData:       &repositories.ChurnData{},
	}
	currentUser := &mockDashboardCurrentUserService{trainer: trainer}
	mockCache := &mockDashboardCache{}
	logger := &dashboardTestLogger{}

	service := NewDashboardService(repo, currentUser, mockCache, logger)

	ctx := context.Background()
	result, err := service.GetDashboard(ctx, "month")

	require.NoError(t, err)
	assert.Nil(t, result.Trainer.ProfileImageURL)
}

func TestDashboardService_GetDashboard_WeekPeriod(t *testing.T) {
	trainerID := uuid.New()
	trainer := dashboardMakeTrainer(trainerID, nil)

	repo := &mockDashboardRepo{
		stats:           &repositories.TrainerStats{},
		statsComparison: &repositories.StatsComparison{},
		performanceData: &repositories.PerformanceData{},
		todayStats:      &repositories.TodayStats{},
		churnData:       &repositories.ChurnData{},
	}
	currentUser := &mockDashboardCurrentUserService{trainer: trainer}
	mockCache := &mockDashboardCache{}
	logger := &dashboardTestLogger{}

	service := NewDashboardService(repo, currentUser, mockCache, logger)

	ctx := context.Background()
	result, err := service.GetDashboard(ctx, "week")

	require.NoError(t, err)
	assert.Equal(t, "week", result.StatsComparison.Period)
	assert.Equal(t, "week", result.Performance.Period)
}

func TestDashboardService_buildTodayDTO_NilInput(t *testing.T) {
	service := &DashboardService{}
	result := service.buildTodayDTO(nil)

	assert.Equal(t, dtos.DashboardTodayDTO{}, result)
}

func TestDashboardService_buildTodayDTO_WithData(t *testing.T) {
	service := &DashboardService{}
	result := service.buildTodayDTO(&repositories.TodayStats{
		WorkoutsToday:      7,
		ClientsActiveToday: 4,
		ReadinessLogsToday: 2,
	})

	assert.Equal(t, int64(7), result.WorkoutsToday)
	assert.Equal(t, int64(4), result.ClientsActiveToday)
	assert.Equal(t, int64(2), result.ReadinessLogsToday)
}

func TestDashboardService_buildStatsDTO_NilInput(t *testing.T) {
	service := &DashboardService{}
	result := service.buildStatsDTO(nil)

	assert.Equal(t, dtos.DashboardStatsDTO{}, result)
}

func TestDashboardService_buildStatsComparisonDTO_PercentChange(t *testing.T) {
	tests := []struct {
		name            string
		previous        int64
		current         int64
		expectedChange  int64
		expectedPercent float64
	}{
		{
			name:            "positive growth",
			previous:        10,
			current:         15,
			expectedChange:  5,
			expectedPercent: 50.0,
		},
		{
			name:            "negative growth",
			previous:        20,
			current:         15,
			expectedChange:  -5,
			expectedPercent: -25.0,
		},
		{
			name:            "no change",
			previous:        10,
			current:         10,
			expectedChange:  0,
			expectedPercent: 0.0,
		},
		{
			name:            "zero previous with current",
			previous:        0,
			current:         10,
			expectedChange:  10,
			expectedPercent: 100.0,
		},
		{
			name:            "zero previous and current",
			previous:        0,
			current:         0,
			expectedChange:  0,
			expectedPercent: 0.0,
		},
	}

	service := &DashboardService{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp := &repositories.StatsComparison{
				ClientsPrevious: tt.previous,
				ClientsCurrent:  tt.current,
			}
			result := service.buildStatsComparisonDTO(comp, nil, "month")

			assert.Equal(t, tt.expectedChange, result.ClientsChange)
			assert.Equal(t, tt.expectedPercent, result.ClientsChangePercent)
		})
	}
}

func TestDashboardService_buildStatsComparisonDTO_AvgWorkoutsAndChurn(t *testing.T) {
	service := &DashboardService{}

	comp := &repositories.StatsComparison{
		ClientsCurrent:   10,
		ClientsPrevious:  5,
		WorkoutsCurrent:  30,
		WorkoutsPrevious: 25,
	}
	churn := &repositories.ChurnData{
		NewClients:     4,
		ChurnedClients: 2,
	}

	result := service.buildStatsComparisonDTO(comp, churn, "month")

	assert.Equal(t, 3.0, result.AvgWorkoutsPerClient)         // 30/10
	assert.Equal(t, 5.0, result.AvgWorkoutsPerClientPrevious) // 25/5
	assert.Equal(t, int64(4), result.NewClients)
	assert.Equal(t, int64(2), result.ChurnedClients)
}

func TestDashboardService_buildStatsComparisonDTO_NilChurn(t *testing.T) {
	service := &DashboardService{}

	comp := &repositories.StatsComparison{
		ClientsCurrent:  5,
		ClientsPrevious: 5,
	}

	result := service.buildStatsComparisonDTO(comp, nil, "month")

	assert.Equal(t, int64(0), result.NewClients)
	assert.Equal(t, int64(0), result.ChurnedClients)
}

func TestDashboardService_clientStatus(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		name     string
		row      repositories.ClientOverviewRow
		expected string
	}{
		{
			name: "active: recent workout + has routine",
			row: repositories.ClientOverviewRow{
				LastWorkoutAt: dashboardTimePtr(now.AddDate(0, 0, -2)),
				HasRoutine:    true,
			},
			expected: "active",
		},
		{
			name: "needs_attention: workout 8 days ago",
			row: repositories.ClientOverviewRow{
				LastWorkoutAt: dashboardTimePtr(now.AddDate(0, 0, -8)),
				HasRoutine:    true,
			},
			expected: "needs_attention",
		},
		{
			name: "needs_attention: recent workout but no routine",
			row: repositories.ClientOverviewRow{
				LastWorkoutAt: dashboardTimePtr(now.AddDate(0, 0, -2)),
				HasRoutine:    false,
			},
			expected: "needs_attention",
		},
		{
			name: "inactive: workout 15 days ago",
			row: repositories.ClientOverviewRow{
				LastWorkoutAt: dashboardTimePtr(now.AddDate(0, 0, -15)),
				HasRoutine:    true,
			},
			expected: "inactive",
		},
		{
			name: "needs_attention: never worked out but no routine",
			row: repositories.ClientOverviewRow{
				LastWorkoutAt: nil,
				HasRoutine:    false,
			},
			expected: "needs_attention",
		},
		{
			name: "inactive: never worked out but has routine",
			row: repositories.ClientOverviewRow{
				LastWorkoutAt: nil,
				HasRoutine:    true,
			},
			expected: "inactive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, clientStatus(&tt.row, now))
		})
	}
}

func TestDashboardService_buildWorkoutActivityDTO(t *testing.T) {
	service := &DashboardService{}

	daily := []repositories.DailyWorkoutCount{
		{Date: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), WorkoutCount: 5},
		{Date: time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC), WorkoutCount: 3},
	}
	stats := &repositories.TrainerStats{TotalClients: 2}

	result := service.buildWorkoutActivityDTO(daily, stats)

	assert.Equal(t, int64(8), result.TotalWorkouts)
	assert.Len(t, result.DailyBreakdown, 2)
	assert.Equal(t, "2026-03-01", result.DailyBreakdown[0].Date)
	assert.Equal(t, int64(5), result.DailyBreakdown[0].WorkoutCount)
	// 8 total / 4 weeks / 2 clients = 1.0
	assert.Equal(t, 1.0, result.AvgPerWeek)
}

func TestDashboardService_buildWorkoutActivityDTO_NoClients(t *testing.T) {
	service := &DashboardService{}

	result := service.buildWorkoutActivityDTO(nil, &repositories.TrainerStats{TotalClients: 0})

	assert.Equal(t, int64(0), result.TotalWorkouts)
	assert.Equal(t, 0.0, result.AvgPerWeek)
	assert.Empty(t, result.DailyBreakdown)
}

func TestDashboardService_buildReadinessAlertDTOs(t *testing.T) {
	service := &DashboardService{}

	rows := []repositories.ReadinessAlertRow{
		{
			ClientID:     uuid.New(),
			FirstName:    "Ana",
			LastName:     "K",
			RecordedAt:   time.Now().UTC(),
			SleepQuality: 1,
			Soreness:     4,
			StressLevel:  2,
			EnergyLevel:  5,
		},
	}

	result := service.buildReadinessAlertDTOs(rows)

	require.Len(t, result, 1)
	assert.Equal(t, "Ana K", result[0].ClientName)
	assert.Contains(t, result[0].LowFactors, "sleep_quality")
	assert.Contains(t, result[0].LowFactors, "stress_level")
	assert.NotContains(t, result[0].LowFactors, "soreness_level")
	assert.NotContains(t, result[0].LowFactors, "energy_level")
	assert.Equal(t, 3.0, result[0].AvgScore) // avg of sleep=1, soreness=4, stress=2, energy=5
}

func TestDashboardService_buildReadinessAlertDTOs_EmptyInput(t *testing.T) {
	service := &DashboardService{}

	result := service.buildReadinessAlertDTOs(nil)

	assert.Empty(t, result)
}

func TestDashboardService_buildClientOverviewDTOs(t *testing.T) {
	service := &DashboardService{}
	clientID := uuid.New()

	rows := []repositories.ClientOverviewRow{
		{
			ClientID:          clientID,
			FirstName:         "Jane",
			LastName:          "Smith",
			WorkoutsThisWeek:  3,
			WorkoutsThisMonth: 10,
			LastWorkoutAt:     dashboardTimePtr(time.Now().UTC()),
			HasRoutine:        true,
			GoalPhase:         dashboardStrPtr("cutting"),
			SessionsDue:       10,
			SessionsDone:      8,
			MissedSessions:    2,
		},
	}

	streaks := map[uuid.UUID]int{clientID: 5}
	result := service.buildClientOverviewDTOs(rows, streaks, time.Now().UTC())

	require.Len(t, result, 1)
	assert.Equal(t, clientID.String(), result[0].ID)
	assert.Equal(t, "active", result[0].Status)
	assert.Equal(t, 5, result[0].StreakDays)
	assert.Equal(t, "cutting", *result[0].GoalPhase)
	require.NotNil(t, result[0].AdherenceRate)
	assert.Equal(t, 80.0, *result[0].AdherenceRate)
	assert.Equal(t, int64(2), result[0].MissedSessions)
}

func TestDashboardService_adherenceRate(t *testing.T) {
	t.Run("nil when the client has no due sessions (no assigned program)", func(t *testing.T) {
		row := &repositories.ClientOverviewRow{SessionsDue: 0, SessionsDone: 0}
		assert.Nil(t, adherenceRate(row))
	})

	t.Run("computes a rounded percentage when sessions are due", func(t *testing.T) {
		row := &repositories.ClientOverviewRow{SessionsDue: 3, SessionsDone: 1}
		rate := adherenceRate(row)
		require.NotNil(t, rate)
		assert.InDelta(t, 33.3, *rate, 0.01)
	})

	t.Run("100% when every due session was completed", func(t *testing.T) {
		row := &repositories.ClientOverviewRow{SessionsDue: 5, SessionsDone: 5}
		rate := adherenceRate(row)
		require.NotNil(t, rate)
		assert.Equal(t, 100.0, *rate)
	})
}

func TestDashboardService_buildActivityDTOs_ActivityTypes(t *testing.T) {
	now := time.Now().UTC()
	service := &DashboardService{}

	tests := []struct {
		activityType string
	}{
		{"routine_created"},
		{"routine_assigned"},
		{"program_assigned"},
		{"client_joined"},
		{"client_left"},
		{"contract_received"},
		{"contract_accepted"},
		{"contract_rejected"},
		{"workout_completed"},
		{"exercise_created"},
	}

	for _, tt := range tests {
		t.Run(tt.activityType, func(t *testing.T) {
			rows := []repositories.RecentActivityRow{
				{
					ID:        uuid.New(),
					Type:      tt.activityType,
					Title:     "Test Activity",
					ActorName: "Test Actor",
					CreatedAt: now,
				},
			}
			result := service.buildActivityDTOs(rows, "en")

			require.Len(t, result, 1)
			assert.Equal(t, tt.activityType, result[0].Type)
			assert.NotEmpty(t, result[0].Title)
		})
	}
}

func TestDashboardService_buildActivityDTOs_EmptyActorName(t *testing.T) {
	service := &DashboardService{}
	rows := []repositories.RecentActivityRow{
		{
			ID:        uuid.New(),
			Type:      "routine_created",
			Title:     "My Routine",
			ActorName: "",
			CreatedAt: time.Now().UTC(),
		},
	}

	result := service.buildActivityDTOs(rows, "en")

	require.Len(t, result, 1)
	assert.NotEmpty(t, result[0].ActorName)
	assert.NotEqual(t, "", result[0].ActorName)
}

func TestDashboardService_buildPerformanceDTO_Metrics(t *testing.T) {
	service := &DashboardService{}

	data := &repositories.PerformanceData{
		TotalClientsWithContract:  10,
		ClientsWithWorkoutCurrent: 8,
		ActiveContractsCurrent:    9,
		ActiveContractsPrevious:   10,
		AssignedRoutines:          5,
		RoutinesWithWorkout:       4,
	}

	result := service.buildPerformanceDTO(data, "month", "en")

	assert.Equal(t, "month", result.Period)
	assert.Equal(t, 80, result.ClientEngagement.Value)
	assert.Equal(t, 90, result.RetentionRate.Value)
	assert.Equal(t, 80, result.RoutineCompletion.Value)
	assert.NotEmpty(t, result.ClientEngagement.Label)
	assert.NotEmpty(t, result.RetentionRate.Label)
	assert.NotEmpty(t, result.RoutineCompletion.Label)
}

func TestDashboardService_buildPerformanceDTO_RetentionCap(t *testing.T) {
	service := &DashboardService{}

	data := &repositories.PerformanceData{
		TotalClientsWithContract:  10,
		ClientsWithWorkoutCurrent: 8,
		ActiveContractsCurrent:    15,
		ActiveContractsPrevious:   10,
		AssignedRoutines:          5,
		RoutinesWithWorkout:       4,
	}

	result := service.buildPerformanceDTO(data, "month", "en")

	assert.LessOrEqual(t, result.RetentionRate.Value, 100)
}

func TestDashboardService_buildUpcomingSection_AllTypes(t *testing.T) {
	service := &DashboardService{}

	expiring := []repositories.ExpiringContractRow{
		{ContractID: uuid.New(), ClientID: uuid.New(), FirstName: "Alice", LastName: "A", EndDate: time.Now(), DaysLeft: 3},
	}
	pending := []repositories.PendingContractRow{
		{ContractID: uuid.New(), ClientID: uuid.New(), FirstName: "Bob", LastName: "B", CreatedAt: time.Now()},
	}
	inactive := []repositories.InactiveClientRow{
		{ClientID: uuid.New(), FirstName: "Charlie", LastName: "C", InactiveDays: 14},
	}
	unassigned := []repositories.UnassignedClientRow{
		{ClientID: uuid.New(), FirstName: "Diana", LastName: "D"},
	}
	milestones := []repositories.ClientMilestoneRow{
		{ClientID: uuid.New(), FirstName: "Eve", LastName: "E", TotalWorkouts: 100, Milestone: 100},
	}

	result := service.buildUpcomingSection(expiring, pending, inactive, unassigned, milestones, nil, "en")

	assert.Equal(t, 5, result.TotalCount)
	require.Len(t, result.Items, 5)

	types := make(map[string]bool)
	for _, item := range result.Items {
		types[item.Type] = true
	}

	assert.True(t, types["contract_expiring"])
	assert.True(t, types["pending_contract"])
	assert.True(t, types["inactive_client"])
	assert.True(t, types["unassigned_client"])
	assert.True(t, types["milestone"])

	// Verify priority sorting
	priorities := make(map[string]string)
	for _, item := range result.Items {
		priorities[item.Type] = item.Priority
	}

	assert.Equal(t, "high", priorities["contract_expiring"])
	assert.Equal(t, "high", priorities["pending_contract"])
	assert.Equal(t, "medium", priorities["inactive_client"])
	assert.Equal(t, "medium", priorities["unassigned_client"])
	assert.Equal(t, "low", priorities["milestone"])
}

func TestDashboardService_buildUpcomingSection_AtRiskAdherence(t *testing.T) {
	service := &DashboardService{}

	clientRows := []repositories.ClientOverviewRow{
		{ClientID: uuid.New(), FirstName: "Behind", LastName: "Client", MissedSessions: atRiskAdherenceThreshold},
		{ClientID: uuid.New(), FirstName: "WayBehind", LastName: "Client", MissedSessions: atRiskAdherenceThreshold + 5},
		{ClientID: uuid.New(), FirstName: "OnTrack", LastName: "Client", MissedSessions: atRiskAdherenceThreshold - 1},
		{ClientID: uuid.New(), FirstName: "NoProgram", LastName: "Client", MissedSessions: 0},
	}

	result := service.buildUpcomingSection(nil, nil, nil, nil, nil, clientRows, "en")

	require.Len(t, result.Items, 2, "only clients at/above the threshold produce an alert")
	for _, item := range result.Items {
		assert.Equal(t, "at_risk_adherence", item.Type)
		assert.Equal(t, "medium", item.Priority)
	}
}

func TestDashboardService_buildUpcomingSection_Limit(t *testing.T) {
	service := &DashboardService{}

	// Create more than 10 upcoming items
	expiring := make([]repositories.ExpiringContractRow, 6)
	for i := range expiring {
		expiring[i] = repositories.ExpiringContractRow{
			ContractID: uuid.New(), ClientID: uuid.New(),
			FirstName: "A", LastName: "B", EndDate: time.Now(), DaysLeft: i + 1,
		}
	}
	pending := make([]repositories.PendingContractRow, 6)
	for i := range pending {
		pending[i] = repositories.PendingContractRow{
			ContractID: uuid.New(), ClientID: uuid.New(),
			FirstName: "C", LastName: "D", CreatedAt: time.Now(),
		}
	}

	result := service.buildUpcomingSection(expiring, pending, nil, nil, nil, nil, "en")

	assert.Equal(t, 12, result.TotalCount)
	assert.LessOrEqual(t, len(result.Items), 10)
}

func TestDashboardService_buildUpcomingSection_PrioritySorting(t *testing.T) {
	service := &DashboardService{}

	expiring := []repositories.ExpiringContractRow{
		{ContractID: uuid.New(), ClientID: uuid.New(), FirstName: "A", LastName: "X", EndDate: time.Now(), DaysLeft: 1},
		{ContractID: uuid.New(), ClientID: uuid.New(), FirstName: "B", LastName: "Y", EndDate: time.Now(), DaysLeft: 2},
	}
	pending := []repositories.PendingContractRow{
		{ContractID: uuid.New(), ClientID: uuid.New(), FirstName: "C", LastName: "Z", CreatedAt: time.Now()},
	}
	inactive := []repositories.InactiveClientRow{
		{ClientID: uuid.New(), FirstName: "D", LastName: "W", InactiveDays: 10},
	}
	unassigned := []repositories.UnassignedClientRow{
		{ClientID: uuid.New(), FirstName: "E", LastName: "V"},
	}
	milestones := []repositories.ClientMilestoneRow{
		{ClientID: uuid.New(), FirstName: "F", LastName: "U", TotalWorkouts: 50, Milestone: 50},
	}

	result := service.buildUpcomingSection(expiring, pending, inactive, unassigned, milestones, nil, "en")

	require.Len(t, result.Items, 6)

	priorities := make([]string, len(result.Items))
	for i, item := range result.Items {
		priorities[i] = item.Priority
	}

	assert.Equal(t, "high", priorities[0])
	assert.Equal(t, "high", priorities[1])
	assert.Equal(t, "high", priorities[2])
	assert.Equal(t, "medium", priorities[3])
	assert.Equal(t, "medium", priorities[4])
	assert.Equal(t, "low", priorities[5])
}

func TestDashboardService_computeStreaks_ConsecutiveDays(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		name        string
		workoutDays []int
		expected    int
	}{
		{
			name:        "3 day streak",
			workoutDays: []int{0, 1, 2},
			expected:    3,
		},
		{
			name:        "streak starting yesterday",
			workoutDays: []int{1, 2, 3},
			expected:    3,
		},
		{
			name:        "broken streak",
			workoutDays: []int{0, 2},
			expected:    1,
		},
		{
			name:        "single workout today",
			workoutDays: []int{0},
			expected:    1,
		},
		{
			name:        "no workouts",
			workoutDays: []int{},
			expected:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clientID := uuid.New()
			dates := make([]repositories.ClientWorkoutDate, len(tt.workoutDays))
			for i, daysAgo := range tt.workoutDays {
				dates[i] = repositories.ClientWorkoutDate{
					ClientID:    clientID,
					WorkoutDate: now.AddDate(0, 0, -daysAgo),
				}
			}

			streaks := computeStreaks(dates, now)
			assert.Equal(t, tt.expected, streaks[clientID])
		})
	}
}

func TestDashboardService_computeStreaks_MultipleClients(t *testing.T) {
	now := time.Now().UTC()
	client1ID := uuid.New()
	client2ID := uuid.New()

	dates := []repositories.ClientWorkoutDate{
		{ClientID: client1ID, WorkoutDate: now},
		{ClientID: client1ID, WorkoutDate: now.AddDate(0, 0, -1)},
		{ClientID: client2ID, WorkoutDate: now.AddDate(0, 0, -5)},
		{ClientID: client2ID, WorkoutDate: now.AddDate(0, 0, -6)},
		{ClientID: client2ID, WorkoutDate: now.AddDate(0, 0, -7)},
	}

	streaks := computeStreaks(dates, now)

	assert.Equal(t, 2, streaks[client1ID], "Client 1 should have 2-day streak")
	assert.Equal(t, 0, streaks[client2ID], "Client 2 should have 0-day streak (not consecutive to today)")
}

// Verify interface compliance
var _ repositories.DashboardRepository = (*mockDashboardRepo)(nil)
var _ cache.Client = (*mockDashboardCache)(nil)
