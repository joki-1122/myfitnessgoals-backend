package stripe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"

	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/customer"
	"github.com/stripe/stripe-go/v82/subscription"
	"github.com/stripe/stripe-go/v82/webhook"
)

// WebhookGateway processes Stripe webhook events with single signature verification.
type WebhookGateway struct {
	config *Config
}

func NewWebhookGateway(config *Config) *WebhookGateway {
	return &WebhookGateway{config: config}
}

// ProcessEvent verifies the webhook signature and extracts relevant entities.
// Returns the event ID for idempotency tracking.
func (g *WebhookGateway) ProcessEvent(ctx context.Context, payload []byte, sigHeader string) (*gateway.WebhookResult, error) {
	event, err := webhook.ConstructEvent(payload, sigHeader, g.config.WebhookSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid webhook signature: %w", err)
	}

	result := &gateway.WebhookResult{
		EventID:   event.ID,
		EventType: string(event.Type),
	}

	switch event.Type {
	case "checkout.session.completed":
		sub, err := g.handleCheckoutSession(ctx, event.Data.Raw)
		if err != nil {
			return nil, fmt.Errorf("failed to handle checkout.session.completed: %w", err)
		}
		result.Subscription = sub

	case "customer.subscription.created",
		"customer.subscription.updated",
		"customer.subscription.deleted":
		sub, err := g.handleSubscriptionEvent(ctx, event.Data.Raw)
		if err != nil {
			return nil, fmt.Errorf("failed to handle %s: %w", event.Type, err)
		}
		result.Subscription = sub

	case "invoice.paid", "invoice.payment_succeeded", "invoice.payment_failed":
		payment, err := g.handleInvoiceEvent(ctx, event.Data.Raw, string(event.Type))
		if err != nil {
			return nil, fmt.Errorf("failed to handle %s: %w", event.Type, err)
		}
		result.Payment = payment

	default:
		// Unhandled event type - return result with just event metadata
	}

	return result, nil
}

func (g *WebhookGateway) handleCheckoutSession(ctx context.Context, raw json.RawMessage) (*entities.Subscription, error) {
	var sess stripe.CheckoutSession
	if err := json.Unmarshal(raw, &sess); err != nil {
		return nil, fmt.Errorf("failed to parse checkout session: %w", err)
	}

	if sess.Subscription == nil || sess.Subscription.ID == "" {
		return nil, errors.New("no subscription found in checkout session")
	}

	userID, err := parseUserID(sess.Metadata)
	if err != nil {
		return nil, err
	}

	params := &stripe.SubscriptionParams{}
	params.Context = ctx
	sub, err := subscription.Get(sess.Subscription.ID, params)
	if err != nil {
		return nil, MapStripeError(err, "fetch subscription details")
	}

	return g.mapSubscription(userID, sub), nil
}

func (g *WebhookGateway) handleSubscriptionEvent(ctx context.Context, raw json.RawMessage) (*entities.Subscription, error) {
	var sub stripe.Subscription
	if err := json.Unmarshal(raw, &sub); err != nil {
		return nil, fmt.Errorf("failed to parse subscription: %w", err)
	}

	params := &stripe.CustomerParams{}
	params.Context = ctx
	cust, err := customer.Get(sub.Customer.ID, params)
	if err != nil {
		return nil, MapStripeError(err, "fetch customer for subscription")
	}

	userID, err := parseUserID(cust.Metadata)
	if err != nil {
		return nil, err
	}

	return g.mapSubscription(userID, &sub), nil
}

func (g *WebhookGateway) handleInvoiceEvent(ctx context.Context, raw json.RawMessage, eventType string) (*entities.Payment, error) {
	var inv stripe.Invoice
	if err := json.Unmarshal(raw, &inv); err != nil {
		return nil, fmt.Errorf("failed to parse invoice: %w", err)
	}

	params := &stripe.CustomerParams{}
	params.Context = ctx
	cust, err := customer.Get(inv.Customer.ID, params)
	if err != nil {
		return nil, MapStripeError(err, "fetch customer for invoice")
	}

	userID, err := parseUserID(cust.Metadata)
	if err != nil {
		return nil, err
	}

	var status entities.PaymentStatus
	switch eventType {
	case "invoice.paid", "invoice.payment_succeeded":
		status = entities.PaymentStatusSucceeded
	case "invoice.payment_failed":
		status = entities.PaymentStatusFailed
	default:
		status = entities.PaymentStatusPending
	}

	// Extract subscription ID with fallback for different API versions
	stripeSubscriptionID := extractSubscriptionID(&inv)

	description := "Subscription payment"
	if inv.Description != "" {
		description = inv.Description
	}

	payment := entities.NewPayment(
		userID,
		inv.ID,
		stripeSubscriptionID,
		inv.AmountPaid,
		string(inv.Currency),
		description,
	)
	payment.UpdateStatus(status)

	return payment, nil
}

// extractSubscriptionID extracts subscription ID from invoice.
func extractSubscriptionID(inv *stripe.Invoice) string {
	// Use Parent.SubscriptionDetails structure
	if inv.Parent != nil && inv.Parent.SubscriptionDetails != nil && inv.Parent.SubscriptionDetails.Subscription != nil {
		return inv.Parent.SubscriptionDetails.Subscription.ID
	}

	return ""
}

func (g *WebhookGateway) mapSubscription(userID uuid.UUID, sub *stripe.Subscription) *entities.Subscription {
	var periodStart, periodEnd, canceledAt *time.Time
	var priceID, plan string

	if len(sub.Items.Data) > 0 {
		item := sub.Items.Data[0]
		priceID = item.Price.ID
		plan = g.config.GetPlanName(priceID)

		if item.CurrentPeriodStart != 0 {
			t := time.Unix(item.CurrentPeriodStart, 0)
			periodStart = &t
		}

		if item.CurrentPeriodEnd != 0 {
			t := time.Unix(item.CurrentPeriodEnd, 0)
			periodEnd = &t
		}
	}

	if sub.CanceledAt != 0 {
		t := time.Unix(sub.CanceledAt, 0)
		canceledAt = &t
	}

	return &entities.Subscription{
		UserID:               userID,
		StripeSubscriptionID: sub.ID,
		StripeCustomerID:     sub.Customer.ID,
		StripePriceID:        priceID,
		Plan:                 plan,
		Status:               entities.SubscriptionStatus(sub.Status),
		CurrentPeriodStart:   periodStart,
		CurrentPeriodEnd:     periodEnd,
		CancelAtPeriodEnd:    sub.CancelAtPeriodEnd,
		CanceledAt:           canceledAt,
	}
}
