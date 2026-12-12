package commands

import "github.com/google/uuid"

type UpdateExerciseTemplateCommand struct {
	Id                    uuid.UUID
	NameEn                string
	NameHr                string
	DescriptionEn         string
	DescriptionHr         string
	Link                  string
	Modality              string
	PrimaryMuscleGroups   []string
	SecondaryMuscleGroups []string
	Equipments            []string
}
