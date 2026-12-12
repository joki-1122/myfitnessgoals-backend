package requests

import (
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type RescheduleSessionRequest struct {
	NewDate string `json:"new_date"` // YYYY-MM-DD, interpreted in the session's assignment timezone
}

func (r *RescheduleSessionRequest) ToCommand(sessionId uuid.UUID) (commands.RescheduleSessionCommand, error) {
	newDate, err := time.Parse("2006-01-02", r.NewDate)
	if err != nil {
		return commands.RescheduleSessionCommand{}, errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_date_format_expected_YYYY_MM_DD", map[string]interface{}{"new_date": r.NewDate})
	}

	return commands.RescheduleSessionCommand{
		SessionId: sessionId,
		NewDate:   newDate,
	}, nil
}
