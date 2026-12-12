package services

import (
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"myfitnessgoals-api/internal/application/interfaces"
	"net/textproto"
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
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// --- Test Stubs ---

type mockMessageChatRepo struct {
	chat     *entities.Chat
	getErr   error
	create   func(context.Context, *entities.Chat) error
	lastChat *entities.Chat
}

func (m *mockMessageChatRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Chat, error) {
	return nil, nil
}

func (m *mockMessageChatRepo) GetChatById(_ context.Context, _ uuid.UUID) (*entities.Chat, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.chat, nil
}

func (m *mockMessageChatRepo) GetByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (*entities.Chat, error) {
	return nil, nil
}

func (m *mockMessageChatRepo) Create(_ context.Context, chat *entities.Chat) error {
	m.lastChat = chat
	if m.create != nil {
		return m.create(context.Background(), chat)
	}
	return nil
}

func (m *mockMessageChatRepo) GetAll(_ context.Context, _ uuid.UUID, _ *bool) ([]entities.Chat, error) {
	return nil, nil
}

type mockMessageRepo struct {
	message               *entities.Message
	messages              []entities.Message
	getMessageErr         error
	saveMessageErr        error
	getOlderMessagesErr   error
	assets                []entities.MessageAsset
	getAssetsErr          error
	markSeenErr           error
	markChatSeenErr       error
	transactionErr        error
	lastSavedMessage      *entities.Message
	lastCreatedAssets     []entities.MessageAsset
	lastMarkedSeenMsgId   uuid.UUID
	lastMarkedSeenChatId  uuid.UUID
	lastMarkedSeenUserId  uuid.UUID
	transactionCalled     bool
	transactionFnExecuted bool
	deleteErr             error
	deleteURLs            []string
	deleteCalls           int
	lastDeletedAt         time.Time
}

func (m *mockMessageRepo) DeleteMessage(_ context.Context, _ uuid.UUID, deletedAt time.Time) ([]string, error) {
	m.deleteCalls++
	m.lastDeletedAt = deletedAt
	if m.deleteErr != nil {
		return nil, m.deleteErr
	}
	return m.deleteURLs, nil
}

func (m *mockMessageRepo) SaveMessage(_ context.Context, message *entities.Message) error {
	m.lastSavedMessage = message
	return m.saveMessageErr
}

func (m *mockMessageRepo) GetById(_ context.Context, _ uuid.UUID) (*entities.Message, error) {
	if m.getMessageErr != nil {
		return nil, m.getMessageErr
	}
	return m.message, nil
}

func (m *mockMessageRepo) Sync(_ context.Context, _ uuid.UUID, _ time.Time, _ int, _ *bool) ([]entities.Message, error) {
	return nil, nil
}

func (m *mockMessageRepo) GetOlderMessages(_ context.Context, _ uuid.UUID, _ time.Time) ([]entities.Message, error) {
	if m.getOlderMessagesErr != nil {
		return nil, m.getOlderMessagesErr
	}
	return m.messages, nil
}

func (m *mockMessageRepo) CreateMessageAsset(_ context.Context, asset *entities.MessageAsset) error {
	m.lastCreatedAssets = append(m.lastCreatedAssets, *asset)
	return nil
}

func (m *mockMessageRepo) GetMessageAssets(_ context.Context, _ uuid.UUID) ([]entities.MessageAsset, error) {
	if m.getAssetsErr != nil {
		return nil, m.getAssetsErr
	}
	return m.assets, nil
}

func (m *mockMessageRepo) Transaction(_ context.Context, fn func(context.Context, repositories.MessageRepository) error) error {
	m.transactionCalled = true
	if m.transactionErr != nil {
		return m.transactionErr
	}
	m.transactionFnExecuted = true
	return fn(context.Background(), m)
}

func (m *mockMessageRepo) MarkMessageAsSeen(_ context.Context, messageId uuid.UUID) error {
	m.lastMarkedSeenMsgId = messageId
	return m.markSeenErr
}

func (m *mockMessageRepo) MarkChatMessagesAsSeen(_ context.Context, chatId, userId uuid.UUID) error {
	m.lastMarkedSeenChatId = chatId
	m.lastMarkedSeenUserId = userId
	return m.markChatSeenErr
}

type mockMessagesCurrentUser struct {
	user   *shared.CurrentUser
	getErr error
}

func (m *mockMessagesCurrentUser) Get(_ context.Context) (*shared.CurrentUser, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.user, nil
}

func (m *mockMessagesCurrentUser) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return nil, nil
}

func (m *mockMessagesCurrentUser) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, nil
}

type mockMessagesClientRepo struct {
	client *entities.Client
	getErr error
}

func (m *mockMessagesClientRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Client, error) {
	return nil, nil
}

func (m *mockMessagesClientRepo) Create(_ context.Context, _ *entities.Client) error {
	return nil
}

func (m *mockMessagesClientRepo) GetClientById(_ context.Context, _ uuid.UUID) (*entities.Client, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.client, nil
}

func (m *mockMessagesClientRepo) Update(_ context.Context, _ *entities.Client) error {
	return nil
}

func (m *mockMessagesClientRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockMessagesClientRepo) GetClientByEmail(_ context.Context, _ string) (*entities.Client, error) {
	return nil, nil
}

func (m *mockMessagesClientRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}

func (m *mockMessagesClientRepo) GetPaginatedAdmin(_ context.Context, _, _ int, _ string, _ *uuid.UUID, _ bool, _ string) ([]repositories.AdminClientRow, int64, error) {
	return nil, 0, nil
}

func (m *mockMessagesClientRepo) GetClientStats(_ context.Context, _ int) (repositories.AdminClientStats, error) {
	return repositories.AdminClientStats{}, nil
}

type mockMessagesTrainerRepo struct {
	trainer *entities.Trainer
	getErr  error
}

func (m *mockMessagesTrainerRepo) Sync(_ context.Context, _ time.Time, _ int, _ *bool) ([]entities.Trainer, error) {
	return nil, nil
}

func (m *mockMessagesTrainerRepo) Create(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (m *mockMessagesTrainerRepo) Exists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}

func (m *mockMessagesTrainerRepo) GetByTrainerId(_ context.Context, _ uuid.UUID) (*entities.Trainer, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.trainer, nil
}

func (m *mockMessagesTrainerRepo) GetPaginated(_ context.Context, _, _ int, _, _, _ string, _ bool, _ string) ([]entities.Trainer, int64, error) {
	return nil, 0, nil
}

func (m *mockMessagesTrainerRepo) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func (m *mockMessagesTrainerRepo) Update(_ context.Context, _ *entities.Trainer) error {
	return nil
}

func (m *mockMessagesTrainerRepo) CountTotal(_ context.Context) (int64, error) {
	return 0, nil
}

func (m *mockMessagesTrainerRepo) CountCreatedSince(_ context.Context, _ time.Time) (int64, error) {
	return 0, nil
}
func (m *mockMessagesTrainerRepo) ListEligibleForActivationCampaign(_ context.Context, _, _ time.Time) ([]uuid.UUID, error) {
	return nil, nil
}
func (m *mockMessagesTrainerRepo) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return nil, nil
}
func (m *mockMessagesTrainerRepo) MarkActivationCampaignNotified(_ context.Context, _ []uuid.UUID, _ time.Time) error {
	return nil
}

type messagesMockCache struct {
	data     map[string]string
	getErr   error
	setErr   error
	setCalls []messagesCacheCall
}

type messagesCacheCall struct {
	key   string
	value string
	ttl   time.Duration
}

func (m *messagesMockCache) Get(_ context.Context, key string) (string, error) {
	if m.getErr != nil {
		return "", m.getErr
	}
	if m.data == nil {
		return "", errors.New("key not found")
	}
	val, ok := m.data[key]
	if !ok {
		return "", errors.New("key not found")
	}
	return val, nil
}

func (m *messagesMockCache) Set(_ context.Context, key string, value interface{}, ttl time.Duration) error {
	if m.setErr != nil {
		return m.setErr
	}
	if m.data == nil {
		m.data = make(map[string]string)
	}
	strVal, ok := value.(string)
	if !ok {
		// Handle non-string values (e.g., for tests that use other types)
		return nil
	}
	m.setCalls = append(m.setCalls, messagesCacheCall{key: key, value: strVal, ttl: ttl})
	m.data[key] = strVal
	return nil
}

func (m *messagesMockCache) Remove(_ context.Context, _ string) error {
	return nil
}

type messagesMockNotificationService struct {
	pushSyncWithIdCalled          bool
	pushSyncWithIdFormattedCalled bool
	silentSyncCalled              bool
	lastReceiverIds               uuid.UUIDs
	lastTitle                     string
	lastBodyKey                   string
	lastChatId                    uuid.UUID
	lastSyncTarget                string
	lastSenderName                string
	lastBody                      string
	silentSyncAccountIds          uuid.UUIDs
}

func (m *messagesMockNotificationService) SilentSync(_ context.Context, accountIds uuid.UUIDs, syncTargets ...string) error {
	m.silentSyncCalled = true
	m.silentSyncAccountIds = accountIds
	return nil
}

func (m *messagesMockNotificationService) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (m *messagesMockNotificationService) PushSyncWithId(_ context.Context, receiverIds uuid.UUIDs, title, bodyKey string, chatId uuid.UUID, syncTarget string) error {
	m.pushSyncWithIdCalled = true
	m.lastReceiverIds = receiverIds
	m.lastTitle = title
	m.lastBodyKey = bodyKey
	m.lastChatId = chatId
	m.lastSyncTarget = syncTarget
	return nil
}

func (m *messagesMockNotificationService) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (m *messagesMockNotificationService) PushSyncWithIdFormatted(_ context.Context, receiverIds uuid.UUIDs, senderName, body, bodyKey string, chatId uuid.UUID, syncTarget string) error {
	m.pushSyncWithIdFormattedCalled = true
	m.lastReceiverIds = receiverIds
	m.lastSenderName = senderName
	m.lastBody = body
	m.lastBodyKey = bodyKey
	m.lastChatId = chatId
	m.lastSyncTarget = syncTarget
	return nil
}

func (m *messagesMockNotificationService) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

type mockNotificationPublisher struct {
	publishErr    error
	lastChannel   string
	lastPayload   string
	publishCalled bool
	channels      []string
}

func (m *mockNotificationPublisher) Publish(_ context.Context, channel, payload string) error {
	m.publishCalled = true
	m.lastChannel = channel
	m.lastPayload = payload
	m.channels = append(m.channels, channel)
	return m.publishErr
}

// mockImageUploadService guards its recorded state with mu because
// CreateMessageWithAttachment uploads files from parallel goroutines.
type mockImageUploadService struct {
	mu          sync.Mutex
	url         string
	uploadErr   error
	uploads     int
	deleteErr   error
	deletedURLs []string
}

func (m *mockImageUploadService) UploadFile(_ context.Context, _ *multipart.FileHeader, _ string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.uploads++
	if m.uploadErr != nil {
		return "", m.uploadErr
	}
	return m.url, nil
}

func (m *mockImageUploadService) UploadBytes(_ context.Context, _ []byte, _, _, _ string) (string, error) {
	return "", nil
}

func (m *mockImageUploadService) DeleteFileByURL(_ context.Context, url string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deletedURLs = append(m.deletedURLs, url)
	return m.deleteErr
}

type messagesTestLogger struct{}

func (l *messagesTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *messagesTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *messagesTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *messagesTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *messagesTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *messagesTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *messagesTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *messagesTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *messagesTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Test Helpers ---

func createTestMessage(id, chatId, senderId, receiverId uuid.UUID, text string) *entities.Message {
	return &entities.Message{
		Id:            id,
		ChatId:        chatId,
		SenderId:      senderId,
		ReceiverId:    receiverId,
		Text:          text,
		Seen:          false,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
		MessageAssets: []entities.MessageAsset{},
	}
}

func createTestChat(id, clientId, trainerId uuid.UUID) *entities.Chat {
	return &entities.Chat{
		Id:        id,
		ClientId:  clientId,
		TrainerId: trainerId,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

func createTestClient(id uuid.UUID, firstName, lastName string) *entities.Client {
	return &entities.Client{
		Id:        id,
		FirstName: firstName,
		LastName:  lastName,
	}
}

func createTestTrainer(id uuid.UUID, firstName, lastName string) *entities.Trainer {
	return &entities.Trainer{
		Id:        id,
		FirstName: firstName,
		LastName:  lastName,
	}
}

// --- Tests for CreateMessage ---

func TestMessagesService_CreateMessage_Success(t *testing.T) {
	t.Run("creates message successfully and sends notification when receiver not connected via SSE", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		senderId := uuid.New()
		receiverId := uuid.New()

		chat := createTestChat(chatId, receiverId, senderId) // sender is trainer
		currentUser := &shared.CurrentUser{Id: senderId, Type: entities.TrainerAccount}

		chatRepo := &mockMessageChatRepo{chat: chat}
		messageRepo := &mockMessageRepo{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{trainer: createTestTrainer(senderId, "John", "Doe")}
		cache := &messagesMockCache{data: map[string]string{}} // empty = no SSE connection
		notif := &messagesMockNotificationService{}
		currentUserSvc := &mockMessagesCurrentUser{user: currentUser}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, currentUserSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.CreateMessageCommand{
			ChatId:     chatId,
			ReceiverId: receiverId,
			Text:       "Hello, how are you?",
		}

		result, err := svc.CreateMessage(ctx, cmd)

		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, result)
		assert.NotNil(t, messageRepo.lastSavedMessage)
		assert.Equal(t, chatId, messageRepo.lastSavedMessage.ChatId)
		assert.Equal(t, senderId, messageRepo.lastSavedMessage.SenderId)
		assert.Equal(t, receiverId, messageRepo.lastSavedMessage.ReceiverId)
		assert.Equal(t, "Hello, how are you?", messageRepo.lastSavedMessage.Text)
		assert.True(t, notif.pushSyncWithIdFormattedCalled)
		assert.Equal(t, uuid.UUIDs{receiverId}, notif.lastReceiverIds)
		assert.Equal(t, "John Doe", notif.lastSenderName)
	})

	t.Run("creates message successfully without notification when receiver connected via SSE", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		senderId := uuid.New()
		receiverId := uuid.New()

		chat := createTestChat(chatId, senderId, receiverId) // sender is client
		currentUser := &shared.CurrentUser{Id: senderId, Type: entities.ClientAccount}

		// Simulate SSE connection exists - use the correct key format
		cacheKey := "sse_session_" + receiverId.String()
		cache := &messagesMockCache{data: map[string]string{cacheKey: "connected"}}

		chatRepo := &mockMessageChatRepo{chat: chat}
		messageRepo := &mockMessageRepo{}
		clientRepo := &mockMessagesClientRepo{client: createTestClient(senderId, "Test", "Client")}
		trainerRepo := &mockMessagesTrainerRepo{}
		notif := &messagesMockNotificationService{}
		currentUserSvc := &mockMessagesCurrentUser{user: currentUser}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, currentUserSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.CreateMessageCommand{
			ChatId:     chatId,
			ReceiverId: receiverId,
			Text:       "SSE connected message",
		}

		result, err := svc.CreateMessage(ctx, cmd)

		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, result)
		assert.False(t, notif.pushSyncWithIdCalled)
		assert.False(t, notif.pushSyncWithIdFormattedCalled)
	})
}

func TestMessagesService_CreateMessage_Errors(t *testing.T) {
	tests := []struct {
		name       string
		setupChat  func() (*entities.Chat, *mockMessageChatRepo)
		setupUser  func() (*shared.CurrentUser, *mockMessagesCurrentUser)
		setupRepo  func() *mockMessageRepo
		wantErrMsg string
	}{
		{
			name: "returns error when chat not found",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				return nil, &mockMessageChatRepo{getErr: errors.New("chat not found")}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				return &shared.CurrentUser{Id: uuid.New(), Type: entities.ClientAccount}, &mockMessagesCurrentUser{}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{}
			},
			wantErrMsg: "chat not found",
		},
		{
			name: "returns error when current user service fails",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				chat := createTestChat(uuid.New(), uuid.New(), uuid.New())
				return chat, &mockMessageChatRepo{chat: chat}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				return nil, &mockMessagesCurrentUser{getErr: errors.New("unauthorized")}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{}
			},
			wantErrMsg: "unauthorized",
		},
		{
			name: "returns error when saving message fails",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				chat := createTestChat(uuid.New(), uuid.New(), uuid.New())
				return chat, &mockMessageChatRepo{chat: chat}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				senderId := uuid.New()
				user := &shared.CurrentUser{Id: senderId, Type: entities.ClientAccount}
				return user, &mockMessagesCurrentUser{user: user}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{saveMessageErr: errors.New("database error")}
			},
			wantErrMsg: "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			_, chatRepo := tt.setupChat()
			user, userSvc := tt.setupUser()
			messageRepo := tt.setupRepo()

			cache := &messagesMockCache{}
			notif := &messagesMockNotificationService{}

			// Set up client/trainer repos with mock data for notification logic
			var clientRepo *mockMessagesClientRepo
			var trainerRepo *mockMessagesTrainerRepo

			switch {
			case user != nil && user.Type == entities.ClientAccount:
				clientRepo = &mockMessagesClientRepo{client: createTestClient(user.Id, "Test", "Client")}
				trainerRepo = &mockMessagesTrainerRepo{}
			case user != nil && user.Type == entities.TrainerAccount:
				clientRepo = &mockMessagesClientRepo{}
				trainerRepo = &mockMessagesTrainerRepo{trainer: createTestTrainer(user.Id, "Test", "Trainer")}
			default:
				clientRepo = &mockMessagesClientRepo{}
				trainerRepo = &mockMessagesTrainerRepo{}
			}

			imageUploadSvc := &mockImageUploadService{}
			logger := &messagesTestLogger{}

			svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

			// Use the user's ID if available, otherwise use a random UUID
			var chatId, receiverId uuid.UUID
			if user != nil {
				chatId = user.Id
				receiverId = uuid.New()
			} else {
				chatId = uuid.New()
				receiverId = uuid.New()
			}

			cmd := &commands.CreateMessageCommand{
				ChatId:     chatId,
				ReceiverId: receiverId,
				Text:       "Test",
			}

			result, err := svc.CreateMessage(ctx, cmd)

			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErrMsg)
			assert.Equal(t, uuid.Nil, result)
		})
	}
}

// --- Tests for GetOlderMessages ---

func TestMessagesService_GetOlderMessages_Success(t *testing.T) {
	t.Run("returns older messages successfully", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		createdAt := time.Now().UTC()

		messages := []entities.Message{
			*createTestMessage(uuid.New(), chatId, uuid.New(), uuid.New(), "Message 1"),
			*createTestMessage(uuid.New(), chatId, uuid.New(), uuid.New(), "Message 2"),
		}

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{messages: messages}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.GetOlderMessagesCommand{
			ChatId:    chatId,
			CreatedAt: createdAt,
		}

		result, err := svc.GetOlderMessages(ctx, cmd)

		require.NoError(t, err)
		assert.Len(t, result, 2)
		assert.Equal(t, "Message 1", result[0].Text)
		assert.Equal(t, "Message 2", result[1].Text)
	})

	t.Run("returns empty slice when no messages found", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{messages: []entities.Message{}}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.GetOlderMessagesCommand{
			ChatId:    chatId,
			CreatedAt: time.Now().UTC(),
		}

		result, err := svc.GetOlderMessages(ctx, cmd)

		require.NoError(t, err)
		assert.Empty(t, result)
	})
}

func TestMessagesService_GetOlderMessages_Errors(t *testing.T) {
	t.Run("returns error when repository fails", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{getOlderMessagesErr: errors.New("database error")}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.GetOlderMessagesCommand{
			ChatId:    chatId,
			CreatedAt: time.Now().UTC(),
		}

		result, err := svc.GetOlderMessages(ctx, cmd)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "database error")
	})
}

// --- Tests for UploadMessageAsset ---

func TestMessagesService_UploadMessageAsset_Success(t *testing.T) {
	t.Run("uploads message asset successfully", func(t *testing.T) {
		ctx := context.Background()
		messageId := uuid.New()
		uploadedUrl := "https://example.com/assets/image.jpg"

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{url: uploadedUrl}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.UploadAssetCommand{
			Id:   messageId,
			File: &multipart.FileHeader{Filename: "image.jpg"},
		}

		result, err := svc.UploadMessageAsset(ctx, cmd)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, messageId, result.MessageId)
		assert.Equal(t, uploadedUrl, result.Url)
		assert.Len(t, messageRepo.lastCreatedAssets, 1)
		assert.Equal(t, uploadedUrl, messageRepo.lastCreatedAssets[0].Url)
	})
}

func TestMessagesService_UploadMessageAsset_Errors(t *testing.T) {
	t.Run("returns error when file upload fails", func(t *testing.T) {
		ctx := context.Background()

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{uploadErr: errors.New("upload failed")}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.UploadAssetCommand{
			Id:   uuid.New(),
			File: &multipart.FileHeader{Filename: "test.jpg"},
		}

		result, err := svc.UploadMessageAsset(ctx, cmd)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "upload failed")
	})
}

// --- Tests for GetMessageAssets ---

func TestMessagesService_GetMessageAssets_Success(t *testing.T) {
	t.Run("returns message assets successfully", func(t *testing.T) {
		ctx := context.Background()
		messageId := uuid.New()

		assets := []entities.MessageAsset{
			{Id: uuid.New(), MessageId: messageId, Url: "https://example.com/file1.jpg", CreatedAt: time.Now().UTC()},
			{Id: uuid.New(), MessageId: messageId, Url: "https://example.com/file2.jpg", CreatedAt: time.Now().UTC()},
		}

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{assets: assets}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.GetMessageAssets{MessageId: messageId}

		result, err := svc.GetMessageAssets(ctx, cmd)

		require.NoError(t, err)
		assert.Len(t, result, 2)
		assert.Equal(t, messageId, result[0].MessageId)
		assert.Equal(t, "https://example.com/file1.jpg", result[0].Url)
		assert.Equal(t, "https://example.com/file2.jpg", result[1].Url)
	})

	t.Run("returns empty slice when no assets found", func(t *testing.T) {
		ctx := context.Background()
		messageId := uuid.New()

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{assets: []entities.MessageAsset{}}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.GetMessageAssets{MessageId: messageId}

		result, err := svc.GetMessageAssets(ctx, cmd)

		require.NoError(t, err)
		assert.Empty(t, result)
	})
}

func TestMessagesService_GetMessageAssets_Errors(t *testing.T) {
	t.Run("returns error when repository fails", func(t *testing.T) {
		ctx := context.Background()
		messageId := uuid.New()

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{getAssetsErr: errors.New("database error")}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.GetMessageAssets{MessageId: messageId}

		result, err := svc.GetMessageAssets(ctx, cmd)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "database error")
	})
}

// --- Tests for MarkMessageAsSeen ---

func TestMessagesService_MarkMessageAsSeen_Success(t *testing.T) {
	t.Run("marks message as seen successfully and sends silent sync", func(t *testing.T) {
		ctx := context.Background()
		messageId := uuid.New()
		senderId := uuid.New()

		message := createTestMessage(messageId, uuid.New(), senderId, uuid.New(), "Test message")

		chatRepo := &mockMessageChatRepo{}
		messageRepo := &mockMessageRepo{message: message}
		userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		err := svc.MarkMessageAsSeen(ctx, messageId)

		require.NoError(t, err)
		assert.Equal(t, messageId, messageRepo.lastMarkedSeenMsgId)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, uuid.UUIDs{senderId}, notif.silentSyncAccountIds)
	})
}

func TestMessagesService_MarkMessageAsSeen_Errors(t *testing.T) {
	tests := []struct {
		name       string
		setupRepo  func() *mockMessageRepo
		wantErrMsg string
	}{
		{
			name: "returns error when message not found",
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{getMessageErr: errors.New("message not found")}
			},
			wantErrMsg: "message not found",
		},
		{
			name: "returns error when marking as seen fails",
			setupRepo: func() *mockMessageRepo {
				message := createTestMessage(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "Test")
				return &mockMessageRepo{
					message:     message,
					markSeenErr: errors.New("update failed"),
				}
			},
			wantErrMsg: "update failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			messageId := uuid.New()

			chatRepo := &mockMessageChatRepo{}
			messageRepo := tt.setupRepo()
			userSvc := &mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}}
			cache := &messagesMockCache{}
			notif := &messagesMockNotificationService{}
			clientRepo := &mockMessagesClientRepo{}
			trainerRepo := &mockMessagesTrainerRepo{}
			imageUploadSvc := &mockImageUploadService{}
			logger := &messagesTestLogger{}

			svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

			err := svc.MarkMessageAsSeen(ctx, messageId)

			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErrMsg)
		})
	}
}

// --- Tests for MarkChatMessagesAsSeen ---

func TestMessagesService_MarkChatMessagesAsSeen_Success(t *testing.T) {
	t.Run("marks chat messages as seen for client", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		clientId := uuid.New()
		trainerId := uuid.New()

		chat := createTestChat(chatId, clientId, trainerId)
		currentUser := &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}

		chatRepo := &mockMessageChatRepo{chat: chat}
		messageRepo := &mockMessageRepo{}
		userSvc := &mockMessagesCurrentUser{user: currentUser}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		err := svc.MarkChatMessagesAsSeen(ctx, chatId)

		require.NoError(t, err)
		assert.Equal(t, chatId, messageRepo.lastMarkedSeenChatId)
		assert.Equal(t, clientId, messageRepo.lastMarkedSeenUserId)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, uuid.UUIDs{trainerId}, notif.silentSyncAccountIds)
	})

	t.Run("marks chat messages as seen for trainer", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		clientId := uuid.New()
		trainerId := uuid.New()

		chat := createTestChat(chatId, clientId, trainerId)
		currentUser := &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}

		chatRepo := &mockMessageChatRepo{chat: chat}
		messageRepo := &mockMessageRepo{}
		userSvc := &mockMessagesCurrentUser{user: currentUser}
		cache := &messagesMockCache{}
		notif := &messagesMockNotificationService{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		err := svc.MarkChatMessagesAsSeen(ctx, chatId)

		require.NoError(t, err)
		assert.Equal(t, chatId, messageRepo.lastMarkedSeenChatId)
		assert.Equal(t, trainerId, messageRepo.lastMarkedSeenUserId)
		assert.True(t, notif.silentSyncCalled)
		assert.Equal(t, uuid.UUIDs{clientId}, notif.silentSyncAccountIds)
	})
}

func TestMessagesService_MarkChatMessagesAsSeen_PublishesSeenEvent(t *testing.T) {
	t.Run("publishes seen SSE event to sender channel", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		clientId := uuid.New()
		trainerId := uuid.New()

		chat := createTestChat(chatId, clientId, trainerId)
		currentUser := &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}

		publisher := &mockNotificationPublisher{}
		svc := NewMessage(
			&mockMessageChatRepo{chat: chat},
			&mockMessagesCurrentUser{user: currentUser},
			&mockMessageRepo{},
			&mockMessagesClientRepo{},
			&mockMessagesTrainerRepo{},
			&messagesMockCache{},
			&messagesMockNotificationService{},
			&mockImageUploadService{},
			publisher,
			&messagesTestLogger{},
			nil,
		)

		err := svc.MarkChatMessagesAsSeen(ctx, chatId)

		require.NoError(t, err)
		assert.True(t, publisher.publishCalled)
		assert.Contains(t, publisher.lastChannel, "chat_seen_")
		assert.Contains(t, publisher.lastPayload, chatId.String())
	})

	t.Run("does not fail with noop publisher", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		clientId := uuid.New()
		trainerId := uuid.New()

		chat := createTestChat(chatId, clientId, trainerId)
		currentUser := &shared.CurrentUser{Id: clientId}

		svc := NewMessage(
			&mockMessageChatRepo{chat: chat},
			&mockMessagesCurrentUser{user: currentUser},
			&mockMessageRepo{},
			&mockMessagesClientRepo{},
			&mockMessagesTrainerRepo{},
			&messagesMockCache{},
			&messagesMockNotificationService{},
			&mockImageUploadService{},
			gateway.NoopNotificationPublisher{},
			&messagesTestLogger{},
			nil,
		)

		err := svc.MarkChatMessagesAsSeen(ctx, chatId)
		require.NoError(t, err)
	})
}

func TestMessagesService_MarkMessageAsSeen_PublishesSeenEvent(t *testing.T) {
	t.Run("publishes seen SSE event to sender channel", func(t *testing.T) {
		ctx := context.Background()
		messageId := uuid.New()
		chatId := uuid.New()
		senderId := uuid.New()

		message := createTestMessage(messageId, chatId, senderId, uuid.New(), "Test message")

		publisher := &mockNotificationPublisher{}
		svc := NewMessage(
			&mockMessageChatRepo{},
			&mockMessagesCurrentUser{user: &shared.CurrentUser{Id: uuid.New()}},
			&mockMessageRepo{message: message},
			&mockMessagesClientRepo{},
			&mockMessagesTrainerRepo{},
			&messagesMockCache{},
			&messagesMockNotificationService{},
			&mockImageUploadService{},
			publisher,
			&messagesTestLogger{},
			nil,
		)

		err := svc.MarkMessageAsSeen(ctx, messageId)

		require.NoError(t, err)
		assert.True(t, publisher.publishCalled)
		assert.Contains(t, publisher.lastChannel, "chat_seen_")
		assert.Contains(t, publisher.lastChannel, strings.ReplaceAll(senderId.String(), "-", "_"))
		assert.Contains(t, publisher.lastPayload, chatId.String())
	})
}

func TestMessagesService_MarkChatMessagesAsSeen_Errors(t *testing.T) {
	tests := []struct {
		name       string
		setupChat  func() (*entities.Chat, *mockMessageChatRepo)
		setupUser  func() (*shared.CurrentUser, *mockMessagesCurrentUser)
		setupRepo  func() *mockMessageRepo
		wantErrMsg string
	}{
		{
			name: "returns error when current user service fails",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				return createTestChat(uuid.New(), uuid.New(), uuid.New()), &mockMessageChatRepo{}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				return nil, &mockMessagesCurrentUser{getErr: errors.New("unauthorized")}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{}
			},
			wantErrMsg: "unauthorized",
		},
		{
			name: "returns error when chat not found",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				return nil, &mockMessageChatRepo{getErr: errors.New("chat not found")}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				user := &shared.CurrentUser{Id: uuid.New()}
				return user, &mockMessagesCurrentUser{user: user}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{}
			},
			wantErrMsg: "chat not found",
		},
		{
			name: "returns error when marking chat messages as seen fails",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				chat := createTestChat(uuid.New(), uuid.New(), uuid.New())
				return chat, &mockMessageChatRepo{chat: chat}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				user := &shared.CurrentUser{Id: uuid.New()}
				return user, &mockMessagesCurrentUser{user: user}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{markChatSeenErr: errors.New("update failed")}
			},
			wantErrMsg: "update failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			_, chatRepo := tt.setupChat()
			_, userSvc := tt.setupUser()
			messageRepo := tt.setupRepo()

			cache := &messagesMockCache{}
			notif := &messagesMockNotificationService{}
			clientRepo := &mockMessagesClientRepo{}
			trainerRepo := &mockMessagesTrainerRepo{}
			imageUploadSvc := &mockImageUploadService{}
			logger := &messagesTestLogger{}

			svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

			err := svc.MarkChatMessagesAsSeen(ctx, uuid.New())

			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErrMsg)
		})
	}
}

// --- Tests for CreateMessageWithAttachment ---

func TestMessagesService_CreateMessageWithAttachment_Success(t *testing.T) {
	t.Run("creates message with single attachment successfully", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		senderId := uuid.New()
		receiverId := uuid.New()

		chat := createTestChat(chatId, receiverId, senderId)
		currentUser := &shared.CurrentUser{Id: senderId, Type: entities.TrainerAccount}

		fileHeader := &multipart.FileHeader{
			Filename: "image.jpg",
			Header:   textproto.MIMEHeader{"Content-Type": []string{"image/jpeg"}},
			Size:     1024 * 1024, // 1MB
		}

		chatRepo := &mockMessageChatRepo{chat: chat}
		messageRepo := &mockMessageRepo{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{trainer: createTestTrainer(senderId, "Jane", "Smith")}
		cache := &messagesMockCache{data: map[string]string{}}
		notif := &messagesMockNotificationService{}
		currentUserSvc := &mockMessagesCurrentUser{user: currentUser}
		imageUploadSvc := &mockImageUploadService{url: "https://example.com/uploaded/image.jpg"}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, currentUserSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.CreateMessageWithAttachmentCommand{
			ChatId:     chatId,
			ReceiverId: receiverId,
			Text:       "Check this image",
			Files:      []*multipart.FileHeader{fileHeader},
		}

		result, err := svc.CreateMessageWithAttachment(ctx, cmd)

		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, result)
		assert.True(t, messageRepo.transactionCalled)
		assert.True(t, messageRepo.transactionFnExecuted)
		assert.Len(t, messageRepo.lastCreatedAssets, 1)
		assert.NotNil(t, messageRepo.lastSavedMessage)
		assert.True(t, notif.pushSyncWithIdFormattedCalled)
	})

	t.Run("creates message with multiple attachments successfully", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		senderId := uuid.New()
		receiverId := uuid.New()

		chat := createTestChat(chatId, receiverId, senderId)
		currentUser := &shared.CurrentUser{Id: senderId, Type: entities.TrainerAccount}

		files := []*multipart.FileHeader{
			{Filename: "image1.jpg", Header: textproto.MIMEHeader{"Content-Type": []string{"image/jpeg"}}, Size: 1024 * 1024},
			{Filename: "image2.jpg", Header: textproto.MIMEHeader{"Content-Type": []string{"image/jpeg"}}, Size: 2 * 1024 * 1024},
		}

		chatRepo := &mockMessageChatRepo{chat: chat}
		messageRepo := &mockMessageRepo{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{trainer: createTestTrainer(senderId, "Bob", "Johnson")}
		cache := &messagesMockCache{data: map[string]string{}}
		notif := &messagesMockNotificationService{}
		currentUserSvc := &mockMessagesCurrentUser{user: currentUser}
		imageUploadSvc := &mockImageUploadService{url: "https://example.com/uploaded/image.jpg"}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, currentUserSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.CreateMessageWithAttachmentCommand{
			ChatId:     chatId,
			ReceiverId: receiverId,
			Text:       "Multiple images",
			Files:      files,
		}

		result, err := svc.CreateMessageWithAttachment(ctx, cmd)

		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, result)
		assert.Len(t, messageRepo.lastCreatedAssets, 2)
	})

	t.Run("creates message with text only (no files)", func(t *testing.T) {
		ctx := context.Background()
		chatId := uuid.New()
		senderId := uuid.New()
		receiverId := uuid.New()

		chat := createTestChat(chatId, receiverId, senderId)
		currentUser := &shared.CurrentUser{Id: senderId, Type: entities.ClientAccount}

		chatRepo := &mockMessageChatRepo{chat: chat}
		messageRepo := &mockMessageRepo{}
		clientRepo := &mockMessagesClientRepo{}
		trainerRepo := &mockMessagesTrainerRepo{trainer: createTestTrainer(senderId, "Alice", "Williams")}
		cache := &messagesMockCache{data: map[string]string{}}
		notif := &messagesMockNotificationService{}
		currentUserSvc := &mockMessagesCurrentUser{user: currentUser}
		imageUploadSvc := &mockImageUploadService{}
		logger := &messagesTestLogger{}

		svc := NewMessage(chatRepo, currentUserSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

		cmd := &commands.CreateMessageWithAttachmentCommand{
			ChatId:     chatId,
			ReceiverId: receiverId,
			Text:       "Text only message",
			Files:      []*multipart.FileHeader{},
		}

		result, err := svc.CreateMessageWithAttachment(ctx, cmd)

		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, result)
		assert.Empty(t, messageRepo.lastCreatedAssets)
	})
}

func TestMessagesService_CreateMessageWithAttachment_ValidationErrors(t *testing.T) {
	tests := []struct {
		name       string
		setupFiles func() []*multipart.FileHeader
		wantErrMsg string
	}{
		{
			name: "returns error when too many files attached",
			setupFiles: func() []*multipart.FileHeader {
				files := make([]*multipart.FileHeader, 6)
				for i := 0; i < 6; i++ {
					files[i] = &multipart.FileHeader{
						Filename: "file.jpg",
						Header:   textproto.MIMEHeader{"Content-Type": []string{"image/jpeg"}},
						Size:     1024 * 1024,
					}
				}
				return files
			},
			wantErrMsg: "too many files",
		},
		{
			name: "returns error when total file size exceeds limit",
			setupFiles: func() []*multipart.FileHeader {
				return []*multipart.FileHeader{
					{Filename: "large.jpg", Header: textproto.MIMEHeader{"Content-Type": []string{"image/jpeg"}}, Size: MaxTotalFileSizeBytes + 1}, // just over 150 MiB
				}
			},
			wantErrMsg: "total file size exceeds limit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			chatId := uuid.New()
			senderId := uuid.New()
			receiverId := uuid.New()

			chat := createTestChat(chatId, receiverId, senderId)
			currentUser := &shared.CurrentUser{Id: senderId, Type: entities.ClientAccount}

			chatRepo := &mockMessageChatRepo{chat: chat}
			messageRepo := &mockMessageRepo{}
			clientRepo := &mockMessagesClientRepo{}
			trainerRepo := &mockMessagesTrainerRepo{}
			cache := &messagesMockCache{}
			notif := &messagesMockNotificationService{}
			currentUserSvc := &mockMessagesCurrentUser{user: currentUser}
			imageUploadSvc := &mockImageUploadService{}
			logger := &messagesTestLogger{}

			svc := NewMessage(chatRepo, currentUserSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

			cmd := &commands.CreateMessageWithAttachmentCommand{
				ChatId:     chatId,
				ReceiverId: receiverId,
				Text:       "Test",
				Files:      tt.setupFiles(),
			}

			result, err := svc.CreateMessageWithAttachment(ctx, cmd)

			assert.Error(t, err)
			assert.Equal(t, uuid.Nil, result)
			var appErr *apperrors.AppError
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, apperrors.ErrInvalidRequestFormat, appErr.Code)
			assert.Contains(t, err.Error(), tt.wantErrMsg)
		})
	}
}

func TestMessagesService_CreateMessageWithAttachment_Errors(t *testing.T) {
	tests := []struct {
		name        string
		setupChat   func() (*entities.Chat, *mockMessageChatRepo)
		setupUser   func() (*shared.CurrentUser, *mockMessagesCurrentUser)
		setupUpload func() *mockImageUploadService
		setupRepo   func() *mockMessageRepo
		wantErrMsg  string
	}{
		{
			name: "returns error when chat not found",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				return nil, &mockMessageChatRepo{getErr: errors.New("chat not found")}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				user := &shared.CurrentUser{Id: uuid.New()}
				return user, &mockMessagesCurrentUser{user: user}
			},
			setupUpload: func() *mockImageUploadService {
				return &mockImageUploadService{}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{}
			},
			wantErrMsg: "chat not found",
		},
		{
			name: "returns error when current user service fails",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				chat := createTestChat(uuid.New(), uuid.New(), uuid.New())
				return chat, &mockMessageChatRepo{chat: chat}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				return nil, &mockMessagesCurrentUser{getErr: errors.New("unauthorized")}
			},
			setupUpload: func() *mockImageUploadService {
				return &mockImageUploadService{}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{}
			},
			wantErrMsg: "unauthorized",
		},
		{
			name: "returns error when file upload fails",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				chat := createTestChat(uuid.New(), uuid.New(), uuid.New())
				return chat, &mockMessageChatRepo{chat: chat}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				user := &shared.CurrentUser{Id: uuid.New()}
				return user, &mockMessagesCurrentUser{user: user}
			},
			setupUpload: func() *mockImageUploadService {
				return &mockImageUploadService{uploadErr: errors.New("upload failed")}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{}
			},
			wantErrMsg: "upload failed",
		},
		{
			name: "returns error when transaction fails",
			setupChat: func() (*entities.Chat, *mockMessageChatRepo) {
				chat := createTestChat(uuid.New(), uuid.New(), uuid.New())
				return chat, &mockMessageChatRepo{chat: chat}
			},
			setupUser: func() (*shared.CurrentUser, *mockMessagesCurrentUser) {
				user := &shared.CurrentUser{Id: uuid.New()}
				return user, &mockMessagesCurrentUser{user: user}
			},
			setupUpload: func() *mockImageUploadService {
				return &mockImageUploadService{url: "https://example.com/file.jpg"}
			},
			setupRepo: func() *mockMessageRepo {
				return &mockMessageRepo{transactionErr: errors.New("transaction failed")}
			},
			wantErrMsg: "transaction failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			_, chatRepo := tt.setupChat()
			_, userSvc := tt.setupUser()
			imageUploadSvc := tt.setupUpload()
			messageRepo := tt.setupRepo()

			cache := &messagesMockCache{}
			notif := &messagesMockNotificationService{}
			clientRepo := &mockMessagesClientRepo{}
			trainerRepo := &mockMessagesTrainerRepo{}
			logger := &messagesTestLogger{}

			svc := NewMessage(chatRepo, userSvc, messageRepo, clientRepo, trainerRepo, cache, notif, imageUploadSvc, gateway.NoopNotificationPublisher{}, logger, nil)

			cmd := &commands.CreateMessageWithAttachmentCommand{
				ChatId:     uuid.New(),
				ReceiverId: uuid.New(),
				Text:       "Test",
				Files:      []*multipart.FileHeader{{Filename: "test.jpg", Size: 1024}},
			}

			result, err := svc.CreateMessageWithAttachment(ctx, cmd)

			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErrMsg)
			assert.Equal(t, uuid.Nil, result)
		})
	}
}

func (m *messagesMockNotificationService) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *messagesMockNotificationService) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

// --- DeleteMessage (#314) ---

type deleteMessageFixture struct {
	svc       *MessagesService
	repo      *mockMessageRepo
	notif     *messagesMockNotificationService
	publisher *mockNotificationPublisher
	storage   *mockImageUploadService
	message   *entities.Message
	senderId  uuid.UUID
}

func newDeleteMessageFixture(currentUserId *uuid.UUID) *deleteMessageFixture {
	senderId, receiverId := uuid.New(), uuid.New()
	me := senderId
	if currentUserId != nil {
		me = *currentUserId
	}
	message := createTestMessage(uuid.New(), uuid.New(), senderId, receiverId, "oops, wrong chat")
	f := &deleteMessageFixture{
		repo:      &mockMessageRepo{message: message, deleteURLs: []string{"https://cdn.example.com/messages/a.jpg"}},
		notif:     &messagesMockNotificationService{},
		publisher: &mockNotificationPublisher{},
		storage:   &mockImageUploadService{},
		message:   message,
		senderId:  senderId,
	}
	f.svc = NewMessage(
		&mockMessageChatRepo{},
		&mockMessagesCurrentUser{user: &shared.CurrentUser{Id: me, Type: entities.ClientAccount}},
		f.repo,
		&mockMessagesClientRepo{},
		&mockMessagesTrainerRepo{},
		&messagesMockCache{data: map[string]string{}},
		f.notif,
		f.storage,
		f.publisher,
		&messagesTestLogger{},
		nil,
	).(*MessagesService)
	return f
}

func TestMessagesService_DeleteMessage_SenderDeletesAndBothSidesAreTold(t *testing.T) {
	f := newDeleteMessageFixture(nil)

	err := f.svc.DeleteMessage(context.Background(), f.message.Id)

	require.NoError(t, err)
	assert.Equal(t, 1, f.repo.deleteCalls)
	assert.False(t, f.repo.lastDeletedAt.IsZero())
	assert.Equal(t, []string{"https://cdn.example.com/messages/a.jpg"}, f.storage.deletedURLs)

	assert.True(t, f.notif.silentSyncCalled)
	assert.ElementsMatch(t, uuid.UUIDs{f.message.ReceiverId, f.senderId}, f.notif.silentSyncAccountIds)

	receiverChannel := "message_deleted_" + strings.ReplaceAll(f.message.ReceiverId.String(), "-", "_")
	senderChannel := "message_deleted_" + strings.ReplaceAll(f.senderId.String(), "-", "_")
	assert.ElementsMatch(t, []string{receiverChannel, senderChannel}, f.publisher.channels)

	var payload dtos.MessageDto
	require.NoError(t, json.Unmarshal([]byte(f.publisher.lastPayload), &payload))
	assert.Equal(t, f.message.Id, payload.Id)
	assert.NotNil(t, payload.DeletedAt)
	assert.Empty(t, payload.Text, "the deleted text is never sent again")
	assert.Empty(t, payload.MessageAssets)
}

func TestMessagesService_DeleteMessage_OthersMessageIsForbidden(t *testing.T) {
	receiver := uuid.New()
	f := newDeleteMessageFixture(&receiver)

	err := f.svc.DeleteMessage(context.Background(), f.message.Id)

	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.ForbiddenError, appErr.Type)
	assert.Equal(t, 0, f.repo.deleteCalls)
	assert.False(t, f.notif.silentSyncCalled)
}

func TestMessagesService_DeleteMessage_AlreadyDeletedIsNoOp(t *testing.T) {
	f := newDeleteMessageFixture(nil)
	deletedAt := time.Now().UTC()
	f.message.DeletedAt = &deletedAt

	err := f.svc.DeleteMessage(context.Background(), f.message.Id)

	require.NoError(t, err)
	assert.Equal(t, 0, f.repo.deleteCalls)
	assert.False(t, f.publisher.publishCalled)
}

func TestMessagesService_DeleteMessage_NotFound(t *testing.T) {
	f := newDeleteMessageFixture(nil)
	f.repo.getMessageErr = apperrors.NewNotFoundError(apperrors.ErrMessageNotFound, "message_not_found")

	err := f.svc.DeleteMessage(context.Background(), uuid.New())

	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperrors.NotFoundError, appErr.Type)
}

func TestMessagesService_DeleteMessage_RepositoryErrorIsReturned(t *testing.T) {
	f := newDeleteMessageFixture(nil)
	f.repo.deleteErr = errors.New("connection refused")

	err := f.svc.DeleteMessage(context.Background(), f.message.Id)

	require.Error(t, err)
	assert.False(t, f.notif.silentSyncCalled)
	assert.Empty(t, f.storage.deletedURLs)
}

func TestMessagesService_DeleteMessage_StorageAndPublishFailuresDontFailDelete(t *testing.T) {
	f := newDeleteMessageFixture(nil)
	f.storage.deleteErr = errors.New("spaces down")
	f.publisher.publishErr = errors.New("pg down")

	err := f.svc.DeleteMessage(context.Background(), f.message.Id)

	require.NoError(t, err)
	assert.True(t, f.notif.silentSyncCalled)
}

func TestMessagesService_DeleteMessage_CurrentUserError(t *testing.T) {
	f := newDeleteMessageFixture(nil)
	f.svc.currentUserService = &mockMessagesCurrentUser{getErr: errors.New("no session")}

	err := f.svc.DeleteMessage(context.Background(), f.message.Id)

	require.Error(t, err)
	assert.Equal(t, 0, f.repo.deleteCalls)
}

// --- quoted replies (#307) ---

type replyFixture struct {
	svc      *MessagesService
	repo     *mockMessageRepo
	storage  *mockImageUploadService
	chat     *entities.Chat
	original *entities.Message
}

func newReplyFixture() *replyFixture {
	trainerId, clientId := uuid.New(), uuid.New()
	chat := createTestChat(uuid.New(), clientId, trainerId)
	original := createTestMessage(uuid.New(), chat.Id, clientId, trainerId, "how many sets today?")
	f := &replyFixture{
		repo:     &mockMessageRepo{message: original},
		storage:  &mockImageUploadService{url: "https://cdn.example.com/messages/p.jpg"},
		chat:     chat,
		original: original,
	}
	f.svc = NewMessage(
		&mockMessageChatRepo{chat: chat},
		&mockMessagesCurrentUser{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}},
		f.repo,
		&mockMessagesClientRepo{},
		&mockMessagesTrainerRepo{trainer: createTestTrainer(trainerId, "Marta", "Kovač")},
		&messagesMockCache{data: map[string]string{}},
		&messagesMockNotificationService{},
		f.storage,
		&mockNotificationPublisher{},
		&messagesTestLogger{},
		nil,
	).(*MessagesService)
	return f
}

func (f *replyFixture) send(replyTo *uuid.UUID) error {
	_, err := f.svc.CreateMessage(context.Background(), &commands.CreateMessageCommand{
		ChatId: f.chat.Id, ReceiverId: f.chat.ClientId, Text: "3 sets", ReplyToMessageId: replyTo,
	})
	return err
}

func assertValidationError(t *testing.T, err error) {
	t.Helper()
	var appErr *apperrors.AppError
	require.True(t, errors.As(err, &appErr), "expected AppError, got %v", err)
	assert.Equal(t, apperrors.ValidationError, appErr.Type)
	assert.Equal(t, apperrors.ErrInvalidReplyTarget, appErr.Code)
}

func TestMessagesService_CreateMessage_ReplyIsLinked(t *testing.T) {
	f := newReplyFixture()

	require.NoError(t, f.send(&f.original.Id))

	saved := f.repo.lastSavedMessage
	require.NotNil(t, saved.ReplyToMessageId)
	assert.Equal(t, f.original.Id, *saved.ReplyToMessageId)
}

func TestMessagesService_CreateMessage_NoReplyUnchanged(t *testing.T) {
	f := newReplyFixture()

	require.NoError(t, f.send(nil))

	assert.Nil(t, f.repo.lastSavedMessage.ReplyToMessageId)
}

func TestMessagesService_CreateMessage_ReplyToDeletedMessageIsAllowed(t *testing.T) {
	f := newReplyFixture()
	deletedAt := time.Now().UTC()
	f.original.DeletedAt = &deletedAt

	require.NoError(t, f.send(&f.original.Id))
}

func TestMessagesService_CreateMessage_ReplyToMissingMessage(t *testing.T) {
	f := newReplyFixture()
	f.repo.getMessageErr = apperrors.NewNotFoundError(apperrors.ErrMessageNotFound, "message_not_found")
	missing := uuid.New()

	err := f.send(&missing)

	assertValidationError(t, err)
	assert.Nil(t, f.repo.lastSavedMessage, "nothing saved")
}

func TestMessagesService_CreateMessage_ReplyToOtherChat(t *testing.T) {
	f := newReplyFixture()
	f.original.ChatId = uuid.New()

	err := f.send(&f.original.Id)

	assertValidationError(t, err)
	assert.Nil(t, f.repo.lastSavedMessage)
}

func TestMessagesService_CreateMessage_ReplyLookupErrorIsReturned(t *testing.T) {
	f := newReplyFixture()
	f.repo.getMessageErr = errors.New("connection refused")

	err := f.send(&f.original.Id)

	require.Error(t, err)
	var appErr *apperrors.AppError
	assert.False(t, errors.As(err, &appErr), "not turned into a validation error")
}

func TestMessagesService_CreateMessageWithAttachment_BadReplyUploadsNothing(t *testing.T) {
	f := newReplyFixture()
	f.original.ChatId = uuid.New()
	header := &multipart.FileHeader{Filename: "p.jpg", Size: 10, Header: textproto.MIMEHeader{"Content-Type": {"image/jpeg"}}}

	_, err := f.svc.CreateMessageWithAttachment(context.Background(), &commands.CreateMessageWithAttachmentCommand{
		ChatId: f.chat.Id, ReceiverId: f.chat.ClientId, Files: []*multipart.FileHeader{header}, ReplyToMessageId: &f.original.Id,
	})

	assertValidationError(t, err)
	assert.Equal(t, 0, f.storage.uploads, "files are not uploaded for a message that can't be sent")
}

func TestMessagesService_CreateMessageWithAttachment_ReplyIsLinked(t *testing.T) {
	f := newReplyFixture()
	header := &multipart.FileHeader{Filename: "p.jpg", Size: 10, Header: textproto.MIMEHeader{"Content-Type": {"image/jpeg"}}}

	_, err := f.svc.CreateMessageWithAttachment(context.Background(), &commands.CreateMessageWithAttachmentCommand{
		ChatId: f.chat.Id, ReceiverId: f.chat.ClientId, Files: []*multipart.FileHeader{header}, ReplyToMessageId: &f.original.Id,
	})

	require.NoError(t, err)
	require.NotNil(t, f.repo.lastSavedMessage.ReplyToMessageId)
	assert.Equal(t, f.original.Id, *f.repo.lastSavedMessage.ReplyToMessageId)
}

func TestMessagesService_GetReplyPreview(t *testing.T) {
	f := newReplyFixture()

	preview, err := f.svc.GetReplyPreview(context.Background(), f.original.Id)

	require.NoError(t, err)
	assert.Equal(t, f.original.Id, preview.Id)
	assert.Equal(t, f.original.SenderId, preview.SenderId)
	assert.Equal(t, "how many sets today?", preview.Text)

	f.repo.getMessageErr = errors.New("db down")
	_, err = f.svc.GetReplyPreview(context.Background(), f.original.Id)
	assert.Error(t, err)
}
