package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateRoutineRequest struct {
	Title     string                  `json:"title"`
	ClientId  *string                 `json:"client_id,omitempty"` // Optional
	Exercises []CreateExerciseRequest `json:"exercises"`
}

func (r *CreateRoutineRequest) ToCommand() commands.CreateRoutineCommand {
	exercises := make([]commands.CreateExerciseCommand, len(r.Exercises))
	for i, e := range r.Exercises {
		exercises[i] = e.ToCommand()
	}

	var clientId *uuid.UUID
	if r.ClientId != nil && *r.ClientId != "" {
		parsed, err := uuid.Parse(*r.ClientId)
		if err == nil {
			clientId = &parsed
		}
	}

	return commands.CreateRoutineCommand{
		Title:     r.Title,
		ClientId:  clientId,
		Exercises: exercises,
	}
}
