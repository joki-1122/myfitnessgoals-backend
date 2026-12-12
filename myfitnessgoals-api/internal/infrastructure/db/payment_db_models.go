package db

import (
	"time"

	"github.com/google/uuid"
)

// SubscriptionDBModel represents a Stripe-backed subscription in the database
type SubscriptionDBModel struct {
	ID                   uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID               uuid.UUID `gorm:"type:uuid;not null;index"`
	StripeSubscriptionID string    `gorm:"size:100;uniqueIndex;not null"`
	StripeCustomerID     string    `gorm:"size:100;not null;index"`
	StripePriceID        string    `gorm:"size:100;not null"`
	Plan                 string    `gorm:"size:50;not null"`
	Status               string    `gorm:"size:20;not null"`
	CurrentPeriodStart   *time.Time
	CurrentPeriodEnd     *time.Time
	CancelAtPeriodEnd    bool `gorm:"default:false"`
	CanceledAt           *time.Time
	LastReminderSentAt   *time.Time
	CreatedAt            time.Time `gorm:"autoCreateTime:milli"`
	UpdatedAt            time.Time `gorm:"autoUpdateTime:milli"`
}

// PaymentDBModel represents a payment event (invoice/charge) in the database
type PaymentDBModel struct {
	ID                   uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID               uuid.UUID `gorm:"type:uuid;not null;index"`
	StripeSubscriptionID string    `gorm:"size:100;not null;index"`
	StripePaymentID      string    `gorm:"size:100;uniqueIndex;not null"`
	Amount               int64     `gorm:"not null"`
	Currency             string    `gorm:"size:10;not null"`
	Status               string    `gorm:"size:20;not null"`
	Description          string    `gorm:"size:500"`
	CreatedAt            time.Time `gorm:"autoCreateTime:milli"`
	UpdatedAt            time.Time `gorm:"autoUpdateTime:milli"`
}

func (SubscriptionDBModel) TableName() string { return "payment.subscriptions" }
func (PaymentDBModel) TableName() string      { return "payment.payments" }
