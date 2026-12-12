package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type ExerciseTemplateService interface {
	CreateExerciseTemplate(context.Context, *commands.CreateExerciseTemplateCommand) (uuid.UUID, error)
	UpdateExerciseTemplate(context.Context, *commands.UpdateExerciseTemplateCommand) error
	DeleteExerciseTemplate(context.Context, uuid.UUID) error
	GetPaginated(ctx context.Context, page, pageSize int, search, muscleGroup, equipment string, mine *bool) (dtos.PaginatedResponse[dtos.ExerciseTemplateDto], error)
}
