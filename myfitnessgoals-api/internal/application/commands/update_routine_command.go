package commands

import "github.com/google/uuid"

type UpdateRotuineCommand struct {
	Id        uuid.UUID
	Title     string
	Exercises []CreateExerciseCommand
}
