package entities

import "github.com/google/uuid"

// TrainingMax is a trainer-set starting weight for one exercise within one
// routine of a program assignment. Scoped by routine (not globally per
// exercise) because the same exercise can appear in multiple routines within
// a program (e.g. Bench Press in both "Push A" and "Push B") with
// independent starting weights.
type TrainingMax struct {
	RoutineId          uuid.UUID
	ExerciseTemplateId uuid.UUID
	LoadInGrams        int
}
