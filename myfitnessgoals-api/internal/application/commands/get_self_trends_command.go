package commands

import (
	"time"

	"github.com/google/uuid"
)

type GetSelfTrendsCommand struct {
	From                *time.Time
	To                  *time.Time
	Granularity         string
	Timezone            string
	ExerciseTemplateIDs []uuid.UUID
	Language            string
}
