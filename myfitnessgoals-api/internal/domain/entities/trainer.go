package entities

import (
	"time"

	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
)

type Trainer struct {
	Id          uuid.UUID
	FirstName   string
	LastName    string
	Sex         valueobjects.Sex
	DateOfBirth valueobjects.DateOfBirth
	IsInternal  bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time

	PortfolioActivationNotifiedAt *time.Time

	Account *Account
}

func NewTrainer(
	firstName string,
	lastName string,
	sex string,
	dateOfBirth string,
) (*Trainer, error) {
	// Aggregate all validation errors
	validationFields := make(map[string]interface{})
	var firstError string

	// Validate first name
	if firstName == "" || len(firstName) > 50 {
		validationFields["first_name"] = "first_name_char_exceed"
		if firstError == "" {
			firstError = "first_name_char_exceed"
		}
	}

	// Validate last name
	if lastName == "" || len(lastName) > 50 {
		validationFields["last_name"] = "last_name_char_exceed"
		if firstError == "" {
			firstError = "last_name_char_exceed"
		}
	}

	// Validate sex
	validatedSex, err := valueobjects.NewSex(sex)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			validationFields["sex"] = appErr.Message
			if firstError == "" {
				firstError = appErr.Message
			}
		}
	}

	// Validate date of birth
	validatedDateOfBirth, err := valueobjects.NewDateOfBirth(dateOfBirth)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			validationFields["date_of_birth"] = appErr.Message
			if firstError == "" {
				firstError = appErr.Message
			}
		}
	}

	// If there are validation errors, return aggregated error
	if len(validationFields) > 0 {
		return nil, errors.NewValidationError(
			errors.ErrRequiredField,
			firstError, // Use first error as main message
			validationFields,
		)
	}

	trainer := &Trainer{
		Id:          uuid.New(),
		FirstName:   firstName,
		LastName:    lastName,
		Sex:         validatedSex,
		DateOfBirth: validatedDateOfBirth,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	return trainer, nil
}

func (t *Trainer) IsDeleted() bool {
	return t.DeletedAt != nil
}

func (t *Trainer) UpdateFirstName(firstName string) error {
	if firstName == "" || len(firstName) > 50 {
		return errors.NewValidationError(
			errors.ErrRequiredField,
			"first_name_char_exceed",
			map[string]interface{}{
				"field": "first_name",
			},
		)
	}

	t.FirstName = firstName
	return nil
}

func (t *Trainer) UpdateLastName(lastName string) error {
	if lastName == "" || len(lastName) > 50 {
		return errors.NewValidationError(
			errors.ErrRequiredField,
			"last_name_char_exceed",
			map[string]interface{}{
				"field": "last_name",
			},
		)
	}

	t.LastName = lastName
	return nil
}

func (t *Trainer) UpdateDateOfBirth(dateOfBirth string) error {
	date, err := valueobjects.NewDateOfBirth(dateOfBirth)
	if err != nil {
		return err
	}

	t.DateOfBirth = date
	return nil
}

func (t *Trainer) UpdateSex(sex string) error {
	s, err := valueobjects.NewSex(sex)
	if err != nil {
		return err
	}

	t.Sex = s
	return nil
}

func (t *Trainer) GetFullName() string {
	return t.FirstName + " " + t.LastName
}

func (t *Trainer) SetInternal(isInternal bool) {
	t.IsInternal = isInternal
	t.UpdatedAt = time.Now().UTC()
}

// Touch bumps UpdatedAt so a change to a related record (e.g. an admin toggling
// the trainer's portfolio verified/featured badge) propagates through incremental
// trainer sync, whose delta is keyed on the trainer's updated_at — the portfolio's
// own timestamp is invisible to that query.
func (t *Trainer) Touch() {
	t.UpdatedAt = time.Now().UTC()
}

// Anonymize replaces PII fields with non-identifiable placeholders for GDPR-compliant soft deletion.
func (t *Trainer) Anonymize() {
	nowUtc := time.Now().UTC()

	t.FirstName = AnonymizedName()
	t.LastName = AnonymizedName()
	t.Sex = ""
	t.DateOfBirth = valueobjects.DateOfBirth{}
	t.IsInternal = false
	t.DeletedAt = &nowUtc
	t.UpdatedAt = nowUtc
}
