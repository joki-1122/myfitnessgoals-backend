package dtos

import (
	"strings"
	"time"

	"myfitnessgoals-api/internal/domain/repositories"

	"github.com/google/uuid"
)

type PaymentQueueItemDto struct {
	ID                   uuid.UUID `json:"id"`
	TrainerID            uuid.UUID `json:"trainer_id"`
	TrainerEmail         string    `json:"trainer_email"`
	TrainerName          string    `json:"trainer_name"`
	StripePaymentID      string    `json:"stripe_payment_id"`
	StripeSubscriptionID string    `json:"stripe_subscription_id"`
	Amount               int64     `json:"amount"`
	Currency             string    `json:"currency"`
	Status               string    `json:"status"`
	Description          string    `json:"description"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func ToPaymentQueueItemDto(item *repositories.PaymentQueueItem) PaymentQueueItemDto {
	return PaymentQueueItemDto{
		ID:                   item.ID,
		TrainerID:            item.UserID,
		TrainerEmail:         item.TrainerEmail,
		TrainerName:          strings.TrimSpace(item.TrainerFirstName + " " + item.TrainerLastName),
		StripePaymentID:      item.StripePaymentID,
		StripeSubscriptionID: item.StripeSubscriptionID,
		Amount:               item.Amount,
		Currency:             item.Currency,
		Status:               item.Status,
		Description:          item.Description,
		CreatedAt:            item.CreatedAt,
		UpdatedAt:            item.UpdatedAt,
	}
}

func ToPaymentQueueItemDtos(items []repositories.PaymentQueueItem) []PaymentQueueItemDto {
	result := make([]PaymentQueueItemDto, len(items))
	for i := range items {
		result[i] = ToPaymentQueueItemDto(&items[i])
	}
	return result
}
