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

var _ repositories.TrainerGalleryAssetRepository = (*GormTrainerGalleryAssetRepository)(nil)

type GormTrainerGalleryAssetRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainerGalleryAssetRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormTrainerGalleryAssetRepository {
	return &GormTrainerGalleryAssetRepository{db: db, logger: logger}
}

func (repo *GormTrainerGalleryAssetRepository) Create(ctx context.Context, asset *entities.TrainerGalleryAsset) error {
	dbAsset := toDbTrainerGalleryAsset(asset)

	if err := repo.db.WithContext(ctx).Create(dbAsset).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create trainer gallery asset",
			zap.String("asset_id", asset.Id.String()),
			zap.String("trainer_id", asset.TrainerId.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerGalleryAssetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := repo.db.WithContext(ctx).Delete(&TrainerGalleryAsset{}, "id = ?", id).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete trainer gallery asset",
			zap.String("asset_id", id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerGalleryAssetRepository) GetByTrainerId(ctx context.Context, trainerId uuid.UUID) ([]entities.TrainerGalleryAsset, error) {
	var dbAssets []TrainerGalleryAsset

	if err := repo.db.WithContext(ctx).
		Where("trainer_id = ? AND deleted_at IS NULL", trainerId).
		Order("sort_order ASC").
		Find(&dbAssets).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get gallery assets by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return nil, err
	}

	return toTrainerGalleryAssetEntities(dbAssets), nil
}

func (repo *GormTrainerGalleryAssetRepository) GetById(ctx context.Context, id uuid.UUID) (*entities.TrainerGalleryAsset, error) {
	var dbAsset TrainerGalleryAsset

	if err := repo.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&dbAsset).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrGalleryAssetNotFound,
				"gallery_asset_not_found",
			).WithResourceID(id)
		}
		repo.logger.ErrorContext(ctx, "Failed to get gallery asset by ID",
			zap.String("asset_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	asset := toTrainerGalleryAssetEntity(&dbAsset)
	return asset, nil
}

func (repo *GormTrainerGalleryAssetRepository) CountByTrainerId(ctx context.Context, trainerId uuid.UUID) (int, error) {
	var count int64

	if err := repo.db.WithContext(ctx).
		Model(&TrainerGalleryAsset{}).
		Where("trainer_id = ? AND deleted_at IS NULL", trainerId).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count gallery assets by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return 0, err
	}
	return int(count), nil
}

func (repo *GormTrainerGalleryAssetRepository) UpdateSortOrders(ctx context.Context, trainerId uuid.UUID, orderedIds []uuid.UUID) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, id := range orderedIds {
			if err := tx.Model(&TrainerGalleryAsset{}).
				Where("id = ? AND trainer_id = ?", id, trainerId).
				Update("sort_order", i).Error; err != nil {
				repo.logger.ErrorContext(ctx, "Failed to update gallery asset sort order",
					zap.String("asset_id", id.String()),
					zap.String("trainer_id", trainerId.String()),
					zap.Int("sort_order", i),
					zap.Error(err))
				return err
			}
		}
		return nil
	})
}

// --- Mappers ---

func toDbTrainerGalleryAsset(asset *entities.TrainerGalleryAsset) *TrainerGalleryAsset {
	return &TrainerGalleryAsset{
		Id:        asset.Id,
		TrainerId: asset.TrainerId,
		Url:       asset.Url,
		Type:      string(asset.Type),
		SortOrder: asset.SortOrder,
		Caption:   asset.Caption,
		CreatedAt: asset.CreatedAt,
		UpdatedAt: asset.UpdatedAt,
		DeletedAt: asset.DeletedAt,
	}
}

func toTrainerGalleryAssetEntity(dbAsset *TrainerGalleryAsset) *entities.TrainerGalleryAsset {
	return &entities.TrainerGalleryAsset{
		Id:        dbAsset.Id,
		TrainerId: dbAsset.TrainerId,
		Url:       dbAsset.Url,
		Type:      entities.GalleryAssetType(dbAsset.Type),
		SortOrder: dbAsset.SortOrder,
		Caption:   dbAsset.Caption,
		CreatedAt: dbAsset.CreatedAt,
		UpdatedAt: dbAsset.UpdatedAt,
		DeletedAt: dbAsset.DeletedAt,
	}
}

func toTrainerGalleryAssetEntities(dbAssets []TrainerGalleryAsset) []entities.TrainerGalleryAsset {
	result := make([]entities.TrainerGalleryAsset, 0, len(dbAssets))
	for i := range dbAssets {
		result = append(result, *toTrainerGalleryAssetEntity(&dbAssets[i]))
	}
	return result
}
