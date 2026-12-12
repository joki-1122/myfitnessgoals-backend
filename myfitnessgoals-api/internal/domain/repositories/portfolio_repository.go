package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type TrainerProfileRepository interface {
	Create(ctx context.Context, profile *entities.TrainerProfile) error
	Update(ctx context.Context, profile *entities.TrainerProfile) error
	GetByTrainerId(ctx context.Context, trainerId uuid.UUID) (*entities.TrainerProfile, error)
	GetBySlug(ctx context.Context, slug string) (*entities.TrainerProfile, error)
	// GetPublishedByTrainerIds batch-loads published, non-deleted profiles for the
	// given trainer IDs, keyed by trainer ID. Trainers without a published profile
	// are simply absent from the map. Used to enrich the trainers browse list.
	GetPublishedByTrainerIds(ctx context.Context, trainerIds []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error)
	// GetByTrainerIds batch-loads non-deleted profiles for the given trainer IDs
	// regardless of publish state, keyed by trainer ID. Trainers without a profile
	// are simply absent from the map. Used to enrich the admin trainers list with
	// verified/featured state.
	GetByTrainerIds(ctx context.Context, trainerIds []uuid.UUID) (map[uuid.UUID]*entities.TrainerProfile, error)
	SlugExists(ctx context.Context, slug string, excludeProfileId *uuid.UUID) (bool, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.TrainerProfile, error)
}

type TrainerSocialLinkRepository interface {
	Create(ctx context.Context, link *entities.TrainerSocialLink) error
	Update(ctx context.Context, link *entities.TrainerSocialLink) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByTrainerId(ctx context.Context, trainerId uuid.UUID) ([]entities.TrainerSocialLink, error)
	GetById(ctx context.Context, id uuid.UUID) (*entities.TrainerSocialLink, error)
	CountByTrainerId(ctx context.Context, trainerId uuid.UUID) (int, error)
	PlatformExists(ctx context.Context, trainerId uuid.UUID, platform string, excludeId *uuid.UUID) (bool, error)
}

type TrainerTagRepository interface {
	Create(ctx context.Context, tag *entities.TrainerTag) error
	Update(ctx context.Context, tag *entities.TrainerTag) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetAll(ctx context.Context) ([]entities.TrainerTag, error)
	GetById(ctx context.Context, id uuid.UUID) (*entities.TrainerTag, error)
	GetByIds(ctx context.Context, ids []uuid.UUID) ([]entities.TrainerTag, error)
	SlugExists(ctx context.Context, slug string, excludeId *uuid.UUID) (bool, error)
}

type TrainerTagAssignmentRepository interface {
	ReplaceAll(ctx context.Context, trainerId uuid.UUID, tagIds []uuid.UUID) error
	GetTagsByTrainerId(ctx context.Context, trainerId uuid.UUID) ([]entities.TrainerTag, error)
	GetTagsByTrainerIds(ctx context.Context, trainerIds []uuid.UUID) (map[uuid.UUID][]entities.TrainerTag, error)
	CountByTrainerId(ctx context.Context, trainerId uuid.UUID) (int, error)
}

type TrainerGalleryAssetRepository interface {
	Create(ctx context.Context, asset *entities.TrainerGalleryAsset) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByTrainerId(ctx context.Context, trainerId uuid.UUID) ([]entities.TrainerGalleryAsset, error)
	GetById(ctx context.Context, id uuid.UUID) (*entities.TrainerGalleryAsset, error)
	CountByTrainerId(ctx context.Context, trainerId uuid.UUID) (int, error)
	UpdateSortOrders(ctx context.Context, trainerId uuid.UUID, orderedIds []uuid.UUID) error
}

type TrainerTestimonialRepository interface {
	Create(ctx context.Context, testimonial *entities.TrainerTestimonial) error
	Update(ctx context.Context, testimonial *entities.TrainerTestimonial) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByTrainerId(ctx context.Context, trainerId uuid.UUID) ([]entities.TrainerTestimonial, error)
	GetById(ctx context.Context, id uuid.UUID) (*entities.TrainerTestimonial, error)
	CountByTrainerId(ctx context.Context, trainerId uuid.UUID) (int, error)
}

type ProfileViewRepository interface {
	Create(ctx context.Context, view *entities.ProfileView) error
	CountByTrainerId(ctx context.Context, trainerId uuid.UUID, since *time.Time) (int64, error)
	GetViewsByDay(ctx context.Context, trainerId uuid.UUID, since time.Time) ([]DailyViewCount, error)
}

type DailyViewCount struct {
	Date  time.Time
	Count int64
}

type TrainerSlugHistoryRepository interface {
	Create(ctx context.Context, trainerId uuid.UUID, oldSlug string) error
	GetTrainerIdByOldSlug(ctx context.Context, oldSlug string) (*uuid.UUID, error)
}

type PortfolioStatsRepository interface {
	GetTotalClientsTrained(ctx context.Context, trainerId uuid.UUID) (int64, error)
	GetTotalWorkoutsSupervised(ctx context.Context, trainerId uuid.UUID) (int64, error)
	GetActiveRoutines(ctx context.Context, trainerId uuid.UUID) (int64, error)
}
