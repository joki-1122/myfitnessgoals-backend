package commands

import "github.com/google/uuid"

// TrainingMaxCommand is one trainer-set starting weight for an exercise
// within a routine, scoped by routine since the same exercise can appear in
// multiple routines within a program with independent starting weights.
type TrainingMaxCommand struct {
	RoutineId          uuid.UUID
	ExerciseTemplateId uuid.UUID
	LoadInGrams        int
}

type SetTrainingMaxesCommand struct {
	AssignmentId  uuid.UUID
	TrainingMaxes []TrainingMaxCommand
}
