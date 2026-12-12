package commands

import (
	"time"

	"github.com/google/uuid"
)

// GetClientTrendsCommand contains filter inputs for trainer-facing client trend analytics.
type GetClientTrendsCommand struct {
	ClientID            uuid.UUID
	From                *time.Time
	To                  *time.Time
	Granularity         string
	Timezone            string
	ExerciseTemplateIDs []uuid.UUID
	Language            string
}
