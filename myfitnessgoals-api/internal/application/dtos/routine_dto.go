package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type RoutineDto struct {
	ID        uuid.UUID  `json:"id"`
	Title     string     `json:"title"`
	UserId    *uuid.UUID `json:"user_id,omitempty"`
	CreatedBy uuid.UUID  `json:"created_by"`

	Exercises []ExerciseDto `json:"exercises,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func ToRoutineDTOs(items []entities.Routine, lang string) []RoutineDto {
	dTOs := make([]RoutineDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToRoutineDTO(&items[i], lang))
	}

	return dTOs
}

func ToRoutineDTO(entity *entities.Routine, lang string) *RoutineDto {

	return &RoutineDto{
		ID:        entity.Id,
		Title:     entity.Title,
		UserId:    entity.UserId,
		CreatedBy: entity.CreatedBy,
		Exercises: ToExerciseDtos(entity.Exercises, lang),

		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		DeletedAt: entity.DeletedAt,
	}
}
