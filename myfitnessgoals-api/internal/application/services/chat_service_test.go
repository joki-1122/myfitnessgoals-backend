package services

import (
	"context"
	"errors"
	"myfitnessgoals-api/internal/application/interfaces"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/shared"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// --- Test Stubs ---

type chatNotifStub struct {
	silentCalls []chatNotifSilentCall
	silentErr   error
}

type chatNotifSilentCall struct {
	accountIds  uuid.UUIDs
	syncTargets []string
}

func (n *chatNotifStub) SilentSync(_ context.Context, accountIds uuid.UUIDs, syncTargets ...string) error {
	n.silentCalls = append(n.silentCalls, chatNotifSilentCall{accountIds: accountIds, syncTargets: syncTargets})
	return n.silentErr
}

func (n *chatNotifStub) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}

func (n *chatNotifStub) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *chatNotifStub) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}

func (n *chatNotifStub) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}

func (n *chatNotifStub) LogoutSync(_ context.Context, _ uuid.UUIDs) error {
	return nil
}

type chatRepoStub struct {
	createErr error
	lastChat  *entities.Chat

	pageChats   []entities.Chat
	pageErr     error
	lastLimit   int
	lastCursTs  *time.Time
	lastCursId  *uuid.UUID
	lastTrainer bool
}

func (c *chatRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Chat, error) {
	return nil, nil
}

func (c *chatRepoStub) GetChatById(_ context.Context, _ uuid.UUID) (*entities.Chat, error) {
	return nil, nil
}

func (c *chatRepoStub) GetByClientAndTrainer(_ context.Context, _, _ uuid.UUID) (*entities.Chat, error) {
	return nil, nil
}

func (c *chatRepoStub) Create(_ context.Context, chat *entities.Chat) error {
	c.lastChat = chat
	return c.createErr
}

func (c *chatRepoStub) GetAll(_ context.Context, _ uuid.UUID, _ *bool) ([]entities.Chat, error) {
	return nil, nil
}

func (c *chatRepoStub) ListPage(_ context.Context, _ uuid.UUID, isTrainer bool, cursorUpdatedAt *time.Time, cursorId *uuid.UUID, limit int) ([]entities.Chat, error) {
	c.lastTrainer = isTrainer
	c.lastCursTs = cursorUpdatedAt
	c.lastCursId = cursorId
	c.lastLimit = limit
	return c.pageChats, c.pageErr
}

type chatClientReaderStub struct {
	clients []entities.Client
	err     error
}

func (s *chatClientReaderStub) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Client, error) {
	return s.clients, s.err
}

type chatTrainerReaderStub struct {
	trainers []entities.Trainer
	err      error
}

func (s *chatTrainerReaderStub) GetByIds(_ context.Context, _ []uuid.UUID) ([]entities.Trainer, error) {
	return s.trainers, s.err
}

type chatMessageReaderStub struct {
	last      map[uuid.UUID]entities.Message
	unread    map[uuid.UUID]int
	lastErr   error
	unreadErr error
}

func (s *chatMessageReaderStub) GetLastMessagesByChatIds(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]entities.Message, error) {
	return s.last, s.lastErr
}

func (s *chatMessageReaderStub) CountUnreadByChatIds(_ context.Context, _ []uuid.UUID, _ uuid.UUID) (map[uuid.UUID]int, error) {
	return s.unread, s.unreadErr
}

type chatCurrentUserStub struct {
	user   *shared.CurrentUser
	getErr error
}

func (c *chatCurrentUserStub) Get(_ context.Context) (*shared.CurrentUser, error) {
	if c.getErr != nil {
		return nil, c.getErr
	}
	return c.user, nil
}

func (c *chatCurrentUserStub) GetCurrentTrainer(_ context.Context) (*entities.Trainer, error) {
	return nil, nil
}

func (c *chatCurrentUserStub) GetCurrentClient(_ context.Context) (*entities.Client, error) {
	return nil, nil
}

// --- Test Logger ---

type chatTestLogger struct{}

func (l *chatTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *chatTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *chatTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *chatTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *chatTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *chatTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *chatTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *chatTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *chatTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Tests ---

func TestChatService_Create_Success(t *testing.T) {
	t.Run("trainer creates chat with client", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()

		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{
			user: &shared.CurrentUser{
				Id:   trainerId,
				Type: entities.TrainerAccount,
			},
		}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		cmd := &commands.CreateChatCommand{
			ParticipantId: clientId,
		}

		result, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.NotEqual(t, uuid.Nil, *result)
		assert.NotNil(t, chatRepo.lastChat)
		assert.Equal(t, trainerId, chatRepo.lastChat.TrainerId)
		assert.Equal(t, clientId, chatRepo.lastChat.ClientId)
	})

	t.Run("client creates chat with trainer", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()

		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{
			user: &shared.CurrentUser{
				Id:   clientId,
				Type: entities.ClientAccount,
			},
		}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		cmd := &commands.CreateChatCommand{
			ParticipantId: trainerId,
		}

		result, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		require.NotNil(t, result)
		assert.NotEqual(t, uuid.Nil, *result)
		assert.NotNil(t, chatRepo.lastChat)
		assert.Equal(t, trainerId, chatRepo.lastChat.TrainerId)
		assert.Equal(t, clientId, chatRepo.lastChat.ClientId)
	})

	t.Run("creates chat with valid UUIDs", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()

		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{
			user: &shared.CurrentUser{
				Id:   trainerId,
				Type: entities.TrainerAccount,
			},
		}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		cmd := &commands.CreateChatCommand{
			ParticipantId: clientId,
		}

		result, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		require.NotNil(t, result)

		// Verify the chat was created with proper UUIDs
		chat := chatRepo.lastChat
		require.NotNil(t, chat)
		assert.NotEqual(t, uuid.Nil, chat.Id)
		assert.NotEqual(t, uuid.Nil, chat.ClientId)
		assert.NotEqual(t, uuid.Nil, chat.TrainerId)
		assert.False(t, chat.CreatedAt.IsZero())
		assert.False(t, chat.UpdatedAt.IsZero())
	})
}

func TestChatService_Create_Errors(t *testing.T) {
	t.Run("returns error when current user service fails", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		expectedErr := errors.New("authentication failed")

		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{
			getErr: expectedErr,
		}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		cmd := &commands.CreateChatCommand{
			ParticipantId: clientId,
		}

		result, err := svc.Create(ctx, cmd)

		require.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, expectedErr, err)
		assert.Nil(t, chatRepo.lastChat)
	})

	t.Run("returns error when chat repository create fails", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()
		expectedErr := errors.New("database error")

		chatRepo := &chatRepoStub{createErr: expectedErr}
		currentUser := &chatCurrentUserStub{
			user: &shared.CurrentUser{
				Id:   trainerId,
				Type: entities.TrainerAccount,
			},
		}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		cmd := &commands.CreateChatCommand{
			ParticipantId: clientId,
		}

		result, err := svc.Create(ctx, cmd)

		require.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, expectedErr, err)
	})
}

func TestChatService_Create_RoleBasedBehavior(t *testing.T) {
	t.Run("trainer is always assigned as trainerId regardless of participant", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()

		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{
			user: &shared.CurrentUser{
				Id:   trainerId,
				Type: entities.TrainerAccount,
			},
		}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		cmd := &commands.CreateChatCommand{
			ParticipantId: clientId,
		}

		_, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		chat := chatRepo.lastChat
		assert.Equal(t, trainerId, chat.TrainerId, "trainer should be assigned as trainerId")
		assert.Equal(t, clientId, chat.ClientId, "participant should be assigned as clientId")
	})

	t.Run("client is always assigned as clientId regardless of participant", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()

		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{
			user: &shared.CurrentUser{
				Id:   clientId,
				Type: entities.ClientAccount,
			},
		}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		cmd := &commands.CreateChatCommand{
			ParticipantId: trainerId,
		}

		_, err := svc.Create(ctx, cmd)

		require.NoError(t, err)
		chat := chatRepo.lastChat
		assert.Equal(t, trainerId, chat.TrainerId, "participant should be assigned as trainerId")
		assert.Equal(t, clientId, chat.ClientId, "client should be assigned as clientId")
	})
}

func TestChatService_Create_NotifiesTrainerToSyncClients(t *testing.T) {
	t.Run("client starts chat with trainer triggers SyncClients silent sync to trainer", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()

		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{
			user: &shared.CurrentUser{
				Id:   clientId,
				Type: entities.ClientAccount,
			},
		}
		notif := &chatNotifStub{}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, notif, &chatTestLogger{})

		_, err := svc.Create(ctx, &commands.CreateChatCommand{ParticipantId: trainerId})

		require.NoError(t, err)
		require.Len(t, notif.silentCalls, 1, "expected exactly one SilentSync call on chat create")

		call := notif.silentCalls[0]
		require.Equal(t, uuid.UUIDs{trainerId}, call.accountIds, "silent sync must target the trainer")
		require.Equal(t, []string{SyncClients}, call.syncTargets, "silent sync must request SyncClients")
	})

	t.Run("silent sync failure does not fail chat creation", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientId := uuid.New()

		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{
			user: &shared.CurrentUser{
				Id:   clientId,
				Type: entities.ClientAccount,
			},
		}
		notif := &chatNotifStub{silentErr: errors.New("fcm down")}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, notif, &chatTestLogger{})

		result, err := svc.Create(ctx, &commands.CreateChatCommand{ParticipantId: trainerId})

		require.NoError(t, err, "chat create must succeed even if silent sync fails")
		require.NotNil(t, result)
		require.Len(t, notif.silentCalls, 1)
	})
}

func clientWithImage(id uuid.UUID, first, last, imageURL string) entities.Client {
	return entities.Client{
		Id:        id,
		FirstName: first,
		LastName:  last,
		Account: &entities.Account{
			Assets: []entities.AccountAsset{
				{Type: valueobjects.AccountAssetTypeProfileImage, Url: imageURL},
			},
		},
	}
}

func TestChatService_ListForCurrentUser(t *testing.T) {
	t.Run("trainer page resolves client participant, last message and unread; has_more + cursor when extra row returned", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		clientA, clientB, clientC := uuid.New(), uuid.New(), uuid.New()
		chatA, chatB, chatC := uuid.New(), uuid.New(), uuid.New()
		now := time.Now().UTC()

		// Repo returns rows already ordered most-recent-activity first. With limit
		// 2 the service asks for 3 (limit+1) and the stub returns 3 → has_more.
		chatRepo := &chatRepoStub{pageChats: []entities.Chat{
			{Id: chatA, ClientId: clientA, TrainerId: trainerId, UpdatedAt: now.Add(-1 * time.Minute)},
			{Id: chatB, ClientId: clientB, TrainerId: trainerId, UpdatedAt: now.Add(-2 * time.Hour)},
			{Id: chatC, ClientId: clientC, TrainerId: trainerId, UpdatedAt: now.Add(-3 * time.Hour)},
		}}
		clientReader := &chatClientReaderStub{clients: []entities.Client{
			clientWithImage(clientA, "Ann", "Lee", "http://img/a.jpg"),
			clientWithImage(clientB, "Bob", "Ng", "http://img/b.jpg"),
			clientWithImage(clientC, "Cy", "Ng", "http://img/c.jpg"),
		}}
		msgReader := &chatMessageReaderStub{
			last:   map[uuid.UUID]entities.Message{chatA: {Id: uuid.New(), ChatId: chatA, Text: "newest"}},
			unread: map[uuid.UUID]int{chatA: 3},
		}
		currentUser := &chatCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}

		svc := NewChat(chatRepo, clientReader, &chatTrainerReaderStub{}, msgReader, currentUser, &chatNotifStub{}, &chatTestLogger{})

		page, err := svc.ListForCurrentUser(ctx, "", 2)
		require.NoError(t, err)
		require.NotNil(t, page)

		// Page truncated to the limit; extra row signals has_more.
		require.Len(t, page.Items, 2)
		assert.True(t, page.HasMore)
		require.NotNil(t, page.NextCursor)

		// Order preserved from the keyset query (no in-service re-sort).
		assert.Equal(t, chatA, page.Items[0].Id)
		assert.Equal(t, clientA, page.Items[0].Participant.Id)
		assert.Equal(t, "Ann", page.Items[0].Participant.FirstName)
		require.NotNil(t, page.Items[0].Participant.ProfileImageUrl)
		assert.Equal(t, "http://img/a.jpg", *page.Items[0].Participant.ProfileImageUrl)
		require.NotNil(t, page.Items[0].LastMessage)
		assert.Equal(t, "newest", page.Items[0].LastMessage.Text)
		assert.Equal(t, 3, page.Items[0].UnreadCount)
		assert.Equal(t, chatB, page.Items[1].Id)
		assert.Nil(t, page.Items[1].LastMessage)
		assert.Equal(t, 0, page.Items[1].UnreadCount)

		// Service asked the repo for limit+1 and ran as a trainer with no cursor.
		assert.Equal(t, 3, chatRepo.lastLimit)
		assert.True(t, chatRepo.lastTrainer)
		assert.Nil(t, chatRepo.lastCursTs)

		// next_cursor must anchor on the last returned item (chatB).
		ts, id, decErr := decodeChatCursor(*page.NextCursor)
		require.NoError(t, decErr)
		assert.Equal(t, chatB, id)
		assert.WithinDuration(t, page.Items[1].UpdatedAt, ts, time.Microsecond)
	})

	t.Run("last page has no cursor and forwards the decoded cursor to the repo", func(t *testing.T) {
		ctx := context.Background()
		clientId := uuid.New()
		trainerId := uuid.New()
		chatId := uuid.New()
		cursorTs := time.Now().UTC().Add(-time.Hour)
		cursorChat := uuid.New()

		chatRepo := &chatRepoStub{pageChats: []entities.Chat{
			{Id: chatId, ClientId: clientId, TrainerId: trainerId, UpdatedAt: cursorTs.Add(-time.Minute)},
		}}
		trainerReader := &chatTrainerReaderStub{trainers: []entities.Trainer{
			{Id: trainerId, FirstName: "Tom", LastName: "Coach"},
		}}
		currentUser := &chatCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, trainerReader, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		page, err := svc.ListForCurrentUser(ctx, encodeChatCursor(cursorTs, cursorChat), 30)
		require.NoError(t, err)
		require.Len(t, page.Items, 1)
		assert.False(t, page.HasMore)
		assert.Nil(t, page.NextCursor)
		assert.Equal(t, trainerId, page.Items[0].Participant.Id)
		assert.Equal(t, "Tom", page.Items[0].Participant.FirstName)
		assert.Nil(t, page.Items[0].Participant.ProfileImageUrl)
		assert.Nil(t, page.Items[0].LastMessage)

		// Client role → repo queried with isTrainer=false and the decoded cursor.
		assert.False(t, chatRepo.lastTrainer)
		require.NotNil(t, chatRepo.lastCursTs)
		require.NotNil(t, chatRepo.lastCursId)
		assert.Equal(t, cursorChat, *chatRepo.lastCursId)
	})

	t.Run("empty page returns non-nil empty items", func(t *testing.T) {
		ctx := context.Background()
		currentUser := &chatCurrentUserStub{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}}

		svc := NewChat(&chatRepoStub{}, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		page, err := svc.ListForCurrentUser(ctx, "", 0)
		require.NoError(t, err)
		require.NotNil(t, page)
		assert.NotNil(t, page.Items)
		assert.Empty(t, page.Items)
		assert.False(t, page.HasMore)
		assert.Nil(t, page.NextCursor)
	})

	t.Run("rejects a malformed cursor as a validation error without querying", func(t *testing.T) {
		ctx := context.Background()
		chatRepo := &chatRepoStub{}
		currentUser := &chatCurrentUserStub{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		page, err := svc.ListForCurrentUser(ctx, "!!!not-a-cursor!!!", 30)
		require.Error(t, err)
		assert.Nil(t, page)
		assert.Equal(t, 0, chatRepo.lastLimit, "repo must not be queried on a bad cursor")
	})

	t.Run("returns error when current user lookup fails", func(t *testing.T) {
		ctx := context.Background()
		expectedErr := errors.New("auth failed")
		currentUser := &chatCurrentUserStub{getErr: expectedErr}

		svc := NewChat(&chatRepoStub{}, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		page, err := svc.ListForCurrentUser(ctx, "", 30)
		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
		assert.Nil(t, page)
	})

	t.Run("returns error when chat listing fails", func(t *testing.T) {
		ctx := context.Background()
		expectedErr := errors.New("db down")
		chatRepo := &chatRepoStub{pageErr: expectedErr}
		currentUser := &chatCurrentUserStub{user: &shared.CurrentUser{Id: uuid.New(), Type: entities.TrainerAccount}}

		svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		page, err := svc.ListForCurrentUser(ctx, "", 30)
		require.Error(t, err)
		assert.Equal(t, expectedErr, err)
		assert.Nil(t, page)
	})

	t.Run("propagates participant resolution error", func(t *testing.T) {
		ctx := context.Background()
		trainerId := uuid.New()
		chatRepo := &chatRepoStub{pageChats: []entities.Chat{
			{Id: uuid.New(), ClientId: uuid.New(), TrainerId: trainerId, UpdatedAt: time.Now()},
		}}
		clientReader := &chatClientReaderStub{err: errors.New("participant lookup failed")}
		currentUser := &chatCurrentUserStub{user: &shared.CurrentUser{Id: trainerId, Type: entities.TrainerAccount}}

		svc := NewChat(chatRepo, clientReader, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})

		page, err := svc.ListForCurrentUser(ctx, "", 30)
		require.Error(t, err)
		assert.Nil(t, page)
	})
}

func TestChatCursor_RoundTrip(t *testing.T) {
	id := uuid.New()
	ts := time.Now().UTC()

	encoded := encodeChatCursor(ts, id)
	gotTs, gotId, err := decodeChatCursor(encoded)
	require.NoError(t, err)
	assert.Equal(t, id, gotId)
	assert.WithinDuration(t, ts, gotTs, time.Nanosecond)

	for _, bad := range []string{"", "!!!", "Zm9v", encoded + "x"} {
		if bad == "" {
			continue // empty is "no cursor", handled by the caller, not decoded
		}
		if _, _, e := decodeChatCursor(bad); e == nil {
			t.Errorf("expected error decoding %q", bad)
		}
	}
}

func (n *chatNotifStub) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}

func (n *chatNotifStub) PushMessage(_ context.Context, _ *interfaces.PushMessage) (int, error) {
	return 1, nil
}

type strangerGuardStub struct {
	err  error
	args [][3]uuid.UUID
}

func (g *strangerGuardStub) RequireConfirmedUnlessConnected(_ context.Context, accountId, clientId, trainerId uuid.UUID) error {
	g.args = append(g.args, [3]uuid.UUID{accountId, clientId, trainerId})
	return g.err
}

// #355: an unconfirmed user can't start new chats with strangers.
func TestChatService_Create_StrangerChatNeedsConfirmedEmail(t *testing.T) {
	ctx := context.Background()
	clientId, trainerId := uuid.New(), uuid.New()
	chatRepo := &chatRepoStub{}
	currentUser := &chatCurrentUserStub{user: &shared.CurrentUser{Id: clientId, Type: entities.ClientAccount}}
	guard := &strangerGuardStub{err: errFake}
	svc := NewChat(chatRepo, &chatClientReaderStub{}, &chatTrainerReaderStub{}, &chatMessageReaderStub{}, currentUser, &chatNotifStub{}, &chatTestLogger{})
	svc.(*ChatService).WithEmailGuard(guard)

	_, err := svc.Create(ctx, &commands.CreateChatCommand{ParticipantId: trainerId})
	require.ErrorIs(t, err, errFake)
	assert.Nil(t, chatRepo.lastChat, "no chat created")
	require.Len(t, guard.args, 1)
	assert.Equal(t, [3]uuid.UUID{clientId, clientId, trainerId}, guard.args[0])

	guard.err = nil
	id, err := svc.Create(ctx, &commands.CreateChatCommand{ParticipantId: trainerId})
	require.NoError(t, err)
	assert.NotNil(t, id)
}
