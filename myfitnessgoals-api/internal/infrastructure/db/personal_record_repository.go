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

type GormPersonalRecordRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewPersonalRecordRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.PersonalRecordRepository {
	return &GormPersonalRecordRepository{db: db, logger: logger}
}

func (repo *GormPersonalRecordRepository) CreateMany(ctx context.Context, records []*entities.PersonalRecord) error {
	if len(records) == 0 {
		return nil
	}

	dbRecords := make([]*PersonalRecord, 0, len(records))
	for _, r := range records {
		dbRecords = append(dbRecords, toDbPersonalRecord(r))
	}

	if err := repo.db.WithContext(ctx).Create(&dbRecords).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create personal records",
			zap.Int("count", len(records)),
			zap.Error(err))
		return err
	}
	return nil
}

// currentBestsQuery picks the highest-value row per (exercise_template_id,
// record_type). Exactly one of load_in_grams/reps/duration_seconds/
// distance_millimeters is populated per row (the entity enforces this), so
// summing them with COALESCE-to-0 yields a single comparable magnitude
// regardless of which record type the row is.
const currentBestsQuery = `
	SELECT DISTINCT ON (exercise_template_id, record_type) *
	FROM personal_records
	WHERE user_id = ? AND deleted_at IS NULL %s
	ORDER BY exercise_template_id, record_type,
		(COALESCE(load_in_grams, 0) + COALESCE(reps, 0) + COALESCE(duration_seconds, 0) + COALESCE(distance_millimeters, 0)) DESC,
		achieved_at DESC
`

func (repo *GormPersonalRecordRepository) GetCurrentBests(ctx context.Context, userId uuid.UUID, exerciseTemplateIds []uuid.UUID) ([]entities.PersonalRecord, error) {
	if len(exerciseTemplateIds) == 0 {
		return []entities.PersonalRecord{}, nil
	}

	var rows []PersonalRecord
	query := fmt.Sprintf(currentBestsQuery, "AND exercise_template_id = ANY(?)")
	if err := repo.db.WithContext(ctx).Raw(query, userId, exerciseTemplateIds).Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get current personal record bests",
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, err
	}
	return toPersonalRecords(rows), nil
}

func (repo *GormPersonalRecordRepository) GetAllCurrentBests(ctx context.Context, userId uuid.UUID) ([]entities.PersonalRecord, error) {
	var rows []PersonalRecord
	query := fmt.Sprintf(currentBestsQuery, "")
	if err := repo.db.WithContext(ctx).Raw(query, userId).Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get all current personal record bests",
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, err
	}
	return toPersonalRecords(rows), nil
}

func (repo *GormPersonalRecordRepository) Sync(ctx context.Context, updatedAt time.Time, lastId *uuid.UUID, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.PersonalRecord, error) {
	var rows []PersonalRecord
	q := applyKeysetSync(repo.db.WithContext(ctx).Model(&PersonalRecord{}), updatedAt, lastId, isDeleted, "user_id", userId, chunk)
	if err := q.Find(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync personal records",
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, err
	}
	return toPersonalRecords(rows), nil
}
