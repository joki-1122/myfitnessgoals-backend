package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type MessagesService interface {
	CreateMessage(context.Context, *commands.CreateMessageCommand) (uuid.UUID, error)
	CreateMessageWithAttachment(context.Context, *commands.CreateMessageWithAttachmentCommand) (uuid.UUID, error)
	GetOlderMessages(context.Context, *commands.GetOlderMessagesCommand) ([]dtos.MessageDto, error)
	UploadMessageAsset(context.Context, *commands.UploadAssetCommand) (*dtos.MessageAssetDto, error)
	GetMessageAssets(ctx context.Context, command *commands.GetMessageAssets) ([]dtos.MessageAssetDto, error)
	MarkMessageAsSeen(ctx context.Context, messageId uuid.UUID) error
	MarkChatMessagesAsSeen(ctx context.Context, chatId uuid.UUID) error
	// DeleteMessage deletes a message the current user sent (#314).
	DeleteMessage(ctx context.Context, messageId uuid.UUID) error
	// GetReplyPreview returns the quoted preview of a message (#307).
	GetReplyPreview(ctx context.Context, messageId uuid.UUID) (*dtos.MessageReplyDto, error)
	// CreateAttachmentUploads returns URLs to upload files straight to storage (#325).
	CreateAttachmentUploads(ctx context.Context, command *commands.CreateAttachmentUploadsCommand) (*dtos.AttachmentUploadsDto, error)
}
