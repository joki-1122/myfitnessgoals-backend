package requests

import (
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type ScheduleProgramRequest struct {
	StartDate      string `json:"start_date"` // YYYY-MM-DD, interpreted in the client timezone
	ClientTimezone string `json:"client_timezone"`
}

func (r *ScheduleProgramRequest) ToCommand(assignmentId uuid.UUID) (commands.ScheduleProgramCommand, error) {
	startDate, err := time.Parse("2006-01-02", r.StartDate)
	if err != nil {
		return commands.ScheduleProgramCommand{}, errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_date_format_expected_YYYY_MM_DD", map[string]interface{}{"start_date": r.StartDate})
	}

	return commands.ScheduleProgramCommand{
		AssignmentId:   assignmentId,
		StartDate:      startDate,
		ClientTimezone: r.ClientTimezone,
	}, nil
}
