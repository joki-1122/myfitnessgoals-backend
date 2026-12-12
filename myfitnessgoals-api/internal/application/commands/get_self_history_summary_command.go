package commands

import "time"

// GetSelfHistorySummaryCommand contains filter inputs for the client-facing
// training history summary statistics.
type GetSelfHistorySummaryCommand struct {
	Period   string
	Timezone string
	From     *time.Time
	To       *time.Time
}
