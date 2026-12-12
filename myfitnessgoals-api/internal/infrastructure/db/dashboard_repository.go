package db

import (
	"context"
	"fmt"
	"time"

	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type GormDashboardRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormDashboardRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.DashboardRepository {
	return &GormDashboardRepository{db: db, logger: logger}
}

func (r *GormDashboardRepository) GetTrainerStats(ctx context.Context, trainerID uuid.UUID) (*repositories.TrainerStats, error) {
	stats := &repositories.TrainerStats{}

	// Total clients = distinct clients with active contracts for this trainer
	if err := r.db.WithContext(ctx).
		Model(&TrainingContract{}).
		Where("trainer_id = ? AND contract_status = 'active' AND deleted_at IS NULL", trainerID).
		Select("COUNT(DISTINCT client_id)").
		Scan(&stats.TotalClients).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to count total clients", zap.Error(err))
		return nil, fmt.Errorf("failed to count total clients: %w", err)
	}

	// Active routines = routines created by this trainer that are assigned (user_id IS NOT NULL)
	if err := r.db.WithContext(ctx).
		Model(&Routine{}).
		Where("created_by = ? AND user_id IS NOT NULL AND deleted_at IS NULL", trainerID).
		Count(&stats.ActiveRoutines).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to count active routines", zap.Error(err))
		return nil, fmt.Errorf("failed to count active routines: %w", err)
	}

	// Exercises created = exercise templates created by this trainer
	if err := r.db.WithContext(ctx).
		Model(&ExerciseTemplate{}).
		Where("created_by = ? AND deleted_at IS NULL", trainerID).
		Count(&stats.ExercisesCreated).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to count exercises created", zap.Error(err))
		return nil, fmt.Errorf("failed to count exercises created: %w", err)
	}

	// Pending contracts
	if err := r.db.WithContext(ctx).
		Model(&TrainingContract{}).
		Where("trainer_id = ? AND contract_status = 'pending' AND deleted_at IS NULL", trainerID).
		Count(&stats.PendingContracts).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to count pending contracts", zap.Error(err))
		return nil, fmt.Errorf("failed to count pending contracts: %w", err)
	}

	// Total workouts logged by trainer's clients
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT w.id)
		FROM workouts w
		JOIN training_contracts tc ON tc.client_id = w.user_id
		WHERE tc.trainer_id = ?
		  AND tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL
		  AND w.deleted_at IS NULL
	`, trainerID).Scan(&stats.TotalWorkoutsLogged).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to count total workouts", zap.Error(err))
		return nil, fmt.Errorf("failed to count total workouts: %w", err)
	}

	return stats, nil
}

func (r *GormDashboardRepository) GetStatsComparison(ctx context.Context, trainerID uuid.UUID, currentStart, currentEnd, prevStart, prevEnd time.Time) (*repositories.StatsComparison, error) {
	comp := &repositories.StatsComparison{}

	// Clients gained in current period (contracts that became active)
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(DISTINCT client_id) FROM training_contracts
			 WHERE trainer_id = ? AND contract_status = 'active' AND deleted_at IS NULL
			   AND updated_at >= ? AND updated_at < ?) as clients_current,
			(SELECT COUNT(DISTINCT client_id) FROM training_contracts
			 WHERE trainer_id = ? AND contract_status = 'active' AND deleted_at IS NULL
			   AND updated_at >= ? AND updated_at < ?) as clients_previous
	`, trainerID, currentStart, currentEnd, trainerID, prevStart, prevEnd).
		Row().Scan(&comp.ClientsCurrent, &comp.ClientsPrevious); err != nil {
		r.logger.ErrorContext(ctx, "Failed to get clients comparison", zap.Error(err))
		return nil, fmt.Errorf("failed to get clients comparison: %w", err)
	}

	// Routines created in each period
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM routines
			 WHERE created_by = ? AND deleted_at IS NULL
			   AND created_at >= ? AND created_at < ?) as routines_current,
			(SELECT COUNT(*) FROM routines
			 WHERE created_by = ? AND deleted_at IS NULL
			   AND created_at >= ? AND created_at < ?) as routines_previous
	`, trainerID, currentStart, currentEnd, trainerID, prevStart, prevEnd).
		Row().Scan(&comp.RoutinesCurrent, &comp.RoutinesPrevious); err != nil {
		r.logger.ErrorContext(ctx, "Failed to get routines comparison", zap.Error(err))
		return nil, fmt.Errorf("failed to get routines comparison: %w", err)
	}

	// Workouts logged by trainer's clients in each period
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(DISTINCT w.id) FROM workouts w
			 JOIN training_contracts tc ON tc.client_id = w.user_id
			 WHERE tc.trainer_id = ? AND tc.deleted_at IS NULL
			   AND w.deleted_at IS NULL
			   AND w.created_at >= ? AND w.created_at < ?) as workouts_current,
			(SELECT COUNT(DISTINCT w.id) FROM workouts w
			 JOIN training_contracts tc ON tc.client_id = w.user_id
			 WHERE tc.trainer_id = ? AND tc.deleted_at IS NULL
			   AND w.deleted_at IS NULL
			   AND w.created_at >= ? AND w.created_at < ?) as workouts_previous
	`, trainerID, currentStart, currentEnd, trainerID, prevStart, prevEnd).
		Row().Scan(&comp.WorkoutsCurrent, &comp.WorkoutsPrevious); err != nil {
		r.logger.ErrorContext(ctx, "Failed to get workouts comparison", zap.Error(err))
		return nil, fmt.Errorf("failed to get workouts comparison: %w", err)
	}

	return comp, nil
}

func (r *GormDashboardRepository) GetRecentActivity(ctx context.Context, trainerID uuid.UUID, limit int) ([]repositories.RecentActivityRow, error) {
	var rows []repositories.RecentActivityRow

	query := `
		(
			SELECT r.id, 'routine_created' as type, r.title, '' as actor_name, r.created_at
			FROM routines r
			WHERE r.created_by = ? AND r.user_id IS NULL AND r.deleted_at IS NULL
		)
		UNION ALL
		(
			SELECT r.id, 'routine_assigned' as type, r.title,
				COALESCE(c.first_name || ' ' || c.last_name, '') as actor_name,
				r.updated_at as created_at
			FROM routines r
			LEFT JOIN clients c ON c.id = r.user_id
			WHERE r.created_by = ? AND r.user_id IS NOT NULL AND r.deleted_at IS NULL
			  -- Routines copied for a client's program show once, as the program below.
			  AND NOT EXISTS (
				SELECT 1 FROM program_days pd
				JOIN program_weeks pw ON pw.id = pd.program_week_id
				JOIN programs p ON p.id = pw.program_id
				WHERE pd.routine_id = r.id AND p.user_id IS NOT NULL
			  )
		)
		UNION ALL
		(
			SELECT pa.id, 'program_assigned' as type, p.title,
				COALESCE(c.first_name || ' ' || c.last_name, '') as actor_name,
				pa.created_at
			FROM program_assignments pa
			JOIN programs p ON p.id = pa.program_id
			LEFT JOIN clients c ON c.id = pa.client_id
			WHERE pa.trainer_id = ? AND pa.deleted_at IS NULL
		)
		UNION ALL
		(
			SELECT tc.id, 'contract_accepted' as type,
				c.first_name || ' ' || c.last_name as title,
				c.first_name || ' ' || c.last_name as actor_name,
				tc.updated_at as created_at
			FROM training_contracts tc
			JOIN clients c ON c.id = tc.client_id
			WHERE tc.trainer_id = ? AND tc.contract_status = 'active' AND tc.deleted_at IS NULL
		)
		UNION ALL
		(
			SELECT tc.id, 'client_joined' as type,
				c.first_name || ' ' || c.last_name as title,
				c.first_name || ' ' || c.last_name as actor_name,
				tc.updated_at as created_at
			FROM training_contracts tc
			JOIN clients c ON c.id = tc.client_id
			WHERE tc.trainer_id = ? AND tc.contract_status = 'active' AND tc.deleted_at IS NULL
			AND NOT EXISTS (
				SELECT 1 FROM training_contracts tc2
				WHERE tc2.trainer_id = tc.trainer_id AND tc2.client_id = tc.client_id
				  AND tc2.id != tc.id AND tc2.contract_status = 'active'
				  AND tc2.updated_at < tc.updated_at AND tc2.deleted_at IS NULL
			)
		)
		UNION ALL
		(
			SELECT tc.id, 'client_left' as type,
				c.first_name || ' ' || c.last_name as title,
				c.first_name || ' ' || c.last_name as actor_name,
				tc.updated_at as created_at
			FROM training_contracts tc
			JOIN clients c ON c.id = tc.client_id
			WHERE tc.trainer_id = ? AND tc.contract_status = 'cancelled' AND tc.deleted_at IS NULL
		)
		UNION ALL
		(
			SELECT tc.id, 'contract_received' as type,
				c.first_name || ' ' || c.last_name as title,
				c.first_name || ' ' || c.last_name as actor_name,
				tc.created_at
			FROM training_contracts tc
			JOIN clients c ON c.id = tc.client_id
			WHERE tc.trainer_id = ? AND tc.deleted_at IS NULL
		)
		UNION ALL
		(
			SELECT tc.id, 'contract_rejected' as type,
				c.first_name || ' ' || c.last_name as title,
				c.first_name || ' ' || c.last_name as actor_name,
				tc.updated_at as created_at
			FROM training_contracts tc
			JOIN clients c ON c.id = tc.client_id
			WHERE tc.trainer_id = ? AND tc.contract_status = 'rejected' AND tc.deleted_at IS NULL
		)
		UNION ALL
		(
			SELECT w.id, 'workout_completed' as type, w.title,
				c.first_name || ' ' || c.last_name as actor_name,
				w.created_at
			FROM workouts w
			JOIN training_contracts tc ON tc.client_id = w.user_id
			JOIN clients c ON c.id = w.user_id
			WHERE tc.trainer_id = ? AND tc.contract_status = 'active'
			  AND tc.deleted_at IS NULL AND w.deleted_at IS NULL
		)
		UNION ALL
		(
			SELECT et.id, 'exercise_created' as type, et.name_en as title, '' as actor_name, et.created_at
			FROM exercise_templates et
			WHERE et.created_by = ? AND et.deleted_at IS NULL
		)
		ORDER BY created_at DESC
		LIMIT ?
	`

	if err := r.db.WithContext(ctx).Raw(query,
		trainerID, // routine_created
		trainerID, // routine_assigned
		trainerID, // program_assigned
		trainerID, // contract_accepted
		trainerID, // client_joined
		trainerID, // client_left
		trainerID, // contract_received
		trainerID, // contract_rejected
		trainerID, // workout_completed
		trainerID, // exercise_created
		limit,
	).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get recent activity", zap.Error(err))
		return nil, fmt.Errorf("failed to get recent activity: %w", err)
	}

	if rows == nil {
		rows = []repositories.RecentActivityRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetPerformanceData(ctx context.Context, trainerID uuid.UUID, periodStart, periodEnd, prevStart, prevEnd time.Time) (*repositories.PerformanceData, error) {
	data := &repositories.PerformanceData{}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(DISTINCT tc.client_id) FROM training_contracts tc
			 WHERE tc.trainer_id = ? AND tc.contract_status = 'active' AND tc.deleted_at IS NULL
			) as total_clients_with_contract,

			(SELECT COUNT(DISTINCT w.user_id) FROM workouts w
			 JOIN training_contracts tc ON tc.client_id = w.user_id
			 WHERE tc.trainer_id = ? AND tc.contract_status = 'active'
			   AND tc.deleted_at IS NULL AND w.deleted_at IS NULL
			   AND w.created_at >= ? AND w.created_at < ?
			) as clients_with_workout_current,

			(SELECT COUNT(*) FROM training_contracts
			 WHERE trainer_id = ? AND contract_status = 'active' AND deleted_at IS NULL
			   AND updated_at < ?
			) as active_contracts_current,

			(SELECT COUNT(*) FROM training_contracts
			 WHERE trainer_id = ? AND contract_status = 'active' AND deleted_at IS NULL
			   AND updated_at < ?
			) as active_contracts_previous,

			(SELECT COUNT(*) FROM routines
			 WHERE created_by = ? AND user_id IS NOT NULL AND deleted_at IS NULL
			) as assigned_routines,

			(SELECT COUNT(DISTINCT r.id) FROM routines r
			 JOIN workouts w ON w.routine_id = r.id
			 WHERE r.created_by = ? AND r.user_id IS NOT NULL
			   AND r.deleted_at IS NULL AND w.deleted_at IS NULL
			   AND w.created_at >= ? AND w.created_at < ?
			) as routines_with_workout
	`, trainerID, trainerID, periodStart, periodEnd, trainerID, periodEnd, trainerID, prevEnd, trainerID, trainerID, periodStart, periodEnd).
		Row().Scan(
		&data.TotalClientsWithContract,
		&data.ClientsWithWorkoutCurrent,
		&data.ActiveContractsCurrent,
		&data.ActiveContractsPrevious,
		&data.AssignedRoutines,
		&data.RoutinesWithWorkout,
	); err != nil {
		r.logger.ErrorContext(ctx, "Failed to get performance data", zap.Error(err))
		return nil, fmt.Errorf("failed to get performance data: %w", err)
	}

	return data, nil
}

func (r *GormDashboardRepository) GetTopClients(ctx context.Context, trainerID uuid.UUID, monthStart time.Time, limit int) ([]repositories.TopClientRow, error) {
	var rows []repositories.TopClientRow

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			c.id as client_id,
			c.first_name,
			c.last_name,
			aa.url as profile_image_url,
			COUNT(w.id) as workouts_this_month,
			MAX(w.created_at) as last_workout_at
		FROM clients c
		JOIN training_contracts tc ON tc.client_id = c.id
		LEFT JOIN workouts w ON w.user_id = c.id AND w.deleted_at IS NULL AND w.created_at >= ?
		LEFT JOIN account_assets aa ON aa.account_id = c.id AND aa.type = 'profile_image'
		WHERE tc.trainer_id = ? AND tc.contract_status = 'active' AND tc.deleted_at IS NULL
		GROUP BY c.id, c.first_name, c.last_name, aa.url
		ORDER BY workouts_this_month DESC, last_workout_at DESC NULLS LAST
		LIMIT ?
	`, monthStart, trainerID, limit).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get top clients", zap.Error(err))
		return nil, fmt.Errorf("failed to get top clients: %w", err)
	}

	if rows == nil {
		rows = []repositories.TopClientRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetClientWorkoutDates(ctx context.Context, clientIDs []uuid.UUID, since time.Time) ([]repositories.ClientWorkoutDate, error) {
	if len(clientIDs) == 0 {
		return []repositories.ClientWorkoutDate{}, nil
	}

	var rows []repositories.ClientWorkoutDate

	if err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT user_id as client_id, DATE(created_at) as workout_date
		FROM workouts
		WHERE user_id IN ? AND deleted_at IS NULL AND created_at >= ?
		ORDER BY user_id, workout_date DESC
	`, clientIDs, since).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get client workout dates", zap.Error(err))
		return nil, fmt.Errorf("failed to get client workout dates: %w", err)
	}

	if rows == nil {
		rows = []repositories.ClientWorkoutDate{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetExpiringContracts(ctx context.Context, trainerID uuid.UUID, withinDays int) ([]repositories.ExpiringContractRow, error) {
	var rows []repositories.ExpiringContractRow

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			tc.id as contract_id,
			c.id as client_id,
			c.first_name,
			c.last_name,
			tc.end_date,
			EXTRACT(DAY FROM tc.end_date - NOW())::int as days_left
		FROM training_contracts tc
		JOIN clients c ON c.id = tc.client_id
		WHERE tc.trainer_id = ?
		  AND tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL
		  AND tc.end_date IS NOT NULL
		  AND tc.end_date > NOW()
		  AND tc.end_date <= NOW() + INTERVAL '1 day' * ?
		  -- A contract already renewed is not running out (#392).
		  AND NOT EXISTS (
		      SELECT 1 FROM training_contracts renewal
		      WHERE renewal.renewed_from_id = tc.id
		        AND renewal.contract_status = 'scheduled'
		        AND renewal.deleted_at IS NULL
		  )
		ORDER BY tc.end_date ASC
	`, trainerID, withinDays).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get expiring contracts", zap.Error(err))
		return nil, fmt.Errorf("failed to get expiring contracts: %w", err)
	}

	if rows == nil {
		rows = []repositories.ExpiringContractRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetPendingContracts(ctx context.Context, trainerID uuid.UUID, limit int) ([]repositories.PendingContractRow, error) {
	var rows []repositories.PendingContractRow

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			tc.id as contract_id,
			c.id as client_id,
			c.first_name,
			c.last_name,
			tc.created_at
		FROM training_contracts tc
		JOIN clients c ON c.id = tc.client_id
		WHERE tc.trainer_id = ?
		  AND tc.contract_status = 'pending'
		  AND tc.deleted_at IS NULL
		ORDER BY tc.created_at DESC
		LIMIT ?
	`, trainerID, limit).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get pending contracts", zap.Error(err))
		return nil, fmt.Errorf("failed to get pending contracts: %w", err)
	}

	if rows == nil {
		rows = []repositories.PendingContractRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetInactiveClients(ctx context.Context, trainerID uuid.UUID, inactiveDays int) ([]repositories.InactiveClientRow, error) {
	var rows []repositories.InactiveClientRow

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			c.id as client_id,
			c.first_name,
			c.last_name,
			MAX(w.created_at) as last_workout_at,
			EXTRACT(DAY FROM NOW() - COALESCE(MAX(w.created_at), tc.start_date))::int as inactive_days
		FROM training_contracts tc
		JOIN clients c ON c.id = tc.client_id
		LEFT JOIN workouts w ON w.user_id = c.id AND w.deleted_at IS NULL
		WHERE tc.trainer_id = ?
		  AND tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL
		GROUP BY c.id, c.first_name, c.last_name, tc.start_date
		HAVING COALESCE(MAX(w.created_at), tc.start_date) < NOW() - INTERVAL '1 day' * ?
		ORDER BY inactive_days DESC
	`, trainerID, inactiveDays).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get inactive clients", zap.Error(err))
		return nil, fmt.Errorf("failed to get inactive clients: %w", err)
	}

	if rows == nil {
		rows = []repositories.InactiveClientRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetUnassignedClients(ctx context.Context, trainerID uuid.UUID) ([]repositories.UnassignedClientRow, error) {
	var rows []repositories.UnassignedClientRow

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			c.id as client_id,
			c.first_name,
			c.last_name
		FROM training_contracts tc
		JOIN clients c ON c.id = tc.client_id
		WHERE tc.trainer_id = ?
		  AND tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL
		  AND NOT EXISTS (
			SELECT 1 FROM routines r
			WHERE r.user_id = c.id AND r.created_by = ? AND r.deleted_at IS NULL
		  )
	`, trainerID, trainerID).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get unassigned clients", zap.Error(err))
		return nil, fmt.Errorf("failed to get unassigned clients: %w", err)
	}

	if rows == nil {
		rows = []repositories.UnassignedClientRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetClientMilestones(ctx context.Context, trainerID uuid.UUID, thresholds []int) ([]repositories.ClientMilestoneRow, error) {
	if len(thresholds) == 0 {
		return []repositories.ClientMilestoneRow{}, nil
	}

	// Build PostgreSQL integer array literal: {10,25,50,100,200,500}
	arrayLiteral := "{"
	for i, t := range thresholds {
		if i > 0 {
			arrayLiteral += ","
		}
		arrayLiteral += fmt.Sprintf("%d", t)
	}
	arrayLiteral += "}"

	var rows []repositories.ClientMilestoneRow

	// Find clients whose total workout count just crossed a threshold.
	// "Just crossed" = total is >= threshold AND (total - workouts in last 30 days) < threshold
	if err := r.db.WithContext(ctx).Raw(`
		WITH client_counts AS (
			SELECT
				c.id as client_id,
				c.first_name,
				c.last_name,
				COUNT(w.id) as total_workouts,
				COUNT(w.id) FILTER (WHERE w.created_at >= NOW() - INTERVAL '30 days') as recent_workouts
			FROM training_contracts tc
			JOIN clients c ON c.id = tc.client_id
			LEFT JOIN workouts w ON w.user_id = c.id AND w.deleted_at IS NULL
			WHERE tc.trainer_id = ?
			  AND tc.contract_status = 'active'
			  AND tc.deleted_at IS NULL
			GROUP BY c.id, c.first_name, c.last_name
		)
		SELECT
			cc.client_id,
			cc.first_name,
			cc.last_name,
			cc.total_workouts,
			t.threshold as milestone
		FROM client_counts cc
		CROSS JOIN UNNEST(?::int[]) AS t(threshold)
		WHERE cc.total_workouts >= t.threshold
		  AND (cc.total_workouts - cc.recent_workouts) < t.threshold
		ORDER BY t.threshold DESC
	`, trainerID, arrayLiteral).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get client milestones", zap.Error(err))
		return nil, fmt.Errorf("failed to get client milestones: %w", err)
	}

	if rows == nil {
		rows = []repositories.ClientMilestoneRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetTodayStats(ctx context.Context, trainerID uuid.UUID, todayStart time.Time) (*repositories.TodayStats, error) {
	stats := &repositories.TodayStats{}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(DISTINCT w.id) FROM workouts w
			 JOIN training_contracts tc ON tc.client_id = w.user_id
			 WHERE tc.trainer_id = ? AND tc.contract_status = 'active'
			   AND tc.deleted_at IS NULL AND w.deleted_at IS NULL
			   AND w.created_at >= ?
			) as workouts_today,

			(SELECT COUNT(DISTINCT w.user_id) FROM workouts w
			 JOIN training_contracts tc ON tc.client_id = w.user_id
			 WHERE tc.trainer_id = ? AND tc.contract_status = 'active'
			   AND tc.deleted_at IS NULL AND w.deleted_at IS NULL
			   AND w.created_at >= ?
			) as clients_active_today,

			(SELECT COUNT(*) FROM client_readiness_entries cre
			 JOIN training_contracts tc ON tc.client_id = cre.client_id
			 WHERE tc.trainer_id = ? AND tc.contract_status = 'active'
			   AND tc.deleted_at IS NULL AND cre.deleted_at IS NULL
			   AND cre.recorded_at >= ?
			) as readiness_logs_today
	`, trainerID, todayStart, trainerID, todayStart, trainerID, todayStart).
		Row().Scan(&stats.WorkoutsToday, &stats.ClientsActiveToday, &stats.ReadinessLogsToday); err != nil {
		r.logger.ErrorContext(ctx, "Failed to get today stats", zap.Error(err))
		return nil, fmt.Errorf("failed to get today stats: %w", err)
	}

	return stats, nil
}

func (r *GormDashboardRepository) GetClientOverviews(ctx context.Context, trainerID uuid.UUID, weekStart, monthStart time.Time) ([]repositories.ClientOverviewRow, error) {
	var rows []repositories.ClientOverviewRow

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			c.id as client_id,
			c.first_name,
			c.last_name,
			aa.url as profile_image_url,
			COALESCE(week_w.cnt, 0) as workouts_this_week,
			COALESCE(month_w.cnt, 0) as workouts_this_month,
			all_w.last_workout as last_workout_at,
			EXISTS (
				SELECT 1 FROM routines r
				WHERE r.user_id = c.id AND r.created_by = ? AND r.deleted_at IS NULL
			) as has_routine,
			gp.phase as goal_phase,
			COALESCE(adherence.due_cnt, 0) as sessions_due,
			COALESCE(adherence.done_cnt, 0) as sessions_done,
			COALESCE(adherence.missed_cnt, 0) as missed_sessions
		FROM training_contracts tc
		JOIN clients c ON c.id = tc.client_id
		LEFT JOIN account_assets aa ON aa.account_id = c.id AND aa.type = 'profile_image'
		LEFT JOIN LATERAL (
			SELECT COUNT(*) as cnt
			FROM workouts w
			WHERE w.user_id = c.id AND w.deleted_at IS NULL AND w.created_at >= ?
		) week_w ON true
		LEFT JOIN LATERAL (
			SELECT COUNT(*) as cnt
			FROM workouts w
			WHERE w.user_id = c.id AND w.deleted_at IS NULL AND w.created_at >= ?
		) month_w ON true
		LEFT JOIN LATERAL (
			SELECT MAX(w.created_at) as last_workout
			FROM workouts w
			WHERE w.user_id = c.id AND w.deleted_at IS NULL
		) all_w ON true
		LEFT JOIN LATERAL (
			SELECT cgp.phase
			FROM client_goal_phases cgp
			WHERE cgp.client_id = c.id AND cgp.deleted_at IS NULL
			  AND (cgp.start_date IS NULL OR cgp.start_date <= NOW())
			  AND (cgp.end_date IS NULL OR cgp.end_date >= NOW())
			ORDER BY cgp.created_at DESC
			LIMIT 1
		) gp ON true
		LEFT JOIN LATERAL (
			SELECT
				COUNT(*) FILTER (WHERE ss.scheduled_date <= (NOW() AT TIME ZONE COALESCE(pa.client_timezone, 'UTC'))::date) as due_cnt,
				COUNT(*) FILTER (WHERE ss.scheduled_date <= (NOW() AT TIME ZONE COALESCE(pa.client_timezone, 'UTC'))::date AND ss.status = 'done') as done_cnt,
				COUNT(*) FILTER (WHERE ss.scheduled_date < (NOW() AT TIME ZONE COALESCE(pa.client_timezone, 'UTC'))::date AND ss.status = 'planned') as missed_cnt
			FROM scheduled_sessions ss
			JOIN program_assignments pa ON pa.id = ss.assignment_id
			WHERE ss.client_id = c.id AND ss.trainer_id = tc.trainer_id AND ss.deleted_at IS NULL
		) adherence ON true
		WHERE tc.trainer_id = ?
		  AND tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL
		ORDER BY COALESCE(all_w.last_workout, '1970-01-01'::timestamp) DESC
	`, trainerID, weekStart, monthStart, trainerID).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get client overviews", zap.Error(err))
		return nil, fmt.Errorf("failed to get client overviews: %w", err)
	}

	if rows == nil {
		rows = []repositories.ClientOverviewRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetWorkoutActivity(ctx context.Context, trainerID uuid.UUID, since time.Time) ([]repositories.DailyWorkoutCount, error) {
	var rows []repositories.DailyWorkoutCount

	if err := r.db.WithContext(ctx).Raw(`
		SELECT DATE(w.created_at) as date, COUNT(*) as workout_count
		FROM workouts w
		JOIN training_contracts tc ON tc.client_id = w.user_id
		WHERE tc.trainer_id = ? AND tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL AND w.deleted_at IS NULL
		  AND w.created_at >= ?
		GROUP BY DATE(w.created_at)
		ORDER BY date
	`, trainerID, since).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get workout activity", zap.Error(err))
		return nil, fmt.Errorf("failed to get workout activity: %w", err)
	}

	if rows == nil {
		rows = []repositories.DailyWorkoutCount{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetReadinessAlerts(ctx context.Context, trainerID uuid.UUID, since time.Time, maxScore int) ([]repositories.ReadinessAlertRow, error) {
	var rows []repositories.ReadinessAlertRow

	// Get the latest readiness entry per client where any score is <= maxScore.
	if err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (cre.client_id)
			cre.client_id,
			c.first_name,
			c.last_name,
			cre.recorded_at,
			cre.sleep_quality,
			cre.soreness_level as soreness,
			cre.stress_level,
			cre.energy_level
		FROM client_readiness_entries cre
		JOIN training_contracts tc ON tc.client_id = cre.client_id
		JOIN clients c ON c.id = cre.client_id
		WHERE tc.trainer_id = ?
		  AND tc.contract_status = 'active'
		  AND tc.deleted_at IS NULL
		  AND cre.deleted_at IS NULL
		  AND cre.recorded_at >= ?
		  AND (cre.sleep_quality <= ? OR cre.soreness_level <= ? OR cre.stress_level <= ? OR cre.energy_level <= ?)
		ORDER BY cre.client_id, cre.recorded_at DESC
	`, trainerID, since, maxScore, maxScore, maxScore, maxScore).Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to get readiness alerts", zap.Error(err))
		return nil, fmt.Errorf("failed to get readiness alerts: %w", err)
	}

	if rows == nil {
		rows = []repositories.ReadinessAlertRow{}
	}

	return rows, nil
}

func (r *GormDashboardRepository) GetChurnData(ctx context.Context, trainerID uuid.UUID, periodStart, periodEnd time.Time) (*repositories.ChurnData, error) {
	data := &repositories.ChurnData{}

	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(DISTINCT tc.client_id) FROM training_contracts tc
			 WHERE tc.trainer_id = ? AND tc.contract_status = 'active' AND tc.deleted_at IS NULL
			   AND tc.created_at >= ? AND tc.created_at < ?
			) as new_clients,

			(SELECT COUNT(DISTINCT tc.client_id) FROM training_contracts tc
			 WHERE tc.trainer_id = ? AND tc.deleted_at IS NULL
			   AND tc.contract_status IN ('cancelled', 'expired')
			   AND tc.updated_at >= ? AND tc.updated_at < ?
			) as churned_clients
	`, trainerID, periodStart, periodEnd, trainerID, periodStart, periodEnd).
		Row().Scan(&data.NewClients, &data.ChurnedClients); err != nil {
		r.logger.ErrorContext(ctx, "Failed to get churn data", zap.Error(err))
		return nil, fmt.Errorf("failed to get churn data: %w", err)
	}

	return data, nil
}
