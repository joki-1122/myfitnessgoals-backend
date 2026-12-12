package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type ScheduledSessionDto struct {
	ID                  uuid.UUID  `json:"id"`
	AssignmentId        uuid.UUID  `json:"assignment_id"`
	ClientId            uuid.UUID  `json:"client_id"`
	TrainerId           uuid.UUID  `json:"trainer_id"`
	RoutineId           uuid.UUID  `json:"routine_id"`
	ScheduledDate       time.Time  `json:"scheduled_date"`
	Status              string     `json:"status"`
	Notes               *string    `json:"notes,omitempty"`
	LoadModifierPercent *int       `json:"load_modifier_percent,omitempty"`
	IsDeload            bool       `json:"is_deload"`
	CompletedWorkoutId  *uuid.UUID `json:"completed_workout_id,omitempty"`
	OriginalDate        *time.Time `json:"original_date,omitempty"`
	UpdatedAt           time.Time  `json:"updated_at"`
	DeletedAt           *time.Time `json:"deleted_at"`
}

func ToScheduledSessionDTO(entity *entities.ScheduledSession) *ScheduledSessionDto {
	return &ScheduledSessionDto{
		ID:                  entity.Id,
		AssignmentId:        entity.AssignmentId,
		ClientId:            entity.ClientId,
		TrainerId:           entity.TrainerId,
		RoutineId:           entity.RoutineId,
		ScheduledDate:       entity.ScheduledDate,
		Status:              string(entity.Status),
		Notes:               entity.Notes,
		LoadModifierPercent: entity.LoadModifierPercent,
		IsDeload:            entity.IsDeload,
		CompletedWorkoutId:  entity.CompletedWorkoutId,
		OriginalDate:        entity.OriginalDate,
		UpdatedAt:           entity.UpdatedAt,
		DeletedAt:           entity.DeletedAt,
	}
}

func ToScheduledSessionDTOs(items []entities.ScheduledSession) []ScheduledSessionDto {
	dtos := make([]ScheduledSessionDto, 0, len(items))
	for i := range items {
		dtos = append(dtos, *ToScheduledSessionDTO(&items[i]))
	}
	return dtos
}
