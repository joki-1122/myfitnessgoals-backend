package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type TrainerService interface {
	RegisterTrainer(context.Context, *commands.RegisterTrainerCommand) (*commands.LoginResult, error)
	GetCurrentTrainer(context.Context) (*dtos.TrainerDto, error)
	GetPaginated(ctx context.Context, page, pageSize int, search, lang string) (dtos.PaginatedResponse[dtos.TrainerDto], error)
}
