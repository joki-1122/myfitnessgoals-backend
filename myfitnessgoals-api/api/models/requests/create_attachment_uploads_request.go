package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type AttachmentUploadFileRequest struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

// CreateAttachmentUploadsRequest asks for upload URLs for a chat message (#325).
type CreateAttachmentUploadsRequest struct {
	ChatId uuid.UUID                     `json:"chat_id"`
	Files  []AttachmentUploadFileRequest `json:"files"`
}

func (r *CreateAttachmentUploadsRequest) ToCommand() *commands.CreateAttachmentUploadsCommand {
	files := make([]commands.AttachmentUploadFile, 0, len(r.Files))
	for _, f := range r.Files {
		files = append(files, commands.AttachmentUploadFile{
			FileName:    f.FileName,
			ContentType: f.ContentType,
			Size:        f.Size,
		})
	}
	return &commands.CreateAttachmentUploadsCommand{ChatId: r.ChatId, Files: files}
}
