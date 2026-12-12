package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type UpdateRoutineRequest struct {
	Title     string                  `json:"title"`
	Exercises []CreateExerciseRequest `json:"exercises"`
}

func (r *UpdateRoutineRequest) ToCommand(id uuid.UUID) commands.UpdateRotuineCommand {
	exercises := make([]commands.CreateExerciseCommand, len(r.Exercises))
	for i, e := range r.Exercises {
		exercises[i] = e.ToCommand()
	}

	return commands.UpdateRotuineCommand{
		Id:        id,
		Title:     r.Title,
		Exercises: exercises,
	}
}
