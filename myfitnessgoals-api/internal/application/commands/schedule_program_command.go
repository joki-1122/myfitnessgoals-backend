package commands

import (
	"time"

	"github.com/google/uuid"
)

type ScheduleProgramCommand struct {
	AssignmentId   uuid.UUID
	StartDate      time.Time // civil start date (interpreted in the client timezone)
	ClientTimezone string
}
