package services

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Direct uploads (#325): the app asks for upload URLs, sends each file straight
// to storage, then sends the message with the files' keys. Large videos never
// pass through the API or the proxies in front of it, which cap request size.

// uploadURLTTL is how long an upload URL works. A 150 MB video on a slow phone
// connection needs a few minutes; the URL only has to be valid when it starts.
const uploadURLTTL = 15 * time.Minute

// errDirectUploadsOff means storage wasn't wired in; a setup bug, so a 500.
var errDirectUploadsOff = stderrors.New("direct uploads are not configured")

var safeExtension = regexp.MustCompile(`^\.[a-z0-9]{1,8}$`)

// attachmentInfo is what the push preview needs to know about a file.
type attachmentInfo struct {
	name        string
	contentType string
}

// chatAttachmentPrefix is the storage folder for one chat's direct uploads, so a
// key sent with a message can be checked to belong to that chat.
func chatAttachmentPrefix(chatId uuid.UUID) string {
	return fmt.Sprintf("messages/%s/", chatId)
}

func attachmentKey(chatId uuid.UUID, fileName string) string {
	ext := strings.ToLower(path.Ext(fileName))
	if !safeExtension.MatchString(ext) {
		ext = ""
	}
	return chatAttachmentPrefix(chatId) + uuid.New().String() + ext
}

func tooLargeError() *apperrors.AppError {
	return apperrors.NewValidationError(apperrors.ErrAttachmentTooLarge, "attachment_too_large",
		map[string]interface{}{"max_total_size_bytes": MaxTotalFileSizeBytes})
}

func tooManyError() *apperrors.AppError {
	return apperrors.NewValidationError(apperrors.ErrTooManyAttachments, "attachment_too_many",
		map[string]interface{}{"max_files": MaxFilesPerMessage})
}

func invalidAttachmentError() *apperrors.AppError {
	return apperrors.NewValidationError(apperrors.ErrInvalidAttachment, "attachment_invalid",
		map[string]interface{}{"field": "attachment_keys"})
}

// chatForParticipant loads the chat and checks the current user is in it.
func (ms *MessagesService) chatForParticipant(ctx context.Context, chatId uuid.UUID) (*entities.Chat, uuid.UUID, error) {
	chat, err := ms.chatRepo.GetChatById(ctx, chatId)
	if err != nil {
		return nil, uuid.Nil, err
	}
	me, err := ms.currentUserService.Get(ctx)
	if err != nil {
		return nil, uuid.Nil, err
	}
	if me.Id != chat.ClientId && me.Id != chat.TrainerId {
		return nil, uuid.Nil, apperrors.NewForbiddenError(apperrors.ErrChatAccessForbidden, "chat_access_forbidden")
	}
	return chat, me.Id, nil
}

// CreateAttachmentUploads returns one upload URL per file (#325). The sizes are
// checked here so the app can stop before uploading, and again when the message
// is sent, using what storage actually received.
func (ms *MessagesService) CreateAttachmentUploads(ctx context.Context, command *commands.CreateAttachmentUploadsCommand) (*dtos.AttachmentUploadsDto, error) {
	if ms.directUploads == nil {
		return nil, errDirectUploadsOff
	}
	if len(command.Files) == 0 {
		return nil, invalidAttachmentError()
	}
	if len(command.Files) > MaxFilesPerMessage {
		return nil, tooManyError()
	}
	var total int64
	for _, f := range command.Files {
		if f.Size <= 0 || strings.TrimSpace(f.ContentType) == "" {
			return nil, invalidAttachmentError()
		}
		total += f.Size
	}
	if total > MaxTotalFileSizeBytes {
		return nil, tooLargeError()
	}

	chat, _, err := ms.chatForParticipant(ctx, command.ChatId)
	if err != nil {
		return nil, err
	}

	uploads := make([]dtos.AttachmentUploadDto, 0, len(command.Files))
	for _, f := range command.Files {
		key := attachmentKey(chat.Id, f.FileName)
		presigned, err := ms.directUploads.PresignPut(ctx, key, f.ContentType, uploadURLTTL)
		if err != nil {
			return nil, err
		}
		uploads = append(uploads, dtos.AttachmentUploadDto{
			Key:       key,
			UploadUrl: presigned.URL,
			Method:    http.MethodPut,
			Headers:   presigned.Headers,
			ExpiresAt: presigned.ExpiresAt,
		})
	}

	return &dtos.AttachmentUploadsDto{
		MaxFiles:          MaxFilesPerMessage,
		MaxTotalSizeBytes: MaxTotalFileSizeBytes,
		Uploads:           uploads,
	}, nil
}

// resolveUploadedAttachments checks the keys sent with a message: each must be
// in this chat's folder and really uploaded, and together they must fit the
// size limit. Returns the public URLs and what the push preview needs. Files
// over the limit are deleted so they don't linger in storage.
func (ms *MessagesService) resolveUploadedAttachments(ctx context.Context, chatId uuid.UUID, keys []string) ([]string, []attachmentInfo, error) {
	if ms.directUploads == nil {
		return nil, nil, errDirectUploadsOff
	}
	if len(keys) > MaxFilesPerMessage {
		return nil, nil, tooManyError()
	}

	prefix := chatAttachmentPrefix(chatId)
	seen := make(map[string]bool, len(keys))
	urls := make([]string, 0, len(keys))
	infos := make([]attachmentInfo, 0, len(keys))
	var total int64
	for _, key := range keys {
		rest := strings.TrimPrefix(key, prefix)
		if rest == key || rest == "" || strings.Contains(rest, "/") || seen[key] {
			return nil, nil, invalidAttachmentError()
		}
		seen[key] = true

		info, err := ms.directUploads.Stat(ctx, key)
		if err != nil {
			if stderrors.Is(err, objectstorage.ErrObjectNotFound) {
				return nil, nil, invalidAttachmentError()
			}
			return nil, nil, err
		}
		total += info.Size
		urls = append(urls, ms.directUploads.PublicURL(key))
		infos = append(infos, attachmentInfo{name: key, contentType: info.ContentType})
	}

	if total > MaxTotalFileSizeBytes {
		for key := range seen {
			if err := ms.directUploads.Delete(ctx, key); err != nil {
				ms.logger.WarnContext(ctx, "Failed to delete oversized attachment",
					zap.String("key", key), zap.Error(err))
			}
		}
		return nil, nil, tooLargeError()
	}
	return urls, infos, nil
}
