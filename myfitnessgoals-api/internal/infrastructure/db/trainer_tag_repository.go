package db

import (
	"context"
	"errors"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

// --- TrainerTagRepository ---

var _ repositories.TrainerTagRepository = (*GormTrainerTagRepository)(nil)

type GormTrainerTagRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainerTagRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormTrainerTagRepository {
	return &GormTrainerTagRepository{db: db, logger: logger}
}

func (repo *GormTrainerTagRepository) Create(ctx context.Context, tag *entities.TrainerTag) error {
	dbTag := toDbTrainerTag(tag)

	if err := repo.db.WithContext(ctx).Create(dbTag).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create trainer tag",
			zap.String("tag_id", tag.Id.String()),
			zap.String("slug", tag.Slug),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerTagRepository) Update(ctx context.Context, tag *entities.TrainerTag) error {
	dbTag := toDbTrainerTag(tag)

	if err := repo.db.WithContext(ctx).Save(dbTag).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update trainer tag",
			zap.String("tag_id", tag.Id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerTagRepository) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	if err := repo.db.WithContext(ctx).
		Model(&TrainerTag{}).
		Where("id = ?", id).
		Update("deleted_at", now).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete trainer tag",
			zap.String("tag_id", id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerTagRepository) GetAll(ctx context.Context) ([]entities.TrainerTag, error) {
	var dbTags []TrainerTag

	if err := repo.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("category ASC, sort_order ASC").
		Find(&dbTags).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get all trainer tags",
			zap.Error(err))
		return nil, err
	}

	return toTrainerTagEntities(dbTags), nil
}

func (repo *GormTrainerTagRepository) GetById(ctx context.Context, id uuid.UUID) (*entities.TrainerTag, error) {
	var dbTag TrainerTag

	if err := repo.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&dbTag).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrTagNotFound,
				"trainer_tag_not_found",
			).WithResourceID(id)
		}
		repo.logger.ErrorContext(ctx, "Failed to get trainer tag by ID",
			zap.String("tag_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	tag := toTrainerTagEntity(&dbTag)
	return tag, nil
}

func (repo *GormTrainerTagRepository) GetByIds(ctx context.Context, ids []uuid.UUID) ([]entities.TrainerTag, error) {
	var dbTags []TrainerTag

	if err := repo.db.WithContext(ctx).
		Where("id IN ? AND deleted_at IS NULL", ids).
		Find(&dbTags).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get trainer tags by IDs",
			zap.Int("count", len(ids)),
			zap.Error(err))
		return nil, err
	}

	return toTrainerTagEntities(dbTags), nil
}

func (repo *GormTrainerTagRepository) SlugExists(ctx context.Context, slug string, excludeId *uuid.UUID) (bool, error) {
	var count int64

	query := repo.db.WithContext(ctx).
		Model(&TrainerTag{}).
		Where("slug = ? AND deleted_at IS NULL", slug)

	if excludeId != nil {
		query = query.Where("id != ?", *excludeId)
	}

	if err := query.Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check tag slug existence",
			zap.String("slug", slug),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

// --- TrainerTagAssignmentRepository ---

var _ repositories.TrainerTagAssignmentRepository = (*GormTrainerTagAssignmentRepository)(nil)

type GormTrainerTagAssignmentRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainerTagAssignmentRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormTrainerTagAssignmentRepository {
	return &GormTrainerTagAssignmentRepository{db: db, logger: logger}
}

func (repo *GormTrainerTagAssignmentRepository) ReplaceAll(ctx context.Context, trainerId uuid.UUID, tagIds []uuid.UUID) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete all existing assignments for this trainer
		if err := tx.Where("trainer_id = ?", trainerId).
			Delete(&TrainerTagAssignment{}).Error; err != nil {
			repo.logger.ErrorContext(ctx, "Failed to delete trainer tag assignments",
				zap.String("trainer_id", trainerId.String()),
				zap.Error(err))
			return err
		}

		// Insert new assignments
		if len(tagIds) == 0 {
			return nil
		}

		now := time.Now().UTC()
		assignments := make([]TrainerTagAssignment, 0, len(tagIds))
		for _, tagId := range tagIds {
			assignments = append(assignments, TrainerTagAssignment{
				TrainerId: trainerId,
				TagId:     tagId,
				CreatedAt: now,
			})
		}

		if err := tx.Create(&assignments).Error; err != nil {
			repo.logger.ErrorContext(ctx, "Failed to create trainer tag assignments",
				zap.String("trainer_id", trainerId.String()),
				zap.Int("tag_count", len(tagIds)),
				zap.Error(err))
			return err
		}

		return nil
	})
}

func (repo *GormTrainerTagAssignmentRepository) GetTagsByTrainerId(ctx context.Context, trainerId uuid.UUID) ([]entities.TrainerTag, error) {
	var dbTags []TrainerTag

	if err := repo.db.WithContext(ctx).
		Joins("JOIN trainer_tag_assignments ON trainer_tag_assignments.tag_id = trainer_tags.id").
		Where("trainer_tag_assignments.trainer_id = ? AND trainer_tags.deleted_at IS NULL", trainerId).
		Order("trainer_tags.category ASC, trainer_tags.sort_order ASC").
		Find(&dbTags).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get tags by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return nil, err
	}

	return toTrainerTagEntities(dbTags), nil
}

func (repo *GormTrainerTagAssignmentRepository) GetTagsByTrainerIds(ctx context.Context, trainerIds []uuid.UUID) (map[uuid.UUID][]entities.TrainerTag, error) {
	if len(trainerIds) == 0 {
		return map[uuid.UUID][]entities.TrainerTag{}, nil
	}

	var rows []struct {
		TrainerID uuid.UUID `gorm:"column:trainer_id"`
		TrainerTag
	}

	if err := repo.db.WithContext(ctx).
		Table("trainer_tags").
		Select("trainer_tag_assignments.trainer_id, trainer_tags.*").
		Joins("JOIN trainer_tag_assignments ON trainer_tag_assignments.tag_id = trainer_tags.id").
		Where("trainer_tag_assignments.trainer_id IN ? AND trainer_tags.deleted_at IS NULL", trainerIds).
		Order("trainer_tags.category ASC, trainer_tags.sort_order ASC").
		Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get tags by trainer IDs",
			zap.Int("trainer_count", len(trainerIds)),
			zap.Error(err))
		return nil, err
	}

	result := make(map[uuid.UUID][]entities.TrainerTag, len(trainerIds))
	for i := range rows {
		result[rows[i].TrainerID] = append(result[rows[i].TrainerID], *toTrainerTagEntity(&rows[i].TrainerTag))
	}
	return result, nil
}

func (repo *GormTrainerTagAssignmentRepository) CountByTrainerId(ctx context.Context, trainerId uuid.UUID) (int, error) {
	var count int64

	if err := repo.db.WithContext(ctx).
		Model(&TrainerTagAssignment{}).
		Joins("JOIN trainer_tags ON trainer_tags.id = trainer_tag_assignments.tag_id AND trainer_tags.deleted_at IS NULL").
		Where("trainer_tag_assignments.trainer_id = ?", trainerId).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count tag assignments by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return 0, err
	}
	return int(count), nil
}

// --- Mappers ---

func toDbTrainerTag(tag *entities.TrainerTag) *TrainerTag {
	return &TrainerTag{
		Id:        tag.Id,
		Slug:      tag.Slug,
		NameEn:    tag.NameEn,
		NameHr:    tag.NameHr,
		Category:  tag.Category,
		Icon:      tag.Icon,
		SortOrder: tag.SortOrder,
		CreatedAt: tag.CreatedAt,
		UpdatedAt: tag.UpdatedAt,
		DeletedAt: tag.DeletedAt,
	}
}

func toTrainerTagEntity(dbTag *TrainerTag) *entities.TrainerTag {
	return &entities.TrainerTag{
		Id:        dbTag.Id,
		Slug:      dbTag.Slug,
		NameEn:    dbTag.NameEn,
		NameHr:    dbTag.NameHr,
		Category:  dbTag.Category,
		Icon:      dbTag.Icon,
		SortOrder: dbTag.SortOrder,
		CreatedAt: dbTag.CreatedAt,
		UpdatedAt: dbTag.UpdatedAt,
		DeletedAt: dbTag.DeletedAt,
	}
}

func toTrainerTagEntities(dbTags []TrainerTag) []entities.TrainerTag {
	result := make([]entities.TrainerTag, 0, len(dbTags))
	for i := range dbTags {
		result = append(result, *toTrainerTagEntity(&dbTags[i]))
	}
	return result
}
