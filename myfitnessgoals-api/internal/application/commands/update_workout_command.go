package commands

import "github.com/google/uuid"

type UpdateWorkoutCommand struct {
	Id        uuid.UUID
	Title     string
	Exercises []CreateExerciseCommand
}
