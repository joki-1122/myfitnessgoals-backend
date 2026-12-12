package db

import (
	"context"
	"errors"
	"fmt"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type gormSubscriptionRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewSubscriptionRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.SubscriptionRepository {
	return &gormSubscriptionRepository{db: db, logger: logger}
}

func (r *gormSubscriptionRepository) Create(ctx context.Context, subscription *entities.Subscription) error {
	dbModel := toDBSubscription(subscription)

	if err := r.db.WithContext(ctx).Create(dbModel).Error; err != nil {
		r.logger.ErrorContext(ctx, "Failed to create subscription",
			zap.String("user_id", subscription.UserID.String()),
			zap.String("stripe_subscription_id", subscription.StripeSubscriptionID),
			zap.Error(err))
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	subscription.ID = dbModel.ID
	return nil
}

func (r *gormSubscriptionRepository) Upsert(ctx context.Context, subscription *entities.Subscription) error {
	dbModel := toDBSubscription(subscription)

	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "stripe_subscription_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"stripe_customer_id",
				"stripe_price_id",
				"plan",
				"status",
				"current_period_start",
				"current_period_end",
				"cancel_at_period_end",
				"canceled_at",
				"updated_at",
			}),
		}).
		Create(dbModel).Error

	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to upsert subscription",
			zap.String("user_id", subscription.UserID.String()),
			zap.String("stripe_subscription_id", subscription.StripeSubscriptionID),
			zap.Error(err))
		return fmt.Errorf("failed to upsert subscription: %w", err)
	}

	subscription.ID = dbModel.ID
	return nil
}

func (r *gormSubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Subscription, error) {
	var dbModel SubscriptionDBModel

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&dbModel).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("subscription not found")
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get subscription",
			zap.String("subscription_id", id.String()),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return toEntitySubscription(&dbModel), nil
}

func (r *gormSubscriptionRepository) GetByStripeSubscriptionID(ctx context.Context, stripeSubscriptionID string) (*entities.Subscription, error) {
	var dbModel SubscriptionDBModel

	err := r.db.WithContext(ctx).
		Table("payment.subscriptions").
		Where("stripe_subscription_id = ?", stripeSubscriptionID).
		First(&dbModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("subscription not found for stripe subscription ID")
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get subscription by stripe ID",
			zap.String("stripe_subscription_id", stripeSubscriptionID),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get subscription by stripe ID: %w", err)
	}

	return toEntitySubscription(&dbModel), nil
}

func (r *gormSubscriptionRepository) GetByUserID(ctx context.Context, userID string) (*entities.Subscription, error) {
	var dbModel SubscriptionDBModel

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&dbModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("subscription not found for user")
	}
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get subscription by user ID",
			zap.String("user_id", userID),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get subscription by user ID: %w", err)
	}

	return toEntitySubscription(&dbModel), nil
}

func (r *gormSubscriptionRepository) GetLatestActiveByUserID(ctx context.Context, userID uuid.UUID) (*entities.Subscription, error) {
	var dbModel SubscriptionDBModel

	// Include both active and trialing statuses (matches Subscription.IsActive() behavior)
	activeStatuses := []string{
		string(entities.SubscriptionStatusActive),
		string(entities.SubscriptionStatusTrialing),
	}

	err := r.db.
		WithContext(ctx).
		Where("user_id = ? AND status IN ?", userID, activeStatuses).
		Order("current_period_end DESC").
		First(&dbModel).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get active subscription",
			zap.String("user_id", userID.String()),
			zap.Error(err))
		return nil, fmt.Errorf("failed to get active subscription: %w", err)
	}

	return toEntitySubscription(&dbModel), nil
}

func (r *gormSubscriptionRepository) Update(ctx context.Context, subscription *entities.Subscription) error {
	dbModel := toDBSubscription(subscription)

	result := r.db.WithContext(ctx).Model(&SubscriptionDBModel{}).Where("id = ?", subscription.ID).Updates(dbModel)
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to update subscription",
			zap.String("subscription_id", subscription.ID.String()),
			zap.String("stripe_subscription_id", subscription.StripeSubscriptionID),
			zap.Error(result.Error))
		return fmt.Errorf("failed to update subscription: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("subscription not found for update")
	}

	return nil
}

func (r *gormSubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Table("payment.subscriptions").Delete(&SubscriptionDBModel{}, id)
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to delete subscription",
			zap.String("subscription_id", id.String()),
			zap.Error(result.Error))
		return fmt.Errorf("failed to delete subscription: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("subscription not found for deletion")
	}

	return nil
}

func (r *gormSubscriptionRepository) ListByStatus(ctx context.Context, status entities.SubscriptionStatus) ([]*entities.Subscription, error) {
	var dbModels []SubscriptionDBModel

	err := r.db.WithContext(ctx).Where("status = ?", string(status)).Find(&dbModels).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to list subscriptions by status",
			zap.String("status", string(status)),
			zap.Error(err))
		return nil, fmt.Errorf("failed to list subscriptions by status: %w", err)
	}

	subscriptions := make([]*entities.Subscription, len(dbModels))
	for i := range dbModels {
		subscriptions[i] = toEntitySubscription(&dbModels[i])
	}

	return subscriptions, nil
}

func (r *gormSubscriptionRepository) ListActiveSubscriptions(ctx context.Context) ([]*entities.Subscription, error) {
	var dbModels []SubscriptionDBModel

	err := r.db.WithContext(ctx).Where("status IN ?", []string{
		string(entities.SubscriptionStatusActive),
		string(entities.SubscriptionStatusTrialing),
	}).Find(&dbModels).Error

	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to list active subscriptions",
			zap.Error(err))
		return nil, fmt.Errorf("failed to list active subscriptions: %w", err)
	}

	subscriptions := make([]*entities.Subscription, len(dbModels))
	for i := range dbModels {
		subscriptions[i] = toEntitySubscription(&dbModels[i])
	}

	return subscriptions, nil
}

func (r *gormSubscriptionRepository) GetSubscriptionStats(ctx context.Context) (repositories.SubscriptionStats, error) {
	var result struct {
		ActiveCount       int64
		TrialingCount     int64
		ProCount          int64
		ExpiringSoonCount int64
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'active')                                                                            AS active_count,
			COUNT(*) FILTER (WHERE status = 'trialing')                                                                          AS trialing_count,
			COUNT(*) FILTER (WHERE plan = 'pro' AND status IN ('active', 'trialing'))                                            AS pro_count,
			COUNT(*) FILTER (WHERE status = 'active' AND current_period_end > NOW() AND current_period_end <= NOW() + INTERVAL '30 days') AS expiring_soon_count
		FROM payment.subscriptions
	`).Scan(&result).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to get subscription stats", zap.Error(err))
		return repositories.SubscriptionStats{}, err
	}
	return repositories.SubscriptionStats{
		ActiveCount:       result.ActiveCount,
		TrialingCount:     result.TrialingCount,
		ProCount:          result.ProCount,
		ExpiringSoonCount: result.ExpiringSoonCount,
	}, nil
}

func (r *gormSubscriptionRepository) ListSubscriptionsForReminder(ctx context.Context, daysBefore int) ([]*entities.Subscription, error) {
	var dbModels []SubscriptionDBModel

	// daysBefore is cast to ::int because make_interval's named-notation argument
	// (days => $n) leaves the placeholder's type unknown at Parse time, so pgx falls
	// back to text encoding and fails with "unable to encode N into text format".
	// The explicit cast gives the parameter a concrete OID so binary encoding works.
	err := r.db.WithContext(ctx).
		Table("payment.subscriptions").
		Where(`status IN ?
			AND cancel_at_period_end = false
			AND current_period_end IS NOT NULL
			AND (current_period_end AT TIME ZONE 'UTC')::date = (CURRENT_DATE AT TIME ZONE 'UTC' + make_interval(days => ?::int))::date
			AND (last_reminder_sent_at IS NULL
				OR (last_reminder_sent_at AT TIME ZONE 'UTC')::date < (CURRENT_DATE AT TIME ZONE 'UTC')::date)`,
			[]string{
				string(entities.SubscriptionStatusActive),
				string(entities.SubscriptionStatusTrialing),
			}, daysBefore).
		Find(&dbModels).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to list subscriptions for reminder",
			zap.Int("days_before", daysBefore),
			zap.Error(err))
		return nil, fmt.Errorf("failed to list subscriptions for reminder: %w", err)
	}

	subscriptions := make([]*entities.Subscription, len(dbModels))
	for i := range dbModels {
		subscriptions[i] = toEntitySubscription(&dbModels[i])
	}
	return subscriptions, nil
}

func (r *gormSubscriptionRepository) MarkReminderSent(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Table("payment.subscriptions").
		Where("id = ?", id).
		Update("last_reminder_sent_at", gorm.Expr("NOW()"))
	if result.Error != nil {
		r.logger.ErrorContext(ctx, "Failed to mark subscription reminder sent",
			zap.String("subscription_id", id.String()),
			zap.Error(result.Error))
		return fmt.Errorf("failed to mark subscription reminder sent: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("subscription not found for reminder mark")
	}
	return nil
}

func (r *gormSubscriptionRepository) GetActiveByUserIDs(ctx context.Context, userIDs []uuid.UUID) ([]*entities.Subscription, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	var dbModels []SubscriptionDBModel
	err := r.db.WithContext(ctx).
		Where("user_id IN ? AND status IN ?", userIDs, []string{
			string(entities.SubscriptionStatusActive),
			string(entities.SubscriptionStatusTrialing),
		}).
		Find(&dbModels).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to batch fetch subscriptions by user IDs", zap.Error(err))
		return nil, fmt.Errorf("failed to batch fetch subscriptions: %w", err)
	}

	subscriptions := make([]*entities.Subscription, len(dbModels))
	for i := range dbModels {
		subscriptions[i] = toEntitySubscription(&dbModels[i])
	}
	return subscriptions, nil
}

func (r *gormSubscriptionRepository) GetLatestByUserIDs(ctx context.Context, userIDs []uuid.UUID) ([]*entities.Subscription, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	var dbModels []SubscriptionDBModel
	err := r.db.WithContext(ctx).
		Raw(`SELECT DISTINCT ON (user_id) * FROM payment.subscriptions WHERE user_id IN ? ORDER BY user_id, updated_at DESC`, userIDs).
		Scan(&dbModels).Error
	if err != nil {
		r.logger.ErrorContext(ctx, "Failed to batch fetch latest subscriptions by user IDs", zap.Error(err))
		return nil, fmt.Errorf("failed to batch fetch latest subscriptions: %w", err)
	}

	subscriptions := make([]*entities.Subscription, len(dbModels))
	for i := range dbModels {
		subscriptions[i] = toEntitySubscription(&dbModels[i])
	}
	return subscriptions, nil
}
func toDBSubscription(subscription *entities.Subscription) *SubscriptionDBModel {
	return &SubscriptionDBModel{
		ID:                   subscription.ID,
		UserID:               subscription.UserID,
		StripeSubscriptionID: subscription.StripeSubscriptionID,
		StripeCustomerID:     subscription.StripeCustomerID,
		StripePriceID:        subscription.StripePriceID,
		Plan:                 subscription.Plan,
		Status:               string(subscription.Status),
		CurrentPeriodStart:   subscription.CurrentPeriodStart,
		CurrentPeriodEnd:     subscription.CurrentPeriodEnd,
		CancelAtPeriodEnd:    subscription.CancelAtPeriodEnd,
		CanceledAt:           subscription.CanceledAt,
		LastReminderSentAt:   subscription.LastReminderSentAt,
		CreatedAt:            subscription.CreatedAt,
		UpdatedAt:            subscription.UpdatedAt,
	}
}

func toEntitySubscription(dbModel *SubscriptionDBModel) *entities.Subscription {
	return &entities.Subscription{
		ID:                   dbModel.ID,
		UserID:               dbModel.UserID,
		StripeSubscriptionID: dbModel.StripeSubscriptionID,
		StripeCustomerID:     dbModel.StripeCustomerID,
		StripePriceID:        dbModel.StripePriceID,
		Plan:                 dbModel.Plan,
		Status:               entities.SubscriptionStatus(dbModel.Status),
		CurrentPeriodStart:   dbModel.CurrentPeriodStart,
		CurrentPeriodEnd:     dbModel.CurrentPeriodEnd,
		CancelAtPeriodEnd:    dbModel.CancelAtPeriodEnd,
		CanceledAt:           dbModel.CanceledAt,
		LastReminderSentAt:   dbModel.LastReminderSentAt,
		CreatedAt:            dbModel.CreatedAt,
		UpdatedAt:            dbModel.UpdatedAt,
	}
}
