package valueobjects

import (
	"myfitnessgoals-api/internal/common/errors"
)

type DistanceInMillimeters int

func NewDistance(mm int) (DistanceInMillimeters, error) {
	if mm < 0 || mm > 1_000_000_000 { // 1000 km
		return 0, errors.NewValidationError(errors.ErrInvalidRequestFormat, "distance_validation", map[string]interface{}{
			"value": mm,
		})
	}
	return DistanceInMillimeters(mm), nil
}
