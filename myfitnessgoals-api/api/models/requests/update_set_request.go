package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type UpdateSetRequest struct {
	Index               int        `json:"index"`
	Type                string     `json:"type"`
	ExerciseId          *uuid.UUID `json:"exercise_id,omitempty"`
	LoadGrams           *int       `json:"load_in_grams,omitempty"`
	Reps                *int       `json:"reps,omitempty"`
	DistanceMillimeters *int       `json:"distance_in_millimeters,omitempty"`
	DurationSeconds     *int       `json:"duration_in_seconds,omitempty"`
	RPE                 *int       `json:"rpe,omitempty"`

	PrescriptionTargetType *string `json:"prescription_target_type,omitempty"`
	PrescribedWeightGrams  *int    `json:"prescribed_weight_in_grams,omitempty"`
	PrescribedMinReps      *int    `json:"prescribed_min_reps,omitempty"`
	PrescribedMaxReps      *int    `json:"prescribed_max_reps,omitempty"`
	PrescribedPercent1RM   *int    `json:"prescribed_percent_1rm,omitempty"`
}

func (r *UpdateSetRequest) ToCommand(id uuid.UUID) commands.UpdateSetCommand {
	var exerciseId uuid.UUID
	if r.ExerciseId != nil {
		exerciseId = *r.ExerciseId
	}

	return commands.UpdateSetCommand{
		Id:                  id,
		Index:               r.Index,
		Type:                r.Type,
		ExerciseId:          exerciseId,
		LoadGrams:           r.LoadGrams,
		Reps:                r.Reps,
		DistanceMillimeters: r.DistanceMillimeters,
		DurationSeconds:     r.DurationSeconds,
		RPE:                 r.RPE,

		PrescriptionTargetType: r.PrescriptionTargetType,
		PrescribedWeightGrams:  r.PrescribedWeightGrams,
		PrescribedMinReps:      r.PrescribedMinReps,
		PrescribedMaxReps:      r.PrescribedMaxReps,
		PrescribedPercent1RM:   r.PrescribedPercent1RM,
	}
}
