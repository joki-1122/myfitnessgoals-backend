package db

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// GormNotificationRepository implements the notification preference,
// delivery-claim and plan-notification queue repositories. They share one
// struct because they are small and always wired together.
type GormNotificationRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewNotificationRepository(db *gorm.DB, logger logging.UnifiedLogger) *GormNotificationRepository {
	return &GormNotificationRepository{db: db, logger: logger}
}

var (
	_ repositories.NotificationPreferenceRepository = (*GormNotificationRepository)(nil)
	_ repositories.NotificationDeliveryRepository   = (*GormNotificationRepository)(nil)
	_ repositories.PlanNotificationQueueRepository  = (*GormNotificationRepository)(nil)
)

type notificationPreferenceRow struct {
	NotificationType string
	Enabled          bool
}

func (repo *GormNotificationRepository) GetOverrides(ctx context.Context, accountId uuid.UUID) (map[valueobjects.NotificationType]bool, error) {
	var rows []notificationPreferenceRow
	if err := repo.db.WithContext(ctx).
		Table("notification_preferences").
		Select("notification_type, enabled").
		Where("account_id = ?", accountId).
		Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get notification preferences",
			zap.String("account_id", accountId.String()),
			zap.Error(err))
		return nil, err
	}

	result := make(map[valueobjects.NotificationType]bool, len(rows))
	for _, row := range rows {
		result[valueobjects.NotificationType(row.NotificationType)] = row.Enabled
	}
	return result, nil
}

type notificationPreferenceAccountRow struct {
	AccountId uuid.UUID
	Enabled   bool
}

func (repo *GormNotificationRepository) GetOverridesForAccounts(ctx context.Context, accountIds uuid.UUIDs, notificationType valueobjects.NotificationType) (map[uuid.UUID]bool, error) {
	result := make(map[uuid.UUID]bool, len(accountIds))
	if len(accountIds) == 0 {
		return result, nil
	}

	var rows []notificationPreferenceAccountRow
	if err := repo.db.WithContext(ctx).
		Table("notification_preferences").
		Select("account_id, enabled").
		Where("notification_type = ? AND account_id IN ?", string(notificationType), []uuid.UUID(accountIds)).
		Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get notification preferences for accounts",
			zap.String("notification_type", string(notificationType)),
			zap.Int("account_count", len(accountIds)),
			zap.Error(err))
		return nil, err
	}

	for _, row := range rows {
		result[row.AccountId] = row.Enabled
	}
	return result, nil
}

func (repo *GormNotificationRepository) Upsert(ctx context.Context, accountId uuid.UUID, values map[valueobjects.NotificationType]bool) error {
	if len(values) == 0 {
		return nil
	}

	now := time.Now().UTC()
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for notificationType, enabled := range values {
			if err := tx.Exec(`
				INSERT INTO notification_preferences (account_id, notification_type, enabled, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?)
				ON CONFLICT (account_id, notification_type)
				DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = EXCLUDED.updated_at
			`, accountId, string(notificationType), enabled, now, now).Error; err != nil {
				repo.logger.ErrorContext(ctx, "Failed to upsert notification preference",
					zap.String("account_id", accountId.String()),
					zap.String("notification_type", string(notificationType)),
					zap.Error(err))
				return err
			}
		}
		return nil
	})
}

func (repo *GormNotificationRepository) ListAccountsWithEnabled(ctx context.Context, notificationType valueobjects.NotificationType) (uuid.UUIDs, error) {
	var ids []uuid.UUID
	if err := repo.db.WithContext(ctx).
		Table("notification_preferences").
		Where("notification_type = ? AND enabled", string(notificationType)).
		Pluck("account_id", &ids).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list accounts with notification enabled",
			zap.String("notification_type", string(notificationType)),
			zap.Error(err))
		return nil, err
	}
	return ids, nil
}

func (repo *GormNotificationRepository) Claim(ctx context.Context, accountId uuid.UUID, notificationType valueobjects.NotificationType, dedupeKey string, sentAt time.Time) (bool, error) {
	result := repo.db.WithContext(ctx).Exec(`
		INSERT INTO notification_deliveries (account_id, notification_type, dedupe_key, sent_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT DO NOTHING
	`, accountId, string(notificationType), dedupeKey, sentAt)
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to claim notification delivery",
			zap.String("account_id", accountId.String()),
			zap.String("notification_type", string(notificationType)),
			zap.String("dedupe_key", dedupeKey),
			zap.Error(result.Error))
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (repo *GormNotificationRepository) Enqueue(ctx context.Context, change *repositories.PendingPlanNotification, maxWait time.Duration) error {
	// An existing "assigned" entry wins over a later "updated": a client who
	// was just handed a plan should hear "new plan", not "plan changed".
	if err := repo.db.WithContext(ctx).Exec(`
		INSERT INTO pending_plan_notifications
			(client_id, trainer_id, variant, subject_type, subject_id, first_queued_at, due_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (client_id) DO UPDATE SET
			trainer_id   = EXCLUDED.trainer_id,
			subject_type = CASE WHEN pending_plan_notifications.variant = 'assigned' AND EXCLUDED.variant <> 'assigned'
			                    THEN pending_plan_notifications.subject_type ELSE EXCLUDED.subject_type END,
			subject_id   = CASE WHEN pending_plan_notifications.variant = 'assigned' AND EXCLUDED.variant <> 'assigned'
			                    THEN pending_plan_notifications.subject_id ELSE EXCLUDED.subject_id END,
			variant      = CASE WHEN pending_plan_notifications.variant = 'assigned'
			                    THEN pending_plan_notifications.variant ELSE EXCLUDED.variant END,
			due_at       = LEAST(EXCLUDED.due_at, pending_plan_notifications.first_queued_at + make_interval(secs => ?))
	`,
		change.ClientId, change.TrainerId, string(change.Variant), string(change.SubjectType), change.SubjectId,
		change.FirstQueuedAt, change.DueAt, maxWait.Seconds(),
	).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to enqueue plan notification",
			zap.String("client_id", change.ClientId.String()),
			zap.String("subject_id", change.SubjectId.String()),
			zap.Error(err))
		return err
	}
	return nil
}

type pendingPlanNotificationRow struct {
	ClientId      uuid.UUID
	TrainerId     uuid.UUID
	Variant       string
	SubjectType   string
	SubjectId     uuid.UUID
	FirstQueuedAt time.Time
	DueAt         time.Time
}

func (repo *GormNotificationRepository) TakeDue(ctx context.Context, now time.Time) ([]repositories.PendingPlanNotification, error) {
	// DELETE ... RETURNING claims the rows atomically, so two overlapping
	// flushes can never send the same notification twice.
	var rows []pendingPlanNotificationRow
	if err := repo.db.WithContext(ctx).Raw(`
		DELETE FROM pending_plan_notifications
		WHERE due_at <= ?
		RETURNING client_id, trainer_id, variant, subject_type, subject_id, first_queued_at, due_at
	`, now).Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to take due plan notifications",
			zap.Time("now", now),
			zap.Error(err))
		return nil, err
	}

	result := make([]repositories.PendingPlanNotification, 0, len(rows))
	for i := range rows {
		row := &rows[i]
		result = append(result, repositories.PendingPlanNotification{
			ClientId:      row.ClientId,
			TrainerId:     row.TrainerId,
			Variant:       repositories.PlanChangeVariant(row.Variant),
			SubjectType:   repositories.PlanSubjectType(row.SubjectType),
			SubjectId:     row.SubjectId,
			FirstQueuedAt: row.FirstQueuedAt,
			DueAt:         row.DueAt,
		})
	}
	return result, nil
}

func (repo *GormNotificationRepository) Release(ctx context.Context, accountId uuid.UUID, notificationType valueobjects.NotificationType, dedupeKey string) error {
	if err := repo.db.WithContext(ctx).Exec(`
		DELETE FROM notification_deliveries
		WHERE account_id = ? AND notification_type = ? AND dedupe_key = ?
	`, accountId, string(notificationType), dedupeKey).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to release notification delivery claim",
			zap.String("account_id", accountId.String()),
			zap.String("notification_type", string(notificationType)),
			zap.String("dedupe_key", dedupeKey),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormNotificationRepository) DeleteSentBefore(ctx context.Context, before time.Time) (int64, error) {
	result := repo.db.WithContext(ctx).Exec(`DELETE FROM notification_deliveries WHERE sent_at < ?`, before)
	if result.Error != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete old notification deliveries",
			zap.Time("before", before),
			zap.Error(result.Error))
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (repo *GormNotificationRepository) Requeue(ctx context.Context, pending *repositories.PendingPlanNotification, dueAt time.Time) error {
	if err := repo.db.WithContext(ctx).Exec(`
		INSERT INTO pending_plan_notifications
			(client_id, trainer_id, variant, subject_type, subject_id, first_queued_at, due_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (client_id) DO NOTHING
	`,
		pending.ClientId, pending.TrainerId, string(pending.Variant), string(pending.SubjectType), pending.SubjectId,
		pending.FirstQueuedAt, dueAt,
	).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to requeue plan notification",
			zap.String("client_id", pending.ClientId.String()),
			zap.Error(err))
		return err
	}
	return nil
}
