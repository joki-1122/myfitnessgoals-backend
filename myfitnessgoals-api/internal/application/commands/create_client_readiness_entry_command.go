package commands

import (
	"time"

	"github.com/google/uuid"
)

type CreateClientReadinessEntryCommand struct {
	ClientID      uuid.UUID
	SleepQuality  int
	SorenessLevel int
	StressLevel   int
	EnergyLevel   int
	Notes         string
	RecordedAt    time.Time
}
