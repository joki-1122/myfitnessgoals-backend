package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type RPE int

func NewRPE(value int) (RPE, error) {
	if value < 1 || value > 10 {
		return 0, errors.NewValidationError(errors.ErrInvalidRequestFormat, "RPE_validation", map[string]interface{}{
			"value": value,
			"min":   1,
			"max":   10,
		})
	}

	return RPE(value), nil
}
