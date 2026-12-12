package entities

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestMessage_SetReplyTo(t *testing.T) {
	chatId := uuid.New()
	original := NewMessage(chatId, uuid.New(), uuid.New(), "how many sets?")
	reply := NewMessage(chatId, uuid.New(), uuid.New(), "3")

	assert.True(t, reply.SetReplyTo(original))
	assert.Equal(t, original.Id, *reply.ReplyToMessageId)
	assert.Same(t, original, reply.ReplyTo)

	other := NewMessage(uuid.New(), uuid.New(), uuid.New(), "elsewhere")
	fresh := NewMessage(chatId, uuid.New(), uuid.New(), "x")
	assert.False(t, fresh.SetReplyTo(other), "other chat")
	assert.False(t, fresh.SetReplyTo(nil))
	assert.False(t, fresh.SetReplyTo(fresh), "itself")
	assert.Nil(t, fresh.ReplyToMessageId)
}
