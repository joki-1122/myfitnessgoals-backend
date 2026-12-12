package repositories

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

type PaymentQueueItem struct {
	ID                   uuid.UUID
	UserID               uuid.UUID
	StripePaymentID      string
	StripeSubscriptionID string
	Amount               int64
	Currency             string
	Status               string
	Description          string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	TrainerEmail         string
	TrainerFirstName     string
	TrainerLastName      string
}

type PaymentRepository interface {
	Create(ctx context.Context, payment *entities.Payment) error
	Upsert(ctx context.Context, payment *entities.Payment) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Payment, error)
	GetByStripePaymentID(ctx context.Context, stripePaymentID string) (*entities.Payment, error)
	GetByUserID(ctx context.Context, userID string) ([]*entities.Payment, error)
	Update(ctx context.Context, payment *entities.Payment) error
	ListByStatus(ctx context.Context, status entities.PaymentStatus) ([]*entities.Payment, error)
	GetQueuePaginated(ctx context.Context, page, pageSize int, statuses []string, search string, from, to *time.Time) ([]PaymentQueueItem, int64, error)
	GetQueueItemByID(ctx context.Context, id uuid.UUID) (*PaymentQueueItem, error)
	GetByTrainerIDPaginated(ctx context.Context, trainerID uuid.UUID, page, pageSize int, statuses []string, from, to *time.Time) ([]PaymentQueueItem, int64, error)
	GetLastSucceededByUserIDs(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]time.Time, error)
}
