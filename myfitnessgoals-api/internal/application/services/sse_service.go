package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/application/keygenerators"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

var _ interfaces.SSEService = (*SSEService)(nil)

type SSEService struct {
	listener       gateway.NotificationListener
	currentUser    interfaces.CurrentUserService
	messageService interfaces.MessagesService
	cache          cache.Client
	logger         logging.UnifiedLogger
}

func NewSSEService(
	listener gateway.NotificationListener,
	currentUser interfaces.CurrentUserService,
	messageService interfaces.MessagesService,
	cacheClient cache.Client,
	logger logging.UnifiedLogger,
) *SSEService {
	return &SSEService{
		listener:       listener,
		currentUser:    currentUser,
		messageService: messageService,
		cache:          cacheClient,
		logger:         logger,
	}
}

func (s *SSEService) StreamMessages(ctx context.Context) (<-chan interfaces.SSEEvent, error) {
	me, err := s.currentUser.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("get current user: %w", err)
	}

	sanitizedUserId := strings.ReplaceAll(me.Id.String(), "-", "_")

	msgChannel := fmt.Sprintf("new_message_%s", sanitizedUserId)
	notifChan, err := s.listener.Listen(ctx, msgChannel)
	if err != nil {
		return nil, fmt.Errorf("listen on channel %s: %w", msgChannel, err)
	}

	seenChannel := fmt.Sprintf("chat_seen_%s", sanitizedUserId)
	seenNotifChan, err := s.listener.Listen(ctx, seenChannel)
	if err != nil {
		return nil, fmt.Errorf("listen on channel %s: %w", seenChannel, err)
	}

	deletedChannel := fmt.Sprintf("message_deleted_%s", sanitizedUserId)
	deletedNotifChan, err := s.listener.Listen(ctx, deletedChannel)
	if err != nil {
		return nil, fmt.Errorf("listen on channel %s: %w", deletedChannel, err)
	}

	// Set SSE session cache key
	key := keygenerators.GenerateForSSESession(me.Id)
	_ = s.cache.Set(ctx, key, "1", 24*time.Hour)

	eventChan := make(chan interfaces.SSEEvent, 1)

	go func() {
		defer close(eventChan)
		defer func() {
			removeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := s.cache.Remove(removeCtx, key); err != nil {
				s.logger.ErrorContext(ctx, "Failed to remove SSE session key", zap.Error(err))
			} else {
				s.logger.InfoContext(ctx, "Removed SSE session key from cache")
			}
		}()

		for {
			select {
			case <-ctx.Done():
				return

			case notification, ok := <-notifChan:
				if !ok {
					return
				}
				event, err := s.processNotification(ctx, notification)
				if err != nil {
					s.logger.WarnContext(ctx, "Error processing notification", zap.Error(err))
					continue
				}
				select {
				case eventChan <- *event:
				case <-ctx.Done():
					return
				}

			case notification, ok := <-deletedNotifChan:
				if !ok {
					return
				}
				event, err := processDeletedNotification(notification)
				if err != nil {
					s.logger.WarnContext(ctx, "Error processing deleted notification", zap.Error(err))
					continue
				}
				select {
				case eventChan <- event:
				case <-ctx.Done():
					return
				}

			case notification, ok := <-seenNotifChan:
				if !ok {
					return
				}
				event, err := s.processSeenNotification(notification)
				if err != nil {
					s.logger.WarnContext(ctx, "Error processing seen notification", zap.Error(err))
					continue
				}
				select {
				case eventChan <- event:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return eventChan, nil
}

func (s *SSEService) processNotification(ctx context.Context, notification gateway.Notification) (*interfaces.SSEEvent, error) {
	var msg entities.Message
	if err := json.Unmarshal([]byte(notification.Payload), &msg); err != nil {
		return nil, fmt.Errorf("unmarshal notification payload: %w", err)
	}

	dto := dtos.ToMessageDto(&msg)

	// Use a timeout context for GetMessageAssets to prevent blocking indefinitely
	fetchCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	assets, err := s.messageService.GetMessageAssets(fetchCtx, &commands.GetMessageAssets{MessageId: dto.Id})
	cancel()
	if err != nil {
		s.logger.WarnContext(ctx, "Error fetching message assets", zap.Error(err))
		assets = []dtos.MessageAssetDto{}
	}
	dto.MessageAssets = assets

	// A reply carries a preview of the message it quotes (#307)
	if dto.ReplyToMessageId != nil {
		replyCtx, cancelReply := context.WithTimeout(ctx, 3*time.Second)
		preview, err := s.messageService.GetReplyPreview(replyCtx, *dto.ReplyToMessageId)
		cancelReply()
		if err != nil {
			s.logger.WarnContext(ctx, "Error fetching reply preview", zap.Error(err))
		} else {
			dto.ReplyTo = preview
		}
	}

	return &interfaces.SSEEvent{Type: interfaces.SSEEventMessage, Message: dto}, nil
}

// processDeletedNotification turns a deletion into an SSE event. The payload
// is already a MessageDto with deleted_at set.
func processDeletedNotification(notification gateway.Notification) (interfaces.SSEEvent, error) {
	var dto dtos.MessageDto
	if err := json.Unmarshal([]byte(notification.Payload), &dto); err != nil {
		return interfaces.SSEEvent{}, fmt.Errorf("unmarshal deleted notification payload: %w", err)
	}
	if dto.Id == uuid.Nil || dto.DeletedAt == nil {
		return interfaces.SSEEvent{}, fmt.Errorf("deleted notification without id or deleted_at")
	}
	return interfaces.SSEEvent{Type: interfaces.SSEEventDeleted, Message: &dto}, nil
}

func (s *SSEService) processSeenNotification(notification gateway.Notification) (interfaces.SSEEvent, error) {
	var payload struct {
		ChatID string `json:"chat_id"`
	}
	if err := json.Unmarshal([]byte(notification.Payload), &payload); err != nil {
		return interfaces.SSEEvent{}, fmt.Errorf("unmarshal seen notification payload: %w", err)
	}
	chatID, err := uuid.Parse(payload.ChatID)
	if err != nil {
		return interfaces.SSEEvent{}, fmt.Errorf("parse chat_id in seen notification: %w", err)
	}
	return interfaces.SSEEvent{
		Type: interfaces.SSEEventSeen,
		Seen: &dtos.SeenEventDto{ChatID: chatID},
	}, nil
}
