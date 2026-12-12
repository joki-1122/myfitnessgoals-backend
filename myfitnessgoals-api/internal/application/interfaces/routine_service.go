package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type RoutineService interface {
	Create(context.Context, *commands.CreateRoutineCommand) (*dtos.RoutineDto, error)
	Get(context.Context, uuid.UUID) (*dtos.RoutineDto, error)
	Update(context.Context, *commands.UpdateRotuineCommand) (*dtos.RoutineDto, error)
	Delete(context.Context, uuid.UUID) error
	GetPaginated(ctx context.Context, page, pageSize int, search string, assigned *string, filterUserId *uuid.UUID, filterCreatedBy *uuid.UUID) (dtos.PaginatedResponse[dtos.RoutineDto], error)
	AssignToClient(context.Context, *commands.AssignRoutineToClientCommand) (*dtos.RoutineDto, error)
}
