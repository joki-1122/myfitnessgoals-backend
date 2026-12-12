package gateway

import (
	"context"

	"myfitnessgoals-api/internal/domain/entities"
)

// WebhookResult contains all entities extracted from a webhook event.
type WebhookResult struct {
	EventID      string
	EventType    string
	Subscription *entities.Subscription
	Payment      *entities.Payment
}

// WebhookGateway processes Stripe webhook events with single signature verification.
type WebhookGateway interface {
	// ProcessEvent verifies the webhook signature and extracts relevant entities.
	// Returns the event ID and type for idempotency tracking.
	ProcessEvent(ctx context.Context, payload []byte, signature string) (*WebhookResult, error)
}
