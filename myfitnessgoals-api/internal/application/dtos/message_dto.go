package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type MessageDto struct {
	Id       uuid.UUID `json:"id"`
	ChatId   uuid.UUID `json:"chat_id"`
	SenderId uuid.UUID `json:"sender_id"`
	Text     string    `json:"text"`
	Seen     bool      `json:"seen"`

	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	DeletedAt     *time.Time        `json:"deleted_at"`
	MessageAssets []MessageAssetDto `json:"message_assets"`

	// Quoted reply (#307). ReplyTo is a short preview of the original; it can
	// be null while ReplyToMessageId is set if the original couldn't be loaded.
	ReplyToMessageId *uuid.UUID       `json:"reply_to_message_id"`
	ReplyTo          *MessageReplyDto `json:"reply_to"`
}

// MessageReplyDto is what a reply shows of the message it quotes: who sent it,
// the start of the text and its attachments. A deleted original comes with
// deleted_at set and no text or attachments.
type MessageReplyDto struct {
	Id            uuid.UUID         `json:"id"`
	SenderId      uuid.UUID         `json:"sender_id"`
	Text          string            `json:"text"`
	DeletedAt     *time.Time        `json:"deleted_at"`
	MessageAssets []MessageAssetDto `json:"message_assets"`
}

// replyPreviewLength is how much of the quoted text a reply carries.
const replyPreviewLength = 200

type MessageAssetDto struct {
	Id        uuid.UUID `json:"id"`
	MessageId uuid.UUID `json:"message_id"`
	Url       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

func ToMessageDTOs(items []entities.Message) []MessageDto {
	dTOs := make([]MessageDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToMessageDto(&items[i]))
	}

	return dTOs
}

func ToMessageDto(entity *entities.Message) *MessageDto {
	return &MessageDto{
		Id:            entity.Id,
		ChatId:        entity.ChatId,
		SenderId:      entity.SenderId,
		Text:          entity.Text,
		Seen:          entity.Seen,
		CreatedAt:     entity.CreatedAt,
		UpdatedAt:     entity.UpdatedAt,
		DeletedAt:     entity.DeletedAt,
		MessageAssets: ToMessageAssetDTOs(entity.MessageAssets),

		ReplyToMessageId: entity.ReplyToMessageId,
		ReplyTo:          ToMessageReplyDto(entity.ReplyTo),
	}
}

// ToMessageReplyDto shortens a quoted message to a preview (#307).
func ToMessageReplyDto(original *entities.Message) *MessageReplyDto {
	if original == nil {
		return nil
	}
	text := original.Text
	if runes := []rune(text); len(runes) > replyPreviewLength {
		text = string(runes[:replyPreviewLength]) + "…"
	}
	return &MessageReplyDto{
		Id:            original.Id,
		SenderId:      original.SenderId,
		Text:          text,
		DeletedAt:     original.DeletedAt,
		MessageAssets: ToMessageAssetDTOs(original.MessageAssets),
	}
}

func ToMessageAssetDTOs(items []entities.MessageAsset) []MessageAssetDto {
	dTOs := make([]MessageAssetDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToMessageAssetDto(&items[i]))
	}

	return dTOs
}

func ToMessageAssetDto(entity *entities.MessageAsset) *MessageAssetDto {
	return &MessageAssetDto{
		Id:        entity.Id,
		MessageId: entity.MessageId,
		Url:       entity.Url,
		CreatedAt: entity.CreatedAt,
	}
}
