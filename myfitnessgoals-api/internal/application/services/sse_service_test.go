package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/infrastructure/cache"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// --- Test Logger ---

type sseTestLogger struct{}

func (l *sseTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *sseTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *sseTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *sseTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *sseTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *sseTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *sseTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *sseTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *sseTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Test Stubs ---

type sseListenerStub struct {
	notifChan        <-chan gateway.Notification
	seenNotifChan    <-chan gateway.Notification
	deletedNotifChan <-chan gateway.Notification // nil blocks forever, like a quiet channel
	listenErr        error
}

func (s *sseListenerStub) Listen(_ context.Context, channel string) (<-chan gateway.Notification, error) {
	if s.listenErr != nil {
		return nil, s.listenErr
	}
	if strings.HasPrefix(channel, "chat_seen_") {
		return s.seenNotifChan, nil
	}
	if strings.HasPrefix(channel, "message_deleted_") {
		return s.deletedNotifChan, nil
	}
	return s.notifChan, nil
}

type sseCurrentUserStub struct {
	user   *shared.CurrentUser
	getErr error
}

func (s *sseCurrentUserStub) Get(_ context.Context) (*shared.CurrentUser, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.user, nil
}

func (s *sseCurrentUserStub) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return nil, nil
}

func (s *sseCurrentUserStub) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, nil
}

type sseMessageServiceStub struct {
	assets     []dtos.MessageAssetDto
	assetsErr  error
	replyTo    *dtos.MessageReplyDto
	replyToErr error
}

func (s *sseMessageServiceStub) GetReplyPreview(_ context.Context, _ uuid.UUID) (*dtos.MessageReplyDto, error) {
	return s.replyTo, s.replyToErr
}

func (s *sseMessageServiceStub) CreateAttachmentUploads(_ context.Context, _ *commands.CreateAttachmentUploadsCommand) (*dtos.AttachmentUploadsDto, error) {
	return nil, nil
}

func (s *sseMessageServiceStub) CreateMessage(_ context.Context, _ *commands.CreateMessageCommand) (uuid.UUID, error) {
	return uuid.Nil, nil
}

func (s *sseMessageServiceStub) CreateMessageWithAttachment(_ context.Context, _ *commands.CreateMessageWithAttachmentCommand) (uuid.UUID, error) {
	return uuid.Nil, nil
}

func (s *sseMessageServiceStub) GetOlderMessages(_ context.Context, _ *commands.GetOlderMessagesCommand) ([]dtos.MessageDto, error) {
	return nil, nil
}

func (s *sseMessageServiceStub) UploadMessageAsset(_ context.Context, _ *commands.UploadAssetCommand) (*dtos.MessageAssetDto, error) {
	return nil, nil
}

func (s *sseMessageServiceStub) GetMessageAssets(_ context.Context, _ *commands.GetMessageAssets) ([]dtos.MessageAssetDto, error) {
	if s.assetsErr != nil {
		return nil, s.assetsErr
	}
	return s.assets, nil
}

func (s *sseMessageServiceStub) MarkMessageAsSeen(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (s *sseMessageServiceStub) MarkChatMessagesAsSeen(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (s *sseMessageServiceStub) DeleteMessage(_ context.Context, _ uuid.UUID) error {
	return nil
}

type sseCacheStub struct {
	mu        sync.Mutex
	setErr    error
	getErr    error
	removeErr error
	setKey    string
	removeKey string
	removed   bool
}

func (c *sseCacheStub) Set(_ context.Context, key string, _ any, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.setKey = key
	return c.setErr
}

func (c *sseCacheStub) Get(_ context.Context, _ string) (string, error) {
	return "", c.getErr
}

func (c *sseCacheStub) Remove(_ context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.removeKey = key
	c.removed = true
	return c.removeErr
}

func (c *sseCacheStub) getRemoveState() (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.removeKey, c.removed
}

// --- Helpers ---

func newTestSSEService(
	listener gateway.NotificationListener,
	currentUser interfaces.CurrentUserService,
	messageService interfaces.MessagesService,
	cacheClient cache.Client,
) *SSEService {
	return NewSSEService(listener, currentUser, messageService, cacheClient, &sseTestLogger{})
}

func buildNotificationPayload(msg *entities.Message) string {
	data, _ := json.Marshal(msg)
	return string(data)
}

func readEventChanWithTimeout(t *testing.T, ch <-chan interfaces.SSEEvent) (interfaces.SSEEvent, bool) {
	t.Helper()
	select {
	case event := <-ch:
		return event, true
	case <-time.After(2 * time.Second):
		return interfaces.SSEEvent{}, false
	}
}

// --- Tests ---

func TestSSEService_StreamMessages_Success(t *testing.T) {
	t.Run("sends notification and receives SSE event", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		userId := uuid.New()
		msg := &entities.Message{
			Id:         uuid.New(),
			ChatId:     uuid.New(),
			SenderId:   uuid.New(),
			ReceiverId: userId,
			Text:       "Hello!",
			Seen:       false,
			CreatedAt:  time.Now().UTC().Truncate(time.Second),
			UpdatedAt:  time.Now().UTC().Truncate(time.Second),
		}

		notifChan := make(chan gateway.Notification, 1)
		defer close(notifChan)

		cacheStub := &sseCacheStub{}
		messageService := &sseMessageServiceStub{
			assets: []dtos.MessageAssetDto{
				{Id: uuid.New(), MessageId: msg.Id, Url: "https://example.com/img.png", CreatedAt: time.Now().UTC()},
			},
		}

		svc := newTestSSEService(
			&sseListenerStub{notifChan: notifChan},
			&sseCurrentUserStub{user: &shared.CurrentUser{Id: userId}},
			messageService,
			cacheStub,
		)

		eventChan, err := svc.StreamMessages(ctx)
		require.NoError(t, err)
		require.NotNil(t, eventChan)

		// Verify cache set was called
		assert.Contains(t, cacheStub.setKey, userId.String())

		// Send notification
		notifChan <- gateway.Notification{
			Channel: "new_message_" + userId.String(),
			Payload: buildNotificationPayload(msg),
		}

		// Read event from channel
		event, ok := readEventChanWithTimeout(t, eventChan)
		require.True(t, ok, "expected to receive an SSE event")
		require.NotNil(t, event.Message)
		assert.Equal(t, msg.Id, event.Message.Id)
		assert.Equal(t, msg.Text, event.Message.Text)
		assert.Equal(t, msg.ChatId, event.Message.ChatId)
		assert.Equal(t, msg.SenderId, event.Message.SenderId)
		assert.Len(t, event.Message.MessageAssets, 1)
	})
}

func TestSSEService_StreamMessages_CurrentUserError(t *testing.T) {
	t.Run("returns error when current user service fails", func(t *testing.T) {
		ctx := context.Background()
		expectedErr := errors.New("authentication failed")

		svc := newTestSSEService(
			&sseListenerStub{},
			&sseCurrentUserStub{getErr: expectedErr},
			&sseMessageServiceStub{},
			&sseCacheStub{},
		)

		eventChan, err := svc.StreamMessages(ctx)

		require.Error(t, err)
		assert.Nil(t, eventChan)
		assert.Contains(t, err.Error(), "get current user")
		assert.Contains(t, err.Error(), "authentication failed")
	})
}

func TestSSEService_StreamMessages_ListenerError(t *testing.T) {
	t.Run("returns error when notification listener fails", func(t *testing.T) {
		ctx := context.Background()
		userId := uuid.New()
		expectedErr := errors.New("redis connection failed")

		cacheStub := &sseCacheStub{}

		svc := newTestSSEService(
			&sseListenerStub{listenErr: expectedErr},
			&sseCurrentUserStub{user: &shared.CurrentUser{Id: userId}},
			&sseMessageServiceStub{},
			cacheStub,
		)

		eventChan, err := svc.StreamMessages(ctx)

		require.Error(t, err)
		assert.Nil(t, eventChan)
		assert.Contains(t, err.Error(), "listen on channel")
		assert.Contains(t, err.Error(), "redis connection failed")
	})
}

func TestSSEService_StreamMessages_RemovesSessionKeyOnCleanup(t *testing.T) {
	t.Run("removes SSE session key from cache when stream ends", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())

		userId := uuid.New()

		notifChan := make(chan gateway.Notification, 1)
		cacheStub := &sseCacheStub{}

		svc := newTestSSEService(
			&sseListenerStub{notifChan: notifChan},
			&sseCurrentUserStub{user: &shared.CurrentUser{Id: userId}},
			&sseMessageServiceStub{},
			cacheStub,
		)

		eventChan, err := svc.StreamMessages(ctx)
		require.NoError(t, err)
		require.NotNil(t, eventChan)

		// Verify session key was set
		assert.Contains(t, cacheStub.setKey, userId.String())

		// Close notification channel to trigger goroutine cleanup
		close(notifChan)

		// Wait for goroutine to finish by draining the event channel until it closes
		for range eventChan {
		}

		// Verify cache Remove was called
		removeKey, removed := cacheStub.getRemoveState()
		assert.True(t, removed, "expected cache Remove to be called on cleanup")
		assert.Contains(t, removeKey, userId.String())

		cancel()
	})
}

func TestSSEService_StreamMessages_ContextCancellation(t *testing.T) {
	t.Run("stops processing and cleans up when context is cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())

		userId := uuid.New()
		msg := &entities.Message{
			Id:         uuid.New(),
			ChatId:     uuid.New(),
			SenderId:   uuid.New(),
			ReceiverId: userId,
			Text:       "Hello!",
			Seen:       false,
			CreatedAt:  time.Now().UTC().Truncate(time.Second),
			UpdatedAt:  time.Now().UTC().Truncate(time.Second),
		}

		notifChan := make(chan gateway.Notification, 1)
		cacheStub := &sseCacheStub{}

		svc := newTestSSEService(
			&sseListenerStub{notifChan: notifChan},
			&sseCurrentUserStub{user: &shared.CurrentUser{Id: userId}},
			&sseMessageServiceStub{},
			cacheStub,
		)

		eventChan, err := svc.StreamMessages(ctx)
		require.NoError(t, err)
		require.NotNil(t, eventChan)

		// Send one notification
		notifChan <- gateway.Notification{
			Channel: "new_message_" + userId.String(),
			Payload: buildNotificationPayload(msg),
		}

		// Read the event
		event, ok := readEventChanWithTimeout(t, eventChan)
		require.True(t, ok, "expected to receive an SSE event before cancellation")
		assert.Equal(t, msg.Id, event.Message.Id)

		// Cancel context to stop the stream
		cancel()

		// Close notifChan so the range loop exits and the deferred cleanup runs
		close(notifChan)

		// Wait for goroutine to finish by draining the event channel until it closes
		for range eventChan {
		}

		// Verify cleanup happened
		removeKey, removed := cacheStub.getRemoveState()
		assert.True(t, removed, "expected cache Remove to be called after context cancellation")
		assert.Contains(t, removeKey, userId.String())
	})
}

func TestSSEService_ProcessNotification_SuccessWithAssets(t *testing.T) {
	t.Run("returns SSE event with message assets", func(t *testing.T) {
		ctx := context.Background()
		msg := &entities.Message{
			Id:         uuid.New(),
			ChatId:     uuid.New(),
			SenderId:   uuid.New(),
			ReceiverId: uuid.New(),
			Text:       "Check this image",
			Seen:       false,
			CreatedAt:  time.Now().UTC().Truncate(time.Second),
			UpdatedAt:  time.Now().UTC().Truncate(time.Second),
		}

		expectedAssets := []dtos.MessageAssetDto{
			{Id: uuid.New(), MessageId: msg.Id, Url: "https://example.com/photo.jpg", CreatedAt: time.Now().UTC()},
			{Id: uuid.New(), MessageId: msg.Id, Url: "https://example.com/doc.pdf", CreatedAt: time.Now().UTC()},
		}

		messageService := &sseMessageServiceStub{assets: expectedAssets}

		svc := newTestSSEService(
			&sseListenerStub{},
			&sseCurrentUserStub{},
			messageService,
			&sseCacheStub{},
		)

		notification := gateway.Notification{
			Channel: "new_message_test",
			Payload: buildNotificationPayload(msg),
		}

		result, err := svc.processNotification(ctx, notification)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotNil(t, result.Message)
		assert.Equal(t, msg.Id, result.Message.Id)
		assert.Equal(t, msg.Text, result.Message.Text)
		assert.Equal(t, msg.ChatId, result.Message.ChatId)
		assert.Equal(t, msg.SenderId, result.Message.SenderId)
		assert.Equal(t, msg.Seen, result.Message.Seen)
		assert.Len(t, result.Message.MessageAssets, 2)
		assert.Equal(t, expectedAssets[0].Url, result.Message.MessageAssets[0].Url)
		assert.Equal(t, expectedAssets[1].Url, result.Message.MessageAssets[1].Url)
	})
}

func TestSSEService_ProcessNotification_EmptyAssetsOnError(t *testing.T) {
	t.Run("returns SSE event with empty assets when GetMessageAssets fails", func(t *testing.T) {
		ctx := context.Background()
		msg := &entities.Message{
			Id:         uuid.New(),
			ChatId:     uuid.New(),
			SenderId:   uuid.New(),
			ReceiverId: uuid.New(),
			Text:       "Text only message",
			Seen:       true,
			CreatedAt:  time.Now().UTC().Truncate(time.Second),
			UpdatedAt:  time.Now().UTC().Truncate(time.Second),
		}

		messageService := &sseMessageServiceStub{
			assetsErr: errors.New("database connection lost"),
		}

		svc := newTestSSEService(
			&sseListenerStub{},
			&sseCurrentUserStub{},
			messageService,
			&sseCacheStub{},
		)

		notification := gateway.Notification{
			Channel: "new_message_test",
			Payload: buildNotificationPayload(msg),
		}

		result, err := svc.processNotification(ctx, notification)

		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotNil(t, result.Message)
		assert.Equal(t, msg.Id, result.Message.Id)
		assert.Equal(t, msg.Text, result.Message.Text)
		assert.Empty(t, result.Message.MessageAssets, "expected empty assets when GetMessageAssets fails")
	})
}

func TestSSEService_ProcessNotification_InvalidPayloadJSON(t *testing.T) {
	t.Run("returns error when notification payload is invalid JSON", func(t *testing.T) {
		ctx := context.Background()

		svc := newTestSSEService(
			&sseListenerStub{},
			&sseCurrentUserStub{},
			&sseMessageServiceStub{},
			&sseCacheStub{},
		)

		notification := gateway.Notification{
			Channel: "new_message_test",
			Payload: "this is not valid json",
		}

		result, err := svc.processNotification(ctx, notification)

		require.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "unmarshal notification payload")
	})

	t.Run("returns error when notification payload is empty", func(t *testing.T) {
		ctx := context.Background()

		svc := newTestSSEService(
			&sseListenerStub{},
			&sseCurrentUserStub{},
			&sseMessageServiceStub{},
			&sseCacheStub{},
		)

		notification := gateway.Notification{
			Channel: "new_message_test",
			Payload: "",
		}

		result, err := svc.processNotification(ctx, notification)

		require.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "unmarshal notification payload")
	})
}

func TestSSEService_StreamMessages_ProcessingErrorSkipsNotification(t *testing.T) {
	t.Run("skips invalid notifications and continues processing valid ones", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		userId := uuid.New()
		validMsg := &entities.Message{
			Id:         uuid.New(),
			ChatId:     uuid.New(),
			SenderId:   uuid.New(),
			ReceiverId: userId,
			Text:       "Valid message",
			Seen:       false,
			CreatedAt:  time.Now().UTC().Truncate(time.Second),
			UpdatedAt:  time.Now().UTC().Truncate(time.Second),
		}

		notifChan := make(chan gateway.Notification, 2)

		svc := newTestSSEService(
			&sseListenerStub{notifChan: notifChan},
			&sseCurrentUserStub{user: &shared.CurrentUser{Id: userId}},
			&sseMessageServiceStub{},
			&sseCacheStub{},
		)

		eventChan, err := svc.StreamMessages(ctx)
		require.NoError(t, err)
		require.NotNil(t, eventChan)

		// Send an invalid notification first
		notifChan <- gateway.Notification{
			Channel: "new_message_" + userId.String(),
			Payload: "invalid json payload",
		}

		// Send a valid notification
		notifChan <- gateway.Notification{
			Channel: "new_message_" + userId.String(),
			Payload: buildNotificationPayload(validMsg),
		}

		// Should receive the valid event (invalid one is skipped)
		event, ok := readEventChanWithTimeout(t, eventChan)
		require.True(t, ok, "expected to receive the valid SSE event")
		require.NotNil(t, event.Message)
		assert.Equal(t, validMsg.Id, event.Message.Id)
		assert.Equal(t, validMsg.Text, event.Message.Text)

		// Close channel to clean up
		close(notifChan)
	})
}

func TestSSEService_ProcessSeenNotification_Success(t *testing.T) {
	t.Run("returns seen SSE event with chat_id", func(t *testing.T) {
		chatId := uuid.New()
		svc := newTestSSEService(&sseListenerStub{}, &sseCurrentUserStub{}, &sseMessageServiceStub{}, &sseCacheStub{})

		notification := gateway.Notification{
			Channel: "chat_seen_test",
			Payload: `{"chat_id":"` + chatId.String() + `"}`,
		}

		event, err := svc.processSeenNotification(notification)

		require.NoError(t, err)
		assert.Equal(t, "seen", event.Type)
		require.NotNil(t, event.Seen)
		assert.Equal(t, chatId, event.Seen.ChatID)
		assert.Nil(t, event.Message)
	})
}

func TestSSEService_ProcessSeenNotification_InvalidPayload(t *testing.T) {
	t.Run("returns error on invalid JSON", func(t *testing.T) {
		svc := newTestSSEService(&sseListenerStub{}, &sseCurrentUserStub{}, &sseMessageServiceStub{}, &sseCacheStub{})

		notification := gateway.Notification{
			Channel: "chat_seen_test",
			Payload: "not json",
		}

		_, err := svc.processSeenNotification(notification)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "unmarshal seen notification payload")
	})

	t.Run("returns error on invalid chat_id UUID", func(t *testing.T) {
		svc := newTestSSEService(&sseListenerStub{}, &sseCurrentUserStub{}, &sseMessageServiceStub{}, &sseCacheStub{})

		notification := gateway.Notification{
			Channel: "chat_seen_test",
			Payload: `{"chat_id":"not-a-uuid"}`,
		}

		_, err := svc.processSeenNotification(notification)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "parse chat_id")
	})
}

func TestSSEService_StreamMessages_SeenNotification(t *testing.T) {
	t.Run("delivers seen SSE event from chat_seen channel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		userId := uuid.New()
		chatId := uuid.New()

		msgChan := make(chan gateway.Notification, 1)
		seenChan := make(chan gateway.Notification, 1)
		defer close(msgChan)
		defer close(seenChan)

		svc := newTestSSEService(
			&sseListenerStub{notifChan: msgChan, seenNotifChan: seenChan},
			&sseCurrentUserStub{user: &shared.CurrentUser{Id: userId}},
			&sseMessageServiceStub{},
			&sseCacheStub{},
		)

		eventChan, err := svc.StreamMessages(ctx)
		require.NoError(t, err)

		seenChan <- gateway.Notification{
			Channel: "chat_seen_" + strings.ReplaceAll(userId.String(), "-", "_"),
			Payload: `{"chat_id":"` + chatId.String() + `"}`,
		}

		event, ok := readEventChanWithTimeout(t, eventChan)
		require.True(t, ok, "expected to receive a seen SSE event")
		assert.Equal(t, "seen", event.Type)
		require.NotNil(t, event.Seen)
		assert.Equal(t, chatId, event.Seen.ChatID)
		assert.Nil(t, event.Message)
	})
}

// --- deleted messages (#314) ---

func TestProcessDeletedNotification(t *testing.T) {
	id := uuid.New()
	deletedAt := time.Now().UTC().Truncate(time.Second)
	payload, err := json.Marshal(dtos.MessageDto{Id: id, ChatId: uuid.New(), DeletedAt: &deletedAt})
	require.NoError(t, err)

	event, err := processDeletedNotification(gateway.Notification{Payload: string(payload)})

	require.NoError(t, err)
	assert.Equal(t, interfaces.SSEEventDeleted, event.Type)
	require.NotNil(t, event.Message)
	assert.Equal(t, id, event.Message.Id)

	for _, bad := range []string{"not json", `{"id":"` + id.String() + `"}`, `{"deleted_at":"2026-01-01T00:00:00Z"}`} {
		_, err := processDeletedNotification(gateway.Notification{Payload: bad})
		assert.Error(t, err, bad)
	}
}

func TestSSEService_StreamMessages_DeletedNotification(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	deleted := make(chan gateway.Notification, 1)
	deletedAt := time.Now().UTC()
	id := uuid.New()
	payload, _ := json.Marshal(dtos.MessageDto{Id: id, DeletedAt: &deletedAt})
	deleted <- gateway.Notification{Payload: string(payload)}

	svc := NewSSEService(
		&sseListenerStub{notifChan: make(chan gateway.Notification), seenNotifChan: make(chan gateway.Notification), deletedNotifChan: deleted},
		&sseCurrentUserStub{user: &shared.CurrentUser{Id: uuid.New()}},
		&sseMessageServiceStub{},
		&sseCacheStub{},
		&sseTestLogger{},
	)

	events, err := svc.StreamMessages(ctx)
	require.NoError(t, err)

	select {
	case event := <-events:
		assert.Equal(t, interfaces.SSEEventDeleted, event.Type)
		require.NotNil(t, event.Message)
		assert.Equal(t, id, event.Message.Id)
	case <-time.After(2 * time.Second):
		t.Fatal("no deleted event")
	}
}

// --- quoted replies (#307) ---

func TestSSEService_ProcessNotification_AddsReplyPreview(t *testing.T) {
	originalId := uuid.New()
	msg := &entities.Message{Id: uuid.New(), ChatId: uuid.New(), SenderId: uuid.New(), Text: "yes, 3 sets", ReplyToMessageId: &originalId}
	preview := &dtos.MessageReplyDto{Id: originalId, Text: "how many sets?"}

	svc := newTestSSEService(&sseListenerStub{}, &sseCurrentUserStub{}, &sseMessageServiceStub{replyTo: preview}, &sseCacheStub{})
	result, err := svc.processNotification(context.Background(), gateway.Notification{Payload: buildNotificationPayload(msg)})

	require.NoError(t, err)
	require.NotNil(t, result.Message.ReplyToMessageId)
	assert.Equal(t, originalId, *result.Message.ReplyToMessageId)
	require.NotNil(t, result.Message.ReplyTo)
	assert.Equal(t, "how many sets?", result.Message.ReplyTo.Text)
}

func TestSSEService_ProcessNotification_ReplyPreviewErrorKeepsMessage(t *testing.T) {
	originalId := uuid.New()
	msg := &entities.Message{Id: uuid.New(), ChatId: uuid.New(), Text: "ok", ReplyToMessageId: &originalId}

	svc := newTestSSEService(&sseListenerStub{}, &sseCurrentUserStub{}, &sseMessageServiceStub{replyToErr: errors.New("db down")}, &sseCacheStub{})
	result, err := svc.processNotification(context.Background(), gateway.Notification{Payload: buildNotificationPayload(msg)})

	require.NoError(t, err)
	assert.Nil(t, result.Message.ReplyTo, "the message still arrives, just without the preview")
	require.NotNil(t, result.Message.ReplyToMessageId)
}
