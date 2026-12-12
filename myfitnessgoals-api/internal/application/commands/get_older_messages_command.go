package commands

import (
	"time"

	"github.com/google/uuid"
)

type GetOlderMessagesCommand struct {
	ChatId    uuid.UUID
	CreatedAt time.Time
}
