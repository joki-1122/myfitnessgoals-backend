package requests

import (
	"time"

	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

type SyncRequest struct {
	UpdatedAt time.Time  `json:"updated_at" query:"updated_at"`
	Chunk     int        `json:"chunk" query:"chunk"`
	IsDeleted *bool      `json:"is_deleted" query:"is_deleted"`
	LastId    *uuid.UUID `json:"last_id" query:"last_id"` // keyset cursor for program-sync endpoints
}

func (r *SyncRequest) ToSyncCommand() *commands.SyncCommand {
	return &commands.SyncCommand{
		UpdatedAt: r.UpdatedAt,
		Chunk:     r.Chunk,
		IsDeleted: r.IsDeleted,
		LastId:    r.LastId,
	}
}
