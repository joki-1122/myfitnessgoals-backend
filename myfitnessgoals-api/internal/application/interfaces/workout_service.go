package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"time"

	"github.com/google/uuid"
)

type WorkoutService interface {
	Create(context.Context, *commands.CreateWorkoutCommand) (*dtos.WorkoutDto, error)
	Get(context.Context, uuid.UUID) (*dtos.WorkoutDto, error)
	Update(context.Context, *commands.UpdateWorkoutCommand) (*dtos.WorkoutDto, error)
	Delete(context.Context, uuid.UUID) error
	GetPaginated(ctx context.Context, page, pageSize int, search string, userId *uuid.UUID, dateFrom, dateTo *time.Time) (dtos.PaginatedResponse[dtos.WorkoutDto], error)
	GetLastForRoutine(ctx context.Context, routineId, clientId uuid.UUID) (*dtos.WorkoutDto, error)
}
