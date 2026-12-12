package entities

import (
	"time"

	"github.com/google/uuid"
)

type MessageAsset struct {
	Id        uuid.UUID
	MessageId uuid.UUID
	Url       string

	CreatedAt time.Time
}

func NewMessageAsset(messageId uuid.UUID, url string) *MessageAsset {
	return &MessageAsset{
		Id:        uuid.New(),
		MessageId: messageId,
		Url:       url,

		CreatedAt: time.Now().UTC(),
	}
}
