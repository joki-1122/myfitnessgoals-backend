package requests

import (
	"github.com/google/uuid"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"
)

type TrainingMaxEntry struct {
	RoutineId          uuid.UUID `json:"routine_id"`
	ExerciseTemplateId uuid.UUID `json:"exercise_template_id"`
	LoadInGrams        int       `json:"load_in_grams"`
}

// SetTrainingMaxesRequest is a plain top-level list, no envelope — matches
// the ProgramWeekRequest.Days convention.
type SetTrainingMaxesRequest struct {
	TrainingMaxes []TrainingMaxEntry `json:"training_maxes"`
}

func (r *SetTrainingMaxesRequest) ToCommand(assignmentId uuid.UUID) (commands.SetTrainingMaxesCommand, error) {
	maxes := make([]commands.TrainingMaxCommand, len(r.TrainingMaxes))
	for i, m := range r.TrainingMaxes {
		if m.LoadInGrams <= 0 {
			return commands.SetTrainingMaxesCommand{}, errors.NewValidationError(
				errors.ErrInvalidRequestFormat, "invalid_load_in_grams",
				map[string]interface{}{"load_in_grams": m.LoadInGrams},
			)
		}
		maxes[i] = commands.TrainingMaxCommand{
			RoutineId:          m.RoutineId,
			ExerciseTemplateId: m.ExerciseTemplateId,
			LoadInGrams:        m.LoadInGrams,
		}
	}
	return commands.SetTrainingMaxesCommand{
		AssignmentId:  assignmentId,
		TrainingMaxes: maxes,
	}, nil
}
