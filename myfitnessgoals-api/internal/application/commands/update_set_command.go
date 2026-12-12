package commands

import "github.com/google/uuid"

type UpdateSetCommand struct {
	Id                  uuid.UUID
	Index               int
	Type                string
	ExerciseId          uuid.UUID
	LoadGrams           *int
	Reps                *int
	DistanceMillimeters *int
	DurationSeconds     *int
	RPE                 *int

	// PrescriptionTargetType nil leaves an existing prescription untouched;
	// a non-nil pointer (including one pointing at "") explicitly replaces or
	// clears it. See CreateSetCommand for the same convention.
	PrescriptionTargetType *string
	PrescribedWeightGrams  *int
	PrescribedMinReps      *int
	PrescribedMaxReps      *int
	PrescribedPercent1RM   *int
}
