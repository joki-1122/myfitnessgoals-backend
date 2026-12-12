package dtos

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/domain/entities"
)

func TestToMessageReplyDto(t *testing.T) {
	assert.Nil(t, ToMessageReplyDto(nil))

	original := &entities.Message{
		Id:            uuid.New(),
		SenderId:      uuid.New(),
		Text:          strings.Repeat("č", 250),
		MessageAssets: []entities.MessageAsset{{Id: uuid.New(), Url: "https://cdn.example.com/a.jpg"}},
	}
	preview := ToMessageReplyDto(original)
	require.NotNil(t, preview)
	assert.Equal(t, original.Id, preview.Id)
	assert.Equal(t, original.SenderId, preview.SenderId)
	assert.Equal(t, 201, len([]rune(preview.Text)), "200 characters plus an ellipsis, cut by character not byte")
	assert.True(t, strings.HasSuffix(preview.Text, "…"))
	assert.Len(t, preview.MessageAssets, 1)

	short := ToMessageReplyDto(&entities.Message{Text: "ok"})
	assert.Equal(t, "ok", short.Text)
}

func TestToMessageDto_IncludesReply(t *testing.T) {
	originalId := uuid.New()
	deletedAt := time.Now()
	msg := &entities.Message{
		Id:               uuid.New(),
		ReplyToMessageId: &originalId,
		ReplyTo:          &entities.Message{Id: originalId, DeletedAt: &deletedAt},
	}

	dto := ToMessageDto(msg)

	require.NotNil(t, dto.ReplyToMessageId)
	assert.Equal(t, originalId, *dto.ReplyToMessageId)
	require.NotNil(t, dto.ReplyTo)
	assert.NotNil(t, dto.ReplyTo.DeletedAt)

	plain := ToMessageDto(&entities.Message{Id: uuid.New()})
	assert.Nil(t, plain.ReplyToMessageId)
	assert.Nil(t, plain.ReplyTo)
}
