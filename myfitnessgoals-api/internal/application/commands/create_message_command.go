package commands

import "github.com/google/uuid"

type CreateMessageCommand struct {
	ChatId     uuid.UUID
	ReceiverId uuid.UUID
	Text       string
	// ReplyToMessageId makes it a reply to an earlier message in the chat (#307).
	ReplyToMessageId *uuid.UUID
	// AttachmentKeys are files the app already uploaded straight to storage (#325).
	AttachmentKeys []string
}
