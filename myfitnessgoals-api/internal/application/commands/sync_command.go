package commands

import (
	"time"

	"github.com/google/uuid"
)

type SyncCommand struct {
	UpdatedAt time.Time
	Chunk     int
	IsDeleted *bool
	// LastId is the id of the last row from the previous page. Used only by
	// keyset-paginated sync endpoints (program assignments, scheduled sessions,
	// personal records) to avoid skipping rows that share updated_at. Nil on
	// the first page / other endpoints.
	LastId *uuid.UUID
}
