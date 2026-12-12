package requests

import (
	"myfitnessgoals-api/internal/application/commands"
)

type CreateSystemExerciseTemplateRequest struct {
	NameEn                string   `json:"name_en"`
	NameHr                string   `json:"name_hr"`
	DescriptionEn         string   `json:"description_en"`
	DescriptionHr         string   `json:"description_hr"`
	Link                  string   `json:"link"`
	Modality              string   `json:"modality"`
	PrimaryMuscleGroups   []string `json:"primary_muscle_groups"`
	SecondaryMuscleGroups []string `json:"secondary_muscle_groups"`
	Equipments            []string `json:"equipments"`
}

func (r *CreateSystemExerciseTemplateRequest) ToCommand() *commands.CreateExerciseTemplateCommand {
	return &commands.CreateExerciseTemplateCommand{
		NameEn:                r.NameEn,
		NameHr:                r.NameHr,
		DescriptionEn:         r.DescriptionEn,
		DescriptionHr:         r.DescriptionHr,
		Link:                  r.Link,
		Modality:              r.Modality,
		PrimaryMuscleGroups:   r.PrimaryMuscleGroups,
		SecondaryMuscleGroups: r.SecondaryMuscleGroups,
		Equipments:            r.Equipments,
	}
}
