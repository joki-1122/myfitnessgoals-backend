package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateSetRequest struct {
	Id                  *uuid.UUID `json:"id,omitempty"` // Optional: for updates
	Index               int        `json:"index"`
	Type                string     `json:"type"`
	LoadGrams           *int       `json:"load_in_grams,omitempty"`
	Reps                *int       `json:"reps,omitempty"`
	DistanceMillimeters *int       `json:"distance_in_millimeters,omitempty"`
	DurationSeconds     *int       `json:"duration_in_seconds,omitempty"`
	RPE                 *int       `json:"rpe,omitempty"`
	ExerciseId          *uuid.UUID `json:"exercise_id,omitempty"` // Optional: not needed when creating sets as part of exercise/routine

	PrescriptionTargetType *string `json:"prescription_target_type,omitempty"`
	PrescribedWeightGrams  *int    `json:"prescribed_weight_in_grams,omitempty"`
	PrescribedMinReps      *int    `json:"prescribed_min_reps,omitempty"`
	PrescribedMaxReps      *int    `json:"prescribed_max_reps,omitempty"`
	PrescribedPercent1RM   *int    `json:"prescribed_percent_1rm,omitempty"`
}

func (r *CreateSetRequest) ToCommand() commands.CreateSetCommand {
	var exerciseId uuid.UUID
	if r.ExerciseId != nil {
		exerciseId = *r.ExerciseId
	}

	return commands.CreateSetCommand{
		Id:                  r.Id,
		Index:               r.Index,
		Type:                r.Type,
		LoadGrams:           r.LoadGrams,
		Reps:                r.Reps,
		DistanceMillimeters: r.DistanceMillimeters,
		DurationSeconds:     r.DurationSeconds,
		RPE:                 r.RPE,
		ExerciseId:          exerciseId,

		PrescriptionTargetType: r.PrescriptionTargetType,
		PrescribedWeightGrams:  r.PrescribedWeightGrams,
		PrescribedMinReps:      r.PrescribedMinReps,
		PrescribedMaxReps:      r.PrescribedMaxReps,
		PrescribedPercent1RM:   r.PrescribedPercent1RM,
	}
}
