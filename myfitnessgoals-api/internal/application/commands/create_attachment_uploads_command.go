package commands

import "github.com/google/uuid"

// AttachmentUploadFile describes one file the app is about to upload (#325).
type AttachmentUploadFile struct {
	FileName    string
	ContentType string
	Size        int64
}

// CreateAttachmentUploadsCommand asks for upload URLs for a chat message's files.
type CreateAttachmentUploadsCommand struct {
	ChatId uuid.UUID
	Files  []AttachmentUploadFile
}
