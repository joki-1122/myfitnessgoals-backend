package entities

import (
	"time"

	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
)

type Client struct {
	Id                  uuid.UUID
	FirstName           string
	LastName            string
	Sex                 valueobjects.Sex
	WeightInGrams       valueobjects.WeightInGrams
	HeightInMillimeters valueobjects.HeightInMillimeters
	DateOfBirth         valueobjects.DateOfBirth
	Account             *Account
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           *time.Time
}

func NewClient(
	firstName string,
	lastName string,
	sex string,
	weightInGrams int,
	heightInMillimeters int,
	dateOfBirth string,
) (*Client, error) {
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

	// Validate weight only when provided (0 means "not set" during onboarding).
	var weight valueobjects.WeightInGrams
	if weightInGrams != 0 {
		w, err := valueobjects.NewWeight(weightInGrams)
		if err != nil {
			if appErr, ok := err.(*errors.AppError); ok {
				validationFields["weight"] = appErr.Message
				if firstError == "" {
					firstError = appErr.Message
				}
			}
		}
		weight = w
	}

	// Validate height only when provided (0 means "not set" during onboarding).
	var height valueobjects.HeightInMillimeters
	if heightInMillimeters != 0 {
		h, err := valueobjects.NewHeight(heightInMillimeters)
		if err != nil {
			if appErr, ok := err.(*errors.AppError); ok {
				validationFields["height"] = appErr.Message
				if firstError == "" {
					firstError = appErr.Message
				}
			}
		}
		height = h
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

	client := &Client{
		Id:                  uuid.New(),
		FirstName:           firstName,
		LastName:            lastName,
		Sex:                 validatedSex,
		WeightInGrams:       weight,
		HeightInMillimeters: height,
		DateOfBirth:         validatedDateOfBirth,
		CreatedAt:           time.Now().UTC(),
		UpdatedAt:           time.Now().UTC(),
	}

	return client, nil
}

func (c *Client) IsDeleted() bool {
	return c.DeletedAt != nil
}

func (c *Client) UpdateFirstName(firstName string) error {
	if firstName == "" || len(firstName) > 50 {
		return errors.NewValidationError(
			errors.ErrRequiredField,
			"first_name_char_exceed",
			map[string]interface{}{
				"field": "first_name",
			},
		)
	}

	c.FirstName = firstName
	return nil
}

func (c *Client) UpdateLastName(lastName string) error {
	if lastName == "" || len(lastName) > 50 {
		return errors.NewValidationError(
			errors.ErrRequiredField,
			"last_name_char_exceed",
			map[string]interface{}{
				"field": "last_name",
			},
		)
	}

	c.LastName = lastName
	return nil
}

func (c *Client) UpdateDateOfBirth(dateOfBirth string) error {
	date, err := valueobjects.NewDateOfBirth(dateOfBirth)
	if err != nil {
		return err
	}

	c.DateOfBirth = date
	return nil
}

func (c *Client) UpdateSex(sex string) error {
	s, err := valueobjects.NewSex(sex)
	if err != nil {
		return err
	}

	c.Sex = s
	return nil
}

func (c *Client) UpdateWeight(weight int) error {
	w, err := valueobjects.NewWeight(weight)
	if err != nil {
		return err
	}

	c.WeightInGrams = w
	return nil
}

func (c *Client) UpdateHeight(height int) error {
	h, err := valueobjects.NewHeight(height)
	if err != nil {
		return err
	}

	c.HeightInMillimeters = h
	return nil
}

// Anonymize replaces PII fields with non-identifiable placeholders for GDPR-compliant soft deletion.
func (c *Client) Anonymize() {
	nowUtc := time.Now().UTC()

	c.FirstName = AnonymizedName()
	c.LastName = AnonymizedName()
	c.Sex = ""
	c.WeightInGrams = 0
	c.HeightInMillimeters = 0
	c.DateOfBirth = valueobjects.DateOfBirth{}
	c.DeletedAt = &nowUtc
	c.UpdatedAt = nowUtc
}

func (c *Client) GetFullName() string {
	return c.FirstName + " " + c.LastName
}
