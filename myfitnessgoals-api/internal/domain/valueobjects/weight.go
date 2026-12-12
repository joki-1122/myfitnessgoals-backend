package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type WeightInGrams int

func NewWeight(weightInGrams int) (WeightInGrams, error) {
	if weightInGrams < 30000 || weightInGrams > 300000 {
		return 0, errors.NewValidationError(
			errors.ErrInvalidWeight,
			"weight_validation", // translation key
			map[string]interface{}{
				"field":     "weight",
				"min_grams": 30000,
				"max_grams": 300000,
				"min_kg":    30,
				"max_kg":    300,
			},
		)
	}

	return WeightInGrams(weightInGrams), nil
}
