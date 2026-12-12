package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type ChatService interface {
	Create(context.Context, *commands.CreateChatCommand) (*uuid.UUID, error)
	ListForCurrentUser(ctx context.Context, cursor string, limit int) (*dtos.ChatListPageDto, error)
}
