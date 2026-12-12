package interfaces

import (
	"context"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type SubscriptionService interface {
	Create(ctx context.Context, command *commands.CreateSubscriptionCommand) (*string, error)
	GetPlans(ctx context.Context) (any, error)
	ProcessWebhook(ctx context.Context, payload []byte, signature string) error
	CheckIsSubscriptionActive(ctx context.Context) (bool, error)
	GetPlanForTrainer(ctx context.Context, trainerID uuid.UUID) (string, error)
	GetTrainerClientLimit(ctx context.Context) (*dtos.TrainerClientLimitDTO, error)
	GetSubscriptionStatus(ctx context.Context) (*dtos.SubscriptionStatusDTO, error)
	InvalidateSubscriptionCache(ctx context.Context, trainerID uuid.UUID)
}
