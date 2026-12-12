package services

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/application/keygenerators"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	// MaxFilesPerMessage defines the maximum number of files that can be attached to a single message
	MaxFilesPerMessage = 5
	// MaxTotalFileSizeBytes is the most all files in one message may add up to:
	// 150 MiB (#325), so a 150 MB video still fits. Apps check it before uploading.
	MaxTotalFileSizeBytes = 150 * 1024 * 1024
)

type MessagesService struct {
	chatRepo           repositories.ChatRepository
	currentUserService interfaces.CurrentUserService
	messageRepo        repositories.MessageRepository
	clientRepo         repositories.ClientRepository
	trainerRepo        repositories.TrainerRepository
	cache              cache.Client
	notif              interfaces.NotificationService
	publisher          gateway.NotificationPublisher
	imageUploadSvc     objectstorage.UploadService
	directUploads      objectstorage.DirectUploadService
	logger             logging.UnifiedLogger
}

func NewMessage(
	chatRepo repositories.ChatRepository,
	currentUserService interfaces.CurrentUserService,
	messageRepo repositories.MessageRepository,
	clientRepo repositories.ClientRepository,
	trainerRepo repositories.TrainerRepository,
	cacheClient cache.Client,
	notif interfaces.NotificationService,
	imageUploader objectstorage.UploadService,
	publisher gateway.NotificationPublisher,
	logger logging.UnifiedLogger,
	directUploads objectstorage.DirectUploadService,
) interfaces.MessagesService {
	return &MessagesService{
		chatRepo:           chatRepo,
		currentUserService: currentUserService,
		messageRepo:        messageRepo,
		clientRepo:         clientRepo,
		trainerRepo:        trainerRepo,
		cache:              cacheClient,
		notif:              notif,
		publisher:          publisher,
		imageUploadSvc:     imageUploader,
		directUploads:      directUploads,
		logger:             logger,
	}
}

func (ms *MessagesService) getSenderName(ctx context.Context, senderID uuid.UUID, isTrainer bool) (string, error) {
	cacheKey := keygenerators.GenerateForUserName(senderID)
	cached, err := ms.cache.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		return cached, nil
	}

	var fullName string
	if isTrainer {
		trainer, err := ms.trainerRepo.GetByTrainerId(ctx, senderID)
		if err != nil {
			return "", err
		}
		fullName = trainer.GetFullName()

	} else {
		client, err := ms.clientRepo.GetClientById(ctx, senderID)
		if err != nil {
			return "", err
		}
		fullName = client.GetFullName()
	}

	_ = ms.cache.Set(ctx, cacheKey, fullName, time.Hour)
	return fullName, nil
}

func filesInfo(files []*multipart.FileHeader) []attachmentInfo {
	infos := make([]attachmentInfo, 0, len(files))
	for _, f := range files {
		infos = append(infos, attachmentInfo{name: f.Filename, contentType: f.Header.Get("Content-Type")})
	}
	return infos
}

func classifyFiles(files []attachmentInfo) string {
	if len(files) == 0 {
		return ""
	}

	counts := make(map[string]int)
	for _, f := range files {
		category := getFileCategory(f)
		counts[category]++
	}

	if len(counts) > 1 {
		return localization.KeyMessageAttachmentGeneric
	}

	for cat := range counts {
		switch cat {
		case "photo":
			return localization.KeyMessageAttachmentPhoto
		case "video":
			return localization.KeyMessageAttachmentVideo
		case "voice":
			return localization.KeyMessageAttachmentVoice
		case "document":
			return localization.KeyMessageAttachmentDocument
		default:
			return localization.KeyMessageAttachmentGeneric
		}
	}

	return localization.KeyMessageAttachmentGeneric
}

func getFileCategory(f attachmentInfo) string {
	contentType := strings.ToLower(f.contentType)
	if strings.HasPrefix(contentType, "image/") {
		return "photo"
	}
	if strings.HasPrefix(contentType, "video/") {
		return "video"
	}
	if strings.HasPrefix(contentType, "audio/") {
		return "voice"
	}
	if contentType == "application/pdf" ||
		strings.Contains(contentType, "word") ||
		strings.Contains(contentType, "excel") ||
		strings.Contains(contentType, "spreadsheet") ||
		strings.Contains(contentType, "text/") {
		return "document"
	}

	// Fallback to extension
	ext := strings.ToLower(filepath.Ext(f.name))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".heic", ".heif":
		return "photo"
	case ".mp4", ".mov", ".avi", ".mkv":
		return "video"
	case ".m4a", ".wav", ".mp3", ".aac", ".opus":
		return "voice"
	case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt":
		return "document"
	}

	return "generic"
}

func formatMessagePreview(text string, files []*multipart.FileHeader) (body, bodyKey string) {
	return formatPreview(text, filesInfo(files))
}

func formatPreview(text string, files []attachmentInfo) (body, bodyKey string) {
	if text != "" {
		runes := []rune(text)
		if len(runes) > 100 {
			return string(runes[:100]) + "...", ""
		}
		return text, ""
	}

	if len(files) > 0 {
		return "", classifyFiles(files)
	}

	return "", ""
}

func (ms *MessagesService) CreateMessage(ctx context.Context, command *commands.CreateMessageCommand) (uuid.UUID, error) {
	if len(command.AttachmentKeys) > 0 {
		return ms.createMessageWithUploadedFiles(ctx, command)
	}

	chat, err := ms.chatRepo.GetChatById(ctx, command.ChatId)
	if err != nil {
		ms.logger.ErrorContext(ctx, "Error fetching chat", zap.Error(err))
		return uuid.Nil, err
	}

	me, err := ms.currentUserService.Get(ctx)
	if err != nil {
		ms.logger.ErrorContext(ctx, "Error fetching current user", zap.Error(err))
		return uuid.Nil, err
	}

	msg := entities.NewMessage(chat.Id, me.Id, command.ReceiverId, command.Text)
	if err := ms.applyReplyTo(ctx, msg, command.ReplyToMessageId); err != nil {
		return uuid.Nil, err
	}

	if err := ms.messageRepo.SaveMessage(ctx, msg); err != nil {
		ms.logger.ErrorContext(ctx, "Error saving message", zap.Error(err))
		return uuid.Nil, err
	}

	ms.notifyReceiver(ctx, chat, me.Id, command.ReceiverId, command.Text, nil)

	ms.logger.InfoContext(ctx, "Message created",
		zap.String("message_id", msg.Id.String()),
		zap.String("chat_id", command.ChatId.String()),
	)
	return msg.Id, nil
}

// createMessageWithUploadedFiles sends a message whose files the app already
// uploaded straight to storage (#325).
func (ms *MessagesService) createMessageWithUploadedFiles(ctx context.Context, command *commands.CreateMessageCommand) (uuid.UUID, error) {
	chat, meId, err := ms.chatForParticipant(ctx, command.ChatId)
	if err != nil {
		return uuid.Nil, err
	}

	msg := entities.NewMessage(chat.Id, meId, command.ReceiverId, command.Text)
	if err := ms.applyReplyTo(ctx, msg, command.ReplyToMessageId); err != nil {
		return uuid.Nil, err
	}

	fileUrls, files, err := ms.resolveUploadedAttachments(ctx, chat.Id, command.AttachmentKeys)
	if err != nil {
		return uuid.Nil, err
	}

	if err := ms.saveMessageWithAssets(ctx, msg, fileUrls); err != nil {
		return uuid.Nil, err
	}

	ms.notifyReceiver(ctx, chat, meId, command.ReceiverId, command.Text, files)

	ms.logger.InfoContext(ctx, "Message with uploaded files created",
		zap.String("message_id", msg.Id.String()),
		zap.String("chat_id", command.ChatId.String()),
		zap.Int("attachment_count", len(fileUrls)),
	)
	return msg.Id, nil
}

// notifyReceiver pushes the new message when the receiver has no live SSE connection.
func (ms *MessagesService) notifyReceiver(ctx context.Context, chat *entities.Chat, senderId, receiverId uuid.UUID, text string, files []attachmentInfo) {
	key := keygenerators.GenerateForSSESession(receiverId)
	connected, cacheErr := ms.cache.Get(ctx, key)
	if cacheErr != nil {
		ms.logger.WarnContext(ctx, "Cache lookup failed for SSE session",
			zap.String("receiver_id", receiverId.String()),
			zap.Error(cacheErr))
	}
	if connected != "" {
		return
	}

	isTrainer := senderId == chat.TrainerId
	senderName, nameErr := ms.getSenderName(ctx, senderId, isTrainer)
	if nameErr != nil {
		ms.logger.WarnContext(ctx, "Failed to resolve sender name, using fallback notification",
			zap.Error(nameErr))
		bodyKey := localization.KeyNewMessageFromClientBody
		if isTrainer {
			bodyKey = localization.KeyNewMessageFromTrainerBody
		}
		_ = ms.notif.PushSyncWithId(ctx, uuid.UUIDs{receiverId}, localization.KeyNewMessageTitle, bodyKey, chat.Id, SyncMessages)
		return
	}
	body, bodyKey := formatPreview(text, files)
	_ = ms.notif.PushSyncWithIdFormatted(ctx, uuid.UUIDs{receiverId}, senderName, body, bodyKey, chat.Id, SyncMessages)
}

// saveMessageWithAssets saves the message and its files atomically.
// IMPORTANT: assets are inserted BEFORE the message to fix an SSE race. The
// repository defers FK constraints within the transaction, so assets can
// reference the message_id before the message exists. When the message is
// inserted, the trigger fires and SSE can fetch the assets right away.
func (ms *MessagesService) saveMessageWithAssets(ctx context.Context, msg *entities.Message, fileUrls []string) error {
	err := ms.messageRepo.Transaction(ctx, func(txCtx context.Context, txRepo repositories.MessageRepository) error {
		for i, fileUrl := range fileUrls {
			if err := txRepo.CreateMessageAsset(txCtx, entities.NewMessageAsset(msg.Id, fileUrl)); err != nil {
				ms.logger.ErrorContext(txCtx, "Error creating message asset",
					zap.Int("asset_index", i+1),
					zap.Error(err),
				)
				return err
			}
		}
		if err := txRepo.SaveMessage(txCtx, msg); err != nil {
			ms.logger.ErrorContext(txCtx, "Error saving message", zap.Error(err))
			return err
		}
		return nil
	})
	if err != nil {
		ms.logger.ErrorContext(ctx, "Transaction failed", zap.Error(err))
	}
	return err
}

func (ms *MessagesService) GetOlderMessages(ctx context.Context, command *commands.GetOlderMessagesCommand) ([]dtos.MessageDto, error) {
	msgs, err := ms.messageRepo.GetOlderMessages(ctx, command.ChatId, command.CreatedAt)
	if err != nil {
		return nil, err
	}

	dTOs := dtos.ToMessageDTOs(msgs)

	return dTOs, nil
}

func (ms *MessagesService) UploadMessageAsset(ctx context.Context, command *commands.UploadAssetCommand) (*dtos.MessageAssetDto, error) {
	url, err := ms.imageUploadSvc.UploadFile(ctx, command.File, "messages")
	if err != nil {
		return nil, err
	}

	messageAsset := entities.NewMessageAsset(command.Id, url)

	if err := ms.messageRepo.CreateMessageAsset(ctx, messageAsset); err != nil {
		return nil, err
	}

	return dtos.ToMessageAssetDto(messageAsset), err
}

func (ms *MessagesService) GetMessageAssets(
	ctx context.Context, command *commands.GetMessageAssets) ([]dtos.MessageAssetDto, error) {

	assets, err := ms.messageRepo.GetMessageAssets(ctx, command.MessageId)
	if err != nil {
		return nil, err
	}

	return dtos.ToMessageAssetDTOs(assets), nil
}

func (ms *MessagesService) MarkMessageAsSeen(ctx context.Context, messageId uuid.UUID) error {
	ms.logger.InfoContext(ctx, "Marking message as seen",
		zap.String("message_id", messageId.String()))

	// Fetch message to get sender ID
	message, err := ms.messageRepo.GetById(ctx, messageId)
	if err != nil {
		ms.logger.ErrorContext(ctx, "Failed to fetch message",
			zap.Error(err),
			zap.String("message_id", messageId.String()))
		return err
	}

	if err := ms.messageRepo.MarkMessageAsSeen(ctx, messageId); err != nil {
		ms.logger.ErrorContext(ctx, "Failed to mark message as seen",
			zap.Error(err),
			zap.String("message_id", messageId.String()))
		return err
	}

	ms.logger.InfoContext(ctx, "Message marked as seen successfully",
		zap.String("message_id", messageId.String()))

	ms.logger.InfoContext(ctx, "Sending silent sync for message seen",
		zap.String("sender_id", message.SenderId.String()))
	_ = ms.notif.SilentSync(ctx, uuid.UUIDs{message.SenderId}, SyncMessages)

	ms.publishSeenEvent(ctx, message.SenderId, message.ChatId)

	return nil
}

func (ms *MessagesService) MarkChatMessagesAsSeen(ctx context.Context, chatId uuid.UUID) error {
	ms.logger.InfoContext(ctx, "Marking chat messages as seen",
		zap.String("chat_id", chatId.String()))

	me, err := ms.currentUserService.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, ms.logger, "Failed to get current user", err)
		return err
	}

	// Fetch chat to determine the other participant (message sender)
	chat, err := ms.chatRepo.GetChatById(ctx, chatId)
	if err != nil {
		ms.logger.ErrorContext(ctx, "Failed to fetch chat", zap.Error(err))
		return err
	}

	// Determine sender ID (the other participant in the chat)
	var senderId uuid.UUID
	if me.Id == chat.ClientId {
		senderId = chat.TrainerId
	} else {
		senderId = chat.ClientId
	}

	if err := ms.messageRepo.MarkChatMessagesAsSeen(ctx, chatId, me.Id); err != nil {
		ms.logger.ErrorContext(ctx, "Failed to mark chat messages as seen",
			zap.Error(err),
			zap.String("chat_id", chatId.String()),
			zap.String("user_id", me.Id.String()))
		return err
	}

	ms.logger.InfoContext(ctx, "Chat messages marked as seen successfully",
		zap.String("chat_id", chatId.String()),
		zap.String("user_id", me.Id.String()))

	// Always send silent sync to sender — SSE only handles new message inserts (Postgres trigger),
	// not seen status updates, so push is needed regardless of SSE connection state.
	ms.logger.InfoContext(ctx, "Sending silent sync for chat messages seen",
		zap.String("sender_id", senderId.String()),
		zap.String("chat_id", chatId.String()))
	_ = ms.notif.SilentSync(ctx, uuid.UUIDs{senderId}, SyncMessages)

	ms.publishSeenEvent(ctx, senderId, chatId)

	return nil
}

// applyReplyTo links msg to the message it replies to (#307). The original must
// exist and be in the same chat; anything else is a 400, so a client bug never
// links messages across conversations.
func (ms *MessagesService) applyReplyTo(ctx context.Context, msg *entities.Message, replyToId *uuid.UUID) error {
	if replyToId == nil {
		return nil
	}
	invalid := apperrors.NewValidationError(apperrors.ErrInvalidReplyTarget, "reply_to_message_invalid",
		map[string]interface{}{"field": "reply_to_message_id"})

	original, err := ms.messageRepo.GetById(ctx, *replyToId)
	if err != nil {
		var appErr *apperrors.AppError
		if stderrors.As(err, &appErr) && appErr.Type == apperrors.NotFoundError {
			return invalid
		}
		return err
	}
	if !msg.SetReplyTo(original) {
		return invalid
	}
	return nil
}

// GetReplyPreview returns the quoted preview of a message (#307), used when a
// reply arrives over SSE.
func (ms *MessagesService) GetReplyPreview(ctx context.Context, messageId uuid.UUID) (*dtos.MessageReplyDto, error) {
	original, err := ms.messageRepo.GetById(ctx, messageId)
	if err != nil {
		return nil, err
	}
	return dtos.ToMessageReplyDto(original), nil
}

// DeleteMessage deletes a message the current user sent (#314). The text and
// attachments are removed; the message stays in the conversation with
// deleted_at set, so apps show a "message deleted" placeholder. Both
// participants' devices are told. Deleting an already deleted message is a
// no-op, so retries are safe.
func (ms *MessagesService) DeleteMessage(ctx context.Context, messageId uuid.UUID) error {
	me, err := ms.currentUserService.Get(ctx)
	if err != nil {
		return err
	}

	message, err := ms.messageRepo.GetById(ctx, messageId)
	if err != nil {
		return err
	}
	if !message.CanBeDeletedBy(me.Id) {
		return apperrors.NewForbiddenError(apperrors.ErrMessageDeleteForbidden, "message_delete_forbidden")
	}
	if message.IsDeleted() {
		return nil
	}

	deletedAt := time.Now().UTC()
	urls, err := ms.messageRepo.DeleteMessage(ctx, messageId, deletedAt)
	if err != nil {
		return err
	}

	// Best effort: a leftover file is not worth failing the delete for.
	for _, url := range urls {
		if err := ms.imageUploadSvc.DeleteFileByURL(ctx, url); err != nil {
			ms.logger.WarnContext(ctx, "Failed to delete message attachment from storage",
				zap.String("message_id", messageId.String()),
				zap.Error(err))
		}
	}

	message.Text = ""
	message.DeletedAt = &deletedAt
	message.UpdatedAt = deletedAt
	message.MessageAssets = []entities.MessageAsset{}

	// Both sides: the receiver, and the sender's other devices.
	participants := uuid.UUIDs{message.ReceiverId, message.SenderId}
	if err := ms.notif.SilentSync(ctx, participants, SyncMessages); err != nil {
		ms.logger.WarnContext(ctx, "Failed to sync deleted message", zap.Error(err))
	}
	for _, id := range participants {
		ms.publishDeletedEvent(ctx, id, message)
	}

	ms.logger.InfoContext(ctx, "Message deleted",
		zap.String("message_id", messageId.String()),
		zap.String("chat_id", message.ChatId.String()))
	return nil
}

func (ms *MessagesService) publishDeletedEvent(ctx context.Context, recipientId uuid.UUID, message *entities.Message) {
	payload, err := json.Marshal(dtos.ToMessageDto(message))
	if err != nil {
		ms.logger.WarnContext(ctx, "Failed to encode deleted message event", zap.Error(err))
		return
	}
	channel := fmt.Sprintf("message_deleted_%s", strings.ReplaceAll(recipientId.String(), "-", "_"))
	if err := ms.publisher.Publish(ctx, channel, string(payload)); err != nil {
		ms.logger.WarnContext(ctx, "Failed to publish deleted message SSE notification",
			zap.String("channel", channel),
			zap.Error(err))
	}
}

func (ms *MessagesService) publishSeenEvent(ctx context.Context, recipientId, chatId uuid.UUID) {
	sanitized := strings.ReplaceAll(recipientId.String(), "-", "_")
	channel := fmt.Sprintf("chat_seen_%s", sanitized)
	payload := fmt.Sprintf(`{"chat_id":%q}`, chatId.String())
	if err := ms.publisher.Publish(ctx, channel, payload); err != nil {
		ms.logger.WarnContext(ctx, "Failed to publish chat seen SSE notification",
			zap.String("channel", channel),
			zap.Error(err))
	}
}

func (ms *MessagesService) CreateMessageWithAttachment(ctx context.Context, command *commands.CreateMessageWithAttachmentCommand) (uuid.UUID, error) {
	// Validate file count
	if len(command.Files) > MaxFilesPerMessage {
		ms.logger.WarnContext(ctx, "Too many files",
			zap.Int("provided", len(command.Files)),
			zap.Int("max_allowed", MaxFilesPerMessage),
		)
		return uuid.Nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, fmt.Sprintf(
			"too many files: maximum %d files allowed, got %d",
			MaxFilesPerMessage,
			len(command.Files),
		), map[string]interface{}{
			"max_files": MaxFilesPerMessage,
			"got_files": len(command.Files),
		})
	}

	// Validate total file size
	if len(command.Files) > 0 {
		var totalSize int64
		for _, file := range command.Files {
			totalSize += file.Size
		}

		if totalSize > MaxTotalFileSizeBytes {
			ms.logger.WarnContext(ctx, "Total file size exceeds limit",
				zap.Int64("total_size_bytes", totalSize),
				zap.Int64("max_allowed_bytes", MaxTotalFileSizeBytes),
				zap.Float64("total_size_mb", float64(totalSize)/(1024*1024)),
				zap.Float64("max_allowed_mb", float64(MaxTotalFileSizeBytes)/(1024*1024)),
			)
			return uuid.Nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, fmt.Sprintf(
				"total file size exceeds limit: maximum %.2f MB allowed, got %.2f MB",
				float64(MaxTotalFileSizeBytes)/(1024*1024),
				float64(totalSize)/(1024*1024),
			), map[string]interface{}{
				"max_size_mb": float64(MaxTotalFileSizeBytes) / (1024 * 1024),
				"got_size_mb": float64(totalSize) / (1024 * 1024),
			})
		}

	}

	chat, err := ms.chatRepo.GetChatById(ctx, command.ChatId)
	if err != nil {
		ms.logger.ErrorContext(ctx, "Error fetching chat", zap.Error(err))
		return uuid.Nil, err
	}

	me, err := ms.currentUserService.Get(ctx)
	if err != nil {
		ms.logger.ErrorContext(ctx, "Error fetching current user", zap.Error(err))
		return uuid.Nil, err
	}

	// Check the quoted message before uploading anything
	msg := entities.NewMessage(chat.Id, me.Id, command.ReceiverId, command.Text)
	if err := ms.applyReplyTo(ctx, msg, command.ReplyToMessageId); err != nil {
		return uuid.Nil, err
	}

	// Upload all files in parallel before the transaction
	var fileUrls []string
	if len(command.Files) > 0 {
		fileUrls = make([]string, len(command.Files))

		g, gCtx := errgroup.WithContext(ctx)
		for i, file := range command.Files {
			i, file := i, file
			g.Go(func() error {
				url, err := ms.imageUploadSvc.UploadFile(gCtx, file, "messages")
				if err != nil {
					ms.logger.ErrorContext(gCtx, "Error uploading file",
						zap.Int("file_index", i+1),
						zap.Error(err),
					)
					return err
				}
				fileUrls[i] = url
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return uuid.Nil, err
		}
	}

	if err := ms.saveMessageWithAssets(ctx, msg, fileUrls); err != nil {
		return uuid.Nil, err
	}

	ms.notifyReceiver(ctx, chat, me.Id, command.ReceiverId, command.Text, filesInfo(command.Files))

	ms.logger.InfoContext(ctx, "Message with attachments created",
		zap.String("message_id", msg.Id.String()),
		zap.String("chat_id", command.ChatId.String()),
		zap.Int("attachment_count", len(fileUrls)),
	)
	return msg.Id, nil
}
