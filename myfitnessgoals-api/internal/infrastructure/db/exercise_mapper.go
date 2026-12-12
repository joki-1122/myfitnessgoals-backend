package db

import (
	"myfitnessgoals-api/internal/domain/entities"
)

// Ex => dbEx
func toDbExercise(exercise *entities.Exercise) Exercise {
	dbExercise := Exercise{
		Id:          exercise.Id,
		Index:       exercise.Index,
		Title:       exercise.Title,
		Notes:       exercise.Notes,
		RestSeconds: exercise.RestSeconds,

		RoutineId:          exercise.RoutineId,
		WorkoutId:          exercise.WorkoutId,
		ExerciseTemplateId: exercise.ExerciseTemplateId,

		Sets: toDbSets(exercise.Sets),

		CreatedAt: exercise.CreatedAt,
		UpdatedAt: exercise.UpdatedAt,
		DeletedAt: exercise.DeletedAt,
	}
	return dbExercise
}

func toDbExercises(exercises []entities.Exercise) []Exercise {
	dbExercises := make([]Exercise, 0, len(exercises))
	for i := range exercises {
		dbExercises = append(dbExercises, toDbExercise(&exercises[i]))
	}
	return dbExercises
}

// []dbEx => []Ex
func toExercises(dbExercises []Exercise) []entities.Exercise {
	exercises := make([]entities.Exercise, 0, len(dbExercises))
	for i := range dbExercises {
		exercises = append(exercises, toExercise(&dbExercises[i]))
	}

	return exercises
}

// dbEx => Ex
func toExercise(dbExercise *Exercise) entities.Exercise {
	exercise := entities.Exercise{
		Id:          dbExercise.Id,
		Index:       dbExercise.Index,
		Title:       dbExercise.Title,
		Notes:       dbExercise.Notes,
		RestSeconds: dbExercise.RestSeconds,
		Sets:        toSets(dbExercise.Sets), // []entities.Set

		RoutineId:          dbExercise.RoutineId,
		WorkoutId:          dbExercise.WorkoutId,
		ExerciseTemplateId: dbExercise.ExerciseTemplateId,
		ExerciseTemplate:   *toExerciseTemplate(&dbExercise.ExerciseTemplate),

		CreatedAt: dbExercise.CreatedAt,
		UpdatedAt: dbExercise.UpdatedAt,
		DeletedAt: dbExercise.DeletedAt,
	}

	return exercise
}
