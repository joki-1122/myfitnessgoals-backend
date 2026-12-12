package utils

import (
	"myfitnessgoals-api/internal/common/errors"
)

func ValidateChunkSize(chunk int) error {
	if chunk < 1 || chunk > 1000 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "chunk_size_invalid", map[string]interface{}{
			"value": chunk,
		})
	}
	return nil
}
