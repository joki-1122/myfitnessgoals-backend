package entities

import (
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

const exerciseTemplateNameMaxLength = 100

type ExerciseTemplate struct {
	Id                    uuid.UUID
	NameEn                string
	NameHr                string
	DescriptionEn         string
	DescriptionHr         string
	ImageUrl              *string
	Link                  string
	Modality              valueobjects.ExerciseModality
	PrimaryMuscleGroups   []valueobjects.MuscleGroup
	SecondaryMuscleGroups []valueobjects.MuscleGroup
	Equipments            []valueobjects.Equipment
	CreatedBy             *uuid.UUID // nil for system/seed templates

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewExerciseTemplate(
	nameEn string,
	nameHr string,
	descriptionEn string,
	descriptionHr string,
	link string,
	modality string,
	primaryMuscleGroups []string,
	secondaryMuscleGroups []string,
	equipments []string,
	createdBy uuid.UUID,
) (*ExerciseTemplate, error) {

	if createdBy == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "created_by_required", map[string]interface{}{"field": "createdBy"})
	}

	template, err := buildExerciseTemplate(nameEn, nameHr, descriptionEn, descriptionHr, link, modality, primaryMuscleGroups, secondaryMuscleGroups, equipments)
	if err != nil {
		return nil, err
	}

	template.CreatedBy = &createdBy
	return template, nil
}

func NewSystemExerciseTemplate(
	nameEn string,
	nameHr string,
	descriptionEn string,
	descriptionHr string,
	link string,
	modality string,
	primaryMuscleGroups []string,
	secondaryMuscleGroups []string,
	equipments []string,
) (*ExerciseTemplate, error) {
	return buildExerciseTemplate(nameEn, nameHr, descriptionEn, descriptionHr, link, modality, primaryMuscleGroups, secondaryMuscleGroups, equipments)
}

func buildExerciseTemplate(
	nameEn string,
	nameHr string,
	descriptionEn string,
	descriptionHr string,
	link string,
	modality string,
	primaryMuscleGroups []string,
	secondaryMuscleGroups []string,
	equipments []string,
) (*ExerciseTemplate, error) {
	if err := isNameValid(nameEn); err != nil {
		return nil, err
	}

	if err := isOptionalNameValid(nameHr); err != nil {
		return nil, err
	}

	if err := isDescriptionValid(descriptionEn); err != nil {
		return nil, err
	}

	if err := isOptionalDescriptionValid(descriptionHr); err != nil {
		return nil, err
	}

	if err := isLinkValid(link); err != nil {
		return nil, err
	}

	modalityValue, err := valueobjects.NewExerciseModality(modality)
	if err != nil {
		return nil, err
	}

	primaryMuscleGroupValues, err := createMuscleGroupValues(primaryMuscleGroups)
	if err != nil {
		return nil, err
	}

	if len(primaryMuscleGroupValues) == 0 {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "primary_muscle_group_required", nil)
	}

	secondaryMuscleGroupValues, err := createMuscleGroupValues(secondaryMuscleGroups)
	if err != nil {
		return nil, err
	}

	if err := validateNoMuscleGroupOverlap(primaryMuscleGroupValues, secondaryMuscleGroupValues); err != nil {
		return nil, err
	}

	equipmentValues, err := createEquipmentValues(equipments)
	if err != nil {
		return nil, err
	}

	if len(equipmentValues) == 0 {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "equipment_required", nil)
	}

	return &ExerciseTemplate{
		Id:                    uuid.New(),
		NameEn:                nameEn,
		NameHr:                nameHr,
		DescriptionEn:         descriptionEn,
		DescriptionHr:         descriptionHr,
		Link:                  link,
		Modality:              modalityValue,
		PrimaryMuscleGroups:   primaryMuscleGroupValues,
		SecondaryMuscleGroups: secondaryMuscleGroupValues,
		Equipments:            equipmentValues,
		CreatedAt:             time.Now().UTC(),
		UpdatedAt:             time.Now().UTC(),
	}, nil
}

func isNameValid(name string) error {
	if name == "" || len(name) > exerciseTemplateNameMaxLength {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "name_char_exceed", map[string]interface{}{"max_length": exerciseTemplateNameMaxLength, "got": len(name)})
	}

	return nil
}

// isOptionalNameValid allows empty strings (translation not yet provided) but enforces max length.
func isOptionalNameValid(name string) error {
	if len(name) > exerciseTemplateNameMaxLength {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "name_char_exceed", map[string]interface{}{"max_length": exerciseTemplateNameMaxLength, "got": len(name)})
	}

	return nil
}

func isDescriptionValid(description string) error {
	if description == "" || len(description) > 500 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "description_char_exceed", map[string]interface{}{"max_length": 500, "got": len(description)})
	}

	return nil
}

// isOptionalDescriptionValid allows empty strings (translation not yet provided) but enforces max length.
func isOptionalDescriptionValid(description string) error {
	if len(description) > 500 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "description_char_exceed", map[string]interface{}{"max_length": 500, "got": len(description)})
	}

	return nil
}

func isLinkValid(link string) error {
	if len(link) > 255 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "link_char_exceed", map[string]interface{}{"max_length": 255, "got": len(link)})
	}

	return nil
}

func (e *ExerciseTemplate) Update(
	nameEn string,
	nameHr string,
	descriptionEn string,
	descriptionHr string,
	link string,
	modality string,
	primaryMuscleGroups []string,
	secondaryMuscleGroup []string,
	equipment []string,
) error {
	if err := isNameValid(nameEn); err != nil {
		return err
	}

	if err := isOptionalNameValid(nameHr); err != nil {
		return err
	}

	if err := isDescriptionValid(descriptionEn); err != nil {
		return err
	}

	if err := isOptionalDescriptionValid(descriptionHr); err != nil {
		return err
	}

	if err := isLinkValid(link); err != nil {
		return err
	}

	modalityValue, err := valueobjects.NewExerciseModality(modality)
	if err != nil {
		return err
	}

	primary, err := createMuscleGroupValues(primaryMuscleGroups)
	if err != nil {
		return err
	}

	if len(primary) == 0 {
		return errors.NewValidationError(errors.ErrRequiredField, "primary_muscle_group_required", nil)
	}

	secondary, err := createMuscleGroupValues(secondaryMuscleGroup)
	if err != nil {
		return err
	}

	if err := validateNoMuscleGroupOverlap(primary, secondary); err != nil {
		return err
	}

	equip, err := createEquipmentValues(equipment)
	if err != nil {
		return err
	}

	if len(equip) == 0 {
		return errors.NewValidationError(errors.ErrRequiredField, "equipment_required", nil)
	}

	e.NameEn = nameEn
	e.NameHr = nameHr
	e.DescriptionEn = descriptionEn
	e.DescriptionHr = descriptionHr
	e.Link = link
	e.Modality = modalityValue
	e.PrimaryMuscleGroups = primary
	e.SecondaryMuscleGroups = secondary
	e.Equipments = equip

	e.UpdatedAt = time.Now().UTC()

	return nil
}

func (e *ExerciseTemplate) UpdateImage(imageUrl string) {
	e.ImageUrl = &imageUrl
	e.UpdatedAt = time.Now().UTC()
}

func validateNoMuscleGroupOverlap(primary, secondary []valueobjects.MuscleGroup) error {
	primarySet := make(map[valueobjects.MuscleGroup]struct{}, len(primary))
	for _, mg := range primary {
		primarySet[mg] = struct{}{}
	}
	for _, mg := range secondary {
		if _, exists := primarySet[mg]; exists {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "duplicate_muscle_group", nil)
		}
	}
	return nil
}

func createMuscleGroupValues(
	muscleGroups []string,
) ([]valueobjects.MuscleGroup, error) {
	muscleGroupValues := make([]valueobjects.MuscleGroup, 0, len(muscleGroups))

	for _, group := range muscleGroups {
		muscleGroupValue, err := valueobjects.NewMuscleGroup(group)
		if err != nil {
			return nil, err
		}

		muscleGroupValues = append(muscleGroupValues, muscleGroupValue)
	}

	return muscleGroupValues, nil
}

func createEquipmentValues(
	equipments []string,
) ([]valueobjects.Equipment, error) {
	equipmentValues := make([]valueobjects.Equipment, 0, len(equipments))

	for _, equip := range equipments {
		equipValue, err := valueobjects.NewEquipment(equip)
		if err != nil {
			return nil, err
		}
		equipmentValues = append(equipmentValues, equipValue)
	}

	return equipmentValues, nil
}
