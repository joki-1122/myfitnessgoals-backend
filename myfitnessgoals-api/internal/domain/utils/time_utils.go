package utils

import (
	"time"

	"myfitnessgoals-api/internal/common/errors"
)

const DateOnlyLayout = "02-01-2006"

// ParseDateOnly parses a date string in DD-MM-YYYY format
func ParseDateOnly(date string) (time.Time, error) {
	parsedDate, err := time.Parse(DateOnlyLayout, date)
	if err != nil {
		return time.Time{}, errors.NewValidationError(
			errors.ErrInvalidDateFormat,
			"invalid_date_format",
			map[string]interface{}{
				"expected_format": DateOnlyLayout,
				"received_value":  date,
				"hint":            "Use format DD-MM-YYYY (e.g., 27-01-2026)",
			},
		)
	}

	return parsedDate, nil
}
