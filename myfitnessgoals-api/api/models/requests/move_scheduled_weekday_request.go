package requests

import (
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

// MoveScheduledWeekdayRequest shifts one training weekday of an active
// assignment to a different weekday for the rest of the block.
type MoveScheduledWeekdayRequest struct {
	FromWeekday int `json:"from_weekday"`
	ToWeekday   int `json:"to_weekday"`
}

func (r *MoveScheduledWeekdayRequest) ToCommand(assignmentId uuid.UUID) (commands.MoveScheduledWeekdayCommand, error) {
	if r.FromWeekday < 0 || r.FromWeekday > 6 {
		return commands.MoveScheduledWeekdayCommand{}, errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_weekday", map[string]interface{}{"weekday": r.FromWeekday})
	}
	if r.ToWeekday < 0 || r.ToWeekday > 6 {
		return commands.MoveScheduledWeekdayCommand{}, errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_weekday", map[string]interface{}{"weekday": r.ToWeekday})
	}

	return commands.MoveScheduledWeekdayCommand{
		AssignmentId: assignmentId,
		FromWeekday:  time.Weekday(r.FromWeekday),
		ToWeekday:    time.Weekday(r.ToWeekday),
	}, nil
}
