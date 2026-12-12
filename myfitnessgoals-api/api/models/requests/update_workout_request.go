package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type UpdateWorkoutRequest struct {
	Title     string                  `json:"title"`
	Exercises []CreateExerciseRequest `json:"exercises"`
}

func (r *UpdateWorkoutRequest) ToCommand(id uuid.UUID) commands.UpdateWorkoutCommand {
	exercises := make([]commands.CreateExerciseCommand, len(r.Exercises))
	for i, e := range r.Exercises {
		exercises[i] = e.ToCommand()
	}

	return commands.UpdateWorkoutCommand{
		Id:        id,
		Title:     r.Title,
		Exercises: exercises,
	}
}
