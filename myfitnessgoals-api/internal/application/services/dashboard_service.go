package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

// Ensure compile-time interface compliance.
var _ interfaces.DashboardService = (*DashboardService)(nil)
var _ interfaces.DashboardCache = (*DashboardCacheImpl)(nil)

var milestoneThresholds = []int{10, 25, 50, 100, 200, 500}

// DashboardCacheImpl invalidates cached dashboard data for a trainer.
type DashboardCacheImpl struct {
	cache  cache.Client
	logger logging.UnifiedLogger
}

func NewDashboardCache(cacheClient cache.Client, logger logging.UnifiedLogger) *DashboardCacheImpl {
	return &DashboardCacheImpl{cache: cacheClient, logger: logger}
}

func (d *DashboardCacheImpl) InvalidateForTrainer(ctx context.Context, trainerID uuid.UUID) {
	tid := trainerID.String()
	for _, period := range []string{"week", "month"} {
		for _, lang := range []string{"en", "hr"} {
			key := fmt.Sprintf("dashboard:%s:%s:%s", tid, period, lang)
			if err := d.cache.Remove(ctx, key); err != nil {
				d.logger.ErrorContext(ctx, "Failed to invalidate dashboard cache",
					zap.String("trainer_id", tid),
					zap.Error(err))
			}
		}
	}
}

type DashboardService struct {
	repo    repositories.DashboardRepository
	current interfaces.CurrentUserService
	cache   cache.Client
	logger  logging.UnifiedLogger
}

func NewDashboardService(
	repo repositories.DashboardRepository,
	current interfaces.CurrentUserService,
	cacheClient cache.Client,
	logger logging.UnifiedLogger,
) *DashboardService {
	return &DashboardService{
		repo:    repo,
		current: current,
		cache:   cacheClient,
		logger:  logger,
	}
}

func (s *DashboardService) GetDashboard(ctx context.Context, performancePeriod string) (*dtos.DashboardDTO, error) {
	if performancePeriod != "week" && performancePeriod != "month" {
		performancePeriod = "month"
	}

	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		return nil, err
	}

	trainerID := trainer.Id
	lang := contextutils.GetLanguage(ctx)

	// Check cache
	cacheKey := fmt.Sprintf("dashboard:%s:%s:%s", trainerID.String(), performancePeriod, lang)
	if cached, _ := s.cache.Get(ctx, cacheKey); cached != "" {
		var dto dtos.DashboardDTO
		if err := json.Unmarshal([]byte(cached), &dto); err == nil {
			return &dto, nil
		}
	}
	now := time.Now().UTC()

	currentStart, currentEnd, prevStart, prevEnd := computePeriodBounds(now, performancePeriod)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-weekday+1, 0, 0, 0, 0, time.UTC)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	fourWeeksAgo := now.AddDate(0, 0, -28)
	fortyEightHoursAgo := now.Add(-48 * time.Hour)

	// Concurrent data fetching — 7 goroutine groups
	var (
		stats        *repositories.TrainerStats
		comparison   *repositories.StatsComparison
		churnData    *repositories.ChurnData
		todayStats   *repositories.TodayStats
		activity     []repositories.RecentActivityRow
		perfData     *repositories.PerformanceData
		workoutDates []repositories.ClientWorkoutDate
		clientRows   []repositories.ClientOverviewRow
		dailyCounts  []repositories.DailyWorkoutCount
		readiness    []repositories.ReadinessAlertRow
		expiring     []repositories.ExpiringContractRow
		pending      []repositories.PendingContractRow
		inactive     []repositories.InactiveClientRow
		unassigned   []repositories.UnassignedClientRow
		milestones   []repositories.ClientMilestoneRow
	)

	g, gCtx := errgroup.WithContext(ctx)

	// G1: Stats + Comparison + Churn
	g.Go(func() error {
		var err error
		stats, err = s.repo.GetTrainerStats(gCtx, trainerID)
		if err != nil {
			return fmt.Errorf("stats: %w", err)
		}
		comparison, err = s.repo.GetStatsComparison(gCtx, trainerID, currentStart, currentEnd, prevStart, prevEnd)
		if err != nil {
			return fmt.Errorf("stats comparison: %w", err)
		}
		churnData, err = s.repo.GetChurnData(gCtx, trainerID, currentStart, currentEnd)
		if err != nil {
			return fmt.Errorf("churn data: %w", err)
		}
		return nil
	})

	// G2: Today stats
	g.Go(func() error {
		var err error
		todayStats, err = s.repo.GetTodayStats(gCtx, trainerID, todayStart)
		if err != nil {
			return fmt.Errorf("today stats: %w", err)
		}
		return nil
	})

	// G3: Recent Activity
	g.Go(func() error {
		var err error
		activity, err = s.repo.GetRecentActivity(gCtx, trainerID, 10)
		if err != nil {
			return fmt.Errorf("recent activity: %w", err)
		}
		return nil
	})

	// G4: Performance
	g.Go(func() error {
		var err error
		perfData, err = s.repo.GetPerformanceData(gCtx, trainerID, currentStart, currentEnd, prevStart, prevEnd)
		if err != nil {
			return fmt.Errorf("performance: %w", err)
		}
		return nil
	})

	// G5: Client overview + workout dates for streaks
	g.Go(func() error {
		var err error
		clientRows, err = s.repo.GetClientOverviews(gCtx, trainerID, weekStart, monthStart)
		if err != nil {
			return fmt.Errorf("client overviews: %w", err)
		}
		if len(clientRows) > 0 {
			clientIDs := make([]uuid.UUID, len(clientRows))
			for i, c := range clientRows {
				clientIDs[i] = c.ClientID
			}
			thirtyDaysAgo := now.AddDate(0, 0, -30)
			workoutDates, err = s.repo.GetClientWorkoutDates(gCtx, clientIDs, thirtyDaysAgo)
			if err != nil {
				return fmt.Errorf("workout dates: %w", err)
			}
		}
		return nil
	})

	// G6: Workout activity heatmap + Readiness alerts
	g.Go(func() error {
		var err error
		dailyCounts, err = s.repo.GetWorkoutActivity(gCtx, trainerID, fourWeeksAgo)
		if err != nil {
			return fmt.Errorf("workout activity: %w", err)
		}
		readiness, err = s.repo.GetReadinessAlerts(gCtx, trainerID, fortyEightHoursAgo, 2)
		if err != nil {
			return fmt.Errorf("readiness alerts: %w", err)
		}
		return nil
	})

	// G7: Upcoming items
	g.Go(func() error {
		var err error
		expiring, err = s.repo.GetExpiringContracts(gCtx, trainerID, 7)
		if err != nil {
			return fmt.Errorf("expiring contracts: %w", err)
		}
		pending, err = s.repo.GetPendingContracts(gCtx, trainerID, 5)
		if err != nil {
			return fmt.Errorf("pending contracts: %w", err)
		}
		inactive, err = s.repo.GetInactiveClients(gCtx, trainerID, 14)
		if err != nil {
			return fmt.Errorf("inactive clients: %w", err)
		}
		unassigned, err = s.repo.GetUnassignedClients(gCtx, trainerID)
		if err != nil {
			return fmt.Errorf("unassigned clients: %w", err)
		}
		milestones, err = s.repo.GetClientMilestones(gCtx, trainerID, milestoneThresholds)
		if err != nil {
			return fmt.Errorf("milestones: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch dashboard data", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch dashboard data: %w", err)
	}

	// Build trainer DTO
	var profileImageURL *string
	if trainer.Account != nil {
		for _, asset := range trainer.Account.Assets {
			if asset.Type == valueobjects.AccountAssetTypeProfileImage {
				url := asset.Url
				profileImageURL = &url
				break
			}
		}
	}
	trainerDTO := dtos.DashboardTrainerDTO{
		FirstName:       trainer.FirstName,
		LastName:        trainer.LastName,
		ProfileImageURL: profileImageURL,
		MemberSince:     trainer.CreatedAt.Format(time.RFC3339),
	}

	streaks := computeStreaks(workoutDates, now)

	// Build DTO
	dto := &dtos.DashboardDTO{
		Trainer:         trainerDTO,
		Today:           s.buildTodayDTO(todayStats),
		Stats:           s.buildStatsDTO(stats),
		StatsComparison: s.buildStatsComparisonDTO(comparison, churnData, performancePeriod),
		Clients:         s.buildClientOverviewDTOs(clientRows, streaks, now),
		WorkoutActivity: s.buildWorkoutActivityDTO(dailyCounts, stats),
		ReadinessAlerts: s.buildReadinessAlertDTOs(readiness),
		RecentActivity:  s.buildActivityDTOs(activity, lang),
		Performance:     s.buildPerformanceDTO(perfData, performancePeriod, lang),
		Upcoming:        s.buildUpcomingSection(expiring, pending, inactive, unassigned, milestones, clientRows, lang),
	}

	// Cache result
	if jsonBytes, err := json.Marshal(dto); err == nil {
		if cacheErr := s.cache.Set(ctx, cacheKey, string(jsonBytes), 5*time.Minute); cacheErr != nil {
			s.logger.ErrorContext(ctx, "Failed to cache dashboard", zap.Error(cacheErr))
		}
	}

	return dto, nil
}

func (s *DashboardService) buildTodayDTO(stats *repositories.TodayStats) dtos.DashboardTodayDTO {
	if stats == nil {
		return dtos.DashboardTodayDTO{}
	}
	return dtos.DashboardTodayDTO{
		WorkoutsToday:      stats.WorkoutsToday,
		ClientsActiveToday: stats.ClientsActiveToday,
		ReadinessLogsToday: stats.ReadinessLogsToday,
	}
}

func (s *DashboardService) buildStatsDTO(stats *repositories.TrainerStats) dtos.DashboardStatsDTO {
	if stats == nil {
		return dtos.DashboardStatsDTO{}
	}
	return dtos.DashboardStatsDTO{
		TotalClients:        stats.TotalClients,
		ActiveRoutines:      stats.ActiveRoutines,
		ExercisesCreated:    stats.ExercisesCreated,
		PendingContracts:    stats.PendingContracts,
		TotalWorkoutsLogged: stats.TotalWorkoutsLogged,
	}
}

func (s *DashboardService) buildStatsComparisonDTO(comp *repositories.StatsComparison, churn *repositories.ChurnData, period string) dtos.DashboardStatsComparisonDTO {
	if comp == nil {
		return dtos.DashboardStatsComparisonDTO{Period: period}
	}

	var avgCurrent, avgPrevious float64
	if comp.ClientsCurrent > 0 {
		avgCurrent = float64(comp.WorkoutsCurrent) / float64(comp.ClientsCurrent)
		avgCurrent = math.Round(avgCurrent*10) / 10
	}
	if comp.ClientsPrevious > 0 {
		avgPrevious = float64(comp.WorkoutsPrevious) / float64(comp.ClientsPrevious)
		avgPrevious = math.Round(avgPrevious*10) / 10
	}

	var newClients, churnedClients int64
	if churn != nil {
		newClients = churn.NewClients
		churnedClients = churn.ChurnedClients
	}

	return dtos.DashboardStatsComparisonDTO{
		ClientsChange:                comp.ClientsCurrent - comp.ClientsPrevious,
		ClientsChangePercent:         percentChange(comp.ClientsPrevious, comp.ClientsCurrent),
		RoutinesChange:               comp.RoutinesCurrent - comp.RoutinesPrevious,
		RoutinesChangePercent:        percentChange(comp.RoutinesPrevious, comp.RoutinesCurrent),
		WorkoutsChange:               comp.WorkoutsCurrent - comp.WorkoutsPrevious,
		WorkoutsChangePercent:        percentChange(comp.WorkoutsPrevious, comp.WorkoutsCurrent),
		AvgWorkoutsPerClient:         avgCurrent,
		AvgWorkoutsPerClientPrevious: avgPrevious,
		NewClients:                   newClients,
		ChurnedClients:               churnedClients,
		Period:                       period,
	}
}

func (s *DashboardService) buildClientOverviewDTOs(rows []repositories.ClientOverviewRow, streaks map[uuid.UUID]int, now time.Time) []dtos.DashboardClientOverviewDTO {
	result := make([]dtos.DashboardClientOverviewDTO, 0, len(rows))
	for _, r := range rows {
		status := clientStatus(&r, now)
		result = append(result, dtos.DashboardClientOverviewDTO{
			ID:                r.ClientID.String(),
			FirstName:         r.FirstName,
			LastName:          r.LastName,
			ProfileImageURL:   r.ProfileImageURL,
			Status:            status,
			WorkoutsThisWeek:  r.WorkoutsThisWeek,
			WorkoutsThisMonth: r.WorkoutsThisMonth,
			StreakDays:        streaks[r.ClientID],
			LastWorkoutAt:     r.LastWorkoutAt,
			HasRoutine:        r.HasRoutine,
			GoalPhase:         r.GoalPhase,
			AdherenceRate:     adherenceRate(&r),
			MissedSessions:    r.MissedSessions,
		})
	}
	return result
}

// adherenceRate returns nil when the client has no assigned program (no
// scheduled sessions have come due yet) rather than a misleading 0%.
func adherenceRate(r *repositories.ClientOverviewRow) *float64 {
	if r.SessionsDue == 0 {
		return nil
	}
	rate := math.Round(float64(r.SessionsDone)/float64(r.SessionsDue)*1000) / 10
	return &rate
}

func clientStatus(r *repositories.ClientOverviewRow, now time.Time) string {
	sevenDaysAgo := now.AddDate(0, 0, -7)
	fourteenDaysAgo := now.AddDate(0, 0, -14)

	if r.LastWorkoutAt == nil {
		if !r.HasRoutine {
			return "needs_attention"
		}
		return "inactive"
	}

	if r.LastWorkoutAt.Before(fourteenDaysAgo) {
		return "inactive"
	}

	if r.LastWorkoutAt.Before(sevenDaysAgo) || !r.HasRoutine {
		return "needs_attention"
	}

	return "active"
}

func (s *DashboardService) buildWorkoutActivityDTO(daily []repositories.DailyWorkoutCount, stats *repositories.TrainerStats) dtos.DashboardWorkoutActivityDTO {
	breakdown := make([]dtos.DashboardDailyWorkoutDTO, 0, len(daily))
	var total int64
	for _, d := range daily {
		total += d.WorkoutCount
		breakdown = append(breakdown, dtos.DashboardDailyWorkoutDTO{
			Date:         d.Date.Format("2006-01-02"),
			WorkoutCount: d.WorkoutCount,
		})
	}

	var avgPerWeek float64
	if stats != nil && stats.TotalClients > 0 {
		// 4 weeks of data, per client
		avgPerWeek = float64(total) / 4.0 / float64(stats.TotalClients)
		avgPerWeek = math.Round(avgPerWeek*10) / 10
	}

	return dtos.DashboardWorkoutActivityDTO{
		TotalWorkouts:  total,
		AvgPerWeek:     avgPerWeek,
		DailyBreakdown: breakdown,
	}
}

func (s *DashboardService) buildReadinessAlertDTOs(rows []repositories.ReadinessAlertRow) []dtos.DashboardReadinessAlertDTO {
	result := make([]dtos.DashboardReadinessAlertDTO, 0, len(rows))
	for _, r := range rows {
		var lowFactors []string
		if r.SleepQuality <= 2 {
			lowFactors = append(lowFactors, "sleep_quality")
		}
		if r.Soreness <= 2 {
			lowFactors = append(lowFactors, "soreness_level")
		}
		if r.StressLevel <= 2 {
			lowFactors = append(lowFactors, "stress_level")
		}
		if r.EnergyLevel <= 2 {
			lowFactors = append(lowFactors, "energy_level")
		}

		avg := float64(r.SleepQuality+r.Soreness+r.StressLevel+r.EnergyLevel) / 4.0
		avg = math.Round(avg*100) / 100

		result = append(result, dtos.DashboardReadinessAlertDTO{
			ClientID:   r.ClientID.String(),
			ClientName: r.FirstName + " " + r.LastName,
			RecordedAt: r.RecordedAt,
			AvgScore:   avg,
			LowFactors: lowFactors,
		})
	}
	return result
}

func (s *DashboardService) buildActivityDTOs(rows []repositories.RecentActivityRow, lang string) []dtos.DashboardActivityDTO {
	result := make([]dtos.DashboardActivityDTO, 0, len(rows))
	youLabel := localization.Translate(lang, localization.KeyDashboardActorYou)

	for _, row := range rows {
		titleKey, descKey := activityTranslationKeys(row.Type)
		title := localization.Translate(lang, titleKey)

		actorName := row.ActorName
		if actorName == "" {
			actorName = youLabel
		}

		description := buildActivityDescription(lang, descKey, &row)

		result = append(result, dtos.DashboardActivityDTO{
			ID:          row.ID.String(),
			Type:        row.Type,
			Title:       title,
			Description: description,
			ActorName:   actorName,
			CreatedAt:   row.CreatedAt,
		})
	}
	return result
}

func (s *DashboardService) buildPerformanceDTO(data *repositories.PerformanceData, period, lang string) dtos.DashboardPerformanceDTO {
	if data == nil {
		return dtos.DashboardPerformanceDTO{Period: period}
	}

	engagement := safePercent(data.ClientsWithWorkoutCurrent, data.TotalClientsWithContract)
	retention := safePercent(data.ActiveContractsCurrent, data.ActiveContractsPrevious)
	if retention > 100 {
		retention = 100
	}
	completion := safePercent(data.RoutinesWithWorkout, data.AssignedRoutines)

	return dtos.DashboardPerformanceDTO{
		Period: period,
		ClientEngagement: dtos.DashboardPerformanceMetricDTO{
			Value:       engagement,
			Label:       localization.Translate(lang, localization.KeyDashboardClientEngagementLabel),
			Description: localization.Translate(lang, localization.KeyDashboardClientEngagementDesc),
		},
		RetentionRate: dtos.DashboardPerformanceMetricDTO{
			Value:       retention,
			Label:       localization.Translate(lang, localization.KeyDashboardRetentionRateLabel),
			Description: localization.Translate(lang, localization.KeyDashboardRetentionRateDesc),
		},
		RoutineCompletion: dtos.DashboardPerformanceMetricDTO{
			Value:       completion,
			Label:       localization.Translate(lang, localization.KeyDashboardRoutineCompletionLabel),
			Description: localization.Translate(lang, localization.KeyDashboardRoutineCompletionDesc),
		},
	}
}

// atRiskAdherenceThreshold is the number of currently-missed sessions that
// makes a client "meaningfully behind" on their program.
const atRiskAdherenceThreshold = 3

func (s *DashboardService) buildUpcomingSection(
	expiring []repositories.ExpiringContractRow,
	pending []repositories.PendingContractRow,
	inactive []repositories.InactiveClientRow,
	unassigned []repositories.UnassignedClientRow,
	milestones []repositories.ClientMilestoneRow,
	clientRows []repositories.ClientOverviewRow,
	lang string,
) dtos.DashboardUpcomingSectionDTO {
	items := make([]dtos.DashboardUpcomingDTO, 0, len(expiring)+len(pending)+len(inactive)+len(unassigned)+len(milestones))

	for _, e := range expiring {
		name := e.FirstName + " " + e.LastName
		items = append(items, dtos.DashboardUpcomingDTO{
			ID:          e.ContractID.String(),
			Type:        "contract_expiring",
			Title:       localization.Translate(lang, localization.KeyDashboardContractExpiring),
			Description: fmt.Sprintf(localization.Translate(lang, localization.KeyDashboardContractExpiringDesc), name, e.DaysLeft),
			DueDate:     &e.EndDate,
			Priority:    "high",
		})
	}

	for _, p := range pending {
		name := p.FirstName + " " + p.LastName
		items = append(items, dtos.DashboardUpcomingDTO{
			ID:          p.ContractID.String(),
			Type:        "pending_contract",
			Title:       localization.Translate(lang, localization.KeyDashboardPendingContract),
			Description: fmt.Sprintf(localization.Translate(lang, localization.KeyDashboardPendingContractDesc), name),
			Priority:    "high",
		})
	}

	for _, i := range inactive {
		name := i.FirstName + " " + i.LastName
		items = append(items, dtos.DashboardUpcomingDTO{
			ID:          i.ClientID.String(),
			Type:        "inactive_client",
			Title:       localization.Translate(lang, localization.KeyDashboardInactiveClient),
			Description: fmt.Sprintf(localization.Translate(lang, localization.KeyDashboardInactiveClientDesc), name, i.InactiveDays),
			Priority:    "medium",
		})
	}

	for _, u := range unassigned {
		name := u.FirstName + " " + u.LastName
		items = append(items, dtos.DashboardUpcomingDTO{
			ID:          u.ClientID.String(),
			Type:        "unassigned_client",
			Title:       localization.Translate(lang, localization.KeyDashboardUnassignedClient),
			Description: fmt.Sprintf(localization.Translate(lang, localization.KeyDashboardUnassignedClientDesc), name),
			Priority:    "medium",
		})
	}

	for _, m := range milestones {
		name := m.FirstName + " " + m.LastName
		items = append(items, dtos.DashboardUpcomingDTO{
			ID:          m.ClientID.String(),
			Type:        "milestone",
			Title:       localization.Translate(lang, localization.KeyDashboardMilestone),
			Description: fmt.Sprintf(localization.Translate(lang, localization.KeyDashboardMilestoneDesc), name, m.Milestone),
			Priority:    "low",
		})
	}

	for _, c := range clientRows {
		if c.MissedSessions < atRiskAdherenceThreshold {
			continue
		}
		name := c.FirstName + " " + c.LastName
		items = append(items, dtos.DashboardUpcomingDTO{
			ID:          c.ClientID.String(),
			Type:        "at_risk_adherence",
			Title:       localization.Translate(lang, localization.KeyDashboardAtRiskAdherence),
			Description: fmt.Sprintf(localization.Translate(lang, localization.KeyDashboardAtRiskAdherenceDesc), name, c.MissedSessions),
			Priority:    "medium",
		})
	}

	totalCount := len(items)

	// Sort by priority: high > medium > low
	priorityOrder := map[string]int{"high": 0, "medium": 1, "low": 2}
	sort.SliceStable(items, func(i, j int) bool {
		return priorityOrder[items[i].Priority] < priorityOrder[items[j].Priority]
	})

	if len(items) > 10 {
		items = items[:10]
	}

	return dtos.DashboardUpcomingSectionDTO{
		TotalCount: totalCount,
		Items:      items,
	}
}

// Helper functions

func computePeriodBounds(now time.Time, period string) (currentStart, currentEnd, prevStart, prevEnd time.Time) {
	if period == "week" {
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		currentStart = time.Date(now.Year(), now.Month(), now.Day()-weekday+1, 0, 0, 0, 0, time.UTC)
		currentEnd = currentStart.AddDate(0, 0, 7)
		prevStart = currentStart.AddDate(0, 0, -7)
		prevEnd = currentStart
	} else {
		currentStart = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		currentEnd = currentStart.AddDate(0, 1, 0)
		prevStart = currentStart.AddDate(0, -1, 0)
		prevEnd = currentStart
	}
	return
}

func percentChange(previous, current int64) float64 {
	if previous == 0 {
		if current > 0 {
			return 100.0
		}
		return 0.0
	}
	change := float64(current-previous) / float64(previous) * 100.0
	return math.Round(change*10) / 10
}

func safePercent(numerator, denominator int64) int {
	if denominator == 0 {
		return 0
	}
	return int(math.Round(float64(numerator) / float64(denominator) * 100))
}

func computeStreaks(dates []repositories.ClientWorkoutDate, now time.Time) map[uuid.UUID]int {
	// Group dates by client
	byClient := make(map[uuid.UUID][]time.Time)
	for _, d := range dates {
		byClient[d.ClientID] = append(byClient[d.ClientID], d.WorkoutDate)
	}

	streaks := make(map[uuid.UUID]int)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	for clientID, clientDates := range byClient {
		// Sort descending
		sort.Slice(clientDates, func(i, j int) bool {
			return clientDates[i].After(clientDates[j])
		})

		streak := 0
		expectedDate := today

		for _, d := range clientDates {
			dateOnly := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
			if dateOnly.Equal(expectedDate) {
				streak++
				expectedDate = expectedDate.AddDate(0, 0, -1)
			} else if dateOnly.Before(expectedDate) {
				// If streak hasn't started yet, allow yesterday as first day
				if streak == 0 {
					yesterday := today.AddDate(0, 0, -1)
					if dateOnly.Equal(yesterday) {
						streak++
						expectedDate = yesterday.AddDate(0, 0, -1)
						continue
					}
				}
				break
			}
		}
		streaks[clientID] = streak
	}

	return streaks
}

func activityTranslationKeys(activityType string) (titleKey, descKey string) {
	switch activityType {
	case "routine_created":
		return localization.KeyDashboardRoutineCreated, localization.KeyDashboardRoutineCreatedDesc
	case "routine_assigned":
		return localization.KeyDashboardRoutineAssigned, localization.KeyDashboardRoutineAssignedDesc
	case "program_assigned":
		return localization.KeyDashboardProgramAssigned, localization.KeyDashboardProgramAssignedDesc
	case "client_joined":
		return localization.KeyDashboardClientJoined, localization.KeyDashboardClientJoinedDesc
	case "client_left":
		return localization.KeyDashboardClientLeft, localization.KeyDashboardClientLeftDesc
	case "contract_received":
		return localization.KeyDashboardContractReceived, localization.KeyDashboardContractReceivedDesc
	case "contract_accepted":
		return localization.KeyDashboardContractAccepted, localization.KeyDashboardContractAcceptedDesc
	case "contract_rejected":
		return localization.KeyDashboardContractRejected, localization.KeyDashboardContractRejectedDesc
	case "workout_completed":
		return localization.KeyDashboardWorkoutCompleted, localization.KeyDashboardWorkoutCompletedDesc
	case "exercise_created":
		return localization.KeyDashboardExerciseCreated, localization.KeyDashboardExerciseCreatedDesc
	default:
		return activityType, activityType
	}
}

func buildActivityDescription(lang, descKey string, row *repositories.RecentActivityRow) string {
	template := localization.Translate(lang, descKey)

	switch row.Type {
	case "routine_created", "exercise_created":
		return fmt.Sprintf(template, row.Title)
	case "routine_assigned", "program_assigned":
		return fmt.Sprintf(template, row.Title, row.ActorName)
	case "workout_completed":
		return fmt.Sprintf(template, row.ActorName, row.Title)
	case "client_joined", "client_left", "contract_received", "contract_accepted", "contract_rejected":
		return fmt.Sprintf(template, row.ActorName)
	default:
		return row.Title
	}
}
