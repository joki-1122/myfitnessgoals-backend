package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type SetService interface {
	Create(context.Context, *commands.CreateSetCommand) (*dtos.SetDto, error)
	Get(context.Context, uuid.UUID) (*dtos.SetDto, error)
	Update(context.Context, *commands.UpdateSetCommand) (*dtos.SetDto, error)
	Delete(context.Context, uuid.UUID) error
}
