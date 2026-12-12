package commands

import (
	"time"

	"github.com/google/uuid"
)

type CreateClientGoalPhaseCommand struct {
	ClientID  uuid.UUID
	Phase     string
	StartDate time.Time
	EndDate   *time.Time
	Notes     string
}
