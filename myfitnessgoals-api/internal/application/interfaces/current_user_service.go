package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
)

type CurrentUserService interface {
	Get(context.Context) (*shared.CurrentUser, error)
	GetCurrentTrainer(context.Context) (*entities.Trainer, error)
	GetCurrentClient(context.Context) (*entities.Client, error)
}
