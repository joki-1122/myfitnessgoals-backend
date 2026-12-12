package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type HeightInMillimeters int

func NewHeight(heightInMillimeters int) (HeightInMillimeters, error) {
	if heightInMillimeters < 1000 || heightInMillimeters > 3000 {
		return 0, errors.NewValidationError(
			errors.ErrInvalidHeight,
			"height_validation", // translation key
			map[string]interface{}{
				"field":  "height",
				"min_mm": 1000,
				"max_mm": 3000,
				"min_m":  1,
				"max_m":  3,
			},
		)
	}

	return HeightInMillimeters(heightInMillimeters), nil
}
