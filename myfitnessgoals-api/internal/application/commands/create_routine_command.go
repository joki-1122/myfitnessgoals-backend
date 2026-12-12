package commands

import "github.com/google/uuid"

type CreateRoutineCommand struct {
	Title    string
	ClientId *uuid.UUID // Optional - can be assigned later

	Exercises []CreateExerciseCommand
}
