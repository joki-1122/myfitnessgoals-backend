package db

import (
	"context"
	"errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type GormSetRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

// Constructor
func NewSetRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.SetRepository {
	return &GormSetRepository{db: db, logger: logger}
}

// Create a new Set
func (repo *GormSetRepository) CreateSet(ctx context.Context, set *entities.Set) error {
	dbSet := toDbSet(set) // Convert entity → DB model
	if err := repo.db.WithContext(ctx).Create(dbSet).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create set",
			zap.String("set_id", set.Id.String()),
			zap.String("exercise_id", set.ExerciseId.String()),
			zap.Error(err))
		return err
	}
	return nil
}

// Get a Set by ID
func (repo *GormSetRepository) GetSet(ctx context.Context, id uuid.UUID) (*entities.Set, error) {
	var dbSet Set // GORM model
	if err := repo.db.WithContext(ctx).Where("id = ?", id).First(&dbSet).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			repo.logger.ErrorContext(ctx, "Failed to get set",
				zap.String("set_id", id.String()),
				zap.Error(err))
		}
		return nil, err
	}

	set := toSet(&dbSet) // Convert DB model → entity
	return set, nil
}

// Update a Set
func (repo *GormSetRepository) UpdateSet(ctx context.Context, set *entities.Set) error {
	dbSet := toDbSet(set) // Convert entity → DB model
	// Use Save instead of Updates to ensure nil/zero values are saved
	result := repo.db.WithContext(ctx).Save(dbSet)
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to update set",
			zap.String("set_id", set.Id.String()),
			zap.Error(result.Error))
		return result.Error
	}
	return nil
}

// Delete a Set by ID
func (repo *GormSetRepository) DeleteSet(ctx context.Context, id uuid.UUID) error {
	result := repo.db.WithContext(ctx).Where("id = ?", id).Delete(&Set{})
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete set",
			zap.String("set_id", id.String()),
			zap.Error(result.Error))
		return result.Error
	}
	return nil
}

func (repo *GormSetRepository) Sync(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool,
	userId uuid.UUID,
	userType string,
) ([]entities.Set, error) {

	var dbSets []*Set

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "sets").
		IsDeleted(isDeleted, "sets")

	if userType == "trainer" {
		builder.db = builder.db.Joins("JOIN exercises e ON e.id = sets.exercise_id").
			Where("e.routine_id IN (SELECT id FROM routines WHERE created_by = ?) OR e.workout_id IN (SELECT id FROM workouts WHERE routine_id IN (SELECT id FROM routines WHERE created_by = ?))",
				userId, userId)
	} else {
		builder.db = builder.db.Joins("JOIN exercises e ON e.id = sets.exercise_id").
			Where("e.routine_id IN (SELECT id FROM routines WHERE user_id = ?) OR e.workout_id IN (SELECT id FROM workouts WHERE user_id = ?)",
				userId, userId)
	}

	if err := builder.db.
		Order("sets.updated_at ASC").
		Limit(chunk).
		Find(&dbSets).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync sets",
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	sets := toSets(dbSets)
	return sets, nil
}
