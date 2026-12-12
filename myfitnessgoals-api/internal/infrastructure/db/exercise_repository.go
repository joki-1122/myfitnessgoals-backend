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

type GormExerciseRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewExerciseRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.ExerciseRepository {
	return &GormExerciseRepository{db: db, logger: logger}
}

func (repo *GormExerciseRepository) CreateExercise(ctx context.Context, exercise *entities.Exercise) error {
	dbExercise := toDbExercise(exercise)

	if err := repo.db.WithContext(ctx).Create(dbExercise).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create exercise",
			zap.String("exercise_id", exercise.Id.String()),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormExerciseRepository) Sync(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool,
	userId uuid.UUID,
	userType string) ([]entities.Exercise, error) {

	var dbExercises []Exercise

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "exercises").
		IsDeleted(isDeleted, "exercises")

	if userType == "trainer" {
		builder.db = builder.db.Where(
			"exercises.routine_id IN (SELECT id FROM routines WHERE created_by = ?) OR exercises.workout_id IN (SELECT id FROM workouts WHERE routine_id IN (SELECT id FROM routines WHERE created_by = ?))",
			userId, userId)
	} else {
		builder.db = builder.db.Where(
			"exercises.routine_id IN (SELECT id FROM routines WHERE user_id = ?) OR exercises.workout_id IN (SELECT id FROM workouts WHERE user_id = ?)",
			userId, userId)
	}

	if err := builder.db.
		Order("exercises.updated_at ASC").
		Limit(chunk).
		Preload("ExerciseTemplate").
		Preload("Sets", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Find(&dbExercises).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync exercises",
			zap.Time("updated_at", updatedAt),
			zap.Int("chunk", chunk),
			zap.Error(err))
		return nil, err
	}

	exercises := toExercises(dbExercises)
	return exercises, nil
}

func (repo *GormExerciseRepository) GetExercise(ctx context.Context, id uuid.UUID) (*entities.Exercise, error) {
	var dbExercise Exercise

	if err := repo.db.WithContext(ctx).
		Preload("Sets", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("index ASC")
		}).
		Preload("ExerciseTemplate").
		Where("id = ?", id).
		First(&dbExercise).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			repo.logger.ErrorContext(ctx, "Failed to get exercise",
				zap.String("exercise_id", id.String()),
				zap.Error(err))
		}
		return nil, err
	}

	exercise := toExercise(&dbExercise)
	return &exercise, nil
}

func (repo *GormExerciseRepository) UpdateExercise(ctx context.Context, exercise *entities.Exercise) error {
	dbExercise := toDbExercise(exercise)

	// Use Save instead of Updates to ensure nil/zero values are saved
	result := repo.db.WithContext(ctx).Save(&dbExercise)
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to update exercise",
			zap.String("exercise_id", exercise.Id.String()),
			zap.Error(result.Error))
		return result.Error
	}

	return nil
}

func (repo *GormExerciseRepository) DeleteExercise(ctx context.Context, id uuid.UUID) error {
	result := repo.db.WithContext(ctx).Where("id = ?", id).Delete(&Exercise{})
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete exercise",
			zap.String("exercise_id", id.String()),
			zap.Error(result.Error))
		return result.Error
	}

	return nil
}
