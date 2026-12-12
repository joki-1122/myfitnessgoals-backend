package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type CreateMessageRequest struct {
	ChatId     uuid.UUID `json:"chat_id"`
	ReceiverId uuid.UUID `json:"receiver_id"`
	Text       string    `json:"text"`
	// Optional: the message this one replies to (#307)
	ReplyToMessageId *uuid.UUID `json:"reply_to_message_id"`
	// Optional: keys of files uploaded with an upload URL (#325)
	AttachmentKeys []string `json:"attachment_keys"`
}

func (r *CreateMessageRequest) ToCreateMessageCommand() *commands.CreateMessageCommand {
	return &commands.CreateMessageCommand{
		ChatId:     r.ChatId,
		ReceiverId: r.ReceiverId,
		Text:       r.Text,

		ReplyToMessageId: r.ReplyToMessageId,
		AttachmentKeys:   r.AttachmentKeys,
	}
}
