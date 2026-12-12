package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// TestServerTimeouts_AllowLargeUploads guards against regressing the HTTP server
// timeouts back to values too small for large chat-video uploads. The
// /messages/with-attachment and /upload-asset handlers stream the whole file to
// object storage synchronously, and Go's WriteTimeout bounds that entire request
// for HTTP/1.x. When it was 30s, uploads that took longer than ~30s to reach
// object storage (roughly 130MB+) had their connection closed mid-flight, which
// surfaced to clients as a 502 from nginx.
func TestServerTimeouts_AllowLargeUploads(t *testing.T) {
	// nginx caps request bodies at 200MB (client_max_body_size).
	const maxUploadBytes = 200 * 1024 * 1024
	// Deliberately pessimistic sustained throughput to object storage.
	const minThroughputBytesPerSec = 2 * 1024 * 1024                                 // 2 MB/s
	required := time.Duration(maxUploadBytes/minThroughputBytesPerSec) * time.Second // 100s

	assert.GreaterOrEqual(t, serverWriteTimeout, required,
		"WriteTimeout must cover a max-size (200MB) synchronous upload to object storage")
	assert.GreaterOrEqual(t, serverReadTimeout, required,
		"ReadTimeout must cover reading a max-size (200MB) request body")
	// Header read stays short so slowloris protection is preserved.
	assert.LessOrEqual(t, serverReadHeaderTimeout, 30*time.Second,
		"ReadHeaderTimeout should stay short to guard against slowloris")
}

func TestSetupRouter_CORS(t *testing.T) {
	tests := []struct {
		name           string
		env            string
		origin         string
		allowedOrigins string
		expectedStatus int
	}{
		{
			name:           "Local environment allows any origin",
			env:            "local",
			origin:         "http://malicious.com",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Production allows only whitelisted origins",
			env:            "production",
			origin:         "http://frontend.com",
			allowedOrigins: "http://frontend.com,http://admin.com",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Production blocks unwhitelisted origins",
			env:            "production",
			origin:         "http://malicious.com",
			allowedOrigins: "http://frontend.com,http://admin.com",
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tt.env)
			t.Setenv("CORS_ALLOWED_ORIGINS", tt.allowedOrigins)
			t.Setenv("JWT_TOKEN_SECRET", "test-secret")

			app := &App{
				env:    tt.env,
				logger: &testLogger{},
			}
			e := setupRouter(app, nil, nil)

			req := httptest.NewRequest(http.MethodOptions, "/health", http.NoBody)
			req.Header.Set(echo.HeaderOrigin, tt.origin)
			req.Header.Set(echo.HeaderAccessControlRequestMethod, http.MethodGet)
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			switch {
			case tt.env == "local":
				assert.Equal(t, "*", rec.Header().Get(echo.HeaderAccessControlAllowOrigin))
			case tt.expectedStatus == http.StatusOK:
				assert.Equal(t, tt.origin, rec.Header().Get(echo.HeaderAccessControlAllowOrigin))
			default:
				assert.Empty(t, rec.Header().Get(echo.HeaderAccessControlAllowOrigin))
			}
		})
	}
}

func TestSetupRouter_RateLimiting(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	app := &App{
		env:        "local",
		logger:     &testLogger{},
		accountSvc: &mockAccountService{},
	}
	e := setupRouter(app, nil, nil)

	// The /api/v1/accounts/login route has a limit of 20 req/min
	// We'll send 21 requests and expect the 21st to be rate limited (429)
	for i := 0; i < 21; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/accounts/login", strings.NewReader(`{"email":"test@test.com","password":"password"}`))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if i < 20 {
			assert.NotEqual(t, http.StatusTooManyRequests, rec.Code, "Request %d should not be rate limited", i+1)
		} else {
			assert.Equal(t, http.StatusTooManyRequests, rec.Code, "Request 21 should be rate limited")
		}
	}
}

func TestSetupRouter_PanicRecovery(t *testing.T) {
	t.Setenv("JWT_TOKEN_SECRET", "test-secret")
	app := &App{
		env:    "local",
		logger: &testLogger{},
	}
	e := setupRouter(app, nil, nil)

	e.GET("/panic", func(c echo.Context) error {
		panic("something went wrong")
	})

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	tokenStr, err := token.SignedString([]byte("test-secret"))
	assert.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/panic", http.NoBody)
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+tokenStr)
	rec := httptest.NewRecorder()

	assert.NotPanics(t, func() {
		e.ServeHTTP(rec, req)
	})
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

// Minimal logger for testing
type testLogger struct{}

func (l *testLogger) InfoContext(ctx context.Context, msg string, fields ...zap.Field)  {}
func (l *testLogger) WarnContext(ctx context.Context, msg string, fields ...zap.Field)  {}
func (l *testLogger) ErrorContext(ctx context.Context, msg string, fields ...zap.Field) {}
func (l *testLogger) DebugContext(ctx context.Context, msg string, fields ...zap.Field) {}
func (l *testLogger) Info(msg string, fields ...zap.Field)                              {}
func (l *testLogger) Warn(msg string, fields ...zap.Field)                              {}
func (l *testLogger) Error(msg string, fields ...zap.Field)                             {}
func (l *testLogger) Debug(msg string, fields ...zap.Field)                             {}
func (l *testLogger) With(fields ...zap.Field) logging.UnifiedLogger                    { return l }

// Stubs for interfaces
type mockAccountService struct{ interfaces.AccountService }

func (m *mockAccountService) Login(ctx context.Context, cmd *commands.LoginCommand) (*commands.LoginResult, error) {
	return &commands.LoginResult{}, nil
}
