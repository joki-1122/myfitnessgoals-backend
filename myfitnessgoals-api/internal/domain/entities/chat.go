package entities

import (
	"time"

	"github.com/google/uuid"
)

type Chat struct {
	Id        uuid.UUID
	ClientId  uuid.UUID
	TrainerId uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time

	Messages []Message
}

func NewChat(clientId, trainerId uuid.UUID) *Chat {
	return &Chat{
		Id:        uuid.New(),
		ClientId:  clientId,
		TrainerId: trainerId,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

func (c *Chat) AddMessages(messages []Message) {
	c.Messages = append(c.Messages, messages...)
}
