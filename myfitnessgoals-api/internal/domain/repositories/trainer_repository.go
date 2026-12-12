package repositories

import (
	"context"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type TrainerRepository interface {
	Sync(ctx context.Context, updatedAt time.Time, chunk int, isDeleted *bool) ([]entities.Trainer, error)
	Create(ctx context.Context, trainer *entities.Trainer) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	GetByTrainerId(ctx context.Context, id uuid.UUID) (*entities.Trainer, error)
	// GetByIds batch-loads trainers by primary key with their account assets preloaded.
	GetByIds(ctx context.Context, ids []uuid.UUID) ([]entities.Trainer, error)
	// sort selects the ordering: "last_active" orders by the account's last_active_at
	// ascending (most dormant first); any other value keeps the default created_at desc.
	GetPaginated(ctx context.Context, page, pageSize int, search, verificationStatus, subscriptionFilter string, includeInternal bool, sort string) ([]entities.Trainer, int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Update(ctx context.Context, trainer *entities.Trainer) error
	CountTotal(ctx context.Context) (int64, error)
	CountCreatedSince(ctx context.Context, since time.Time) (int64, error)
	ListEligibleForActivationCampaign(ctx context.Context, accountAgeCutoff, lastNotifiedCutoff time.Time) ([]uuid.UUID, error)
	MarkActivationCampaignNotified(ctx context.Context, trainerIDs []uuid.UUID, notifiedAt time.Time) error
}
