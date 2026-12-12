package db

import (
	"myfitnessgoals-api/internal/domain/entities"
)

// Wr => dbWr
func toDbWorkout(entity *entities.Workout) *Workout {
	return &Workout{
		Id:          entity.Id,
		Title:       entity.Title,
		Description: entity.Description,
		UserId:      entity.UserId,
		RoutineId:   entity.RoutineId,
		StartTime:   entity.StartTime,
		EndTime:     entity.EndTime,
		Exercises:   toDbExercises(entity.Exercises),

		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		DeletedAt: entity.DeletedAt,
	}
}

// dbWr => Wr
func toWorkout(dbWorkout *Workout) *entities.Workout {
	return &entities.Workout{
		Id:          dbWorkout.Id,
		Title:       dbWorkout.Title,
		Description: dbWorkout.Description,
		UserId:      dbWorkout.UserId,
		RoutineId:   dbWorkout.RoutineId,
		StartTime:   dbWorkout.StartTime,
		EndTime:     dbWorkout.EndTime,
		Exercises:   toExercises(dbWorkout.Exercises),

		CreatedAt: dbWorkout.CreatedAt,
		UpdatedAt: dbWorkout.UpdatedAt,
		DeletedAt: dbWorkout.DeletedAt,
	}
}

// []dbWr => []Wr
func toWorkouts(dbWorkouts []Workout) []entities.Workout {
	workouts := make([]entities.Workout, 0, len(dbWorkouts))

	for i := range dbWorkouts {
		workouts = append(workouts, *toWorkout(&dbWorkouts[i]))
	}

	return workouts
}
