package commands

import (
	"time"

	"github.com/google/uuid"
)

type SyncMessagesCommand struct {
	ChatId    uuid.UUID
	UpdatedAt time.Time
	Chunk     int
	IsDeleted *bool
}
