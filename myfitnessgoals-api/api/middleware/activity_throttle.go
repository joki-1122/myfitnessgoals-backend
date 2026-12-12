package middleware

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// ActivityThrottle decides whether an account's last_active_at is stale enough to be
// worth writing, using an in-memory record of the last write time per account.
//
// This keeps the request hot path free of DB reads: a fresh entry short-circuits
// without touching the database, so a busy user produces at most one write per
// interval instead of one per request.
//
//	ShouldTouch(id, now):
//	  no entry          -> store now, return true   (first activity since boot)
//	  now - last < ttl  -> return false              (throttled)
//	  now - last >= ttl -> store now, return true    (stale, write again)
//
// Concurrent callers for the same account may both observe staleness and both write;
// that is a benign double-write on a last-writer-wins timestamp. Entries are never
// evicted: the map is bounded by the number of distinct active accounts, and a stale
// entry for a deleted account only causes a write to be skipped (harmless), so unlike
// langCache there is nothing to invalidate.
type ActivityThrottle struct {
	interval time.Duration
	lastSeen sync.Map // map[uuid.UUID]time.Time
}

// NewActivityThrottle returns a throttle that allows one write per account per interval.
func NewActivityThrottle(interval time.Duration) *ActivityThrottle {
	return &ActivityThrottle{interval: interval}
}

// ShouldTouch reports whether the account's last_active_at should be written at `now`.
// When it returns true it records `now`, so calls within the interval are throttled.
func (t *ActivityThrottle) ShouldTouch(id uuid.UUID, now time.Time) bool {
	if prev, ok := t.lastSeen.Load(id); ok {
		if now.Sub(prev.(time.Time)) < t.interval {
			return false
		}
	}
	t.lastSeen.Store(id, now)
	return true
}
