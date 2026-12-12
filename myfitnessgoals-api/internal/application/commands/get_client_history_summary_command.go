package commands

import (
	"time"

	"github.com/google/uuid"
)

// GetClientHistorySummaryCommand contains filter inputs for trainer-facing
// client training history summary statistics.
type GetClientHistorySummaryCommand struct {
	ClientID uuid.UUID
	Period   string
	Timezone string
	From     *time.Time
	To       *time.Time
}
