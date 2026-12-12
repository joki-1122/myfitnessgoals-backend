package requests

import (
	"myfitnessgoals-api/internal/application/commands"
	"time"

	"github.com/google/uuid"
)

type SyncMessagesRequest struct {
	ChatId    uuid.UUID `json:"chat_id" query:"chat_id"`
	UpdatedAt time.Time `json:"updated_at" query:"updated_at"`
	Chunk     int       `json:"chunk" query:"chunk"`
	IsDeleted *bool     `json:"is_deleted" query:"is_deleted"`
}

func (r *SyncMessagesRequest) ToSyncCommand() *commands.SyncMessagesCommand {
	return &commands.SyncMessagesCommand{
		ChatId:    r.ChatId,
		UpdatedAt: r.UpdatedAt,
		Chunk:     r.Chunk,
		IsDeleted: r.IsDeleted,
	}
}
