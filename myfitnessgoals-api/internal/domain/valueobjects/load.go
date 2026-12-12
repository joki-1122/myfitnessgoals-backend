package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type LoadInGrams int

func NewLoad(loadInGrams int) (LoadInGrams, error) {
	if loadInGrams < 0 || loadInGrams > 1_000_000 {
		return 0, errors.NewValidationError(errors.ErrInvalidWeight, "weight_validation", map[string]interface{}{
			"value": loadInGrams,
		})
	}

	return LoadInGrams(loadInGrams), nil
}
