package entities

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewAccount_SeedsLastActiveAt verifies last_active_at is seeded at registration
// (equal to created_at). This is what lets the rest of the system treat last_active_at
// as always-present (NOT NULL) and skip any "never active" special case.
func TestNewAccount_SeedsLastActiveAt(t *testing.T) {
	acc, err := NewAccount("user@example.com", fakePw("Strong"), ClientAccount, "HR", uuid.New(), true, true)
	require.NoError(t, err)
	require.NotNil(t, acc)

	assert.False(t, acc.LastActiveAt.IsZero(), "last_active_at must be seeded at registration")
	assert.Equal(t, acc.CreatedAt, acc.LastActiveAt, "seeded last_active_at equals created_at")
}
