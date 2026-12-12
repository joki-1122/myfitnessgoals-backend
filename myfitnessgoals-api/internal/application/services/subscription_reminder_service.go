package services

import (
	"context"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// SubscriptionReminderDaysBefore is the fixed v1 reminder window in days.
// See issue #85 auto-spec for why a single T-3 window was chosen.
const SubscriptionReminderDaysBefore = 3

type SubscriptionReminderResult struct {
	Scanned  int
	Notified int
	Failed   int
}

type SubscriptionReminderService struct {
	subscriptionRepo repositories.SubscriptionRepository
	notifSvc         interfaces.NotificationService
	logger           logging.UnifiedLogger
}

func NewSubscriptionReminderService(
	subscriptionRepo repositories.SubscriptionRepository,
	notifSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) *SubscriptionReminderService {
	return &SubscriptionReminderService{
		subscriptionRepo: subscriptionRepo,
		notifSvc:         notifSvc,
		logger:           logger,
	}
}

func (s *SubscriptionReminderService) SendReminders(ctx context.Context) (*SubscriptionReminderResult, error) {
	subs, err := s.subscriptionRepo.ListSubscriptionsForReminder(ctx, SubscriptionReminderDaysBefore)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch subscriptions due for reminder",
			zap.Int("days_before", SubscriptionReminderDaysBefore),
			zap.Error(err))
		return nil, err
	}

	result := &SubscriptionReminderResult{Scanned: len(subs)}

	if len(subs) == 0 {
		s.logger.InfoContext(ctx, "Subscription reminders skipped: no subscriptions due",
			zap.Int("days_before", SubscriptionReminderDaysBefore))
		return result, nil
	}

	for _, sub := range subs {
		if err := s.notifSvc.PushSync(
			ctx,
			uuid.UUIDs{sub.UserID},
			localization.KeySubscriptionExpiringTitle,
			localization.KeySubscriptionExpiringBody,
			SyncTrainers,
		); err != nil {
			result.Failed++
			s.logger.WarnContext(ctx, "Failed to send subscription expiry push notification",
				zap.String("subscription_id", sub.ID.String()),
				zap.String("user_id", sub.UserID.String()),
				zap.Error(err))
			continue
		}

		if err := s.subscriptionRepo.MarkReminderSent(ctx, sub.ID); err != nil {
			result.Failed++
			s.logger.WarnContext(ctx, "Push sent but failed to mark subscription reminder sent",
				zap.String("subscription_id", sub.ID.String()),
				zap.Error(err))
			continue
		}

		result.Notified++
	}

	s.logger.InfoContext(ctx, "Subscription expiry reminders processed",
		zap.Int("scanned", result.Scanned),
		zap.Int("notified", result.Notified),
		zap.Int("failed", result.Failed),
		zap.Int("days_before", SubscriptionReminderDaysBefore))

	return result, nil
}
