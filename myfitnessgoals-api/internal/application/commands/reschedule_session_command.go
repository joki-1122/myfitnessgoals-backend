package commands

import (
	"time"

	"github.com/google/uuid"
)

type RescheduleSessionCommand struct {
	SessionId uuid.UUID
	NewDate   time.Time
}
