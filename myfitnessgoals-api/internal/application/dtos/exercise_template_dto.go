package dtos

import (
	"myfitnessgoals-api/internal/application/converters"
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

// ExerciseTemplateDto is the trainer-facing DTO with localized name/description.
type ExerciseTemplateDto struct {
	ID                   uuid.UUID  `json:"id"`
	Name                 string     `json:"name"`
	NameEn               string     `json:"name_en"`
	NameHr               string     `json:"name_hr"`
	Description          string     `json:"description"`
	DescriptionEn        string     `json:"description_en"`
	DescriptionHr        string     `json:"description_hr"`
	ImageUrl             *string    `json:"image_url"`
	Link                 string     `json:"link"`
	Modality             string     `json:"modality"`
	PrimaryMuscleGroup   []string   `json:"primary_muscle_groups"`
	SecondaryMuscleGroup []string   `json:"secondary_muscle_groups"`
	Equipment            []string   `json:"equipments"`
	CreatedBy            *uuid.UUID `json:"created_by"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	DeletedAt            *time.Time `json:"deleted_at"`
}

// AdminExerciseTemplateDto exposes all language fields for the admin page.
type AdminExerciseTemplateDto struct {
	ID                   uuid.UUID `json:"id"`
	NameEn               string    `json:"name_en"`
	NameHr               string    `json:"name_hr"`
	DescriptionEn        string    `json:"description_en"`
	DescriptionHr        string    `json:"description_hr"`
	ImageUrl             *string   `json:"image_url"`
	Link                 string    `json:"link"`
	Modality             string    `json:"modality"`
	PrimaryMuscleGroup   []string  `json:"primary_muscle_groups"`
	SecondaryMuscleGroup []string  `json:"secondary_muscle_groups"`
	Equipment            []string  `json:"equipments"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func ToExerciseTemplateDTOs(items []entities.ExerciseTemplate, lang string) []ExerciseTemplateDto {
	dTOs := make([]ExerciseTemplateDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToExerciseTemplateDTO(&items[i], lang))
	}

	return dTOs
}

func ToExerciseTemplateDTO(entity *entities.ExerciseTemplate, lang string) *ExerciseTemplateDto {
	name := entity.NameEn
	description := entity.DescriptionEn

	if lang == "hr" && entity.NameHr != "" {
		name = entity.NameHr
		description = entity.DescriptionHr
	}

	return &ExerciseTemplateDto{
		ID:                   entity.Id,
		Name:                 name,
		NameEn:               entity.NameEn,
		NameHr:               entity.NameHr,
		Description:          description,
		DescriptionEn:        entity.DescriptionEn,
		DescriptionHr:        entity.DescriptionHr,
		ImageUrl:             entity.ImageUrl,
		Link:                 entity.Link,
		Modality:             string(entity.Modality),
		PrimaryMuscleGroup:   converters.ConvertToStringSlice(entity.PrimaryMuscleGroups),
		SecondaryMuscleGroup: converters.ConvertToStringSlice(entity.SecondaryMuscleGroups),
		Equipment:            converters.ConvertToStringSlice(entity.Equipments),
		CreatedBy:            entity.CreatedBy,
		CreatedAt:            entity.CreatedAt,
		UpdatedAt:            entity.UpdatedAt,
		DeletedAt:            entity.DeletedAt,
	}
}

func ToAdminExerciseTemplateDTOs(items []entities.ExerciseTemplate) []AdminExerciseTemplateDto {
	dTOs := make([]AdminExerciseTemplateDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToAdminExerciseTemplateDTO(&items[i]))
	}

	return dTOs
}

func ToAdminExerciseTemplateDTO(entity *entities.ExerciseTemplate) *AdminExerciseTemplateDto {
	return &AdminExerciseTemplateDto{
		ID:                   entity.Id,
		NameEn:               entity.NameEn,
		NameHr:               entity.NameHr,
		DescriptionEn:        entity.DescriptionEn,
		DescriptionHr:        entity.DescriptionHr,
		ImageUrl:             entity.ImageUrl,
		Link:                 entity.Link,
		Modality:             string(entity.Modality),
		PrimaryMuscleGroup:   converters.ConvertToStringSlice(entity.PrimaryMuscleGroups),
		SecondaryMuscleGroup: converters.ConvertToStringSlice(entity.SecondaryMuscleGroups),
		Equipment:            converters.ConvertToStringSlice(entity.Equipments),
		CreatedAt:            entity.CreatedAt,
		UpdatedAt:            entity.UpdatedAt,
	}
}
