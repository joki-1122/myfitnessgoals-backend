package valueobjects

import (
	"strings"

	"myfitnessgoals-api/internal/common/errors"
)

type SetType string

const (
	WarmUp  SetType = "Warm up"
	Normal  SetType = "Normal"
	Failure SetType = "Failure"
	Drop    SetType = "Drop"
)

func NewSetType(setType string) (SetType, error) {
	switch strings.ToLower(setType) {
	case strings.ToLower(string(WarmUp)):
		return WarmUp, nil
	case strings.ToLower(string(Normal)):
		return Normal, nil
	case strings.ToLower(string(Failure)):
		return Failure, nil
	case strings.ToLower(string(Drop)):
		return Drop, nil
	default:
		return "", errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_set_type", map[string]interface{}{
			"value": setType,
		})
	}
}
