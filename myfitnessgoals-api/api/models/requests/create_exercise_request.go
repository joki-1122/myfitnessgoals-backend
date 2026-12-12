package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateExerciseRequest struct {
	Id                 *uuid.UUID         `json:"id,omitempty"` // Optional: for updates
	Index              int                `json:"index"`
	Title              string             `json:"title"`
	Notes              string             `json:"notes"`
	RestSeconds        *int               `json:"rest_seconds,omitempty"`
	RoutineId          *uuid.UUID         `json:"routine_id,omitempty"`
	WorkoutId          *uuid.UUID         `json:"workout_id,omitempty"`
	ExerciseTemplateId uuid.UUID          `json:"exercise_template_id"`
	Sets               []CreateSetRequest `json:"sets"`
}

func (r *CreateExerciseRequest) ToCommand() commands.CreateExerciseCommand {
	sets := make([]commands.CreateSetCommand, len(r.Sets))
	for i := range r.Sets {
		sets[i] = r.Sets[i].ToCommand()
	}

	return commands.CreateExerciseCommand{
		Id:                 r.Id,
		Index:              r.Index,
		Title:              r.Title,
		Notes:              r.Notes,
		RestSeconds:        r.RestSeconds,
		RoutineId:          r.RoutineId,
		WorkoutId:          r.WorkoutId,
		ExerciseTemplateId: r.ExerciseTemplateId,
		Sets:               sets,
	}
}
