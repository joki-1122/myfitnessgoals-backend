package db

import (
	"context"
	"errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"time"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type GormRoutineRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewRoutineRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.RoutineRepository {
	return &GormRoutineRepository{db: db, logger: logger}
}

func (repo *GormRoutineRepository) CreateRoutine(ctx context.Context, routine *entities.Routine) error {
	dbTemplate := toDbRoutine(routine)

	if err := repo.db.WithContext(ctx).Create(dbTemplate).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create routine",
			zap.String("routine_id", routine.Id.String()),
			zap.String("title", routine.Title),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormRoutineRepository) Sync(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool,
	userId uuid.UUID,
	userType string) ([]entities.Routine, error) {

	var dbRoutines []Routine

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "").
		IsDeleted(isDeleted, "")

	if userType == "trainer" {
		builder.db = builder.db.Where("created_by = ?", userId)
	} else {
		builder.db = builder.db.Where("user_id = ? OR created_by = ?", userId, userId)
	}

	// NOTE: program-member routine copies (program_id set) ARE synced here so the
	// device has the blueprints its scheduled sessions reference. They are excluded
	// from the standalone "My Routines" LIST (GetPaginated) and filtered out of the
	// routine list in the apps by program_id. Excluding them from sync would leave
	// their already-synced exercises/sets as dangling references.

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
		Find(&dbRoutines).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync routines",
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	routines := toRoutines(dbRoutines)
	return routines, nil
}

func (repo *GormRoutineRepository) GetRoutine(ctx context.Context, id uuid.UUID) (*entities.Routine, error) {
	var dbRoutine Routine

	if err := repo.db.WithContext(ctx).
		Preload("Exercises", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.Sets", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.ExerciseTemplate").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&dbRoutine).Error; err != nil {
		// Deleted routines are a normal client state (e.g. an offline edit of a
		// routine deleted on another device), so surface a 404, not a 500.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(apperrors.ErrRoutineNotFound, "routine_not_found")
		}
		repo.logger.ErrorContext(ctx, "Failed to get routine",
			zap.String("routine_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	routine := toRoutine(&dbRoutine)
	return routine, nil
}

// GetRoutines batch-fetches routines by id in a single query, avoiding an
// N+1 round trip when a caller (e.g. program assignment) needs several
// routines at once.
func (repo *GormRoutineRepository) GetRoutines(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*entities.Routine, error) {
	result := make(map[uuid.UUID]*entities.Routine, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	var dbRoutines []Routine
	if err := repo.db.WithContext(ctx).
		Preload("Exercises", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.Sets", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("Exercises.ExerciseTemplate").
		Where("id IN ?", ids).
		Find(&dbRoutines).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to batch get routines",
			zap.Int("count", len(ids)),
			zap.Error(err))
		return nil, err
	}

	for i := range dbRoutines {
		routine := toRoutine(&dbRoutines[i])
		result[routine.Id] = routine
	}
	return result, nil
}

func (repo *GormRoutineRepository) UpdateRoutine(ctx context.Context, routine *entities.Routine) error {
	dbRoutine := toDbRoutine(routine)

	// Start a transaction to ensure all updates are atomic
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Update the routine itself
		if err := tx.Model(dbRoutine).Updates(map[string]interface{}{
			"title":      dbRoutine.Title,
			"user_id":    dbRoutine.UserId,
			"updated_at": dbRoutine.UpdatedAt,
		}).Error; err != nil {
			repo.logger.ErrorContext(ctx, "Failed to update routine",
				zap.String("routine_id", routine.Id.String()),
				zap.Error(err))
			return err
		}

		// 2. Save all exercises (including new, updated, and soft-deleted ones)
		for i := range dbRoutine.Exercises {
			exercise := &dbRoutine.Exercises[i]

			// Use explicit field map to ensure deleted_at is always persisted
			// GORM's Save() may not reliably include deleted_at in the ON CONFLICT UPDATE SET clause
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
				repo.logger.ErrorContext(ctx, "Failed to save exercise in routine update",
					zap.String("routine_id", routine.Id.String()),
					zap.String("exercise_id", exercise.Id.String()),
					zap.Error(result.Error))
				return result.Error
			}
			// New exercise — insert it
			if result.RowsAffected == 0 {
				if err := tx.Omit("Sets").Create(exercise).Error; err != nil {
					repo.logger.ErrorContext(ctx, "Failed to create exercise in routine update",
						zap.String("routine_id", routine.Id.String()),
						zap.String("exercise_id", exercise.Id.String()),
						zap.Error(err))
					return err
				}
			}

			// 3. Save all sets for this exercise
			for j := range exercise.Sets {
				set := exercise.Sets[j]

				// Use Updates with explicit field selection to handle zero values and nil pointers correctly
				// GORM's Save() doesn't properly update pointer fields to zero/nil values
				result := tx.Model(set).Select("*").Updates(setUpdateFields(set))
				if result.Error != nil {
					repo.logger.ErrorContext(ctx, "Failed to save set in routine update",
						zap.String("routine_id", routine.Id.String()),
						zap.String("exercise_id", exercise.Id.String()),
						zap.String("set_id", set.Id.String()),
						zap.Error(result.Error))
					return result.Error
				}
				// New set — insert it
				if result.RowsAffected == 0 {
					if err := tx.Create(set).Error; err != nil {
						repo.logger.ErrorContext(ctx, "Failed to create set in routine update",
							zap.String("routine_id", routine.Id.String()),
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
		repo.logger.ErrorContext(ctx, "Routine update transaction failed",
			zap.String("routine_id", routine.Id.String()),
			zap.Error(err))
	}
	return err
}

// DeleteRoutine soft-deletes the routine together with its exercises and sets.
// A soft delete (rather than a row delete) is required because workouts keep a
// routine_id FK to their source routine, and because mobile sync discovers
// removals through the `deleted_at IS NOT NULL` pass. Bumping updated_at puts
// the rows into the next sync window.
func (repo *GormRoutineRepository) DeleteRoutine(ctx context.Context, id uuid.UUID) error {
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		softDelete := map[string]interface{}{"deleted_at": now, "updated_at": now}

		// workout_id IS NULL is defensive: the domain never gives an exercise both
		// parents, but the schema allows it, and performed workout history must
		// never be touched by a routine delete.
		if err := tx.Model(&Set{}).
			Where("deleted_at IS NULL AND exercise_id IN (?)",
				tx.Model(&Exercise{}).Select("id").Where("routine_id = ? AND workout_id IS NULL", id)).
			Updates(softDelete).Error; err != nil {
			return err
		}

		if err := tx.Model(&Exercise{}).
			Where("routine_id = ? AND workout_id IS NULL AND deleted_at IS NULL", id).
			Updates(softDelete).Error; err != nil {
			return err
		}

		return tx.Model(&Routine{}).
			Where("id = ? AND deleted_at IS NULL", id).
			Updates(softDelete).Error
	})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete routine",
			zap.String("routine_id", id.String()),
			zap.Error(err))
		return err
	}

	return nil
}

// GetRoutineCreatorId returns the author of a routine, including soft-deleted
// ones. Workouts outlive the routine they were started from, and the author
// (usually the trainer) must still be notified when such a workout changes.
func (repo *GormRoutineRepository) GetRoutineCreatorId(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	// Scan into a struct field: a bare uuid.UUID destination is treated as a
	// byte array by the driver instead of going through uuid's Scanner.
	var row struct{ CreatedBy uuid.UUID }
	if err := repo.db.WithContext(ctx).
		Model(&Routine{}).
		Select("created_by").
		Where("id = ?", id).
		Take(&row).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get routine creator",
			zap.String("routine_id", id.String()),
			zap.Error(err))
		return uuid.Nil, err
	}

	return row.CreatedBy, nil
}

func (repo *GormRoutineRepository) GetPaginated(
	ctx context.Context,
	userId uuid.UUID,
	userType string,
	page, pageSize int,
	search string,
	assigned *string,
	filterUserId *uuid.UUID,
	filterCreatedBy *uuid.UUID) ([]entities.Routine, int64, error) {

	var dbRoutines []Routine

	builder := NewQueryBuilder(repo.db.WithContext(ctx))

	// Filter by user type and ownership
	if userType == "trainer" {
		// Apply explicit filters; default to created_by = current trainer when no filters set
		if filterCreatedBy != nil {
			builder.db = builder.db.Where("created_by = ?", *filterCreatedBy)
		} else if filterUserId == nil {
			builder.db = builder.db.Where("created_by = ?", userId)
		}

		if filterUserId != nil {
			builder.db = builder.db.Where("user_id = ?", *filterUserId)
		}

		// Filter by assigned status
		if assigned != nil {
			switch *assigned {
			case "false":
				builder.db = builder.db.Where("user_id IS NULL")
			case "true":
				builder.db = builder.db.Where("user_id IS NOT NULL")
			}
		}
	} else {
		if filterCreatedBy != nil {
			builder.db = builder.db.Where("created_by = ?", *filterCreatedBy)
		} else if filterUserId == nil {
			builder.db = builder.db.Where("user_id = ?", userId)
		}

		if filterUserId != nil {
			builder.db = builder.db.Where("user_id = ?", *filterUserId)
		}
	}

	// Exclude private program-member copies from the standalone routine list; they
	// are surfaced only through their program. Standalone routines have program_id
	// NULL (i.e. !entities.Routine.IsProgramMember()). Keep in sync with that
	// method's definition; Sync (above) deliberately does NOT apply this filter.
	builder.db = builder.db.Where("program_id IS NULL")

	// Only show non-deleted routines
	isDeleted := false
	builder.IsDeleted(&isDeleted, "")

	// Apply search filter if provided
	if search != "" {
		searchPattern := "%" + search + "%"
		builder.db = builder.db.Where("title ILIKE ?", searchPattern)
	}

	// Get total count before pagination
	paginationInfo, err := builder.GetPaginationInfo(&Routine{})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get pagination info for routines",
			zap.String("user_id", userId.String()),
			zap.String("user_type", userType),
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
		Order("created_at DESC").
		Find(&dbRoutines).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get paginated routines",
			zap.String("user_id", userId.String()),
			zap.String("user_type", userType),
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	routines := toRoutines(dbRoutines)
	return routines, paginationInfo.TotalItems, nil
}

func (repo *GormRoutineRepository) IsRoutineAssignedToClient(ctx context.Context, clientId, trainerId uuid.UUID, title string) (bool, error) {
	var count int64
	err := repo.db.WithContext(ctx).
		Model(&Routine{}).
		Where("user_id = ? AND created_by = ? AND title = ? AND deleted_at IS NULL", clientId, trainerId, title).
		Count(&count).Error

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check routine assignment",
			zap.String("client_id", clientId.String()),
			zap.String("trainer_id", trainerId.String()),
			zap.String("title", title),
			zap.Error(err))
		return false, err
	}

	return count > 0, nil
}
