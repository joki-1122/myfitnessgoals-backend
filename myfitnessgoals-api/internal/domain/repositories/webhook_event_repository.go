package repositories

import (
	"context"
	"errors"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
)

// ErrEventAlreadyProcessed is returned when attempting to claim an event that was already processed.
var ErrEventAlreadyProcessed = errors.New("webhook event already processed")

// WebhookEventTypeCount holds the count of processed events per type.
type WebhookEventTypeCount struct {
	Type  string
	Count int64
}

type WebhookEventRepository interface {
	// TryClaim attempts to atomically claim an event for processing.
	// Returns ErrEventAlreadyProcessed if the event was already claimed.
	// This provides race-condition-safe idempotency.
	TryClaim(ctx context.Context, event *entities.WebhookEvent) error

	// GetPaginated returns webhook events ordered by processed_at DESC with optional time range and category filters.
	GetPaginated(ctx context.Context, page, pageSize int, from, to *time.Time, category string) ([]entities.WebhookEvent, int64, error)

	// GetEventTypeCounts returns per-type event counts within the optional time range.
	GetEventTypeCounts(ctx context.Context, from, to *time.Time) ([]WebhookEventTypeCount, error)
}
