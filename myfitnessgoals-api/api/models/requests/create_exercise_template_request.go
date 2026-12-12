package requests

import (
	"myfitnessgoals-api/internal/application/commands"
)

type CreateExerciseTemplateRequest struct {
	Name                  string   `json:"name"`
	Description           string   `json:"description"`
	Link                  string   `json:"link"`
	Modality              string   `json:"modality"`
	PrimaryMuscleGroups   []string `json:"primary_muscle_groups"`
	SecondaryMuscleGroups []string `json:"secondary_muscle_groups"`
	Equipments            []string `json:"equipments"`
}

func (r *CreateExerciseTemplateRequest) ToCommand() *commands.CreateExerciseTemplateCommand {
	return &commands.CreateExerciseTemplateCommand{
		NameEn:                r.Name,
		NameHr:                r.Name,
		DescriptionEn:         r.Description,
		DescriptionHr:         r.Description,
		Link:                  r.Link,
		Modality:              r.Modality,
		PrimaryMuscleGroups:   r.PrimaryMuscleGroups,
		SecondaryMuscleGroups: r.SecondaryMuscleGroups,
		Equipments:            r.Equipments,
	}
}
