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

var _ repositories.TrainerTestimonialRepository = (*GormTrainerTestimonialRepository)(nil)

type GormTrainerTestimonialRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainerTestimonialRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormTrainerTestimonialRepository {
	return &GormTrainerTestimonialRepository{db: db, logger: logger}
}

func (repo *GormTrainerTestimonialRepository) Create(ctx context.Context, testimonial *entities.TrainerTestimonial) error {
	dbTestimonial := toDbTrainerTestimonial(testimonial)

	if err := repo.db.WithContext(ctx).Create(dbTestimonial).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create trainer testimonial",
			zap.String("testimonial_id", testimonial.Id.String()),
			zap.String("trainer_id", testimonial.TrainerId.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerTestimonialRepository) Update(ctx context.Context, testimonial *entities.TrainerTestimonial) error {
	dbTestimonial := toDbTrainerTestimonial(testimonial)

	if err := repo.db.WithContext(ctx).Save(dbTestimonial).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update trainer testimonial",
			zap.String("testimonial_id", testimonial.Id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerTestimonialRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := repo.db.WithContext(ctx).Delete(&TrainerTestimonial{}, "id = ?", id).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete trainer testimonial",
			zap.String("testimonial_id", id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerTestimonialRepository) GetByTrainerId(ctx context.Context, trainerId uuid.UUID) ([]entities.TrainerTestimonial, error) {
	var dbTestimonials []TrainerTestimonial

	if err := repo.db.WithContext(ctx).
		Where("trainer_id = ? AND deleted_at IS NULL", trainerId).
		Order("sort_order ASC").
		Find(&dbTestimonials).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get testimonials by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return nil, err
	}

	return toTrainerTestimonialEntities(dbTestimonials), nil
}

func (repo *GormTrainerTestimonialRepository) GetById(ctx context.Context, id uuid.UUID) (*entities.TrainerTestimonial, error) {
	var dbTestimonial TrainerTestimonial

	if err := repo.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&dbTestimonial).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrTestimonialNotFound,
				"testimonial_not_found",
			).WithResourceID(id)
		}
		repo.logger.ErrorContext(ctx, "Failed to get testimonial by ID",
			zap.String("testimonial_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	testimonial := toTrainerTestimonialEntity(&dbTestimonial)
	return testimonial, nil
}

func (repo *GormTrainerTestimonialRepository) CountByTrainerId(ctx context.Context, trainerId uuid.UUID) (int, error) {
	var count int64

	if err := repo.db.WithContext(ctx).
		Model(&TrainerTestimonial{}).
		Where("trainer_id = ? AND deleted_at IS NULL", trainerId).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count testimonials by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return 0, err
	}
	return int(count), nil
}

// --- Mappers ---

func toDbTrainerTestimonial(testimonial *entities.TrainerTestimonial) *TrainerTestimonial {
	return &TrainerTestimonial{
		Id:         testimonial.Id,
		TrainerId:  testimonial.TrainerId,
		ClientName: testimonial.ClientName,
		Quote:      testimonial.Quote,
		PhotoUrl:   testimonial.PhotoUrl,
		SortOrder:  testimonial.SortOrder,
		CreatedAt:  testimonial.CreatedAt,
		UpdatedAt:  testimonial.UpdatedAt,
		DeletedAt:  testimonial.DeletedAt,
	}
}

func toTrainerTestimonialEntity(dbTestimonial *TrainerTestimonial) *entities.TrainerTestimonial {
	return &entities.TrainerTestimonial{
		Id:         dbTestimonial.Id,
		TrainerId:  dbTestimonial.TrainerId,
		ClientName: dbTestimonial.ClientName,
		Quote:      dbTestimonial.Quote,
		PhotoUrl:   dbTestimonial.PhotoUrl,
		SortOrder:  dbTestimonial.SortOrder,
		CreatedAt:  dbTestimonial.CreatedAt,
		UpdatedAt:  dbTestimonial.UpdatedAt,
		DeletedAt:  dbTestimonial.DeletedAt,
	}
}

func toTrainerTestimonialEntities(dbTestimonials []TrainerTestimonial) []entities.TrainerTestimonial {
	result := make([]entities.TrainerTestimonial, 0, len(dbTestimonials))
	for i := range dbTestimonials {
		result = append(result, *toTrainerTestimonialEntity(&dbTestimonials[i]))
	}
	return result
}
