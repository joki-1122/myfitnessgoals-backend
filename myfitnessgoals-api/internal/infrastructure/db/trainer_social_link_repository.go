package db

import (
	"context"
	"errors"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

var _ repositories.TrainerSocialLinkRepository = (*GormTrainerSocialLinkRepository)(nil)

type GormTrainerSocialLinkRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainerSocialLinkRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormTrainerSocialLinkRepository {
	return &GormTrainerSocialLinkRepository{db: db, logger: logger}
}

func (repo *GormTrainerSocialLinkRepository) Create(ctx context.Context, link *entities.TrainerSocialLink) error {
	dbLink := toDbTrainerSocialLink(link)

	if err := repo.db.WithContext(ctx).Create(dbLink).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create trainer social link",
			zap.String("link_id", link.Id.String()),
			zap.String("trainer_id", link.TrainerId.String()),
			zap.String("platform", link.Platform),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerSocialLinkRepository) Update(ctx context.Context, link *entities.TrainerSocialLink) error {
	dbLink := toDbTrainerSocialLink(link)

	if err := repo.db.WithContext(ctx).Save(dbLink).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update trainer social link",
			zap.String("link_id", link.Id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerSocialLinkRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := repo.db.WithContext(ctx).Delete(&TrainerSocialLink{}, "id = ?", id).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete trainer social link",
			zap.String("link_id", id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerSocialLinkRepository) GetByTrainerId(ctx context.Context, trainerId uuid.UUID) ([]entities.TrainerSocialLink, error) {
	var dbLinks []TrainerSocialLink

	if err := repo.db.WithContext(ctx).
		Where("trainer_id = ? AND deleted_at IS NULL", trainerId).
		Order("created_at ASC").
		Find(&dbLinks).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get social links by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return nil, err
	}

	return toTrainerSocialLinkEntities(dbLinks), nil
}

func (repo *GormTrainerSocialLinkRepository) GetById(ctx context.Context, id uuid.UUID) (*entities.TrainerSocialLink, error) {
	var dbLink TrainerSocialLink

	if err := repo.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&dbLink).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrSocialLinkNotFound,
				"social_link_not_found",
			).WithResourceID(id)
		}
		repo.logger.ErrorContext(ctx, "Failed to get social link by ID",
			zap.String("link_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	link := toTrainerSocialLinkEntity(&dbLink)
	return link, nil
}

func (repo *GormTrainerSocialLinkRepository) CountByTrainerId(ctx context.Context, trainerId uuid.UUID) (int, error) {
	var count int64

	if err := repo.db.WithContext(ctx).
		Model(&TrainerSocialLink{}).
		Where("trainer_id = ? AND deleted_at IS NULL", trainerId).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count social links by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return 0, err
	}
	return int(count), nil
}

func (repo *GormTrainerSocialLinkRepository) PlatformExists(ctx context.Context, trainerId uuid.UUID, platform string, excludeId *uuid.UUID) (bool, error) {
	var count int64

	query := repo.db.WithContext(ctx).
		Model(&TrainerSocialLink{}).
		Where("trainer_id = ? AND platform = ? AND deleted_at IS NULL", trainerId, platform)

	if excludeId != nil {
		query = query.Where("id != ?", *excludeId)
	}

	if err := query.Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check platform existence",
			zap.String("trainer_id", trainerId.String()),
			zap.String("platform", platform),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

// --- Mappers ---

func toDbTrainerSocialLink(link *entities.TrainerSocialLink) *TrainerSocialLink {
	return &TrainerSocialLink{
		Id:        link.Id,
		TrainerId: link.TrainerId,
		Platform:  link.Platform,
		Url:       link.Url,
		CreatedAt: link.CreatedAt,
		UpdatedAt: link.UpdatedAt,
		DeletedAt: link.DeletedAt,
	}
}

func toTrainerSocialLinkEntity(dbLink *TrainerSocialLink) *entities.TrainerSocialLink {
	return &entities.TrainerSocialLink{
		Id:        dbLink.Id,
		TrainerId: dbLink.TrainerId,
		Platform:  dbLink.Platform,
		Url:       dbLink.Url,
		CreatedAt: dbLink.CreatedAt,
		UpdatedAt: dbLink.UpdatedAt,
		DeletedAt: dbLink.DeletedAt,
	}
}

func toTrainerSocialLinkEntities(dbLinks []TrainerSocialLink) []entities.TrainerSocialLink {
	result := make([]entities.TrainerSocialLink, 0, len(dbLinks))
	for i := range dbLinks {
		result = append(result, *toTrainerSocialLinkEntity(&dbLinks[i]))
	}
	return result
}
