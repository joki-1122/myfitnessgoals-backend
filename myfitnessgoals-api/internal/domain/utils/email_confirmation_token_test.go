package utils

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmailConfirmationToken_RoundTrip(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	id := uuid.New()

	token, err := GenerateEmailConfirmationToken(id, " Ana@Example.com ", time.Now())
	require.NoError(t, err)

	gotId, gotEmail, err := ParseEmailConfirmationToken(token)
	require.NoError(t, err)
	assert.Equal(t, id, gotId)
	assert.Equal(t, "ana@example.com", gotEmail)
}

func TestEmailConfirmationToken_Expired(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	token, err := GenerateEmailConfirmationToken(uuid.New(), "a@b.co", time.Now().Add(-EmailConfirmationTokenLifetime-time.Hour))
	require.NoError(t, err)

	_, _, err = ParseEmailConfirmationToken(token)
	assert.ErrorIs(t, err, ErrExpiredConfirmationToken)
}

func TestEmailConfirmationToken_RejectsTamperingAndOtherSecrets(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	token, err := GenerateEmailConfirmationToken(uuid.New(), "a@b.co", time.Now())
	require.NoError(t, err)

	_, _, err = ParseEmailConfirmationToken(token + "x")
	assert.ErrorIs(t, err, ErrInvalidConfirmationToken)

	_, _, err = ParseEmailConfirmationToken("not-a-token")
	assert.ErrorIs(t, err, ErrInvalidConfirmationToken)

	t.Setenv("JWT_TOKEN_SECRET", "other-secret")
	_, _, err = ParseEmailConfirmationToken(token)
	assert.ErrorIs(t, err, ErrInvalidConfirmationToken)
}

// A confirmation token travels in an email: it must never work as an API
// auth token, and an auth token must never confirm an email.
func TestEmailConfirmationToken_IsNotInterchangeableWithAuthTokens(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	id := uuid.New()

	confirm, err := GenerateEmailConfirmationToken(id, "a@b.co", time.Now())
	require.NoError(t, err)
	_, err = GetUserClaimsFromToken(confirm)
	assert.Error(t, err, "confirmation token must not authenticate API calls")

	auth, _, err := GenerateAuthTokenPairs(id, "a@b.co", "client", false, false)
	require.NoError(t, err)
	_, _, err = ParseEmailConfirmationToken(auth)
	assert.ErrorIs(t, err, ErrInvalidConfirmationToken, "auth token must not confirm an email")
}
