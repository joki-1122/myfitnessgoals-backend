package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type WorkoutDto struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	UserId      uuid.UUID  `json:"user_id"`
	RoutineId   *uuid.UUID `json:"routine_id"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     time.Time  `json:"end_time"`

	Exercises []ExerciseDto `json:"exercises,omitempty"`

	// NewRecords lists any personal records this workout just set — set by
	// the service after ToWorkoutDto returns, not by the mapper itself, since
	// it isn't part of the Workout entity.
	NewRecords []PersonalRecordDto `json:"new_records,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func ToWorkoutDtos(items []entities.Workout, lang string) []WorkoutDto {
	dTOs := make([]WorkoutDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToWorkoutDto(&items[i], lang))
	}

	return dTOs
}

func ToWorkoutDto(entity *entities.Workout, lang string) *WorkoutDto {
	return &WorkoutDto{
		ID:          entity.Id,
		Title:       entity.Title,
		Description: entity.Description,
		UserId:      entity.UserId,
		RoutineId:   entity.RoutineId,
		StartTime:   entity.StartTime,
		EndTime:     entity.EndTime,
		Exercises:   ToExerciseDtos(entity.Exercises, lang),

		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		DeletedAt: entity.DeletedAt,
	}
}
