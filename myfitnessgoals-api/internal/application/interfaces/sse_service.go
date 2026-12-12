package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/dtos"
)

// SSE event type identifiers, used as the SSEEvent.Type discriminator and as
// the SSE `event:` field name on the wire.
const (
	SSEEventMessage = "message"
	SSEEventSeen    = "seen"
	// SSEEventDeleted carries the deleted message (with deleted_at set) so
	// clients can remove it (#314).
	SSEEventDeleted = "deleted"
)

type SSEEvent struct {
	Type    string             // SSEEventMessage or SSEEventSeen
	Message *dtos.MessageDto   // set when Type == SSEEventMessage or SSEEventDeleted
	Seen    *dtos.SeenEventDto // set when Type == SSEEventSeen
}

type SSEService interface {
	StreamMessages(ctx context.Context) (events <-chan SSEEvent, err error)
}
