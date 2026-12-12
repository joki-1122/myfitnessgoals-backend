package db

import (
	"context"
	"fmt"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type GormAnalyticsRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewAnalyticsRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.AnalyticsRepository {
	return &GormAnalyticsRepository{db: db, logger: logger}
}

func (r *GormAnalyticsRepository) GetClientWorkouts(ctx context.Context, clientID uuid.UUID, trainerID *uuid.UUID, from, to time.Time) ([]repositories.ClientWorkoutRow, error) {
	var rows []repositories.ClientWorkoutRow

	query := r.db.WithContext(ctx).
		Table("workouts w").
		Select(`
			w.id AS workout_id,
			w.routine_id AS routine_id,
			w.start_time AS workout_start_at,
			w.end_time AS workout_end_at,
			w.created_at AS workout_created_at,
			EXISTS (
				SELECT 1 FROM exercises e
				WHERE e.workout_id = w.id AND e.deleted_at IS NULL
			) AS has_active_exercise`).
		Where("w.user_id = ? AND w.deleted_at IS NULL", clientID)

	if trainerID != nil {
		// No r.deleted_at filter: workouts outlive the routine they were performed
		// from (#338), so deleting a routine must not erase the client's history
		// from the trainer's analytics.
		query = query.Joins("JOIN routines r ON r.id = w.routine_id").
			Where("r.created_by = ?", *trainerID)
	}

	if !from.IsZero() {
		query = query.Where("w.created_at >= ?", from)
	}
	if !to.IsZero() {
		query = query.Where("w.created_at <= ?", to)
	}

	if err := query.Order("w.created_at ASC").Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to query client workouts for analytics",
			zap.String("client_id", clientID.String()),
			zap.Error(err))
		return nil, fmt.Errorf("query client workouts: %w", err)
	}

	if rows == nil {
		rows = []repositories.ClientWorkoutRow{}
	}

	return rows, nil
}

// GetClientHistorySummaryStats computes the training history summary totals
// as a single SQL aggregate instead of fetching per-workout rows, so an
// on-demand summary request doesn't materialize a client's full workout
// history (the exact cost this endpoint exists to avoid -- see #295).
//
// Trainer access is authorized by the caller via the active-contract check
// (authorizeTrainerForClient), not by routine ownership -- unlike
// GetClientWorkouts/GetClientExerciseRows/GetClientSetRows, this method
// takes no trainerID and never scopes by `routines.created_by`. Scoping by
// routine ownership here would silently drop freeform workouts and workouts
// under routines authored by a different trainer, producing different totals
// for the trainer than for the client themselves.
func (r *GormAnalyticsRepository) GetClientHistorySummaryStats(ctx context.Context, clientID uuid.UUID, from, to time.Time) (repositories.ClientHistorySummaryStats, error) {
	var stats repositories.ClientHistorySummaryStats

	query := `
		WITH scoped_workouts AS (
			SELECT
				w.routine_id,
				w.start_time,
				w.end_time,
				EXISTS (
					SELECT 1 FROM exercises e
					WHERE e.workout_id = w.id AND e.deleted_at IS NULL
				) AS has_active_exercise,
				(
					SELECT COUNT(*) FROM exercises e
					WHERE e.workout_id = w.id AND e.deleted_at IS NULL
				) AS exercise_count,
				(
					SELECT COUNT(*) FROM sets s
					JOIN exercises e ON e.id = s.exercise_id AND e.deleted_at IS NULL
					WHERE e.workout_id = w.id AND s.deleted_at IS NULL
				) AS completed_sets,
				(
					SELECT COUNT(*) FROM sets rs
					JOIN exercises re ON re.id = rs.exercise_id AND re.deleted_at IS NULL
					WHERE re.routine_id = w.routine_id AND rs.deleted_at IS NULL
				) AS planned_sets
			FROM workouts w
			WHERE w.user_id = ? AND w.deleted_at IS NULL`

	// Filter on the workout's performed time (start_time), falling back to
	// created_at only when start_time is unset -- mirrors
	// workoutTimeForAggregation's fallback order in the service layer, so a
	// backdated or imported workout lands in the same week/month bucket here
	// as it does in the trends/history views (start_time is nullable, see
	// migration 20251017101212_add_workouts.up.sql).
	args := []interface{}{clientID}
	if !from.IsZero() {
		query += " AND COALESCE(w.start_time, w.created_at) >= ?"
		args = append(args, from)
	}
	if !to.IsZero() {
		query += " AND COALESCE(w.start_time, w.created_at) <= ?"
		args = append(args, to)
	}

	query += `
		)
		SELECT
			COUNT(*) FILTER (WHERE has_active_exercise) AS total_workouts,
			COALESCE(SUM(exercise_count) FILTER (WHERE has_active_exercise), 0) AS total_exercises,
			COALESCE(SUM(EXTRACT(EPOCH FROM (end_time - start_time)) / 60.0)
				FILTER (WHERE has_active_exercise AND end_time > start_time), 0) AS total_duration_minutes,
			COUNT(*) FILTER (WHERE has_active_exercise AND end_time > start_time) AS duration_sample_count,
			COALESCE(SUM(completed_sets)
				FILTER (WHERE has_active_exercise AND routine_id IS NOT NULL AND planned_sets > 0), 0) AS completed_sets,
			COALESCE(SUM(planned_sets)
				FILTER (WHERE has_active_exercise AND routine_id IS NOT NULL AND planned_sets > 0), 0) AS planned_sets
		FROM scoped_workouts`

	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&stats).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to query client history summary stats",
			zap.String("client_id", clientID.String()),
			zap.Error(err))
		return repositories.ClientHistorySummaryStats{}, fmt.Errorf("query client history summary stats: %w", err)
	}

	return stats, nil
}

func (r *GormAnalyticsRepository) GetClientExerciseRows(ctx context.Context, clientID uuid.UUID, trainerID *uuid.UUID, from, to time.Time, exerciseTemplateIDs []uuid.UUID) ([]repositories.ClientExerciseRow, error) {
	var rows []repositories.ClientExerciseRow

	query := r.db.WithContext(ctx).
		Table("exercises e").
		Select(`
			w.id AS workout_id,
			w.routine_id AS routine_id,
			w.start_time AS workout_start_at,
			w.end_time AS workout_end_at,
			w.created_at AS workout_created_at,
			e.id AS exercise_id,
			et.id AS exercise_template_id,
			et.name_en AS exercise_template_name_en,
			et.name_hr AS exercise_template_name_hr,
			et.modality AS modality,
			et.primary_muscle_groups AS primary_muscle_groups,
			et.secondary_muscle_groups AS secondary_muscle_groups`).
		Joins("JOIN workouts w ON w.id = e.workout_id AND w.deleted_at IS NULL").
		Joins("JOIN exercise_templates et ON et.id = e.exercise_template_id AND et.deleted_at IS NULL")

	if trainerID != nil {
		// No r.deleted_at filter: workouts outlive the routine they were performed
		// from (#338), so deleting a routine must not erase the client's history
		// from the trainer's analytics.
		query = query.Joins("JOIN routines r ON r.id = w.routine_id").
			Where("r.created_by = ?", *trainerID)
	}

	query = query.Where("w.user_id = ? AND e.deleted_at IS NULL", clientID)

	if !from.IsZero() {
		query = query.Where("w.created_at >= ?", from)
	}
	if !to.IsZero() {
		query = query.Where("w.created_at <= ?", to)
	}
	if len(exerciseTemplateIDs) > 0 {
		query = query.Where("et.id IN ?", exerciseTemplateIDs)
	}

	if err := query.Order("w.created_at ASC, e.index ASC, e.created_at ASC").Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to query client exercises for analytics",
			zap.String("client_id", clientID.String()),
			zap.Int("exercise_filter_count", len(exerciseTemplateIDs)),
			zap.Error(err))
		return nil, fmt.Errorf("query client exercise rows: %w", err)
	}

	if rows == nil {
		rows = []repositories.ClientExerciseRow{}
	}

	return rows, nil
}

func (r *GormAnalyticsRepository) GetClientSetRows(ctx context.Context, clientID uuid.UUID, trainerID *uuid.UUID, from, to time.Time, exerciseTemplateIDs []uuid.UUID) ([]repositories.ClientSetRow, error) {
	var rows []repositories.ClientSetRow

	query := r.db.WithContext(ctx).
		Table("sets s").
		Select(`
			w.id AS workout_id,
			w.title AS workout_title,
			w.routine_id AS routine_id,
			w.start_time AS workout_start_at,
			w.end_time AS workout_end_at,
			w.created_at AS workout_created_at,
			e.id AS exercise_id,
			et.id AS exercise_template_id,
			et.name_en AS exercise_template_name,
			et.name_en AS exercise_template_name_en,
			et.name_hr AS exercise_template_name_hr,
			et.modality AS modality,
			et.primary_muscle_groups AS primary_muscle_groups,
			et.secondary_muscle_groups AS secondary_muscle_groups,
			s.index AS set_index,
			s.type AS set_type,
			s.load_in_grams AS load_in_grams,
			s.reps AS reps,
			s.distance_millimeters AS distance_millimeters,
			s.duration_seconds AS duration_seconds,
			s.rpe AS rpe`).
		Joins("JOIN exercises e ON e.id = s.exercise_id AND e.deleted_at IS NULL").
		Joins("JOIN workouts w ON w.id = e.workout_id AND w.deleted_at IS NULL").
		Joins("JOIN exercise_templates et ON et.id = e.exercise_template_id AND et.deleted_at IS NULL")

	if trainerID != nil {
		// No r.deleted_at filter: workouts outlive the routine they were performed
		// from (#338), so deleting a routine must not erase the client's history
		// from the trainer's analytics.
		query = query.Joins("JOIN routines r ON r.id = w.routine_id").
			Where("r.created_by = ?", *trainerID)
	}

	query = query.Where("w.user_id = ? AND s.deleted_at IS NULL", clientID)

	if !from.IsZero() {
		query = query.Where("w.created_at >= ?", from)
	}
	if !to.IsZero() {
		query = query.Where("w.created_at <= ?", to)
	}
	if len(exerciseTemplateIDs) > 0 {
		query = query.Where("et.id IN ?", exerciseTemplateIDs)
	}

	if err := query.Order("w.created_at ASC, e.index ASC, s.index ASC, s.created_at ASC").Scan(&rows).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to query client sets for analytics",
			zap.String("client_id", clientID.String()),
			zap.Int("exercise_filter_count", len(exerciseTemplateIDs)),
			zap.Error(err))
		return nil, fmt.Errorf("query client set rows: %w", err)
	}

	if rows == nil {
		rows = []repositories.ClientSetRow{}
	}

	return rows, nil
}

func (r *GormAnalyticsRepository) ListActiveContractClientIDsMissingBodyMeasurementSince(ctx context.Context, cutoff time.Time) ([]uuid.UUID, error) {
	var clientIDs []uuid.UUID

	// Eligibility for the weekly measurement reminder:
	//   * the client's active training contract has existed for ≥7 days, so
	//     brand-new clients are not pinged before they have a chance to
	//     orient (`tc.start_date <= cutoff`),
	//   * the client account itself is not soft-deleted -- orphan active
	//     contracts whose client row was soft-deleted must NOT receive a
	//     push to whatever device tokens still exist,
	//   * no client_body_measurements row was recorded since the cutoff,
	//   * the client has either never been reminded, or has logged a
	//     measurement since the last reminder (engagement reset). Without
	//     this gate the cron would ping the same disengaged client every
	//     Monday forever, training them to disable notifications.
	query := r.db.WithContext(ctx).
		Table("training_contracts tc").
		Distinct("tc.client_id").
		Joins("JOIN clients c ON c.id = tc.client_id AND c.deleted_at IS NULL").
		Joins(`
			LEFT JOIN client_body_measurements cbm
				ON cbm.client_id = tc.client_id
				AND cbm.deleted_at IS NULL
				AND cbm.recorded_at >= ?
		`, cutoff.UTC()).
		Where("tc.contract_status = ?", "active").
		Where("tc.deleted_at IS NULL").
		Where("tc.start_date <= ?", cutoff.UTC()).
		Where("cbm.id IS NULL").
		Where(`
			c.last_measurement_reminder_at IS NULL
			OR EXISTS (
				SELECT 1 FROM client_body_measurements cbm_after
				WHERE cbm_after.client_id = c.id
				  AND cbm_after.deleted_at IS NULL
				  AND cbm_after.recorded_at > c.last_measurement_reminder_at
			)
		`)

	if err := query.Pluck("tc.client_id", &clientIDs).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to list active-contract clients missing recent body measurements",
			zap.Time("cutoff", cutoff.UTC()),
			zap.Error(err))
		return nil, fmt.Errorf("list active-contract clients missing body measurements since cutoff: %w", err)
	}

	if clientIDs == nil {
		clientIDs = []uuid.UUID{}
	}

	return clientIDs, nil
}

func (r *GormAnalyticsRepository) MarkMeasurementReminderSent(ctx context.Context, clientIDs []uuid.UUID, sentAt time.Time) error {
	if len(clientIDs) == 0 {
		return nil
	}

	result := r.db.WithContext(ctx).
		Table("clients").
		Where("id IN ?", clientIDs).
		Update("last_measurement_reminder_at", sentAt.UTC())
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to mark measurement reminders sent",
			zap.Int("client_count", len(clientIDs)),
			zap.Error(result.Error))
		return fmt.Errorf("mark measurement reminders sent: %w", result.Error)
	}
	return nil
}

func (r *GormAnalyticsRepository) CreateClientBodyMeasurement(ctx context.Context, measurement *entities.ClientBodyMeasurement) error {
	dbEntity := &ClientBodyMeasurement{
		Id:               measurement.ID,
		ClientId:         measurement.ClientID,
		RecordedBy:       measurement.RecordedBy,
		RecordedAt:       measurement.RecordedAt,
		WeightInGrams:    measurement.WeightInGrams,
		WaistMillimeters: measurement.WaistMillimeters,
		HipMillimeters:   measurement.HipMillimeters,
		BodyFatPercent:   measurement.BodyFatPercent,
		Notes:            measurement.Notes,
		CreatedAt:        measurement.CreatedAt,
		UpdatedAt:        measurement.UpdatedAt,
		DeletedAt:        measurement.DeletedAt,
	}

	if err := r.db.WithContext(ctx).Create(dbEntity).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to create client body measurement", zap.Error(err))
		return fmt.Errorf("create client body measurement: %w", err)
	}

	return nil
}

func (r *GormAnalyticsRepository) ListClientBodyMeasurements(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int) ([]entities.ClientBodyMeasurement, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}

	query := r.db.WithContext(ctx).
		Model(&ClientBodyMeasurement{}).
		Where("client_id = ? AND deleted_at IS NULL", clientID)

	if from != nil {
		query = query.Where("recorded_at >= ?", from.UTC())
	}
	if to != nil {
		query = query.Where("recorded_at <= ?", to.UTC())
	}

	var dbEntities []ClientBodyMeasurement
	if err := query.Order("recorded_at DESC").Limit(limit).Find(&dbEntities).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to list client body measurements", zap.Error(err))
		return nil, fmt.Errorf("list client body measurements: %w", err)
	}

	result := make([]entities.ClientBodyMeasurement, 0, len(dbEntities))
	for i := range dbEntities {
		result = append(result, entities.ClientBodyMeasurement{
			ID:               dbEntities[i].Id,
			ClientID:         dbEntities[i].ClientId,
			RecordedBy:       dbEntities[i].RecordedBy,
			RecordedAt:       dbEntities[i].RecordedAt,
			WeightInGrams:    dbEntities[i].WeightInGrams,
			WaistMillimeters: dbEntities[i].WaistMillimeters,
			HipMillimeters:   dbEntities[i].HipMillimeters,
			BodyFatPercent:   dbEntities[i].BodyFatPercent,
			Notes:            dbEntities[i].Notes,
			CreatedAt:        dbEntities[i].CreatedAt,
			UpdatedAt:        dbEntities[i].UpdatedAt,
			DeletedAt:        dbEntities[i].DeletedAt,
		})
	}

	return result, nil
}

func (r *GormAnalyticsRepository) CreateClientReadinessEntry(ctx context.Context, readiness *entities.ClientReadinessEntry) error {
	dbEntity := &ClientReadinessEntry{
		Id:            readiness.ID,
		ClientId:      readiness.ClientID,
		RecordedBy:    readiness.RecordedBy,
		SleepQuality:  readiness.SleepQuality,
		SorenessLevel: readiness.SorenessLevel,
		StressLevel:   readiness.StressLevel,
		EnergyLevel:   readiness.EnergyLevel,
		Notes:         readiness.Notes,
		RecordedAt:    readiness.RecordedAt,
		CreatedAt:     readiness.CreatedAt,
		UpdatedAt:     readiness.UpdatedAt,
		DeletedAt:     readiness.DeletedAt,
	}

	if err := r.db.WithContext(ctx).Create(dbEntity).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to create client readiness entry", zap.Error(err))
		return fmt.Errorf("create client readiness entry: %w", err)
	}

	return nil
}

func (r *GormAnalyticsRepository) ListClientReadinessEntries(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int) ([]entities.ClientReadinessEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}

	query := r.db.WithContext(ctx).
		Model(&ClientReadinessEntry{}).
		Where("client_id = ? AND deleted_at IS NULL", clientID)

	if from != nil {
		query = query.Where("recorded_at >= ?", from.UTC())
	}
	if to != nil {
		query = query.Where("recorded_at <= ?", to.UTC())
	}

	var dbEntities []ClientReadinessEntry
	if err := query.Order("recorded_at DESC").Limit(limit).Find(&dbEntities).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to list client readiness entries", zap.Error(err))
		return nil, fmt.Errorf("list client readiness entries: %w", err)
	}

	result := make([]entities.ClientReadinessEntry, 0, len(dbEntities))
	for i := range dbEntities {
		result = append(result, entities.ClientReadinessEntry{
			ID:            dbEntities[i].Id,
			ClientID:      dbEntities[i].ClientId,
			RecordedBy:    dbEntities[i].RecordedBy,
			SleepQuality:  dbEntities[i].SleepQuality,
			SorenessLevel: dbEntities[i].SorenessLevel,
			StressLevel:   dbEntities[i].StressLevel,
			EnergyLevel:   dbEntities[i].EnergyLevel,
			Notes:         dbEntities[i].Notes,
			RecordedAt:    dbEntities[i].RecordedAt,
			CreatedAt:     dbEntities[i].CreatedAt,
			UpdatedAt:     dbEntities[i].UpdatedAt,
			DeletedAt:     dbEntities[i].DeletedAt,
		})
	}

	return result, nil
}

func (r *GormAnalyticsRepository) CreateClientGoalPhase(ctx context.Context, goalPhase *entities.ClientGoalPhase) error {
	dbEntity := &ClientGoalPhase{
		Id:        goalPhase.ID,
		ClientId:  goalPhase.ClientID,
		CreatedBy: goalPhase.CreatedBy,
		Phase:     goalPhase.Phase,
		StartDate: goalPhase.StartDate,
		EndDate:   goalPhase.EndDate,
		Notes:     goalPhase.Notes,
		CreatedAt: goalPhase.CreatedAt,
		UpdatedAt: goalPhase.UpdatedAt,
		DeletedAt: goalPhase.DeletedAt,
	}

	if err := r.db.WithContext(ctx).Create(dbEntity).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to create client goal phase", zap.Error(err))
		return fmt.Errorf("create client goal phase: %w", err)
	}

	return nil
}

func (r *GormAnalyticsRepository) ListClientGoalPhases(ctx context.Context, clientID uuid.UUID, activeOn *time.Time) ([]entities.ClientGoalPhase, error) {
	query := r.db.WithContext(ctx).
		Model(&ClientGoalPhase{}).
		Where("client_id = ? AND deleted_at IS NULL", clientID)

	if activeOn != nil {
		at := time.Date(activeOn.Year(), activeOn.Month(), activeOn.Day(), 0, 0, 0, 0, time.UTC)
		query = query.Where("start_date <= ?", at).
			Where("end_date IS NULL OR end_date >= ?", at)
	}

	var dbEntities []ClientGoalPhase
	if err := query.Order("start_date DESC").Find(&dbEntities).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to list client goal phases", zap.Error(err))
		return nil, fmt.Errorf("list client goal phases: %w", err)
	}

	result := make([]entities.ClientGoalPhase, 0, len(dbEntities))
	for i := range dbEntities {
		result = append(result, entities.ClientGoalPhase{
			ID:        dbEntities[i].Id,
			ClientID:  dbEntities[i].ClientId,
			CreatedBy: dbEntities[i].CreatedBy,
			Phase:     dbEntities[i].Phase,
			StartDate: dbEntities[i].StartDate,
			EndDate:   dbEntities[i].EndDate,
			Notes:     dbEntities[i].Notes,
			CreatedAt: dbEntities[i].CreatedAt,
			UpdatedAt: dbEntities[i].UpdatedAt,
			DeletedAt: dbEntities[i].DeletedAt,
		})
	}

	return result, nil
}

var _ repositories.AnalyticsRepository = (*GormAnalyticsRepository)(nil)
