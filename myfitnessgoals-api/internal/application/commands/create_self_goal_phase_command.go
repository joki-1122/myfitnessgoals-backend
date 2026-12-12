package commands

import (
	"github.com/google/uuid"
)

type CreateSelfGoalPhaseCommand struct {
	ClientID  uuid.UUID
	Phase     string
	StartDate string
	EndDate   *string
	Notes     string
}
