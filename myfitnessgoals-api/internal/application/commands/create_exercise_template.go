package commands

type CreateExerciseTemplateCommand struct {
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
