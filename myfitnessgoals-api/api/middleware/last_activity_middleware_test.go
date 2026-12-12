package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/utils"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLastActivityMiddleware covers the orchestration around the throttle: which
// callers are tracked, which routes are skipped, and that the per-account throttle
// gates the (async, fire-and-forget) write. The throttle math itself is covered in
// activity_throttle_test.go.
func TestLastActivityMiddleware(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret-activity")

	clientID := uuid.New()
	clientToken, err := utils.GenerateAuthToken(clientID, "c@example.com", entities.ClientAccount, false)
	require.NoError(t, err)
	trainerID := uuid.New()
	trainerToken, err := utils.GenerateAuthToken(trainerID, "t@example.com", entities.TrainerAccount, false)
	require.NoError(t, err)
	adminToken, err := utils.GenerateAuthToken(uuid.New(), "a@example.com", entities.AdminAccount, false)
	require.NoError(t, err)

	e := echo.New()

	newHandler := func(repo *languageSyncAccountRepoStub) echo.HandlerFunc {
		return LastActivityMiddleware(repo)(func(c echo.Context) error { return c.NoContent(http.StatusOK) })
	}
	fire := func(t *testing.T, h echo.HandlerFunc, method, path, auth string) {
		t.Helper()
		req := httptest.NewRequest(method, path, http.NoBody)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		require.NoError(t, h(e.NewContext(req, httptest.NewRecorder())))
	}
	// awaitWrite waits briefly for the fire-and-forget goroutine to dispatch its write.
	awaitWrite := func(repo *languageSyncAccountRepoStub) (uuid.UUID, bool) {
		select {
		case id := <-repo.lastActive:
			return id, true
		case <-time.After(300 * time.Millisecond):
			return uuid.Nil, false
		}
	}

	t.Run("client request writes last_active_at for that account", func(t *testing.T) {
		repo := &languageSyncAccountRepoStub{lastActive: make(chan uuid.UUID, 4)}
		fire(t, newHandler(repo), http.MethodGet, "/api/v1/clients/me", clientToken)
		id, wrote := awaitWrite(repo)
		require.True(t, wrote, "client activity should write last_active_at")
		assert.Equal(t, clientID, id)
	})

	t.Run("trainer request writes last_active_at for that account", func(t *testing.T) {
		repo := &languageSyncAccountRepoStub{lastActive: make(chan uuid.UUID, 4)}
		fire(t, newHandler(repo), http.MethodGet, "/api/v1/trainingcontract", trainerToken)
		id, wrote := awaitWrite(repo)
		require.True(t, wrote)
		assert.Equal(t, trainerID, id)
	})

	t.Run("admin token is not tracked", func(t *testing.T) {
		repo := &languageSyncAccountRepoStub{lastActive: make(chan uuid.UUID, 4)}
		fire(t, newHandler(repo), http.MethodGet, "/api/v1/admin/clients", adminToken)
		_, wrote := awaitWrite(repo)
		assert.False(t, wrote, "admins have no tracked last_active_at")
	})

	t.Run("anonymous request is not tracked", func(t *testing.T) {
		repo := &languageSyncAccountRepoStub{lastActive: make(chan uuid.UUID, 4)}
		fire(t, newHandler(repo), http.MethodPost, "/api/v1/accounts/login", "")
		_, wrote := awaitWrite(repo)
		assert.False(t, wrote)
	})

	t.Run("noise routes are skipped", func(t *testing.T) {
		for _, path := range []string{"/health", "/api/v1/accounts/fcmtoken", "/api/v1/images/abc.jpg"} {
			repo := &languageSyncAccountRepoStub{lastActive: make(chan uuid.UUID, 4)}
			fire(t, newHandler(repo), http.MethodGet, path, clientToken)
			_, wrote := awaitWrite(repo)
			assert.Falsef(t, wrote, "route %s should be skipped", path)
		}
	})

	t.Run("second request within the throttle window is skipped", func(t *testing.T) {
		repo := &languageSyncAccountRepoStub{lastActive: make(chan uuid.UUID, 4)}
		h := newHandler(repo) // one middleware instance → one shared throttle

		fire(t, h, http.MethodGet, "/api/v1/clients/me", clientToken)
		_, wrote1 := awaitWrite(repo)
		require.True(t, wrote1, "first request writes")

		fire(t, h, http.MethodGet, "/api/v1/clients/me", clientToken)
		_, wrote2 := awaitWrite(repo)
		assert.False(t, wrote2, "second request within 15m window is throttled")
	})
}
