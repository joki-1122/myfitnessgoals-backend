package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type noopLogger struct{}

func (l *noopLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *noopLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *noopLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *noopLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *noopLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *noopLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *noopLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *noopLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *noopLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

type stubSubscriptionService struct {
	isActive bool
	err      error
	called   bool
}

func (s *stubSubscriptionService) Create(_ context.Context, _ *commands.CreateSubscriptionCommand) (*string, error) {
	return nil, nil
}

func (s *stubSubscriptionService) GetPlans(_ context.Context) (any, error) {
	return nil, nil
}

func (s *stubSubscriptionService) ProcessWebhook(_ context.Context, _ []byte, _ string) error {
	return nil
}

func (s *stubSubscriptionService) CheckIsSubscriptionActive(_ context.Context) (bool, error) {
	s.called = true
	return s.isActive, s.err
}

func (s *stubSubscriptionService) GetPlanForTrainer(_ context.Context, _ uuid.UUID) (string, error) {
	return "free", nil
}

func (s *stubSubscriptionService) GetTrainerClientLimit(_ context.Context) (*dtos.TrainerClientLimitDTO, error) {
	return nil, nil
}

func (s *stubSubscriptionService) GetSubscriptionStatus(_ context.Context) (*dtos.SubscriptionStatusDTO, error) {
	return nil, nil
}

func (s *stubSubscriptionService) InvalidateSubscriptionCache(_ context.Context, _ uuid.UUID) {}

func TestRequireSubscription_TrainerWithoutSubscription_ReturnsTrue(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}
	subSvc := &stubSubscriptionService{isActive: true}

	e.Use(GlobalErrorHandler(logger))
	e.Use(RequireSubscription(logger, subSvc))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, subSvc.called)
}

func TestRequireSubscription_ServiceErrorReturns500ProblemDetails(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}
	subSvc := &stubSubscriptionService{err: errors.New("db down")}

	e.Use(GlobalErrorHandler(logger))
	e.Use(RequireSubscription(logger, subSvc))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Equal(t, ProblemDetailsContentType, rec.Header().Get(echo.HeaderContentType))

	var body map[string]any
	err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body)
	assert.NoError(t, err)
	assert.Equal(t, "EXT_INTERNAL_ERROR", body["code"])
	assert.Equal(t, float64(http.StatusInternalServerError), body["status"])
	assert.True(t, subSvc.called)
}

func TestRequireSubscription_ActiveProceeds(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}
	subSvc := &stubSubscriptionService{isActive: true}

	e.Use(GlobalErrorHandler(logger))
	e.Use(RequireSubscription(logger, subSvc))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, subSvc.called)
}

func TestRequireSubscription_AppErrorPreserved(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}
	subSvc := &stubSubscriptionService{
		err: apperrors.NewUnauthorizedError(apperrors.ErrTokenInvalid, "auth_token_invalid"),
	}

	e.Use(GlobalErrorHandler(logger))
	e.Use(RequireSubscription(logger, subSvc))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, ProblemDetailsContentType, rec.Header().Get(echo.HeaderContentType))

	var body map[string]any
	err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body)
	assert.NoError(t, err)
	assert.Equal(t, "AUTH_TOKEN_INVALID", body["code"])
	assert.Equal(t, float64(http.StatusUnauthorized), body["status"])
	assert.True(t, subSvc.called)
}

func TestRequireSubscription_SkipRouteBypassesCheck(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}
	subSvc := &stubSubscriptionService{isActive: false}

	e.Use(GlobalErrorHandler(logger))
	e.Use(RequireSubscription(logger, subSvc))
	e.GET("/api/v1/subscriptions/plans", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/plans", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.False(t, subSvc.called)
}

func TestRequireSubscription_StatusRouteBypassesCheck(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}
	subSvc := &stubSubscriptionService{isActive: false}

	e.Use(GlobalErrorHandler(logger))
	e.Use(RequireSubscription(logger, subSvc))
	e.GET("/api/v1/subscriptions/status", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/status", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.False(t, subSvc.called)
}

func TestRequireSubscription_TrainerMeRouteBypassesCheck(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}
	subSvc := &stubSubscriptionService{isActive: false}

	e.Use(GlobalErrorHandler(logger))
	e.Use(RequireSubscription(logger, subSvc))
	e.GET("/api/v1/trainers/me", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/trainers/me", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.False(t, subSvc.called)
}

func TestRequireSubscription_AffiliateRouteBypassesCheck(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}
	subSvc := &stubSubscriptionService{isActive: false}

	e.Use(GlobalErrorHandler(logger))
	e.Use(RequireSubscription(logger, subSvc))
	e.GET("/api/v1/affiliates/me", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/affiliates/me", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.False(t, subSvc.called)
}
