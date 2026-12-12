package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type ExerciseService interface {
	Create(context.Context, *commands.CreateExerciseCommand) (*dtos.ExerciseDto, error)
	Get(context.Context, uuid.UUID) (*dtos.ExerciseDto, error)
	Update(context.Context, *commands.UpdateExerciseCommand) (*dtos.ExerciseDto, error)
	Delete(context.Context, uuid.UUID) error
}
