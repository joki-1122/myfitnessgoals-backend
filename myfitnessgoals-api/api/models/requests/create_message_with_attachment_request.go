package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateMessageWithAttachmentRequest struct {
	ChatId     string `form:"chat_id"`
	ReceiverId string `form:"receiver_id"`
	Text       string `form:"text"`
	// Optional: the message this one replies to (#307)
	ReplyToMessageId string `form:"reply_to_message_id"`
}

func (r *CreateMessageWithAttachmentRequest) ToCreateMessageWithAttachmentCommand() (*commands.CreateMessageWithAttachmentCommand, error) {
	chatId, err := uuid.Parse(r.ChatId)
	if err != nil {
		return nil, err
	}

	receiverId, err := uuid.Parse(r.ReceiverId)
	if err != nil {
		return nil, err
	}

	var replyTo *uuid.UUID
	if r.ReplyToMessageId != "" {
		id, err := uuid.Parse(r.ReplyToMessageId)
		if err != nil {
			return nil, err
		}
		replyTo = &id
	}

	return &commands.CreateMessageWithAttachmentCommand{
		ChatId:     chatId,
		ReceiverId: receiverId,
		Text:       r.Text,

		ReplyToMessageId: replyTo,
	}, nil
}
