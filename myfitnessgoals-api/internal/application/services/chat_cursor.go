package services

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Chat list pagination defaults. Callers pass 0 to take the default; anything
// above the max is clamped.
const (
	defaultChatPageLimit = 30
	maxChatPageLimit     = 100
)

// normalizeChatPageLimit clamps a requested page size into [1, maxChatPageLimit],
// defaulting to defaultChatPageLimit when unset (<= 0).
func normalizeChatPageLimit(limit int) int {
	switch {
	case limit <= 0:
		return defaultChatPageLimit
	case limit > maxChatPageLimit:
		return maxChatPageLimit
	default:
		return limit
	}
}

// encodeChatCursor builds the opaque keyset cursor for the chat list from the
// last item's (updated_at, id). The format is intentionally private — clients
// must treat the returned string as opaque.
func encodeChatCursor(updatedAt time.Time, id uuid.UUID) string {
	raw := fmt.Sprintf("%d|%s", updatedAt.UTC().UnixNano(), id.String())
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeChatCursor parses a cursor produced by encodeChatCursor. It returns an
// error for any malformed input so the caller can reject it as a bad request.
func decodeChatCursor(cursor string) (time.Time, uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, fmt.Errorf("decode cursor: %w", err)
	}

	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, fmt.Errorf("malformed cursor")
	}

	nanos, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return time.Time{}, uuid.Nil, fmt.Errorf("cursor timestamp: %w", err)
	}

	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, fmt.Errorf("cursor id: %w", err)
	}

	return time.Unix(0, nanos).UTC(), id, nil
}
