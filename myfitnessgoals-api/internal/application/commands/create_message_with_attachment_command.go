package commands

import (
	"mime/multipart"

	"github.com/google/uuid"
)

type CreateMessageWithAttachmentCommand struct {
	ChatId     uuid.UUID
	ReceiverId uuid.UUID
	Text       string
	Files      []*multipart.FileHeader
	// ReplyToMessageId makes it a reply to an earlier message in the chat (#307).
	ReplyToMessageId *uuid.UUID
}
