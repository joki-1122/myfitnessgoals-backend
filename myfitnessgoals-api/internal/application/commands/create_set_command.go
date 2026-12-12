package commands

import "github.com/google/uuid"

type CreateSetCommand struct {
	Id                  *uuid.UUID // Optional: for updates
	Index               int
	Type                string
	ExerciseId          uuid.UUID
	LoadGrams           *int
	Reps                *int
	DistanceMillimeters *int
	DurationSeconds     *int
	RPE                 *int

	// PrescriptionTargetType is a pointer because, unlike Type, an absent value
	// and an explicitly-empty value mean different things when this command is
	// reused for nested set updates (Exercise.UpdateSets): nil leaves an
	// existing prescription untouched, "" clears it.
	PrescriptionTargetType *string
	PrescribedWeightGrams  *int
	PrescribedMinReps      *int
	PrescribedMaxReps      *int
	PrescribedPercent1RM   *int
}
