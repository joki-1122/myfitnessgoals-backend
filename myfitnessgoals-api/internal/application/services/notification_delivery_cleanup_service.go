package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"go.uber.org/zap"
)

// notificationDeliveryRetention is how long "already sent" claims are kept.
// Every job only checks claims inside its own window (contract reminders: 8
// days, daily summary: 1 day), so 30 days is a
// wide margin.
const notificationDeliveryRetention = 30 * 24 * time.Hour

// NotificationDeliveryCleanupService deletes old notification_deliveries rows
// so the table stays small.
type NotificationDeliveryCleanupService struct {
	deliveryRepo repositories.NotificationDeliveryRepository
	logger       logging.UnifiedLogger
	now          func() time.Time
}

func NewNotificationDeliveryCleanupService(deliveryRepo repositories.NotificationDeliveryRepository, logger logging.UnifiedLogger) *NotificationDeliveryCleanupService {
	return &NotificationDeliveryCleanupService{
		deliveryRepo: deliveryRepo,
		logger:       logger,
		now:          func() time.Time { return time.Now().UTC() },
	}
}

// Run deletes claims older than the retention window and returns how many.
func (s *NotificationDeliveryCleanupService) Run(ctx context.Context) (int64, error) {
	cutoff := s.now().Add(-notificationDeliveryRetention)
	deleted, err := s.deliveryRepo.DeleteSentBefore(ctx, cutoff)
	if err != nil {
		return 0, err
	}
	if deleted > 0 {
		s.logger.InfoContext(ctx, "Old notification deliveries deleted",
			zap.Int64("deleted", deleted),
			zap.Time("cutoff", cutoff))
	}
	return deleted, nil
}
