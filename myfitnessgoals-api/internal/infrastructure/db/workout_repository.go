package db

import (
	"context"
	"errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type GormWorkoutRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewWorkoutRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.WorkoutRepository {
	return &GormWorkoutRepository{db: db, logger: logger}
}

func (repo *GormWorkoutRepository) CreateWorkout(ctx context.Context, workout *entities.Workout) error {
	dbTemplate := toDbWorkout(workout)

	if err := repo.db.WithContext(ctx).Create(dbTemplate).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create workout",
			zap.String("workout_id", workout.Id.String()),
			zap.String("title", workout.Title),
			zap.Error(err))
		return err
	}

	return nil
}

// CreateWorkoutAndCompleteSession atomically inserts the workout and updates
// the (already entity.Complete()-mutated) scheduled session in one
// transaction, so a workout is never created without its session link, or
// vice versa.
func (repo *GormWorkoutRepository) CreateWorkoutAndCompleteSession(ctx context.Context, workout *entities.Workout, session *entities.ScheduledSession) error {
	dbWorkout := toDbWorkout(workout)
	dbSession := toDbScheduledSession(session)

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(dbWorkout).Error; err != nil {
			return err
		}
		if err := tx.Model(&ScheduledSession{}).Where("id = ?", dbSession.Id).Updates(map[string]interface{}{
			"status":               dbSession.Status,
			"completed_workout_id": dbSession.CompletedWorkoutId,
			"updated_at":           dbSession.UpdatedAt,
		}).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create workout and complete scheduled session",
			zap.String("workout_id", workout.Id.String()),
			zap.String("session_id", session.Id.String()),
			zap.Error(err))
	}
	return err
}

func (repo *GormWorkoutRepository) Sync(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool,
	userId uuid.UUID,
	userType string) ([]entities.Workout, error) {

	var dbWorkouts []Workout

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "").
		IsDeleted(isDeleted, "")

	if userType == "trainer" {
		// Restrict trainer workout sync to workouts whose routine_id points to a routine created by the current trainer
		builder.db = builder.db.Where(
			"routine_id IN (SELECT id FROM routines WHERE created_by = ?)",
			userId)
	} else {
		builder.db = builder.db.Where("user_id = ?", userId)
	}

	if err := builder.db.
		Preload("Exercises", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.Sets", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.ExerciseTemplate").
		Order("updated_at ASC").
		Limit(chunk).
		Find(&dbWorkouts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync workouts",
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	workouts := toWorkouts(dbWorkouts)
	return workouts, nil
}

func (repo *GormWorkoutRepository) GetWorkout(ctx context.Context, id uuid.UUID) (*entities.Workout, error) {
	var dbWorkout Workout

	if err := repo.db.WithContext(ctx).
		Preload("Exercises", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.Sets", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.ExerciseTemplate").
		Where("id = ?", id).
		First(&dbWorkout).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get workout",
			zap.String("workout_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	workout := toWorkout(&dbWorkout)
	return workout, nil
}

func (repo *GormWorkoutRepository) UpdateWorkout(ctx context.Context, workout *entities.Workout) error {
	dbWorkout := toDbWorkout(workout)

	// Start a transaction to ensure all updates are atomic
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Update the workout itself
		if err := tx.Model(dbWorkout).Updates(map[string]interface{}{
			"title":       dbWorkout.Title,
			"description": dbWorkout.Description,
			"user_id":     dbWorkout.UserId,
			"start_time":  dbWorkout.StartTime,
			"end_time":    dbWorkout.EndTime,
			"updated_at":  dbWorkout.UpdatedAt,
		}).Error; err != nil {
			repo.logger.ErrorContext(ctx, "Failed to update workout",
				zap.String("workout_id", workout.Id.String()),
				zap.Error(err))
			return err
		}

		// 2. Save all exercises (including new, updated, and soft-deleted ones)
		for i := range dbWorkout.Exercises {
			exercise := &dbWorkout.Exercises[i]

			// Use explicit field map to ensure deleted_at is always persisted
			result := tx.Model(exercise).Select("*").Updates(map[string]interface{}{
				"index":                exercise.Index,
				"title":                exercise.Title,
				"notes":                exercise.Notes,
				"rest_seconds":         exercise.RestSeconds,
				"routine_id":           exercise.RoutineId,
				"workout_id":           exercise.WorkoutId,
				"exercise_template_id": exercise.ExerciseTemplateId,
				"updated_at":           exercise.UpdatedAt,
				"deleted_at":           exercise.DeletedAt,
			})
			if result.Error != nil {
				repo.logger.ErrorContext(ctx, "Failed to save exercise in workout update",
					zap.String("workout_id", workout.Id.String()),
					zap.String("exercise_id", exercise.Id.String()),
					zap.Error(result.Error))
				return result.Error
			}
			// New exercise — insert it
			if result.RowsAffected == 0 {
				if err := tx.Omit("Sets").Create(exercise).Error; err != nil {
					repo.logger.ErrorContext(ctx, "Failed to create exercise in workout update",
						zap.String("workout_id", workout.Id.String()),
						zap.String("exercise_id", exercise.Id.String()),
						zap.Error(err))
					return err
				}
			}

			// 3. Save all sets for this exercise
			for j := range exercise.Sets {
				set := exercise.Sets[j]

				// Use Updates with explicit field selection to handle zero values and nil pointers correctly
				result := tx.Model(set).Select("*").Updates(map[string]interface{}{
					"index":                set.Index,
					"type":                 set.Type,
					"exercise_id":          set.ExerciseId,
					"load_in_grams":        set.LoadInGrams,
					"reps":                 set.Reps,
					"distance_millimeters": set.DistanceInMillimeters,
					"duration_seconds":     set.DurationSeconds,
					"rpe":                  set.RPE,
					"updated_at":           set.UpdatedAt,
					"deleted_at":           set.DeletedAt,
				})
				if result.Error != nil {
					repo.logger.ErrorContext(ctx, "Failed to save set in workout update",
						zap.String("workout_id", workout.Id.String()),
						zap.String("exercise_id", exercise.Id.String()),
						zap.String("set_id", set.Id.String()),
						zap.Error(result.Error))
					return result.Error
				}
				// New set — insert it
				if result.RowsAffected == 0 {
					if err := tx.Create(set).Error; err != nil {
						repo.logger.ErrorContext(ctx, "Failed to create set in workout update",
							zap.String("workout_id", workout.Id.String()),
							zap.String("exercise_id", exercise.Id.String()),
							zap.String("set_id", set.Id.String()),
							zap.Error(err))
						return err
					}
				}
			}
		}

		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Workout update transaction failed",
			zap.String("workout_id", workout.Id.String()),
			zap.Error(err))
	}
	return err
}

func (repo *GormWorkoutRepository) GetLastByRoutineAndUser(ctx context.Context, routineId, userId uuid.UUID) (*entities.Workout, error) {
	var dbWorkout Workout

	err := repo.db.WithContext(ctx).
		Preload("Exercises", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.Sets", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.ExerciseTemplate").
		Where("routine_id = ? AND user_id = ? AND deleted_at IS NULL", routineId, userId).
		Order("start_time DESC").
		First(&dbWorkout).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		repo.logger.ErrorContext(ctx, "Failed to get last workout by routine and user",
			zap.String("routine_id", routineId.String()),
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, err
	}

	workout := toWorkout(&dbWorkout)
	return workout, nil
}

func (repo *GormWorkoutRepository) DeleteWorkout(ctx context.Context, id uuid.UUID) (int, error) {
	reopened := 0

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", id).Delete(&Workout{}).Error; err != nil {
			return err
		}
		// A session completed by this workout would otherwise stay "done" and
		// point at a deleted workout. Reopening it makes it planned again (or
		// missed, if its date has passed) so the client can still do it.
		res := tx.Model(&ScheduledSession{}).
			Where("completed_workout_id = ? AND deleted_at IS NULL", id).
			Updates(map[string]interface{}{
				"status":               string(entities.ScheduledSessionPlanned),
				"completed_workout_id": nil,
				"updated_at":           time.Now().UTC(),
			})
		if res.Error != nil {
			return res.Error
		}
		reopened = int(res.RowsAffected)
		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete workout",
			zap.String("workout_id", id.String()),
			zap.Error(err))
	}
	return reopened, err
}

func (repo *GormWorkoutRepository) GetPaginated(
	ctx context.Context,
	userId uuid.UUID,
	page, pageSize int,
	search string,
	dateFrom, dateTo *time.Time) ([]entities.Workout, int64, error) {

	var dbWorkouts []Workout

	builder := NewQueryBuilder(repo.db.WithContext(ctx))

	// Filter by user ID - workouts belong to specific user
	builder.db = builder.db.Where("user_id = ?", userId)

	// Only show non-deleted workouts
	isDeleted := false
	builder.IsDeleted(&isDeleted, "")

	// Apply search filter if provided
	if search != "" {
		searchPattern := "%" + search + "%"
		builder.db = builder.db.Where("title ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	// Apply date range filters by start_time (the actual workout date)
	if dateFrom != nil {
		builder.db = builder.db.Where("start_time >= ?", *dateFrom)
	}
	if dateTo != nil {
		builder.db = builder.db.Where("start_time <= ?", *dateTo)
	}

	// Get total count before pagination
	paginationInfo, err := builder.GetPaginationInfo(&Workout{})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get pagination info for workouts",
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, 0, err
	}

	// Apply pagination and ordering
	if err := builder.
		Paginate(page, pageSize).
		db.
		Preload("Exercises", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.Sets", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.ExerciseTemplate").
		Order("start_time DESC").
		Find(&dbWorkouts).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get paginated workouts",
			zap.String("user_id", userId.String()),
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	workouts := toWorkouts(dbWorkouts)
	return workouts, paginationInfo.TotalItems, nil
}

func (repo *GormWorkoutRepository) ExistsByUserAndStartTime(ctx context.Context, userId uuid.UUID, startTimes []time.Time) (map[time.Time]bool, error) {
	var results []struct{ StartTime time.Time }

	if err := repo.db.WithContext(ctx).
		Model(&Workout{}).
		Select("start_time").
		Where("user_id = ? AND start_time = ANY(?) AND deleted_at IS NULL", userId, pq.Array(startTimes)).
		Scan(&results).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check existing workouts by start time",
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, err
	}

	out := make(map[time.Time]bool, len(results))
	for _, r := range results {
		out[r.StartTime.UTC()] = true
	}
	return out, nil
}

func (repo *GormWorkoutRepository) BulkCreateWorkouts(ctx context.Context, workouts []*entities.Workout) error {
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, w := range workouts {
			dbW := toDbWorkout(w)
			if err := tx.Create(dbW).Error; err != nil {
				repo.logger.ErrorContext(ctx, "Failed to create workout in bulk import",
					zap.String("workout_id", w.Id.String()),
					zap.String("title", w.Title),
					zap.Error(err))
				return err
			}
		}
		return nil
	})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Bulk create workouts transaction failed", zap.Error(err))
	}
	return err
}
