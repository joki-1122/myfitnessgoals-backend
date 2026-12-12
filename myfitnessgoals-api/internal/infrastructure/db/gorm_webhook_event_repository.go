package db

import (
	"context"
	"errors"
	"strings"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"

	"gorm.io/gorm"
)

// WebhookEventDBModel stores processed Stripe webhook event IDs
type WebhookEventDBModel struct {
	ID          string    `gorm:"primaryKey;size:100"` // Stripe event ID
	Type        string    `gorm:"size:100;not null"`
	ProcessedAt time.Time `gorm:"not null"`
}

func (WebhookEventDBModel) TableName() string { return "payment.webhook_events" }

type gormWebhookEventRepository struct {
	db *gorm.DB
}

func NewWebhookEventRepository(db *gorm.DB) repositories.WebhookEventRepository {
	return &gormWebhookEventRepository{db: db}
}

// TryClaim attempts to atomically claim an event for processing.
// Uses INSERT with primary key constraint to prevent race conditions.
func (r *gormWebhookEventRepository) TryClaim(ctx context.Context, event *entities.WebhookEvent) error {
	dbModel := &WebhookEventDBModel{
		ID:          event.ID,
		Type:        event.Type,
		ProcessedAt: event.ProcessedAt,
	}

	err := r.db.WithContext(ctx).Create(dbModel).Error
	if err != nil {
		if isDuplicateKeyError(err) {
			return repositories.ErrEventAlreadyProcessed
		}
		return err
	}

	return nil
}

// categoryToPrefix returns the SQL LIKE prefix for a category filter.
func categoryToPrefix(category string) string {
	return entities.WebhookCategoryTypePrefix(category)
}

func (r *gormWebhookEventRepository) GetPaginated(ctx context.Context, page, pageSize int, from, to *time.Time, category string) ([]entities.WebhookEvent, int64, error) {
	q := r.db.WithContext(ctx).Model(&WebhookEventDBModel{})

	if from != nil {
		q = q.Where("processed_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("processed_at <= ?", *to)
	}
	if prefix := categoryToPrefix(category); prefix != "" {
		q = q.Where("type LIKE ?", prefix+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []WebhookEventDBModel
	offset := (page - 1) * pageSize
	if err := q.Order("processed_at DESC").Offset(offset).Limit(pageSize).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	events := make([]entities.WebhookEvent, len(models))
	for i, m := range models {
		events[i] = entities.WebhookEvent{ID: m.ID, Type: m.Type, ProcessedAt: m.ProcessedAt}
	}

	return events, total, nil
}

func (r *gormWebhookEventRepository) GetEventTypeCounts(ctx context.Context, from, to *time.Time) ([]repositories.WebhookEventTypeCount, error) {
	q := r.db.WithContext(ctx).Model(&WebhookEventDBModel{})

	if from != nil {
		q = q.Where("processed_at >= ?", *from)
	}
	if to != nil {
		q = q.Where("processed_at <= ?", *to)
	}

	var rows []struct {
		Type  string
		Count int64
	}
	if err := q.Select("type, count(*) as count").Group("type").Order("count DESC").Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make([]repositories.WebhookEventTypeCount, len(rows))
	for i, row := range rows {
		counts[i] = repositories.WebhookEventTypeCount{Type: row.Type, Count: row.Count}
	}

	return counts, nil
}

// isDuplicateKeyError checks if the error is a duplicate key/unique constraint violation.
func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "duplicate key") ||
		strings.Contains(errMsg, "unique constraint") ||
		strings.Contains(errMsg, "violates unique constraint") ||
		strings.Contains(errMsg, "duplicate entry") ||
		errors.Is(err, gorm.ErrDuplicatedKey)
}
