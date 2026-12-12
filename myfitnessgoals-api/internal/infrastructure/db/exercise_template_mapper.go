package db

import (
	"myfitnessgoals-api/internal/application/converters"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/lib/pq"
)

func toDbExerciseTemplate(entity *entities.ExerciseTemplate) *ExerciseTemplate {
	return &ExerciseTemplate{
		Id:                    entity.Id,
		NameEn:                entity.NameEn,
		NameHr:                entity.NameHr,
		DescriptionEn:         entity.DescriptionEn,
		DescriptionHr:         entity.DescriptionHr,
		ImageUrl:              entity.ImageUrl,
		Link:                  entity.Link,
		Modality:              string(entity.Modality),
		PrimaryMuscleGroups:   pq.StringArray(converters.ConvertToStringSlice(entity.PrimaryMuscleGroups)),
		SecondaryMuscleGroups: pq.StringArray(converters.ConvertToStringSlice(entity.SecondaryMuscleGroups)),
		Equipments:            pq.StringArray(converters.ConvertToStringSlice(entity.Equipments)),
		CreatedBy:             entity.CreatedBy,
		CreatedAt:             entity.CreatedAt,
		UpdatedAt:             entity.UpdatedAt,
		DeletedAt:             entity.DeletedAt,
	}
}

func toExerciseTemplate(entity *ExerciseTemplate) *entities.ExerciseTemplate {
	return &entities.ExerciseTemplate{
		Id:                    entity.Id,
		NameEn:                entity.NameEn,
		NameHr:                entity.NameHr,
		DescriptionEn:         entity.DescriptionEn,
		DescriptionHr:         entity.DescriptionHr,
		ImageUrl:              entity.ImageUrl,
		Link:                  entity.Link,
		Modality:              valueobjects.ExerciseModality(entity.Modality),
		PrimaryMuscleGroups:   converters.ConvertToValueObjectSlice[valueobjects.MuscleGroup](entity.PrimaryMuscleGroups),
		SecondaryMuscleGroups: converters.ConvertToValueObjectSlice[valueobjects.MuscleGroup](entity.SecondaryMuscleGroups),
		Equipments:            converters.ConvertToValueObjectSlice[valueobjects.Equipment](entity.Equipments),
		CreatedBy:             entity.CreatedBy,
		CreatedAt:             entity.CreatedAt,
		UpdatedAt:             entity.UpdatedAt,
		DeletedAt:             entity.DeletedAt,
	}
}

func toExerciseTemplates(dbEntities []ExerciseTemplate) []entities.ExerciseTemplate {
	domainEntities := make([]entities.ExerciseTemplate, 0, len(dbEntities))

	for i := range dbEntities {
		domainEntities = append(domainEntities, *toExerciseTemplate(&dbEntities[i]))
	}

	return domainEntities
}
