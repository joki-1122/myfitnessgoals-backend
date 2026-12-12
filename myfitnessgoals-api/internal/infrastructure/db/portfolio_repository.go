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

var _ repositories.TrainerProfileRepository = (*GormTrainerProfileRepository)(nil)

type GormTrainerProfileRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewGormTrainerProfileRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormTrainerProfileRepository {
	return &GormTrainerProfileRepository{db: db, logger: logger}
}

func (repo *GormTrainerProfileRepository) Create(ctx context.Context, profile *entities.TrainerProfile) error {
	dbProfile := toDbTrainerProfile(profile)

	if err := repo.db.WithContext(ctx).Create(dbProfile).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create trainer profile",
			zap.String("profile_id", profile.Id.String()),
			zap.String("trainer_id", profile.TrainerId.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerProfileRepository) Update(ctx context.Context, profile *entities.TrainerProfile) error {
	dbProfile := toDbTrainerProfile(profile)

	if err := repo.db.WithContext(ctx).Save(dbProfile).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update trainer profile",
			zap.String("profile_id", profile.Id.String()),
			zap.String("trainer_id", profile.TrainerId.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerProfileRepository) GetByTrainerId(ctx context.Context, trainerId uuid.UUID) (*entities.TrainerProfile, error) {
	var dbProfile TrainerProfile

	if err := repo.db.WithContext(ctx).
		Where("trainer_id = ? AND deleted_at IS NULL", trainerId).
		First(&dbProfile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrProfileNotFound,
				"trainer_profile_not_found",
			).WithResourceID(trainerId)
		}
		repo.logger.ErrorContext(ctx, "Failed to get trainer profile by trainer ID",
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
		return nil, err
	}

	profile := toTrainerProfileEntity(&dbProfile)
	return profile, nil
}

func (repo *GormTrainerProfileRepository) GetBySlug(ctx context.Context, slug string) (*entities.TrainerProfile, error) {
	var dbProfile TrainerProfile

	if err := repo.db.WithContext(ctx).
		Where("slug = ? AND is_published = ? AND deleted_at IS NULL", slug, true).
		First(&dbProfile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(
				apperrors.ErrProfileNotFound,
				"trainer_profile_not_found",
			)
		}
		repo.logger.ErrorContext(ctx, "Failed to get trainer profile by slug",
			zap.String("slug", slug),
			zap.Error(err))
		return nil, err
	}

	profile := toTrainerProfileEntity(&dbProfile)
	return profile, nil
}

func (repo *GormTrainerProfileRepository) GetPublishedByTrainerIds(ctx context.Context, trainerIds []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error) {
	if len(trainerIds) == 0 {
		return map[uuid.UUID]*entities.TrainerProfile{}, nil
	}

	var dbProfiles []TrainerProfile
	if err := repo.db.WithContext(ctx).
		Where("trainer_id IN ? AND is_published = ? AND deleted_at IS NULL", trainerIds, true).
		Find(&dbProfiles).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get published profiles by trainer IDs",
			zap.Int("trainer_count", len(trainerIds)),
			zap.Error(err))
		return nil, err
	}

	result := make(map[uuid.UUID]*entities.TrainerProfile, len(dbProfiles))
	for i := range dbProfiles {
		result[dbProfiles[i].TrainerId] = toTrainerProfileEntity(&dbProfiles[i])
	}
	return result, nil
}

func (repo *GormTrainerProfileRepository) GetByTrainerIds(ctx context.Context, trainerIds []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error) {
	if len(trainerIds) == 0 {
		return map[uuid.UUID]*entities.TrainerProfile{}, nil
	}

	var dbProfiles []TrainerProfile
	if err := repo.db.WithContext(ctx).
		Where("trainer_id IN ? AND deleted_at IS NULL", trainerIds).
		Find(&dbProfiles).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get profiles by trainer IDs",
			zap.Int("trainer_count", len(trainerIds)),
			zap.Error(err))
		return nil, err
	}

	result := make(map[uuid.UUID]*entities.TrainerProfile, len(dbProfiles))
	for i := range dbProfiles {
		result[dbProfiles[i].TrainerId] = toTrainerProfileEntity(&dbProfiles[i])
	}
	return result, nil
}

func (repo *GormTrainerProfileRepository) SlugExists(ctx context.Context, slug string, excludeProfileId *uuid.UUID) (bool, error) {
	var count int64

	query := repo.db.WithContext(ctx).
		Model(&TrainerProfile{}).
		Where("slug = ? AND deleted_at IS NULL", slug)

	if excludeProfileId != nil {
		query = query.Where("id != ?", *excludeProfileId)
	}

	if err := query.Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check slug existence",
			zap.String("slug", slug),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

func (repo *GormTrainerProfileRepository) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	if err := repo.db.WithContext(ctx).
		Model(&TrainerProfile{}).
		Where("id = ?", id).
		Update("deleted_at", now).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete trainer profile",
			zap.String("profile_id", id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormTrainerProfileRepository) Sync(
	ctx context.Context,
	updatedAt time.Time,
	chunk int,
	isDeleted *bool) ([]entities.TrainerProfile, error) {

	var dbProfiles []TrainerProfile

	builder := NewQueryBuilder(repo.db.WithContext(ctx)).
		UpdatedSince(updatedAt, "trainer_profiles").
		IsDeleted(isDeleted, "trainer_profiles")

	if err := builder.db.
		Order("trainer_profiles.updated_at ASC").
		Limit(chunk).
		Find(&dbProfiles).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync trainer profiles", zap.Error(err))
		return nil, err
	}

	profiles := make([]entities.TrainerProfile, 0, len(dbProfiles))
	for i := range dbProfiles {
		profiles = append(profiles, *toTrainerProfileEntity(&dbProfiles[i]))
	}
	return profiles, nil
}

// --- Mappers ---

func toDbTrainerProfile(profile *entities.TrainerProfile) *TrainerProfile {
	return &TrainerProfile{
		Id:                     profile.Id,
		TrainerId:              profile.TrainerId,
		Slug:                   profile.Slug,
		Headline:               profile.Headline,
		Bio:                    profile.Bio,
		Phone:                  profile.Phone,
		LocationCity:           profile.LocationCity,
		LocationCountry:        profile.LocationCountry,
		YearsOfExperience:      profile.YearsOfExperience,
		Certifications:         profile.Certifications,
		Languages:              profile.Languages,
		WebsiteUrl:             profile.WebsiteUrl,
		AcceptingClients:       profile.AcceptingClients,
		PricePerSession:        profile.PricePerSession,
		PricePerMonth:          profile.PricePerMonth,
		PriceCurrency:          profile.PriceCurrency,
		SessionDurationMinutes: profile.SessionDurationMinutes,
		IsPublished:            profile.IsPublished,
		IsFeatured:             profile.IsFeatured,
		IsVerified:             profile.IsVerified,
		CreatedAt:              profile.CreatedAt,
		UpdatedAt:              profile.UpdatedAt,
		DeletedAt:              profile.DeletedAt,
	}
}

func toTrainerProfileEntity(dbProfile *TrainerProfile) *entities.TrainerProfile {
	return &entities.TrainerProfile{
		Id:                     dbProfile.Id,
		TrainerId:              dbProfile.TrainerId,
		Slug:                   dbProfile.Slug,
		Headline:               dbProfile.Headline,
		Bio:                    dbProfile.Bio,
		Phone:                  dbProfile.Phone,
		LocationCity:           dbProfile.LocationCity,
		LocationCountry:        dbProfile.LocationCountry,
		YearsOfExperience:      dbProfile.YearsOfExperience,
		Certifications:         dbProfile.Certifications,
		Languages:              dbProfile.Languages,
		WebsiteUrl:             dbProfile.WebsiteUrl,
		AcceptingClients:       dbProfile.AcceptingClients,
		PricePerSession:        dbProfile.PricePerSession,
		PricePerMonth:          dbProfile.PricePerMonth,
		PriceCurrency:          dbProfile.PriceCurrency,
		SessionDurationMinutes: dbProfile.SessionDurationMinutes,
		IsPublished:            dbProfile.IsPublished,
		IsFeatured:             dbProfile.IsFeatured,
		IsVerified:             dbProfile.IsVerified,
		CreatedAt:              dbProfile.CreatedAt,
		UpdatedAt:              dbProfile.UpdatedAt,
		DeletedAt:              dbProfile.DeletedAt,
	}
}
