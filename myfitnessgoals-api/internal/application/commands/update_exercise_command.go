package commands

import "github.com/google/uuid"

type UpdateExerciseCommand struct {
	Id                 uuid.UUID  // The exercise being updated
	Index              *int       // Optional: update index
	Title              *string    // Optional: update title
	Notes              *string    // Optional: update notes
	RestSeconds        *int       // Optional: update rest time
	RoutineId          *uuid.UUID // Optional: update routine association
	WorkoutId          *uuid.UUID // Optional: update workout association
	ExerciseTemplateId *uuid.UUID // Optional: update template
	// Sets               *[]UpdateSetCommand // Optional: update sets
}
