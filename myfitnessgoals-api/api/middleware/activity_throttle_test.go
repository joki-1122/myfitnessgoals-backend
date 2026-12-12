package middleware

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestActivityThrottle_ShouldTouch(t *testing.T) {
	throttle := NewActivityThrottle(15 * time.Minute)
	id := uuid.New()
	base := time.Date(2026, 6, 3, 9, 0, 0, 0, time.UTC)

	// First sighting since boot always writes.
	assert.True(t, throttle.ShouldTouch(id, base))
	// Within the interval: throttled, no write.
	assert.False(t, throttle.ShouldTouch(id, base.Add(5*time.Minute)))
	assert.False(t, throttle.ShouldTouch(id, base.Add(14*time.Minute)))
	// At the interval boundary it is stale again and writes.
	assert.True(t, throttle.ShouldTouch(id, base.Add(15*time.Minute)))
	// The window resets from the most recent write (base+15m), so base+20m is throttled.
	assert.False(t, throttle.ShouldTouch(id, base.Add(20*time.Minute)))
}

func TestActivityThrottle_TracksAccountsIndependently(t *testing.T) {
	throttle := NewActivityThrottle(15 * time.Minute)
	a, b := uuid.New(), uuid.New()
	now := time.Date(2026, 6, 3, 9, 0, 0, 0, time.UTC)

	assert.True(t, throttle.ShouldTouch(a, now))
	// b has never been seen, so it writes even though a was just written.
	assert.True(t, throttle.ShouldTouch(b, now.Add(time.Minute)))
	// a is still within its own window.
	assert.False(t, throttle.ShouldTouch(a, now.Add(2*time.Minute)))
}
