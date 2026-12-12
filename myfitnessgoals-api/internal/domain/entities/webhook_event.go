package entities

import (
	"strings"
	"time"
)

// WebhookEvent tracks processed Stripe webhook events for idempotency.
// Prevents duplicate processing when Stripe retries webhook delivery.
type WebhookEvent struct {
	ID          string    `json:"id"` // Stripe event ID (e.g., "evt_1234...")
	Type        string    `json:"type"`
	ProcessedAt time.Time `json:"processed_at"`
}

func NewWebhookEvent(id, eventType string) *WebhookEvent {
	return &WebhookEvent{
		ID:          id,
		Type:        eventType,
		ProcessedAt: time.Now().UTC(),
	}
}

// Category returns the high-level category for this event type.
func (e *WebhookEvent) Category() string {
	return WebhookEventCategory(e.Type)
}

// WebhookEventCategory maps a Stripe event type string to its category name.
// This is the single source of truth for category classification.
func WebhookEventCategory(eventType string) string {
	switch {
	case strings.HasPrefix(eventType, "checkout."):
		return "checkout"
	case strings.HasPrefix(eventType, "customer.subscription."):
		return "subscription"
	case strings.HasPrefix(eventType, "invoice."):
		return "invoice"
	default:
		return "other"
	}
}

// WebhookCategoryTypePrefix returns the Stripe event type prefix for a given category.
// Used for SQL LIKE filtering. Returns empty string for unknown categories.
func WebhookCategoryTypePrefix(category string) string {
	switch strings.ToLower(category) {
	case "checkout":
		return "checkout."
	case "subscription":
		return "customer.subscription."
	case "invoice":
		return "invoice."
	default:
		return ""
	}
}

// ValidWebhookCategories lists the accepted category filter values.
var ValidWebhookCategories = map[string]bool{
	"checkout":     true,
	"subscription": true,
	"invoice":      true,
}
