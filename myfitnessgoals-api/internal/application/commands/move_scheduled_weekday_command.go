package commands

import (
	"time"

	"github.com/google/uuid"
)

// MoveScheduledWeekdayCommand shifts one training weekday of an active
// assignment to a different weekday for the rest of the block (e.g. Fri ->
// Sat), without changing which routine runs or how many training days exist.
type MoveScheduledWeekdayCommand struct {
	AssignmentId uuid.UUID
	FromWeekday  time.Weekday
	ToWeekday    time.Weekday
}
