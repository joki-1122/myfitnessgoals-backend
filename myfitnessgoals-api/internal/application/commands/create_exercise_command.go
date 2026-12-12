package commands

import "github.com/google/uuid"

type CreateExerciseCommand struct {
	Id                 *uuid.UUID // Optional: for updates
	Index              int
	Title              string
	Notes              string
	RestSeconds        *int
	RoutineId          *uuid.UUID
	WorkoutId          *uuid.UUID
	ExerciseTemplateId uuid.UUID
	Sets               []CreateSetCommand
}
