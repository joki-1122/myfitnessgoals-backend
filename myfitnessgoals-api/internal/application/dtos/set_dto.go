package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

type SetDto struct {
	Id                    uuid.UUID                           `json:"id"`
	Index                 int                                 `json:"index"`
	Type                  valueobjects.SetType                `json:"type"`
	ExerciseId            uuid.UUID                           `json:"exercise_id"`
	LoadInGrams           *valueobjects.LoadInGrams           `json:"load_in_grams,omitempty"`
	Reps                  *int                                `json:"reps,omitempty"`
	DistanceInMillimeters *valueobjects.DistanceInMillimeters `json:"distance_in_millimeters,omitempty"`
	DurationInSeconds     *int                                `json:"duration_in_seconds,omitempty"`
	RPE                   *valueobjects.RPE                   `json:"rpe,omitempty"`

	PrescriptionTargetType  valueobjects.PrescriptionTargetType `json:"prescription_target_type,omitempty"`
	PrescribedWeightInGrams *valueobjects.LoadInGrams           `json:"prescribed_weight_in_grams,omitempty"`
	PrescribedMinReps       *int                                `json:"prescribed_min_reps,omitempty"`
	PrescribedMaxReps       *int                                `json:"prescribed_max_reps,omitempty"`
	PrescribedPercent1RM    *int                                `json:"prescribed_percent_1rm,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

// Converts a slice of entities to a slice of DTOs
func ToSetDtos(items []entities.Set) []SetDto {
	dtos := make([]SetDto, 0, len(items))
	for i := range items {
		dtos = append(dtos, *ToSetDto(&items[i]))
	}
	return dtos
}

// Converts a single entity to a DTO
func ToSetDto(entity *entities.Set) *SetDto {
	return &SetDto{
		Id:                    entity.Id,
		Index:                 entity.Index,
		Type:                  entity.Type,
		ExerciseId:            entity.ExerciseId,
		LoadInGrams:           entity.LoadInGrams,
		Reps:                  entity.Reps,
		DistanceInMillimeters: entity.DistanceInMillimeters,
		DurationInSeconds:     entity.DurationInSeconds,
		RPE:                   entity.RPE,

		PrescriptionTargetType:  entity.PrescriptionTargetType,
		PrescribedWeightInGrams: entity.PrescribedWeightInGrams,
		PrescribedMinReps:       entity.PrescribedMinReps,
		PrescribedMaxReps:       entity.PrescribedMaxReps,
		PrescribedPercent1RM:    entity.PrescribedPercent1RM,

		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		DeletedAt: entity.DeletedAt,
	}
}
