package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type Sex string

const (
	Male   Sex = "M"
	Female Sex = "F"
)

func NewSex(sex string) (Sex, error) {
	switch sex {
	case "M", "m", "male", "Male", "MALE":
		return Male, nil
	case "F", "f", "female", "Female", "FEMALE":
		return Female, nil
	default:
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_sex_value", map[string]interface{}{
			"value": sex,
		})
	}
}
