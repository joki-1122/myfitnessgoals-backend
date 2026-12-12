package dtos

import "github.com/google/uuid"

type SeenEventDto struct {
	ChatID uuid.UUID `json:"chat_id"`
}
