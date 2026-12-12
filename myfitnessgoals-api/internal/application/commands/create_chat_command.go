package commands

import "github.com/google/uuid"

type CreateChatCommand struct {
	ParticipantId uuid.UUID
}
