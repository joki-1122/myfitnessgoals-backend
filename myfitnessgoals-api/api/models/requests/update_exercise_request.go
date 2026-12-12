package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type UpdateExerciseRequest struct {
	Index              *int       `json:"index,omitempty"`
	Title              *string    `json:"title,omitempty"`
	Notes              *string    `json:"notes,omitempty"`
	RestSeconds        *int       `json:"rest_seconds,omitempty"`
	RoutineId          *uuid.UUID `json:"routine_id,omitempty"`
	WorkoutId          *uuid.UUID `json:"workout_id,omitempty"`
	ExerciseTemplateId *uuid.UUID `json:"exercise_template_id,omitempty"`
	// Sets could be added here if you want to allow updating sets
}

func (r *UpdateExerciseRequest) ToCommand(id uuid.UUID) commands.UpdateExerciseCommand {
	return commands.UpdateExerciseCommand{
		Id:                 id,
		Index:              r.Index,
		Title:              r.Title,
		Notes:              r.Notes,
		RestSeconds:        r.RestSeconds,
		RoutineId:          r.RoutineId,
		WorkoutId:          r.WorkoutId,
		ExerciseTemplateId: r.ExerciseTemplateId,
		// Sets: r.Sets, // if you add sets
	}
}
