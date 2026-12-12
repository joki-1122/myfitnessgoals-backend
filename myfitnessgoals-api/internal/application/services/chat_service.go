package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// chatStore is the subset of the chat repository the chat service depends on:
// creating/looking up a chat, and reading a keyset-paginated page for the list.
// Satisfied by the concrete chat repository.
type chatStore interface {
	GetByClientAndTrainer(ctx context.Context, clientId, trainerId uuid.UUID) (*entities.Chat, error)
	Create(ctx context.Context, chat *entities.Chat) error
	ListPage(ctx context.Context, participantId uuid.UUID, isTrainer bool, cursorUpdatedAt *time.Time, cursorId *uuid.UUID, limit int) ([]entities.Chat, error)
}

// clientReader batch-loads clients (with account assets) for chat participant
// resolution. Satisfied by the concrete client repository.
type clientReader interface {
	GetByIds(ctx context.Context, ids []uuid.UUID) ([]entities.Client, error)
}

// trainerReader batch-loads trainers (with account assets) for chat participant
// resolution. Satisfied by the concrete trainer repository.
type trainerReader interface {
	GetByIds(ctx context.Context, ids []uuid.UUID) ([]entities.Trainer, error)
}

// chatMessageReader supplies the last-message preview and unread counts the web
// chat list needs. Satisfied by the concrete message repository.
type chatMessageReader interface {
	GetLastMessagesByChatIds(ctx context.Context, chatIds []uuid.UUID) (map[uuid.UUID]entities.Message, error)
	CountUnreadByChatIds(ctx context.Context, chatIds []uuid.UUID, receiverId uuid.UUID) (map[uuid.UUID]int, error)
}

type ChatService struct {
	chatRepo           chatStore
	clientReader       clientReader
	trainerReader      trainerReader
	messageReader      chatMessageReader
	currentUserService interfaces.CurrentUserService
	notificationSvc    interfaces.NotificationService
	logger             logging.UnifiedLogger
	emailGuard         strangerChatGuard
}

// strangerChatGuard allows an unconfirmed user to start chats only with
// people they already have a contract (request) with (#355).
type strangerChatGuard interface {
	RequireConfirmedUnlessConnected(ctx context.Context, accountId, clientId, trainerId uuid.UUID) error
}

// WithEmailGuard makes new chats with strangers require a confirmed email.
func (cs *ChatService) WithEmailGuard(guard strangerChatGuard) *ChatService {
	cs.emailGuard = guard
	return cs
}

func NewChat(
	chatRepo chatStore,
	clientReader clientReader,
	trainerReader trainerReader,
	messageReader chatMessageReader,
	currentUserService interfaces.CurrentUserService,
	notificationSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) interfaces.ChatService {
	return &ChatService{
		chatRepo:           chatRepo,
		clientReader:       clientReader,
		trainerReader:      trainerReader,
		messageReader:      messageReader,
		currentUserService: currentUserService,
		notificationSvc:    notificationSvc,
		logger:             logger,
	}
}

func (cs *ChatService) Create(ctx context.Context, command *commands.CreateChatCommand) (*uuid.UUID, error) {
	cs.logger.InfoContext(ctx, "Creating chat",
		zap.String("participant_id", command.ParticipantId.String()))

	me, err := cs.currentUserService.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, cs.logger, "Failed to get current user", err)
		return nil, err
	}

	trainerId, clientId := me.Id, command.ParticipantId

	if me.Type == "client" {
		trainerId, clientId = command.ParticipantId, me.Id
	}

	// Check if chat already exists
	existingChat, err := cs.chatRepo.GetByClientAndTrainer(ctx, clientId, trainerId)
	if err != nil {
		cs.logger.ErrorContext(ctx, "Failed to check for existing chat",
			zap.String("trainer_id", trainerId.String()),
			zap.String("client_id", clientId.String()),
			zap.Error(err))
		return nil, err
	}
	if existingChat != nil {
		cs.logger.InfoContext(ctx, "Chat already exists",
			zap.String("chat_id", existingChat.Id.String()))
		return &existingChat.Id, nil
	}

	if cs.emailGuard != nil {
		if err := cs.emailGuard.RequireConfirmedUnlessConnected(ctx, me.Id, clientId, trainerId); err != nil {
			return nil, err
		}
	}

	chat := entities.NewChat(clientId, trainerId)

	if err := cs.chatRepo.Create(ctx, chat); err != nil {
		// Handle race condition: another request created the chat between our check and create
		if isUniqueViolation(err) {
			existingChat, fetchErr := cs.chatRepo.GetByClientAndTrainer(ctx, clientId, trainerId)
			if fetchErr == nil && existingChat != nil {
				cs.logger.InfoContext(ctx, "Chat created by concurrent request",
					zap.String("chat_id", existingChat.Id.String()))
				return &existingChat.Id, nil
			}
		}

		cs.logger.ErrorContext(ctx, "Failed to create chat",
			zap.String("trainer_id", trainerId.String()),
			zap.String("client_id", clientId.String()),
			zap.Error(err))
		return nil, err
	}

	cs.logger.InfoContext(ctx, "Chat created successfully",
		zap.String("chat_id", chat.Id.String()),
		zap.String("trainer_id", trainerId.String()),
		zap.String("client_id", clientId.String()))

	// Nudge the trainer to re-sync clients. A contractless client only becomes
	// visible to the trainer after this chat exists (see client_repository.Sync),
	// so without this push the trainer's chat would render with no sender name
	// until the next manual refresh. The client already syncs trainers globally,
	// so we only fan out to the trainer side.
	if err := cs.notificationSvc.SilentSync(
		ctx,
		uuid.UUIDs{trainerId},
		SyncClients,
	); err != nil {
		cs.logger.WarnContext(ctx, "Failed to silent-sync trainer after chat creation",
			zap.String("chat_id", chat.Id.String()),
			zap.String("trainer_id", trainerId.String()),
			zap.Error(err))
	}

	return &chat.Id, nil
}

// ListForCurrentUser returns one keyset-paginated page of the current user's
// chats shaped for the web UI: each item carries the resolved counterparty (the
// *other* participant with name + profile image), the last message preview, and
// the unread count. This is the read endpoint web uses instead of reusing the
// mobile delta-sync path, which returns neither participant info nor previews.
//
// cursor is the opaque token from a previous page (empty for the first page);
// limit is clamped to a sane default/max. Ordering is most-recent-activity first
// (chats.updated_at, kept fresh by a DB trigger on message insert), so paging is
// stable. Per page it runs three batched queries — participants, last messages,
// unread counts — for the page's chats only.
func (cs *ChatService) ListForCurrentUser(ctx context.Context, cursor string, limit int) (*dtos.ChatListPageDto, error) {
	me, err := cs.currentUserService.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, cs.logger, "Failed to get current user", err)
		return nil, err
	}

	limit = normalizeChatPageLimit(limit)

	var cursorUpdatedAt *time.Time
	var cursorId *uuid.UUID
	if cursor != "" {
		ts, id, decErr := decodeChatCursor(cursor)
		if decErr != nil {
			cs.logger.WarnContext(ctx, "Rejected invalid chat list cursor", zap.Error(decErr))
			return nil, apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_cursor",
				map[string]interface{}{"field": "cursor"},
			)
		}
		cursorUpdatedAt, cursorId = &ts, &id
	}

	isTrainer := me.Type == entities.TrainerAccount

	// Fetch one extra row to detect whether a further page exists.
	chats, err := cs.chatRepo.ListPage(ctx, me.Id, isTrainer, cursorUpdatedAt, cursorId, limit+1)
	if err != nil {
		cs.logger.ErrorContext(ctx, "Failed to list chat page",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return nil, err
	}

	hasMore := len(chats) > limit
	if hasMore {
		chats = chats[:limit]
	}

	page := &dtos.ChatListPageDto{Items: []dtos.ChatListItemDto{}, HasMore: hasMore}
	if len(chats) == 0 {
		return page, nil
	}

	chatIds := make([]uuid.UUID, 0, len(chats))
	participantIds := make([]uuid.UUID, 0, len(chats))
	for i := range chats {
		chatIds = append(chatIds, chats[i].Id)
		// The counterparty is always the opposite role from the current user.
		if isTrainer {
			participantIds = append(participantIds, chats[i].ClientId)
		} else {
			participantIds = append(participantIds, chats[i].TrainerId)
		}
	}

	participants, err := cs.resolveParticipants(ctx, isTrainer, participantIds)
	if err != nil {
		return nil, err
	}

	lastMessages, err := cs.messageReader.GetLastMessagesByChatIds(ctx, chatIds)
	if err != nil {
		cs.logger.ErrorContext(ctx, "Failed to load last messages for chat list", zap.Error(err))
		return nil, err
	}

	unreadCounts, err := cs.messageReader.CountUnreadByChatIds(ctx, chatIds, me.Id)
	if err != nil {
		cs.logger.ErrorContext(ctx, "Failed to count unread messages for chat list", zap.Error(err))
		return nil, err
	}

	items := make([]dtos.ChatListItemDto, 0, len(chats))
	for i := range chats {
		chat := &chats[i]
		participantId := chat.ClientId
		if !isTrainer {
			participantId = chat.TrainerId
		}

		participant, ok := participants[participantId]
		if !ok {
			// chats FKs to clients/trainers, so this is effectively unreachable.
			// Defensively keep the chat visible with at least the correct
			// participant id (never uuid.Nil) rather than an all-zero object.
			cs.logger.WarnContext(ctx, "Chat participant could not be resolved",
				zap.String("chat_id", chat.Id.String()),
				zap.String("participant_id", participantId.String()))
			participant.Id = participantId
		}

		item := dtos.ChatListItemDto{
			Id:          chat.Id,
			ClientId:    chat.ClientId,
			TrainerId:   chat.TrainerId,
			CreatedAt:   chat.CreatedAt,
			UpdatedAt:   chat.UpdatedAt,
			Participant: participant,
			UnreadCount: unreadCounts[chat.Id],
		}
		if msg, ok := lastMessages[chat.Id]; ok {
			item.LastMessage = dtos.ToMessageDto(&msg)
		}
		items = append(items, item)
	}
	// Ordering is already most-recent-activity first from the keyset query.
	page.Items = items

	if hasMore {
		last := &chats[len(chats)-1]
		next := encodeChatCursor(last.UpdatedAt, last.Id)
		page.NextCursor = &next
	}

	cs.logger.InfoContext(ctx, "Listed chats for user",
		zap.String("user_id", me.Id.String()),
		zap.Int("count", len(items)),
		zap.Bool("has_more", hasMore))

	return page, nil
}

// resolveParticipants batch-loads the counterparties and returns them keyed by
// id. A trainer's counterparties are clients; a client's are trainers.
func (cs *ChatService) resolveParticipants(
	ctx context.Context,
	isTrainer bool,
	participantIds []uuid.UUID,
) (map[uuid.UUID]dtos.ChatParticipantDto, error) {
	participants := make(map[uuid.UUID]dtos.ChatParticipantDto, len(participantIds))

	if isTrainer {
		clients, err := cs.clientReader.GetByIds(ctx, participantIds)
		if err != nil {
			cs.logger.ErrorContext(ctx, "Failed to resolve chat client participants", zap.Error(err))
			return nil, err
		}
		for i := range clients {
			participants[clients[i].Id] = dtos.ToChatParticipantFromClient(&clients[i])
		}
		return participants, nil
	}

	trainers, err := cs.trainerReader.GetByIds(ctx, participantIds)
	if err != nil {
		cs.logger.ErrorContext(ctx, "Failed to resolve chat trainer participants", zap.Error(err))
		return nil, err
	}
	for i := range trainers {
		participants[trainers[i].Id] = dtos.ToChatParticipantFromTrainer(&trainers[i])
	}
	return participants, nil
}
