package db

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

// --- ProfileViewRepository ---

var _ repositories.ProfileViewRepository = (*GormProfileViewRepository)(nil)

type GormProfileViewRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormProfileViewRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormProfileViewRepository {
	return &GormProfileViewRepository{db: db, logger: logger}
}

func (repo *GormProfileViewRepository) Create(ctx context.Context, view *entities.ProfileView) error {
	dbView := toDbProfileView(view)

	if err := repo.db.WithContext(ctx).Create(dbView).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create profile view",
			zap.String("view_id", view.Id.String()),
			zap.String("trainer_id", view.TrainerId.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormProfileViewRepository) CountByTrainerId(ctx context.Context, trainerId uuid.UUID, since *time.Time) (int64, error) {
	var count int64

	query := repo.db.WithContext(ctx).
		Model(&ProfileView{}).
		Where("trainer_id = ?", trainerId)

	if since != nil {
		query = query.Where("viewed_at >= ?", *since)
	}

	if err := query.Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count profile views by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return 0, err
	}
	return count, nil
}

func (repo *GormProfileViewRepository) GetViewsByDay(ctx context.Context, trainerId uuid.UUID, since time.Time) ([]repositories.DailyViewCount, error) {
	var results []repositories.DailyViewCount

	if err := repo.db.WithContext(ctx).
		Model(&ProfileView{}).
		Select("DATE(viewed_at) as date, COUNT(*) as count").
		Where("trainer_id = ? AND viewed_at >= ?", trainerId, since).
		Group("DATE(viewed_at)").
		Order("date ASC").
		Find(&results).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get profile views by day",
			zap.String("trainer_id", trainerId.String()),
			zap.Time("since", since),
			zap.Error(err))
		return nil, err
	}

	return results, nil
}

// --- TrainerSlugHistoryRepository ---

var _ repositories.TrainerSlugHistoryRepository = (*GormTrainerSlugHistoryRepository)(nil)

type GormTrainerSlugHistoryRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainerSlugHistoryRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormTrainerSlugHistoryRepository {
	return &GormTrainerSlugHistoryRepository{db: db, logger: logger}
}

func (repo *GormTrainerSlugHistoryRepository) Create(ctx context.Context, trainerId uuid.UUID, oldSlug string) error {
	record := TrainerSlugHistory{
		Id:        uuid.New(),
		TrainerId: trainerId,
		OldSlug:   oldSlug,
		CreatedAt: time.Now().UTC(),
	}

	if err := repo.db.WithContext(ctx).Create(&record).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create trainer slug history",
			zap.String("trainer_id", trainerId.String()),
			zap.String("old_slug", oldSlug),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerSlugHistoryRepository) GetTrainerIdByOldSlug(ctx context.Context, oldSlug string) (*uuid.UUID, error) {
	var record TrainerSlugHistory

	if err := repo.db.WithContext(ctx).
		Where("old_slug = ?", oldSlug).
		Order("created_at DESC").
		First(&record).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		repo.logger.ErrorContext(ctx, "Failed to get trainer ID by old slug",
			zap.String("old_slug", oldSlug),
			zap.Error(err))
		return nil, err
	}

	return &record.TrainerId, nil
}

// --- PortfolioStatsRepository ---

var _ repositories.PortfolioStatsRepository = (*GormPortfolioStatsRepository)(nil)

type GormPortfolioStatsRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormPortfolioStatsRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormPortfolioStatsRepository {
	return &GormPortfolioStatsRepository{db: db, logger: logger}
}

func (repo *GormPortfolioStatsRepository) GetTotalClientsTrained(ctx context.Context, trainerId uuid.UUID) (int64, error) {
	var count int64

	if err := repo.db.WithContext(ctx).
		Model(&TrainingContract{}).
		Where("trainer_id = ? AND contract_status IN (?, ?) AND deleted_at IS NULL", trainerId, "active", "completed").
		Distinct("client_id").
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get total clients trained",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return 0, err
	}
	return count, nil
}

func (repo *GormPortfolioStatsRepository) GetTotalWorkoutsSupervised(ctx context.Context, trainerId uuid.UUID) (int64, error) {
	var count int64

	// Count workouts where the trainer created them for clients via training contracts
	if err := repo.db.WithContext(ctx).
		Model(&Workout{}).
		Where("deleted_at IS NULL").
		Where("user_id IN (SELECT client_id FROM training_contracts WHERE trainer_id = ? AND contract_status IN (?, ?) AND deleted_at IS NULL)",
			trainerId, "active", "completed").
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get total workouts supervised",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return 0, err
	}
	return count, nil
}

func (repo *GormPortfolioStatsRepository) GetActiveRoutines(ctx context.Context, trainerId uuid.UUID) (int64, error) {
	var count int64

	if err := repo.db.WithContext(ctx).
		Model(&Routine{}).
		Where("created_by = ? AND deleted_at IS NULL", trainerId).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get active routines",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return 0, err
	}
	return count, nil
}

// --- Mappers ---

func toDbProfileView(view *entities.ProfileView) *ProfileView {
	return &ProfileView{
		Id:          view.Id,
		TrainerId:   view.TrainerId,
		ViewedAt:    view.ViewedAt,
		UtmSource:   view.UtmSource,
		UtmMedium:   view.UtmMedium,
		UtmCampaign: view.UtmCampaign,
	}
}
