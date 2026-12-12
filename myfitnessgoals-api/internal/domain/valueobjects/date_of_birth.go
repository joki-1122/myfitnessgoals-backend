package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/utils"
	"time"
)

type DateOfBirth time.Time

func NewDateOfBirth(date string) (DateOfBirth, error) {
	parsedDate, err := time.Parse(utils.DateOnlyLayout, date)
	if err != nil {
		return DateOfBirth{}, errors.NewValidationError(
			errors.ErrInvalidDateOfBirth,
			"invalid_date_format_expected_YYYY_MM_DD", // translation key
			map[string]interface{}{
				"field":           "date_of_birth",
				"expected_format": "DD-MM-YYYY",
			},
		)
	}

	if time.Now().Year()-parsedDate.Year() >= 100 {
		return DateOfBirth{}, errors.NewValidationError(
			errors.ErrInvalidDateOfBirth,
			"user_age_validation_younger_than", // translation key
			map[string]interface{}{
				"field":   "date_of_birth",
				"max_age": 100,
			},
		)
	}

	if time.Now().Year()-parsedDate.Year() < 16 {
		return DateOfBirth{}, errors.NewValidationError(
			errors.ErrInvalidDateOfBirth,
			"user_age_validation_older_than", // translation key
			map[string]interface{}{
				"field":   "date_of_birth",
				"min_age": 16,
			},
		)
	}

	return DateOfBirth(parsedDate), nil
}
