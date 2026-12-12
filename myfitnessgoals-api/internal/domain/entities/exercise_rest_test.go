package entities

import (
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

// existingExerciseFixture builds an exercise with a known ID so update paths can
// match it by ID and exercise the existing-exercise branch.
func existingExerciseFixture(parentRoutineId, parentWorkoutId *uuid.UUID) Exercise {
	return Exercise{
		Id:                 uuid.New(),
		Index:              0,
		Title:              "Bench Press",
		ExerciseTemplateId: uuid.New(),
		RoutineId:          parentRoutineId,
		WorkoutId:          parentWorkoutId,
		CreatedAt:          time.Unix(0, 0).UTC(),
		UpdatedAt:          time.Unix(0, 0).UTC(),
	}
}

// Routine.Update must reject a negative rest period on the existing-exercise
// branch, not just on create (NewExercise).
func TestRoutine_Update_RejectsNegativeRestSeconds(t *testing.T) {
	routineId := uuid.New()
	existing := existingExerciseFixture(&routineId, nil)

	routine := &Routine{
		Id:        routineId,
		Title:     "Push Day",
		CreatedBy: uuid.New(),
		Exercises: []Exercise{existing},
	}

	negativeRest := -1
	err := routine.Update("Push Day", []commands.CreateExerciseCommand{
		{
			Id:                 &existing.Id,
			Index:              0,
			Title:              "Bench Press",
			RestSeconds:        &negativeRest,
			ExerciseTemplateId: existing.ExerciseTemplateId,
		},
	})

	if err == nil {
		t.Fatal("expected error for negative rest seconds on routine update, got nil")
	}
}

// Workout.Update must reject a negative rest period on the existing-exercise
// branch, not just on create (NewExercise).
func TestWorkout_Update_RejectsNegativeRestSeconds(t *testing.T) {
	workoutId := uuid.New()
	existing := existingExerciseFixture(nil, &workoutId)

	start := time.Unix(1_000, 0).UTC()
	workout := &Workout{
		Id:        workoutId,
		Title:     "Morning Workout",
		UserId:    uuid.New(),
		StartTime: start,
		EndTime:   start.Add(time.Hour),
		Exercises: []Exercise{existing},
	}

	negativeRest := -5
	err := workout.Update(nil, nil, nil, nil, []commands.CreateExerciseCommand{
		{
			Id:                 &existing.Id,
			Index:              0,
			Title:              "Bench Press",
			RestSeconds:        &negativeRest,
			ExerciseTemplateId: existing.ExerciseTemplateId,
		},
	})

	if err == nil {
		t.Fatal("expected error for negative rest seconds on workout update, got nil")
	}
}
