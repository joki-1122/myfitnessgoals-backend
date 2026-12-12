package entities

import (
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusSucceeded PaymentStatus = "succeeded"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusCanceled  PaymentStatus = "canceled"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type Payment struct {
	ID                   uuid.UUID     `json:"id"`
	UserID               uuid.UUID     `json:"user_id"`
	StripeSubscriptionID string        `json:"stripe_subscription_id"`
	StripePaymentID      string        `json:"stripe_payment_id"`
	Amount               int64         `json:"amount"`
	Currency             string        `json:"currency"`
	Status               PaymentStatus `json:"status"`
	Description          string        `json:"description"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
}

func NewPayment(userID uuid.UUID, stripePaymentID, stripeSubscriptionID string, amount int64, currency, description string) *Payment {
	now := time.Now().UTC()
	return &Payment{
		ID:                   uuid.New(),
		UserID:               userID,
		StripeSubscriptionID: stripeSubscriptionID,
		StripePaymentID:      stripePaymentID,
		Amount:               amount,
		Currency:             currency,
		Status:               PaymentStatusPending,
		Description:          description,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}

func (p *Payment) UpdateStatus(status PaymentStatus) {
	p.Status = status
	p.UpdatedAt = time.Now().UTC()
}

func (p *Payment) IsSuccessful() bool {
	return p.Status == PaymentStatusSucceeded
}

func (p *Payment) IsFailed() bool {
	return p.Status == PaymentStatusFailed || p.Status == PaymentStatusCanceled
}
