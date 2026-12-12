package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type PersonalRecordDto struct {
	Id                    uuid.UUID  `json:"id"`
	ExerciseTemplateId    uuid.UUID  `json:"exercise_template_id"`
	RecordType            string     `json:"record_type"`
	LoadInGrams           *int       `json:"load_in_grams,omitempty"`
	Reps                  *int       `json:"reps,omitempty"`
	DurationInSeconds     *int       `json:"duration_in_seconds,omitempty"`
	DistanceInMillimeters *int       `json:"distance_in_millimeters,omitempty"`
	WorkoutId             uuid.UUID  `json:"workout_id"`
	SetId                 *uuid.UUID `json:"set_id,omitempty"`
	AchievedAt            time.Time  `json:"achieved_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
	DeletedAt             *time.Time `json:"deleted_at"`
}

func ToPersonalRecordDto(entity *entities.PersonalRecord) *PersonalRecordDto {
	return &PersonalRecordDto{
		Id:                    entity.Id,
		ExerciseTemplateId:    entity.ExerciseTemplateId,
		RecordType:            string(entity.RecordType),
		LoadInGrams:           entity.LoadInGrams,
		Reps:                  entity.Reps,
		DurationInSeconds:     entity.DurationInSeconds,
		DistanceInMillimeters: entity.DistanceInMillimeters,
		WorkoutId:             entity.WorkoutId,
		SetId:                 entity.SetId,
		AchievedAt:            entity.AchievedAt,
		CreatedAt:             entity.CreatedAt,
		UpdatedAt:             entity.UpdatedAt,
		DeletedAt:             entity.DeletedAt,
	}
}

func ToPersonalRecordDtos(items []entities.PersonalRecord) []PersonalRecordDto {
	dtos := make([]PersonalRecordDto, 0, len(items))
	for i := range items {
		dtos = append(dtos, *ToPersonalRecordDto(&items[i]))
	}
	return dtos
}

func ToPersonalRecordDtosFromPointers(items []*entities.PersonalRecord) []PersonalRecordDto {
	dtos := make([]PersonalRecordDto, 0, len(items))
	for _, item := range items {
		dtos = append(dtos, *ToPersonalRecordDto(item))
	}
	return dtos
}
