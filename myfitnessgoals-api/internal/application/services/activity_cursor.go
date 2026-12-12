package services

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Activity list pagination defaults. Callers pass 0 to take the default; anything
// above the max is clamped.
const (
	defaultActivityPageLimit = 30
	maxActivityPageLimit     = 100
)

// normalizeActivityPageLimit clamps a requested page size into
// [1, maxActivityPageLimit], defaulting to defaultActivityPageLimit when unset.
func normalizeActivityPageLimit(limit int) int {
	switch {
	case limit <= 0:
		return defaultActivityPageLimit
	case limit > maxActivityPageLimit:
		return maxActivityPageLimit
	default:
		return limit
	}
}

// encodeActivityCursor builds the opaque keyset cursor for the activity list from
// the last item's (created_at, id). Clients must treat it as opaque.
func encodeActivityCursor(createdAt time.Time, id uuid.UUID) string {
	raw := fmt.Sprintf("%d|%s", createdAt.UTC().UnixNano(), id.String())
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeActivityCursor parses a cursor produced by encodeActivityCursor. It
// returns an error for any malformed input so the caller can reject it.
func decodeActivityCursor(cursor string) (time.Time, uuid.UUID, error) {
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
