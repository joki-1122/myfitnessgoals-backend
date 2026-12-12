package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type ExerciseDto struct {
	ID          uuid.UUID `json:"id"`
	Index       int       `json:"index"`
	Title       string    `json:"title"`
	Notes       string    `json:"notes"`
	RestSeconds *int      `json:"rest_seconds,omitempty"`

	RoutineID          *uuid.UUID          `json:"routine_id,omitempty"`
	WorkoutID          *uuid.UUID          `json:"workout_id,omitempty"`
	ExerciseTemplateID uuid.UUID           `json:"exercise_template_id"`
	ExerciseTemplate   ExerciseTemplateDto `json:"exerciseTemplate"`
	Sets               []SetDto            `json:"sets,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

// Converts a slice of entities to a slice of DTOs
func ToExerciseDtos(items []entities.Exercise, lang string) []ExerciseDto {
	dtos := make([]ExerciseDto, 0, len(items))
	for i := range items {
		dtos = append(dtos, *ToExerciseDto(&items[i], lang))
	}
	return dtos
}

// Converts a single entity to a DTO
func ToExerciseDto(entity *entities.Exercise, lang string) *ExerciseDto {
	return &ExerciseDto{
		ID:                 entity.Id,
		Index:              entity.Index,
		Title:              entity.Title,
		Notes:              entity.Notes,
		RestSeconds:        entity.RestSeconds,
		RoutineID:          entity.RoutineId,
		WorkoutID:          entity.WorkoutId,
		ExerciseTemplateID: entity.ExerciseTemplateId,
		ExerciseTemplate:   *ToExerciseTemplateDTO(&entity.ExerciseTemplate, lang),
		Sets:               ToSetDtos(entity.Sets),

		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		DeletedAt: entity.DeletedAt,
	}
}
