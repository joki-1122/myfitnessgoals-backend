package services

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type AnalyticsService struct {
	analyticsRepo   repositories.AnalyticsRepository
	contractRepo    repositories.TrainingContractRepository
	clients         repositories.ClientRepository
	notificationSvc interfaces.NotificationService
	dashboardCache  interfaces.DashboardCache
	current         interfaces.CurrentUserService
	logger          logging.UnifiedLogger
}

func NewAnalyticsService(
	analyticsRepo repositories.AnalyticsRepository,
	contractRepo repositories.TrainingContractRepository,
	clients repositories.ClientRepository,
	notificationSvc interfaces.NotificationService,
	dashboardCache interfaces.DashboardCache,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) interfaces.AnalyticsService {
	return &AnalyticsService{
		analyticsRepo:   analyticsRepo,
		contractRepo:    contractRepo,
		clients:         clients,
		notificationSvc: notificationSvc,
		dashboardCache:  dashboardCache,
		current:         current,
		logger:          logger,
	}
}

func (s *AnalyticsService) syncMeasurementToProfile(ctx context.Context, trainerID, clientID uuid.UUID, weightInGrams *int) {
	if weightInGrams == nil {
		return
	}

	client, err := s.clients.GetClientById(ctx, clientID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch client for profile sync",
			zap.String("client_id", clientID.String()),
			zap.Error(err))
		return
	}

	if err := client.UpdateWeight(*weightInGrams); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update client weight for profile sync",
			zap.String("client_id", clientID.String()),
			zap.Error(err))
		return
	}

	if err := s.clients.Update(ctx, client); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save client profile after weight sync",
			zap.String("client_id", clientID.String()),
			zap.Error(err))
		return
	}

	s.logger.InfoContext(ctx, "Synced measurement weight to client profile",
		zap.String("client_id", clientID.String()))

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{trainerID, clientID}, SyncClients)
}

func (s *AnalyticsService) GetClientTrends(ctx context.Context, cmd *commands.GetClientTrendsCommand) (*dtos.ClientTrendAnalyticsDTO, error) {
	trainerID, err := s.authorizeTrainerForClient(ctx, cmd.ClientID)
	if err != nil {
		return nil, err
	}

	res, err := s.buildTrendsInternal(ctx, cmd.ClientID, &trainerID, cmd.Granularity, cmd.Timezone, cmd.From, cmd.To, cmd.ExerciseTemplateIDs, cmd.Language)
	if err != nil {
		return nil, err
	}

	return &dtos.ClientTrendAnalyticsDTO{
		ClientID:                cmd.ClientID.String(),
		Granularity:             res.granularity,
		Timezone:                res.timezone,
		From:                    &res.effectiveFrom,
		To:                      &res.effectiveTo,
		Consistency:             res.consistency,
		Workload:                res.workload,
		StrengthProgress:        res.strengthProgress,
		ModalitySplit:           res.modalitySplit,
		Intensity:               res.intensity,
		Variation:               res.variation,
		RoutineExecution:        res.routineExecution,
		MuscleGroupDistribution: res.muscleGroupDistribution,
		MovementSplit:           res.movementSplit,
		ModalityDistribution:    res.modalityDistribution,
		TopExercises:            res.topExercises,
		UncategorizedCount:      res.uncategorizedCount,
		Signals:                 res.signals,
	}, nil
}

func (s *AnalyticsService) GetSelfTrends(ctx context.Context, cmd *commands.GetSelfTrendsCommand) (*dtos.SelfTrendAnalyticsDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	res, err := s.buildTrendsInternal(ctx, user.Id, nil, cmd.Granularity, cmd.Timezone, cmd.From, cmd.To, cmd.ExerciseTemplateIDs, cmd.Language)
	if err != nil {
		return nil, err
	}

	return &dtos.SelfTrendAnalyticsDTO{
		AccountID:               user.Id.String(),
		AccountType:             user.Type,
		Granularity:             res.granularity,
		Timezone:                res.timezone,
		From:                    &res.effectiveFrom,
		To:                      &res.effectiveTo,
		Consistency:             res.consistency,
		Workload:                res.workload,
		StrengthProgress:        res.strengthProgress,
		ModalitySplit:           res.modalitySplit,
		Intensity:               res.intensity,
		Variation:               res.variation,
		RoutineExecution:        res.routineExecution,
		MuscleGroupDistribution: res.muscleGroupDistribution,
		MovementSplit:           res.movementSplit,
		ModalityDistribution:    res.modalityDistribution,
		TopExercises:            res.topExercises,
		UncategorizedCount:      res.uncategorizedCount,
		Signals:                 res.signals,
	}, nil
}

func (s *AnalyticsService) GetSelfHistorySummary(ctx context.Context, cmd *commands.GetSelfHistorySummaryCommand) (*dtos.TrainingHistorySummaryDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	return s.buildHistorySummary(ctx, user.Id, cmd.Period, cmd.Timezone, cmd.From, cmd.To)
}

func (s *AnalyticsService) GetClientHistorySummary(ctx context.Context, cmd *commands.GetClientHistorySummaryCommand) (*dtos.TrainingHistorySummaryDTO, error) {
	// authorizeTrainerForClient is the only authorization gate here (active
	// contract check). Unlike GetClientTrends, the summary does NOT also
	// scope by routine ownership -- doing so would silently drop freeform
	// workouts and workouts under routines authored by a different trainer,
	// making the trainer's numbers diverge from what the client sees for the
	// same period.
	if _, err := s.authorizeTrainerForClient(ctx, cmd.ClientID); err != nil {
		return nil, err
	}

	return s.buildHistorySummary(ctx, cmd.ClientID, cmd.Period, cmd.Timezone, cmd.From, cmd.To)
}

func (s *AnalyticsService) buildHistorySummary(
	ctx context.Context,
	userID uuid.UUID,
	periodParam string,
	tzParam string,
	fromParam *time.Time,
	toParam *time.Time,
) (*dtos.TrainingHistorySummaryDTO, error) {
	loc, err := time.LoadLocation(defaultTimezone(tzParam))
	if err != nil {
		return nil, apperrors.NewValidationError(
			apperrors.ErrInvalidRequestFormat,
			"invalid_analytics_timezone",
			map[string]interface{}{"timezone": tzParam},
		)
	}

	period := normalizeHistorySummaryPeriod(periodParam)
	from, to, err := historySummaryRange(period, loc, fromParam, toParam)
	if err != nil {
		return nil, err
	}

	stats, err := s.analyticsRepo.GetClientHistorySummaryStats(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}

	averageDuration := 0.0
	if stats.DurationSampleCount > 0 {
		averageDuration = round2(stats.TotalDurationMinutes / float64(stats.DurationSampleCount))
	}

	// The repository already excludes freeform workouts and workouts whose
	// source routine currently prescribes zero sets from both sides of this
	// ratio (see ClientHistorySummaryStats). Extra sets logged beyond what a
	// routine prescribes (AMRAP, added exercises) can still push completed
	// above planned, so the displayed percentage is capped at 100.
	completionPercentage := 0.0
	if stats.PlannedSets > 0 {
		completionPercentage = round2(float64(stats.CompletedSets) / float64(stats.PlannedSets) * 100)
		if completionPercentage > 100 {
			completionPercentage = 100
		}
	}

	return &dtos.TrainingHistorySummaryDTO{
		Period:                 period,
		From:                   optionalTime(from),
		To:                     optionalTime(to),
		Timezone:               loc.String(),
		TotalWorkouts:          stats.TotalWorkouts,
		AverageDurationMinutes: averageDuration,
		TotalExercises:         stats.TotalExercises,
		CompletionPercentage:   completionPercentage,
	}, nil
}

func optionalTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func normalizeHistorySummaryPeriod(raw string) string {
	n := strings.ToLower(strings.TrimSpace(raw))
	switch n {
	case "week", "month", "custom":
		return n
	default:
		return "all_time"
	}
}

func historySummaryRange(period string, loc *time.Location, fromParam, toParam *time.Time) (start, end time.Time, err error) {
	to := time.Now().UTC()
	if toParam != nil {
		to = toParam.UTC()
	}

	switch period {
	case "week":
		return periodStart(to, "week", loc).UTC(), to, nil
	case "month":
		return periodStart(to, "month", loc).UTC(), to, nil
	case "custom":
		from := time.Time{}
		if fromParam != nil {
			from = fromParam.UTC()
		}
		if !from.IsZero() && from.After(to) {
			return time.Time{}, time.Time{}, apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_date_range",
				map[string]interface{}{"from": from, "to": to},
			)
		}
		return from, to, nil
	default: // all_time
		return time.Time{}, to, nil
	}
}

type internalTrendResult struct {
	effectiveFrom, effectiveTo time.Time
	granularity, timezone      string
	consistency                []dtos.ConsistencyPointDTO
	workload                   []dtos.WorkloadPointDTO
	strengthProgress           []dtos.StrengthProgressSeriesDTO
	modalitySplit              []dtos.ModalitySplitPointDTO
	intensity                  []dtos.IntensityPointDTO
	variation                  []dtos.VariationPointDTO
	routineExecution           []dtos.RoutineExecutionPointDTO
	muscleGroupDistribution    []dtos.MuscleGroupDistributionDTO
	movementSplit              []dtos.MovementSplitDTO
	modalityDistribution       []dtos.ModalityDistributionDTO
	topExercises               []dtos.TopExerciseDTO
	uncategorizedCount         int
	signals                    []dtos.AnalyticsSignalDTO
}

func (s *AnalyticsService) buildTrendsInternal(
	ctx context.Context,
	userID uuid.UUID,
	trainerID *uuid.UUID,
	granParam string,
	tzParam string,
	fromParam *time.Time,
	toParam *time.Time,
	exerciseIDs []uuid.UUID,
	lang string,
) (*internalTrendResult, error) {
	granularity := normalizeAnalyticsGranularity(granParam)
	loc, err := time.LoadLocation(defaultTimezone(tzParam))
	if err != nil {
		return nil, apperrors.NewValidationError(
			apperrors.ErrInvalidRequestFormat,
			"invalid_analytics_timezone",
			map[string]interface{}{"timezone": tzParam},
		)
	}

	from, to, err := normalizeAnalyticsRange(fromParam, toParam)
	if err != nil {
		return nil, err
	}

	workouts, err := s.analyticsRepo.GetClientWorkouts(ctx, userID, trainerID, from, to)
	if err != nil {
		return nil, err
	}

	exerciseRows, err := s.analyticsRepo.GetClientExerciseRows(ctx, userID, trainerID, from, to, exerciseIDs)
	if err != nil {
		return nil, err
	}

	setRows, err := s.analyticsRepo.GetClientSetRows(ctx, userID, trainerID, from, to, exerciseIDs)
	if err != nil {
		return nil, err
	}

	effectiveFrom, effectiveTo := computeEffectiveRange(workouts, setRows, from, to)
	periods := buildAnalyticsPeriods(effectiveFrom, effectiveTo, granularity, loc)

	consistency := buildConsistency(periods, workouts, granularity, loc)
	workload, variation := buildWorkloadAndVariation(periods, workouts, setRows, granularity, loc)
	strengthProgress := buildStrengthProgress(periods, setRows, granularity, loc, exerciseIDs, lang)
	modalitySplit := buildModalitySplit(periods, setRows, granularity, loc)
	intensity := buildIntensity(periods, setRows, granularity, loc)
	routineExecution := buildRoutineExecution(periods, workouts, granularity, loc)
	muscleGroupDistribution, movementSplit, modalityDistribution, topExercises, uncategorizedCount := buildExerciseAnalytics(exerciseRows, lang)

	return &internalTrendResult{
		effectiveFrom:           effectiveFrom,
		effectiveTo:             effectiveTo,
		granularity:             granularity,
		timezone:                loc.String(),
		consistency:             consistency,
		workload:                workload,
		strengthProgress:        strengthProgress,
		modalitySplit:           modalitySplit,
		intensity:               intensity,
		variation:               variation,
		routineExecution:        routineExecution,
		muscleGroupDistribution: muscleGroupDistribution,
		movementSplit:           movementSplit,
		modalityDistribution:    modalityDistribution,
		topExercises:            topExercises,
		uncategorizedCount:      uncategorizedCount,
		signals:                 buildSignals(granularity, consistency, workload, strengthProgress, intensity, lang),
	}, nil
}

func normalizeAnalyticsGranularity(raw string) string {
	n := strings.ToLower(strings.TrimSpace(raw))
	switch n {
	case "day", "week", "month":
		return n
	default:
		return "week"
	}
}

func defaultTimezone(tz string) string {
	if strings.TrimSpace(tz) == "" {
		return "UTC"
	}
	return tz
}

func normalizeAnalyticsRange(from, to *time.Time) (start, end time.Time, err error) {
	end = time.Now().UTC()
	if to != nil {
		end = to.UTC()
	}

	start = time.Time{}
	if from != nil {
		start = from.UTC()
	}

	if !start.IsZero() && start.After(end) {
		return time.Time{}, time.Time{}, apperrors.NewValidationError(
			apperrors.ErrInvalidRequestFormat,
			"invalid_analytics_date_range",
			map[string]interface{}{"from": start, "to": end},
		)
	}

	return start, end, nil
}

func computeEffectiveRange(workouts []repositories.ClientWorkoutRow, sets []repositories.ClientSetRow, from, to time.Time) (effectiveStart, effectiveEnd time.Time) {
	effectiveEnd = to
	if effectiveEnd.IsZero() {
		effectiveEnd = time.Now().UTC()
	}

	if !from.IsZero() {
		return from, effectiveEnd
	}

	var minTime *time.Time

	for i := range workouts {
		t := workouts[i].WorkoutCreatedAt
		if minTime == nil || t.Before(*minTime) {
			tCopy := t
			minTime = &tCopy
		}
	}
	for i := range sets {
		t := sets[i].WorkoutCreatedAt
		if minTime == nil || t.Before(*minTime) {
			tCopy := t
			minTime = &tCopy
		}
	}

	if minTime == nil {
		start := effectiveEnd.AddDate(0, -3, 0)
		return start, effectiveEnd
	}

	return minTime.UTC(), effectiveEnd
}

func buildAnalyticsPeriods(from, to time.Time, granularity string, loc *time.Location) []time.Time {
	if to.Before(from) {
		return []time.Time{}
	}

	start := periodStart(from, granularity, loc)
	end := periodStart(to, granularity, loc)

	periods := make([]time.Time, 0)
	for p := start; !p.After(end); p = nextPeriod(p, granularity, loc) {
		periods = append(periods, p.UTC())
	}

	if len(periods) == 0 {
		periods = append(periods, start.UTC())
	}

	return periods
}

func periodStart(ts time.Time, granularity string, loc *time.Location) time.Time {
	local := ts.In(loc)

	switch granularity {
	case "day":
		return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	case "month":
		return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, loc)
	default: // week (Mon-Sun)
		wd := int(local.Weekday())
		if wd == 0 {
			wd = 7
		}
		return time.Date(local.Year(), local.Month(), local.Day()-wd+1, 0, 0, 0, 0, loc)
	}
}

func nextPeriod(period time.Time, granularity string, loc *time.Location) time.Time {
	p := period.In(loc)
	switch granularity {
	case "day":
		return p.AddDate(0, 0, 1)
	case "month":
		return p.AddDate(0, 1, 0)
	default:
		return p.AddDate(0, 0, 7)
	}
}

func workoutTimeForAggregation(w *repositories.ClientWorkoutRow) time.Time {
	if !w.WorkoutStartAt.IsZero() {
		return w.WorkoutStartAt
	}
	return w.WorkoutCreatedAt
}

func setTimeForAggregation(s *repositories.ClientSetRow) time.Time {
	if !s.WorkoutStartAt.IsZero() {
		return s.WorkoutStartAt
	}
	return s.WorkoutCreatedAt
}

func buildConsistency(periods []time.Time, workouts []repositories.ClientWorkoutRow, granularity string, loc *time.Location) []dtos.ConsistencyPointDTO {
	type agg struct {
		workouts int
		days     map[time.Time]struct{}
	}

	byPeriod := make(map[time.Time]*agg)
	for i := range workouts {
		// Empty sessions (no active exercises) must not inflate workout or
		// active-day counts -- consistency reflects only sessions where the
		// client actually trained. See issue #293.
		if !workouts[i].HasActiveExercise {
			continue
		}
		ts := workoutTimeForAggregation(&workouts[i])
		p := periodStart(ts, granularity, loc).UTC()
		a, ok := byPeriod[p]
		if !ok {
			a = &agg{days: map[time.Time]struct{}{}}
			byPeriod[p] = a
		}
		a.workouts++
		dayKey := periodStart(ts, "day", loc).UTC()
		a.days[dayKey] = struct{}{}
	}

	result := make([]dtos.ConsistencyPointDTO, 0, len(periods))
	for _, p := range periods {
		a, ok := byPeriod[p]
		if !ok {
			result = append(result, dtos.ConsistencyPointDTO{PeriodStart: p, Workouts: 0, ActiveDays: 0})
			continue
		}
		result = append(result, dtos.ConsistencyPointDTO{PeriodStart: p, Workouts: a.workouts, ActiveDays: len(a.days)})
	}

	return result
}

func buildRoutineExecution(periods []time.Time, workouts []repositories.ClientWorkoutRow, granularity string, loc *time.Location) []dtos.RoutineExecutionPointDTO {
	type agg struct {
		total   int
		routine int
	}

	byPeriod := make(map[time.Time]*agg)
	for i := range workouts {
		ts := workoutTimeForAggregation(&workouts[i])
		p := periodStart(ts, granularity, loc).UTC()
		a, ok := byPeriod[p]
		if !ok {
			a = &agg{}
			byPeriod[p] = a
		}
		a.total++
		if workouts[i].RoutineID != nil {
			a.routine++
		}
	}

	result := make([]dtos.RoutineExecutionPointDTO, 0, len(periods))
	for _, p := range periods {
		a := byPeriod[p]
		ratio := 0.0
		if a != nil && a.total > 0 {
			ratio = round2(float64(a.routine) / float64(a.total) * 100)
		}
		result = append(result, dtos.RoutineExecutionPointDTO{PeriodStart: p, Ratio: ratio})
	}

	return result
}

func buildWorkloadAndVariation(
	periods []time.Time,
	workouts []repositories.ClientWorkoutRow,
	sets []repositories.ClientSetRow,
	granularity string,
	loc *time.Location,
) ([]dtos.WorkloadPointDTO, []dtos.VariationPointDTO) {
	type rpeAgg struct {
		sum   float64
		count int
	}

	byWorkoutRPE := make(map[uuid.UUID]rpeAgg)
	for i := range sets {
		if sets[i].RPE == nil {
			continue
		}
		a := byWorkoutRPE[sets[i].WorkoutID]
		a.sum += float64(*sets[i].RPE)
		a.count++
		byWorkoutRPE[sets[i].WorkoutID] = a
	}

	periodLoad := make(map[time.Time]float64)
	dailyLoadsByPeriod := make(map[time.Time]map[time.Time]float64)

	for i := range workouts {
		w := workouts[i]
		rpe := byWorkoutRPE[w.WorkoutID]
		if rpe.count == 0 {
			continue
		}
		duration := w.WorkoutEndAt.Sub(w.WorkoutStartAt).Minutes()
		if duration <= 0 {
			continue
		}
		avgRPE := rpe.sum / float64(rpe.count)
		sessionLoad := avgRPE * duration

		ts := workoutTimeForAggregation(&w)
		periodKey := periodStart(ts, granularity, loc).UTC()
		dayKey := periodStart(ts, "day", loc).UTC()

		periodLoad[periodKey] += sessionLoad
		if _, ok := dailyLoadsByPeriod[periodKey]; !ok {
			dailyLoadsByPeriod[periodKey] = make(map[time.Time]float64)
		}
		dailyLoadsByPeriod[periodKey][dayKey] += sessionLoad
	}

	workload := make([]dtos.WorkloadPointDTO, 0, len(periods))
	variation := make([]dtos.VariationPointDTO, 0, len(periods))

	history := make([]float64, 0, len(periods))
	for _, p := range periods {
		load := round2(periodLoad[p])
		baseline := round2(rollingAverage(history, 4))
		monotony := round2(computeMonotony(dailyLoadsByPeriod[p]))
		strain := round2(load * monotony)

		workload = append(workload, dtos.WorkloadPointDTO{
			PeriodStart: p,
			SessionLoad: load,
			RollingBase: baseline,
			Monotony:    monotony,
			Strain:      strain,
		})
		variation = append(variation, dtos.VariationPointDTO{
			PeriodStart: p,
			Monotony:    monotony,
			Strain:      strain,
		})

		history = append(history, load)
	}

	return workload, variation
}

func rollingAverage(history []float64, window int) float64 {
	if len(history) == 0 {
		return 0
	}
	start := len(history) - window
	if start < 0 {
		start = 0
	}
	s := 0.0
	for i := start; i < len(history); i++ {
		s += history[i]
	}
	return s / float64(len(history)-start)
}

func computeMonotony(dayLoads map[time.Time]float64) float64 {
	if len(dayLoads) == 0 {
		return 0
	}
	values := make([]float64, 0, len(dayLoads))
	for _, v := range dayLoads {
		values = append(values, v)
	}
	mean := 0.0
	for _, v := range values {
		mean += v
	}
	mean /= float64(len(values))
	if mean == 0 {
		return 0
	}

	variance := 0.0
	for _, v := range values {
		d := v - mean
		variance += d * d
	}
	variance /= float64(len(values))
	std := math.Sqrt(variance)
	if std == 0 {
		return 0
	}
	return mean / std
}

func buildStrengthProgress(
	periods []time.Time,
	sets []repositories.ClientSetRow,
	granularity string,
	loc *time.Location,
	exerciseFilter []uuid.UUID,
	lang string,
) []dtos.StrengthProgressSeriesDTO {
	type topSet struct {
		load *float64
		reps *int
	}

	byExercisePeriod := make(map[uuid.UUID]map[time.Time]topSet)
	exerciseNames := make(map[uuid.UUID]string)
	exerciseSetCount := make(map[uuid.UUID]int)

	for i := range sets {
		row := sets[i]
		if !isStrengthModality(row.Modality) {
			continue
		}
		if row.LoadInGrams == nil && row.Reps == nil {
			continue
		}

		exerciseNames[row.ExerciseTemplateID] = localizedExerciseTemplateName(row.ExerciseTemplateName, row.ExerciseTemplateNameHr, lang)
		exerciseSetCount[row.ExerciseTemplateID]++

		p := periodStart(setTimeForAggregation(&row), granularity, loc).UTC()
		if _, ok := byExercisePeriod[row.ExerciseTemplateID]; !ok {
			byExercisePeriod[row.ExerciseTemplateID] = make(map[time.Time]topSet)
		}

		current := byExercisePeriod[row.ExerciseTemplateID][p]
		candidateLoad := setLoadKg(row.LoadInGrams)
		candidateReps := cloneInt(row.Reps)

		if shouldReplaceTopSet(current, candidateLoad, candidateReps) {
			byExercisePeriod[row.ExerciseTemplateID][p] = topSet{load: candidateLoad, reps: candidateReps}
		}
	}

	selected := selectStrengthExercises(exerciseFilter, exerciseSetCount)

	series := make([]dtos.StrengthProgressSeriesDTO, 0, len(selected))
	for _, exID := range selected {
		points := make([]dtos.StrengthProgressPointDTO, 0, len(periods))
		for _, p := range periods {
			t := byExercisePeriod[exID][p]
			if t.load == nil && t.reps == nil {
				continue
			}
			points = append(points, dtos.StrengthProgressPointDTO{
				PeriodStart: p,
				TopLoadKg:   cloneFloat(t.load),
				TopReps:     cloneInt(t.reps),
			})
		}
		if len(points) == 0 {
			continue
		}
		series = append(series, dtos.StrengthProgressSeriesDTO{
			ExerciseTemplateID: exID.String(),
			ExerciseName:       exerciseNames[exID],
			Points:             points,
		})
	}

	return series
}

func selectStrengthExercises(filter []uuid.UUID, counts map[uuid.UUID]int) []uuid.UUID {
	if len(filter) > 0 {
		ids := make([]uuid.UUID, 0, len(filter))
		seen := make(map[uuid.UUID]struct{}, len(filter))
		for _, id := range filter {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
		return ids
	}

	type pair struct {
		id    uuid.UUID
		count int
	}
	pairs := make([]pair, 0, len(counts))
	for id, c := range counts {
		pairs = append(pairs, pair{id: id, count: c})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count == pairs[j].count {
			return pairs[i].id.String() < pairs[j].id.String()
		}
		return pairs[i].count > pairs[j].count
	})

	result := make([]uuid.UUID, 0, len(pairs))
	for _, pair := range pairs {
		result = append(result, pair.id)
	}
	return result
}

func setLoadKg(load *int) *float64 {
	if load == nil {
		return nil
	}
	kg := round2(float64(*load) / 1000.0)
	return &kg
}

func shouldReplaceTopSet(current struct {
	load *float64
	reps *int
}, candidateLoad *float64, candidateReps *int) bool {
	if current.load == nil && current.reps == nil {
		return true
	}

	currentLoad := 0.0
	if current.load != nil {
		currentLoad = *current.load
	}
	newLoad := 0.0
	if candidateLoad != nil {
		newLoad = *candidateLoad
	}

	if newLoad > currentLoad {
		return true
	}
	if newLoad < currentLoad {
		return false
	}

	currentReps := 0
	if current.reps != nil {
		currentReps = *current.reps
	}
	newReps := 0
	if candidateReps != nil {
		newReps = *candidateReps
	}

	return newReps > currentReps
}

func buildModalitySplit(periods []time.Time, sets []repositories.ClientSetRow, granularity string, loc *time.Location) []dtos.ModalitySplitPointDTO {
	type agg struct {
		strengthVol float64
		durationMin float64
		distanceKm  float64
		reps        int
	}

	byPeriod := make(map[time.Time]*agg)
	for i := range sets {
		row := sets[i]
		p := periodStart(setTimeForAggregation(&row), granularity, loc).UTC()
		a, ok := byPeriod[p]
		if !ok {
			a = &agg{}
			byPeriod[p] = a
		}

		if row.Reps != nil {
			a.reps += *row.Reps
		}
		if isStrengthModality(row.Modality) && row.LoadInGrams != nil && row.Reps != nil {
			a.strengthVol += (float64(*row.LoadInGrams) / 1000.0) * float64(*row.Reps)
		}
		if hasDurationModality(row.Modality) && row.DurationSeconds != nil {
			a.durationMin += float64(*row.DurationSeconds) / 60.0
		}
		if hasDistanceModality(row.Modality) && row.DistanceMillimeters != nil {
			a.distanceKm += float64(*row.DistanceMillimeters) / 1000000.0
		}
	}

	result := make([]dtos.ModalitySplitPointDTO, 0, len(periods))
	for _, p := range periods {
		a := byPeriod[p]
		point := dtos.ModalitySplitPointDTO{PeriodStart: p}
		if a != nil {
			point.StrengthVolumeLoad = round2(a.strengthVol)
			point.DurationMinutes = round2(a.durationMin)
			point.DistanceKilometers = round2(a.distanceKm)
			point.TotalRepetitions = a.reps
		}
		result = append(result, point)
	}
	return result
}

func buildExerciseAnalytics(
	exercises []repositories.ClientExerciseRow,
	lang string,
) (
	[]dtos.MuscleGroupDistributionDTO,
	[]dtos.MovementSplitDTO,
	[]dtos.ModalityDistributionDTO,
	[]dtos.TopExerciseDTO,
	int,
) {
	muscleGroups := make(map[string]*analyticsCategoryAgg)
	movements := make(map[string]*analyticsCategoryAgg)
	modalities := make(map[string]*analyticsCategoryAgg)
	top := make(map[uuid.UUID]*topExerciseAgg)

	uncategorizedCount := 0

	for i := range exercises {
		row := exercises[i]
		primaryGroups := normalizeAnalyticsCategories(row.PrimaryMuscleGroups)
		modality := normalizeAnalyticsCategory(row.Modality)

		if len(primaryGroups) == 0 || modality == "" {
			uncategorizedCount++
		}

		for _, group := range primaryGroups {
			addAnalyticsCategoryOccurrence(muscleGroups, group, row.WorkoutID)
		}

		movement := classifyAnalyticsMovement(primaryGroups, modality)
		addAnalyticsCategoryOccurrence(movements, movement, row.WorkoutID)

		if modality != "" {
			addAnalyticsCategoryOccurrence(modalities, modality, row.WorkoutID)
		}

		if row.ExerciseTemplateID == uuid.Nil {
			continue
		}

		agg, ok := top[row.ExerciseTemplateID]
		if !ok {
			agg = &topExerciseAgg{
				name:     localizedExerciseTemplateName(row.ExerciseTemplateNameEn, row.ExerciseTemplateNameHr, lang),
				sessions: make(map[uuid.UUID]struct{}),
			}
			top[row.ExerciseTemplateID] = agg
		}
		agg.occurrences++
		agg.sessions[row.WorkoutID] = struct{}{}

		performedAt := exerciseTimeForAggregation(&row)
		if agg.lastPerformedAt.IsZero() || performedAt.After(agg.lastPerformedAt) {
			agg.lastPerformedAt = performedAt
		}
	}

	return buildMuscleGroupDistribution(muscleGroups),
		buildMovementSplit(movements),
		buildModalityDistribution(modalities),
		buildTopExercises(top),
		uncategorizedCount
}

type analyticsCategoryAgg struct {
	occurrences int
	sessions    map[uuid.UUID]struct{}
}

type topExerciseAgg struct {
	name            string
	occurrences     int
	sessions        map[uuid.UUID]struct{}
	lastPerformedAt time.Time
}

func addAnalyticsCategoryOccurrence(categories map[string]*analyticsCategoryAgg, category string, workoutID uuid.UUID) {
	if category == "" {
		return
	}
	agg, ok := categories[category]
	if !ok {
		agg = &analyticsCategoryAgg{sessions: make(map[uuid.UUID]struct{})}
		categories[category] = agg
	}
	agg.occurrences++
	agg.sessions[workoutID] = struct{}{}
}

type categoryDistributionEntry struct {
	category    string
	sessions    int
	occurrences int
	share       float64
}

func buildSortedDistribution(categories map[string]*analyticsCategoryAgg) []categoryDistributionEntry {
	total := totalAnalyticsCategoryOccurrences(categories)
	result := make([]categoryDistributionEntry, 0, len(categories))
	for cat, agg := range categories {
		result = append(result, categoryDistributionEntry{
			category:    cat,
			sessions:    len(agg.sessions),
			occurrences: agg.occurrences,
			share:       analyticsShare(agg.occurrences, total),
		})
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].occurrences != result[j].occurrences {
			return result[i].occurrences > result[j].occurrences
		}
		if result[i].sessions != result[j].sessions {
			return result[i].sessions > result[j].sessions
		}
		return result[i].category < result[j].category
	})
	return result
}

func buildMuscleGroupDistribution(categories map[string]*analyticsCategoryAgg) []dtos.MuscleGroupDistributionDTO {
	entries := buildSortedDistribution(categories)
	result := make([]dtos.MuscleGroupDistributionDTO, len(entries))
	for i, e := range entries {
		result[i] = dtos.MuscleGroupDistributionDTO{MuscleGroup: e.category, Sessions: e.sessions, ExerciseOccurrences: e.occurrences, Share: e.share}
	}
	return result
}

func buildMovementSplit(categories map[string]*analyticsCategoryAgg) []dtos.MovementSplitDTO {
	entries := buildSortedDistribution(categories)
	result := make([]dtos.MovementSplitDTO, len(entries))
	for i, e := range entries {
		result[i] = dtos.MovementSplitDTO{Movement: e.category, Sessions: e.sessions, ExerciseOccurrences: e.occurrences, Share: e.share}
	}
	return result
}

func buildModalityDistribution(categories map[string]*analyticsCategoryAgg) []dtos.ModalityDistributionDTO {
	entries := buildSortedDistribution(categories)
	result := make([]dtos.ModalityDistributionDTO, len(entries))
	for i, e := range entries {
		result[i] = dtos.ModalityDistributionDTO{Modality: e.category, Sessions: e.sessions, ExerciseOccurrences: e.occurrences, Share: e.share}
	}
	return result
}

func buildTopExercises(exercises map[uuid.UUID]*topExerciseAgg) []dtos.TopExerciseDTO {
	result := make([]dtos.TopExerciseDTO, 0, len(exercises))
	for id, agg := range exercises {
		result = append(result, dtos.TopExerciseDTO{
			ExerciseTemplateID:  id.String(),
			ExerciseName:        agg.name,
			Sessions:            len(agg.sessions),
			ExerciseOccurrences: agg.occurrences,
			LastPerformedAt:     agg.lastPerformedAt.UTC(),
		})
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].ExerciseOccurrences == result[j].ExerciseOccurrences {
			if result[i].Sessions == result[j].Sessions {
				if result[i].LastPerformedAt.Equal(result[j].LastPerformedAt) {
					if result[i].ExerciseName == result[j].ExerciseName {
						return result[i].ExerciseTemplateID < result[j].ExerciseTemplateID
					}
					return result[i].ExerciseName < result[j].ExerciseName
				}
				return result[i].LastPerformedAt.After(result[j].LastPerformedAt)
			}
			return result[i].Sessions > result[j].Sessions
		}
		return result[i].ExerciseOccurrences > result[j].ExerciseOccurrences
	})
	return result
}

func totalAnalyticsCategoryOccurrences(categories map[string]*analyticsCategoryAgg) int {
	total := 0
	for _, agg := range categories {
		total += agg.occurrences
	}
	return total
}

func analyticsShare(occurrences, total int) float64 {
	if total == 0 {
		return 0
	}
	return round4(float64(occurrences) / float64(total))
}

func normalizeAnalyticsCategories(values []string) []string {
	categories := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, raw := range values {
		category := normalizeAnalyticsCategory(raw)
		if category == "" {
			continue
		}
		if _, ok := seen[category]; ok {
			continue
		}
		seen[category] = struct{}{}
		categories = append(categories, category)
	}
	return categories
}

func normalizeAnalyticsCategory(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func localizedExerciseTemplateName(nameEn, nameHr, lang string) string {
	if lang == "hr" && nameHr != "" {
		return nameHr
	}
	return nameEn
}

func exerciseTimeForAggregation(e *repositories.ClientExerciseRow) time.Time {
	if !e.WorkoutStartAt.IsZero() {
		return e.WorkoutStartAt
	}
	return e.WorkoutCreatedAt
}

func classifyAnalyticsMovement(primaryGroups []string, modality string) string {
	groupSet := make(map[string]struct{}, len(primaryGroups))
	for _, group := range primaryGroups {
		groupSet[normalizeAnalyticsCategory(group)] = struct{}{}
	}

	if hasAnalyticsCategory(groupSet, "cardio") {
		return "cardio"
	}
	if hasAnalyticsCategory(groupSet, "full_body") {
		return "full_body"
	}

	movementSet := make(map[string]struct{})
	for group := range groupSet {
		switch group {
		case "chest", "shoulders", "triceps":
			movementSet["push"] = struct{}{}
		case "lats", "upper_back", "traps", "lower_back", "biceps", "forearms", "back":
			movementSet["pull"] = struct{}{}
		case "quadriceps", "hamstrings", "calves", "glutes", "abductors", "adductors", "legs":
			movementSet["legs"] = struct{}{}
		case "abdominals", "core":
			movementSet["core"] = struct{}{}
		}
	}

	if len(movementSet) == 1 {
		for movement := range movementSet {
			return movement
		}
	}
	if len(movementSet) > 1 {
		return "full_body"
	}
	if isCardioFallbackModality(modality) {
		return "cardio"
	}
	return "other"
}

func hasAnalyticsCategory(categories map[string]struct{}, category string) bool {
	_, ok := categories[category]
	return ok
}

func isCardioFallbackModality(modality string) bool {
	switch normalizeAnalyticsCategory(modality) {
	case "distance_and_duration":
		return true
	default:
		return false
	}
}

func buildIntensity(periods []time.Time, sets []repositories.ClientSetRow, granularity string, loc *time.Location) []dtos.IntensityPointDTO {
	type agg struct {
		sumRPE    float64
		countRPE  int
		highCount int
		low       int
		moderate  int
		high      int
	}

	byPeriod := make(map[time.Time]*agg)
	for i := range sets {
		row := sets[i]
		if row.RPE == nil {
			continue
		}
		p := periodStart(setTimeForAggregation(&row), granularity, loc).UTC()
		a, ok := byPeriod[p]
		if !ok {
			a = &agg{}
			byPeriod[p] = a
		}
		rpe := *row.RPE
		a.sumRPE += float64(rpe)
		a.countRPE++
		if rpe >= 8 {
			a.highCount++
		}
		switch {
		case rpe <= 4:
			a.low++
		case rpe <= 7:
			a.moderate++
		default:
			a.high++
		}
	}

	result := make([]dtos.IntensityPointDTO, 0, len(periods))
	for _, p := range periods {
		a := byPeriod[p]
		point := dtos.IntensityPointDTO{PeriodStart: p}
		if a != nil && a.countRPE > 0 {
			point.MeanRPE = round2(a.sumRPE / float64(a.countRPE))
			point.HighIntensityShare = round2(float64(a.highCount) / float64(a.countRPE) * 100.0)
			point.RPELowCount = a.low
			point.RPEModerateCount = a.moderate
			point.RPEHighCount = a.high
		}
		result = append(result, point)
	}
	return result
}

func isStrengthModality(modality string) bool {
	switch strings.ToLower(modality) {
	case "weight_and_reps", "weighted_bodyweight", "assisted_bodyweight", "bodyweight_reps", "weight_and_distance":
		return true
	default:
		return false
	}
}

func hasDurationModality(modality string) bool {
	switch strings.ToLower(modality) {
	case "duration", "duration_and_weight", "distance_and_duration":
		return true
	default:
		return false
	}
}

func hasDistanceModality(modality string) bool {
	switch strings.ToLower(modality) {
	case "distance_and_duration", "weight_and_distance":
		return true
	default:
		return false
	}
}

func cloneFloat(v *float64) *float64 {
	if v == nil {
		return nil
	}
	valCopy := *v
	return &valCopy
}

func cloneInt(v *int) *int {
	if v == nil {
		return nil
	}
	valCopy := *v
	return &valCopy
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func localizeAnalyticsGranularity(lang, granularity string) string {
	switch granularity {
	case "day":
		return localization.Translate(lang, localization.KeyAnalyticsGranularityDay)
	case "month":
		return localization.Translate(lang, localization.KeyAnalyticsGranularityMonth)
	default:
		return localization.Translate(lang, localization.KeyAnalyticsGranularityWeek)
	}
}

func localizeProgressionPlateauDetail(lang string, stalledSeries int) string {
	key := localization.KeySignalProgressionPlateauDetailPlural
	if stalledSeries == 1 {
		key = localization.KeySignalProgressionPlateauDetailSingular
	}

	detailTmpl := localization.Translate(lang, key)
	if detailTmpl == key {
		detailTmpl = localization.Translate(lang, localization.KeySignalProgressionPlateauDetail)
	}

	return fmt.Sprintf(detailTmpl, stalledSeries)
}

func buildSignals(
	granularity string,
	consistency []dtos.ConsistencyPointDTO,
	workload []dtos.WorkloadPointDTO,
	strengthProgress []dtos.StrengthProgressSeriesDTO,
	intensity []dtos.IntensityPointDTO,
	lang string,
) []dtos.AnalyticsSignalDTO {
	signals := make([]dtos.AnalyticsSignalDTO, 0)

	// Risk: consistency drop in latest period.
	if len(consistency) >= 2 {
		current := consistency[len(consistency)-1]
		previous := consistency[len(consistency)-2]
		if previous.Workouts > 0 {
			dropRatio := float64(previous.Workouts-current.Workouts) / float64(previous.Workouts)
			if dropRatio >= 0.30 {
				title := localization.Translate(lang, localization.KeySignalConsistencyDropTitle)
				detailTmpl := localization.Translate(lang, localization.KeySignalConsistencyDropDetail)
				localizedGranularity := localizeAnalyticsGranularity(lang, granularity)
				signals = append(signals, dtos.AnalyticsSignalDTO{
					Type:     "consistency_drop",
					Severity: "high",
					Title:    title,
					Detail:   fmt.Sprintf(detailTmpl, previous.Workouts, current.Workouts, localizedGranularity),
					Priority: 1,
				})
			}
		}
	}

	if len(workload) > 0 {
		latest := workload[len(workload)-1]

		// Risk: abrupt load increase compared to rolling baseline.
		if latest.RollingBase > 0 && latest.SessionLoad >= latest.RollingBase*1.30 {
			title := localization.Translate(lang, localization.KeySignalLoadSpikeTitle)
			detailTmpl := localization.Translate(lang, localization.KeySignalLoadSpikeDetail)
			signals = append(signals, dtos.AnalyticsSignalDTO{
				Type:     "load_spike",
				Severity: "high",
				Title:    title,
				Detail:   fmt.Sprintf(detailTmpl, latest.SessionLoad, latest.RollingBase),
				Priority: 1,
			})
		}

		// Advisory: monotony trend.
		if latest.Monotony >= 2.0 {
			title := localization.Translate(lang, localization.KeySignalHighMonotonyTitle)
			detail := localization.Translate(lang, localization.KeySignalHighMonotonyDetail)
			signals = append(signals, dtos.AnalyticsSignalDTO{
				Type:     "high_monotony",
				Severity: "medium",
				Title:    title,
				Detail:   detail,
				Priority: 2,
			})
		}
	}

	if len(intensity) > 0 {
		latest := intensity[len(intensity)-1]
		if latest.MeanRPE >= 8.0 && latest.HighIntensityShare >= 40.0 {
			title := localization.Translate(lang, localization.KeySignalIntensityDriftTitle)
			detail := localization.Translate(lang, localization.KeySignalIntensityDriftDetail)
			signals = append(signals, dtos.AnalyticsSignalDTO{
				Type:     "intensity_drift",
				Severity: "medium",
				Title:    title,
				Detail:   detail,
				Priority: 2,
			})
		}
	}

	// Plateau: no visible progress in key strength lines over the last 3 points.
	stalledSeries := 0
	for _, series := range strengthProgress {
		if len(series.Points) < 3 {
			continue
		}
		first := series.Points[len(series.Points)-3]
		last := series.Points[len(series.Points)-1]

		firstLoad, lastLoad := 0.0, 0.0
		if first.TopLoadKg != nil {
			firstLoad = *first.TopLoadKg
		}
		if last.TopLoadKg != nil {
			lastLoad = *last.TopLoadKg
		}

		firstReps, lastReps := 0, 0
		if first.TopReps != nil {
			firstReps = *first.TopReps
		}
		if last.TopReps != nil {
			lastReps = *last.TopReps
		}

		if lastLoad <= firstLoad && lastReps <= firstReps {
			stalledSeries++
		}
	}

	if stalledSeries > 0 {
		title := localization.Translate(lang, localization.KeySignalProgressionPlateauTitle)
		signals = append(signals, dtos.AnalyticsSignalDTO{
			Type:     "progression_plateau",
			Severity: "medium",
			Title:    title,
			Detail:   localizeProgressionPlateauDetail(lang, stalledSeries),
			Priority: 2,
		})
	}

	// Positive momentum: consistency and load improved together.
	if len(consistency) >= 2 && len(workload) >= 2 {
		cw := consistency[len(consistency)-1].Workouts
		pw := consistency[len(consistency)-2].Workouts
		cl := workload[len(workload)-1].SessionLoad
		pl := workload[len(workload)-2].SessionLoad

		if cw > pw && (pl == 0 || cl >= pl*1.10) {
			title := localization.Translate(lang, localization.KeySignalPositiveMomentumTitle)
			detail := localization.Translate(lang, localization.KeySignalPositiveMomentumDetail)
			signals = append(signals, dtos.AnalyticsSignalDTO{
				Type:     "positive_momentum",
				Severity: "info",
				Title:    title,
				Detail:   detail,
				Priority: 3,
			})
		}
	}

	sort.SliceStable(signals, func(i, j int) bool {
		if signals[i].Priority == signals[j].Priority {
			return signals[i].Type < signals[j].Type
		}
		return signals[i].Priority < signals[j].Priority
	})

	return signals
}

func (s *AnalyticsService) AddClientBodyMeasurement(ctx context.Context, cmd *commands.CreateClientBodyMeasurementCommand) (*dtos.ClientBodyMeasurementDTO, error) {
	trainerID, err := s.authorizeTrainerForClient(ctx, cmd.ClientID)
	if err != nil {
		return nil, err
	}

	measurement, err := entities.NewClientBodyMeasurement(
		cmd.ClientID,
		trainerID,
		cmd.RecordedAt,
		cmd.WeightInGrams,
		cmd.WaistMillimeters,
		cmd.HipMillimeters,
		cmd.BodyFatPercent,
		cmd.Notes,
	)
	if err != nil {
		return nil, err
	}

	if err := s.analyticsRepo.CreateClientBodyMeasurement(ctx, measurement); err != nil {
		return nil, err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, trainerID)

	s.syncMeasurementToProfile(ctx, trainerID, cmd.ClientID, cmd.WeightInGrams)

	return dtos.ToClientBodyMeasurementDTO(measurement), nil
}

func (s *AnalyticsService) ListClientBodyMeasurements(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int) ([]dtos.ClientBodyMeasurementDTO, error) {
	_, err := s.authorizeTrainerForClient(ctx, clientID)
	if err != nil {
		return nil, err
	}

	measurements, err := s.analyticsRepo.ListClientBodyMeasurements(ctx, clientID, from, to, limit)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientBodyMeasurementDTOs(measurements), nil
}

func (s *AnalyticsService) AddClientReadinessEntry(ctx context.Context, cmd *commands.CreateClientReadinessEntryCommand) (*dtos.ClientReadinessEntryDTO, error) {
	trainerID, err := s.authorizeTrainerForClient(ctx, cmd.ClientID)
	if err != nil {
		return nil, err
	}

	entry, err := entities.NewClientReadinessEntry(
		cmd.ClientID,
		trainerID,
		cmd.SleepQuality,
		cmd.SorenessLevel,
		cmd.StressLevel,
		cmd.EnergyLevel,
		cmd.Notes,
		cmd.RecordedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := s.analyticsRepo.CreateClientReadinessEntry(ctx, entry); err != nil {
		return nil, err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, trainerID)

	return dtos.ToClientReadinessEntryDTO(entry), nil
}

func (s *AnalyticsService) ListClientReadinessEntries(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int) ([]dtos.ClientReadinessEntryDTO, error) {
	_, err := s.authorizeTrainerForClient(ctx, clientID)
	if err != nil {
		return nil, err
	}

	entries, err := s.analyticsRepo.ListClientReadinessEntries(ctx, clientID, from, to, limit)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientReadinessEntryDTOs(entries), nil
}

func (s *AnalyticsService) ListClientReadinessEntriesLocalized(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int, lang string) ([]dtos.ClientReadinessEntryLocalizedDTO, error) {
	_, err := s.authorizeTrainerForClient(ctx, clientID)
	if err != nil {
		return nil, err
	}

	entries, err := s.analyticsRepo.ListClientReadinessEntries(ctx, clientID, from, to, limit)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientReadinessEntryLocalizedDTOs(entries, lang), nil
}

func (s *AnalyticsService) AddSelfReadinessEntry(ctx context.Context, cmd *commands.CreateSelfReadinessEntryCommand) (*dtos.ClientReadinessEntryDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	if user.Type != entities.ClientAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrClientOnlyAction, "client_only_action")
	}

	entry, err := entities.NewClientReadinessEntry(
		cmd.ClientID,
		user.Id,
		cmd.SleepQuality,
		cmd.SorenessLevel,
		cmd.StressLevel,
		cmd.EnergyLevel,
		cmd.Notes,
		cmd.RecordedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := s.analyticsRepo.CreateClientReadinessEntry(ctx, entry); err != nil {
		return nil, err
	}

	return dtos.ToClientReadinessEntryDTO(entry), nil
}

func (s *AnalyticsService) ListSelfReadinessEntries(ctx context.Context, from, to *time.Time, limit int) ([]dtos.ClientReadinessEntryDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	if user.Type != entities.ClientAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrClientOnlyAction, "client_only_action")
	}

	entries, err := s.analyticsRepo.ListClientReadinessEntries(ctx, user.Id, from, to, limit)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientReadinessEntryDTOs(entries), nil
}

func (s *AnalyticsService) ListSelfReadinessEntriesLocalized(ctx context.Context, from, to *time.Time, limit int, lang string) ([]dtos.ClientReadinessEntryLocalizedDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	if user.Type != entities.ClientAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrClientOnlyAction, "client_only_action")
	}

	entries, err := s.analyticsRepo.ListClientReadinessEntries(ctx, user.Id, from, to, limit)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientReadinessEntryLocalizedDTOs(entries, lang), nil
}

func (s *AnalyticsService) AddClientGoalPhase(ctx context.Context, cmd *commands.CreateClientGoalPhaseCommand) (*dtos.ClientGoalPhaseDTO, error) {
	trainerID, err := s.authorizeTrainerForClient(ctx, cmd.ClientID)
	if err != nil {
		return nil, err
	}

	goalPhase, err := entities.NewClientGoalPhase(
		cmd.ClientID,
		trainerID,
		cmd.Phase,
		cmd.StartDate,
		cmd.EndDate,
		cmd.Notes,
	)
	if err != nil {
		return nil, err
	}

	if err := s.analyticsRepo.CreateClientGoalPhase(ctx, goalPhase); err != nil {
		return nil, err
	}

	s.dashboardCache.InvalidateForTrainer(ctx, trainerID)

	return dtos.ToClientGoalPhaseDTO(goalPhase), nil
}

func (s *AnalyticsService) ListClientGoalPhases(ctx context.Context, clientID uuid.UUID, activeOn *time.Time) ([]dtos.ClientGoalPhaseDTO, error) {
	_, err := s.authorizeTrainerForClient(ctx, clientID)
	if err != nil {
		return nil, err
	}

	goalPhases, err := s.analyticsRepo.ListClientGoalPhases(ctx, clientID, activeOn)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientGoalPhaseDTOs(goalPhases), nil
}

func (s *AnalyticsService) AddSelfBodyMeasurement(ctx context.Context, cmd *commands.CreateSelfBodyMeasurementCommand) (*dtos.ClientBodyMeasurementDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	if user.Type != entities.ClientAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrClientOnlyAction, "client_only_action")
	}

	measurement, err := entities.NewClientBodyMeasurement(
		cmd.ClientID,
		user.Id,
		cmd.RecordedAt,
		cmd.WeightInGrams,
		cmd.WaistMillimeters,
		cmd.HipMillimeters,
		cmd.BodyFatPercent,
		cmd.Notes,
	)
	if err != nil {
		return nil, err
	}

	if err := s.analyticsRepo.CreateClientBodyMeasurement(ctx, measurement); err != nil {
		return nil, err
	}

	s.syncMeasurementToProfile(ctx, user.Id, cmd.ClientID, cmd.WeightInGrams)

	return dtos.ToClientBodyMeasurementDTO(measurement), nil
}

func (s *AnalyticsService) ListSelfBodyMeasurements(ctx context.Context, from, to *time.Time, limit int) ([]dtos.ClientBodyMeasurementDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	if user.Type != entities.ClientAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrClientOnlyAction, "client_only_action")
	}

	measurements, err := s.analyticsRepo.ListClientBodyMeasurements(ctx, user.Id, from, to, limit)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientBodyMeasurementDTOs(measurements), nil
}

func (s *AnalyticsService) AddSelfGoalPhase(ctx context.Context, cmd *commands.CreateSelfGoalPhaseCommand) (*dtos.ClientGoalPhaseDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	if user.Type != entities.ClientAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrClientOnlyAction, "client_only_action")
	}

	start, err := parseGoalPhaseDate(cmd.StartDate)
	if err != nil {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_goal_phase_start_date", nil)
	}

	var endDate *time.Time
	if cmd.EndDate != nil && *cmd.EndDate != "" {
		parsed, err := parseGoalPhaseDate(*cmd.EndDate)
		if err != nil {
			return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_goal_phase_end_date", nil)
		}
		endDate = &parsed
	}

	goalPhase, err := entities.NewClientGoalPhase(
		cmd.ClientID,
		user.Id,
		cmd.Phase,
		start,
		endDate,
		cmd.Notes,
	)
	if err != nil {
		return nil, err
	}

	if err := s.analyticsRepo.CreateClientGoalPhase(ctx, goalPhase); err != nil {
		return nil, err
	}

	return dtos.ToClientGoalPhaseDTO(goalPhase), nil
}

func (s *AnalyticsService) ListSelfGoalPhases(ctx context.Context, activeOn *time.Time) ([]dtos.ClientGoalPhaseDTO, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}

	if user.Type != entities.ClientAccount {
		return nil, apperrors.NewForbiddenError(apperrors.ErrClientOnlyAction, "client_only_action")
	}

	goalPhases, err := s.analyticsRepo.ListClientGoalPhases(ctx, user.Id, activeOn)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientGoalPhaseDTOs(goalPhases), nil
}

func (s *AnalyticsService) authorizeTrainerForClient(ctx context.Context, clientID uuid.UUID) (uuid.UUID, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	if user.Type != entities.TrainerAccount {
		return uuid.Nil, apperrors.NewForbiddenError(apperrors.ErrTrainerOnlyAction, "web_only_for_trainers")
	}

	hasContract, err := s.contractRepo.ExistsByClientAndTrainer(ctx, clientID, user.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to verify trainer-client contract", zap.Error(err))
		return uuid.Nil, err
	}
	if !hasContract {
		return uuid.Nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "trainer_can_access_only_own_clients")
	}

	return user.Id, nil
}

func parseGoalPhaseDate(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid date format")
}

var _ interfaces.AnalyticsService = (*AnalyticsService)(nil)
