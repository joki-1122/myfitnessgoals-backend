package repositories

import (
	"context"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

type SubscriptionStats struct {
	ActiveCount       int64
	TrialingCount     int64
	ProCount          int64
	ExpiringSoonCount int64
}

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *entities.Subscription) error
	Upsert(ctx context.Context, subscription *entities.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Subscription, error)
	GetByStripeSubscriptionID(ctx context.Context, stripeSubscriptionID string) (*entities.Subscription, error)
	GetByUserID(ctx context.Context, userID string) (*entities.Subscription, error)
	GetLatestActiveByUserID(ctx context.Context, userID uuid.UUID) (*entities.Subscription, error)
	Update(ctx context.Context, subscription *entities.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByStatus(ctx context.Context, status entities.SubscriptionStatus) ([]*entities.Subscription, error)
	ListActiveSubscriptions(ctx context.Context) ([]*entities.Subscription, error)
	GetActiveByUserIDs(ctx context.Context, userIDs []uuid.UUID) ([]*entities.Subscription, error)
	GetLatestByUserIDs(ctx context.Context, userIDs []uuid.UUID) ([]*entities.Subscription, error)
	GetSubscriptionStats(ctx context.Context) (SubscriptionStats, error)
	// ListSubscriptionsForReminder returns active/trialing subscriptions whose
	// current_period_end falls on the date `daysBefore` days from today (UTC),
	// excluding subscriptions set to cancel at period end and those already
	// reminded today. Used by SubscriptionReminderService.
	ListSubscriptionsForReminder(ctx context.Context, daysBefore int) ([]*entities.Subscription, error)
	MarkReminderSent(ctx context.Context, id uuid.UUID) error
}
