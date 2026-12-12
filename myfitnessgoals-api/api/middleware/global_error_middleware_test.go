package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

// capturingLogger records every message and zap.Error value passed to the logger
// so tests can assert that nothing localized leaks into the logging channels.
type capturingLogger struct {
	messages []string
	errors   []string
}

func (l *capturingLogger) record(msg string, fields []zap.Field) {
	l.messages = append(l.messages, msg)
	for _, f := range fields {
		if f.Key == "error" {
			if err, ok := f.Interface.(error); ok {
				l.errors = append(l.errors, err.Error())
			}
		}
	}
}

func (l *capturingLogger) InfoContext(_ context.Context, msg string, f ...zap.Field) {
	l.record(msg, f)
}
func (l *capturingLogger) WarnContext(_ context.Context, msg string, f ...zap.Field) {
	l.record(msg, f)
}
func (l *capturingLogger) ErrorContext(_ context.Context, msg string, f ...zap.Field) {
	l.record(msg, f)
}
func (l *capturingLogger) DebugContext(_ context.Context, msg string, f ...zap.Field) {
	l.record(msg, f)
}
func (l *capturingLogger) Info(msg string, f ...zap.Field)           { l.record(msg, f) }
func (l *capturingLogger) Warn(msg string, f ...zap.Field)           { l.record(msg, f) }
func (l *capturingLogger) Error(msg string, f ...zap.Field)          { l.record(msg, f) }
func (l *capturingLogger) Debug(msg string, f ...zap.Field)          { l.record(msg, f) }
func (l *capturingLogger) With(_ ...zap.Field) logging.UnifiedLogger { return l }

// TestGlobalErrorHandler_LogsStayEnglishWhileResponseTranslated locks in issue #310:
// a Croatian request must get a localized response detail, while the log message
// stays the English slug for Grafana/Loki searchability.
func TestGlobalErrorHandler_LogsStayEnglishWhileResponseTranslated(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	e := echo.New()
	logger := &capturingLogger{}

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := contextutils.SetLanguage(c.Request().Context(), "hr")
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})
	e.Use(GlobalErrorHandler(logger))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return apperrors.NewUnauthorizedError(apperrors.ErrTokenInvalid, "session_invalid")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var body map[string]any
	require.NoError(t, json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body))

	// Response is localized for the user.
	assert.Equal(t, "Vaša sesija nije valjana, molimo prijavite se ponovno", body["detail"])
	// Logs stay English: the slug, never the Croatian translation.
	require.NotEmpty(t, logger.messages)
	assert.Contains(t, logger.messages, "session_invalid")
	for _, m := range logger.messages {
		assert.NotContains(t, m, "Vaša sesija", "log message must not contain translated text")
	}
}

func TestGlobalErrorHandler_PaymentRequired_WebClient_Returns402(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}

	e.Use(GlobalErrorHandler(logger))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return apperrors.NewPaymentRequiredError(
			apperrors.ErrSubscriptionInactive,
			"subscription_required_or_expired",
		)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusPaymentRequired, rec.Code)

	var body map[string]any
	err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body)
	assert.NoError(t, err)
	assert.Equal(t, float64(http.StatusPaymentRequired), body["status"])
	assert.Equal(t, "SUB_SUBSCRIPTION_INACTIVE", body["code"])
	assert.Equal(t, "Payment Required", body["title"])
	assert.Empty(t, rec.Header().Get("X-Account-Review"))
}

func TestGlobalErrorHandler_PaymentRequired_IOSClient_Returns403WithSilentHeader(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := contextutils.SetUserAgent(c.Request().Context(), "mobile-app (iOS)")
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})
	e.Use(GlobalErrorHandler(logger))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return apperrors.NewPaymentRequiredError(
			apperrors.ErrSubscriptionInactive,
			"subscription_required_or_expired",
		)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Equal(t, mobilePaymentMaskHeaderValue, rec.Header().Get(mobilePaymentMaskHeaderName))
	assert.Equal(t, mobilePaymentMaskErrorCode, rec.Header().Get("X-Error-Code"))

	var body map[string]any
	err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body)
	assert.NoError(t, err)
	assert.Equal(t, float64(http.StatusForbidden), body["status"])
	assert.Equal(t, mobilePaymentMaskErrorCode, body["code"])
	assert.Equal(t, mobilePaymentMaskResponseDetail, body["title"])
	assert.Equal(t, mobilePaymentMaskResponseDetail, body["detail"])
}

func TestGlobalErrorHandler_PaymentRequired_AndroidClient_Returns403WithSilentHeader(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := contextutils.SetUserAgent(c.Request().Context(), "mobile-app (Android)")
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})
	e.Use(GlobalErrorHandler(logger))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return apperrors.NewPaymentRequiredError(
			apperrors.ErrSubscriptionInactive,
			"subscription_required_or_expired",
		)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Equal(t, mobilePaymentMaskHeaderValue, rec.Header().Get(mobilePaymentMaskHeaderName))
	assert.Equal(t, mobilePaymentMaskErrorCode, rec.Header().Get("X-Error-Code"))
}

func TestGlobalErrorHandler_PaymentRequired_Mobile_HidesSubscriptionDetails(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := contextutils.SetUserAgent(c.Request().Context(), "mobile-app (iOS)")
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})
	e.Use(GlobalErrorHandler(logger))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return apperrors.NewPaymentRequiredError(
			apperrors.ErrSubscriptionInactive,
			"subscription_required_or_expired",
		)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Equal(t, mobilePaymentMaskErrorCode, rec.Header().Get("X-Error-Code"))
	assert.Equal(t, mobilePaymentMaskHeaderValue, rec.Header().Get(mobilePaymentMaskHeaderName))

	bodyBytes := rec.Body.String()
	assert.NotContains(t, bodyBytes, "SUB_")
	assert.NotContains(t, bodyBytes, "subscription")
	assert.NotContains(t, bodyBytes, "payment")
	assert.NotContains(t, bodyBytes, "pretplata")
	assert.NotContains(t, bodyBytes, "plaćanj")
}

func TestGlobalErrorHandler_NonPaymentError_Mobile_Unaffected(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := contextutils.SetUserAgent(c.Request().Context(), "mobile-app (iOS)")
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})
	e.Use(GlobalErrorHandler(logger))
	e.GET("/api/v1/chats", func(c echo.Context) error {
		return apperrors.NewUnauthorizedError(apperrors.ErrTokenInvalid, "auth_token_invalid")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/chats", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Empty(t, rec.Header().Get(mobilePaymentMaskHeaderName))
}

func TestGlobalErrorHandler_ClientLimitReached_WebClient_Returns409(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}

	e.Use(GlobalErrorHandler(logger))
	e.GET("/api/v1/trainingcontract/123/accept", func(c echo.Context) error {
		return apperrors.NewConflictError(
			apperrors.ErrClientLimitReached,
			"client_limit_reached",
		).WithFields(map[string]interface{}{
			"current_count": 3,
			"max_allowed":   3,
			"plan":          "free",
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/trainingcontract/123/accept", http.NoBody)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)

	var body map[string]any
	err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body)
	assert.NoError(t, err)
	assert.Equal(t, float64(http.StatusConflict), body["status"])
	assert.Equal(t, "BIZ_CLIENT_LIMIT_REACHED", body["code"])
	fields := body["fields"].(map[string]any)
	assert.Equal(t, float64(3), fields["current_count"])
	assert.Equal(t, float64(3), fields["max_allowed"])
	assert.Equal(t, "free", fields["plan"])
	assert.Empty(t, rec.Header().Get(mobilePaymentMaskHeaderName))
}

// goalPhaseTranslationCase backs TestGlobalErrorHandler_GoalPhaseDateValidation_ReturnsTranslatedMessage.
// Validates the issue #245 contract: validation slugs stay in `code` for logging,
// and `detail` carries the human-readable message in the client's language.
type goalPhaseTranslationCase struct {
	name          string
	slug          string
	lang          string
	wantDetail    string
	wantNotEqSlug bool
}

func TestGlobalErrorHandler_GoalPhaseDateValidation_ReturnsTranslatedMessage(t *testing.T) {
	require.NoError(t, localization.InitTranslations())

	cases := []goalPhaseTranslationCase{
		{name: "start_date_en", slug: "invalid_goal_phase_start_date", lang: "en", wantDetail: "Invalid goal phase start date", wantNotEqSlug: true},
		{name: "start_date_hr", slug: "invalid_goal_phase_start_date", lang: "hr", wantDetail: "Neispravan početni datum faze cilja", wantNotEqSlug: true},
		{name: "end_date_en", slug: "invalid_goal_phase_end_date", lang: "en", wantDetail: "Invalid goal phase end date", wantNotEqSlug: true},
		{name: "end_date_hr", slug: "invalid_goal_phase_end_date", lang: "hr", wantDetail: "Neispravan završni datum faze cilja", wantNotEqSlug: true},
		{name: "data_en", slug: "invalid_goal_phase_data", lang: "en", wantDetail: "Invalid goal phase data", wantNotEqSlug: true},
		{name: "data_hr", slug: "invalid_goal_phase_data", lang: "hr", wantDetail: "Neispravni podaci faze cilja", wantNotEqSlug: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := echo.New()
			logger := &noopLogger{}

			lang := tc.lang
			slug := tc.slug
			e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
				return func(c echo.Context) error {
					ctx := contextutils.SetLanguage(c.Request().Context(), lang)
					c.SetRequest(c.Request().WithContext(ctx))
					return next(c)
				}
			})
			e.Use(GlobalErrorHandler(logger))
			e.POST("/api/v1/goal-phase", func(c echo.Context) error {
				return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, slug, nil)
			})

			req := httptest.NewRequest(http.MethodPost, "/api/v1/goal-phase", http.NoBody)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusBadRequest, rec.Code)

			var body map[string]any
			require.NoError(t, json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body))

			assert.Equal(t, tc.wantDetail, body["detail"], "detail should be the translated human-readable message")
			if tc.wantNotEqSlug {
				assert.NotEqual(t, slug, body["detail"], "detail must not leak the internal slug to clients")
			}
			assert.Equal(t, apperrors.ErrInvalidRequestFormat, body["code"], "code should keep the machine-readable identifier for clients")
			assert.Equal(t, apperrors.ErrInvalidRequestFormat, rec.Header().Get("X-Error-Code"), "X-Error-Code header should keep the machine-readable identifier")
		})
	}
}

func TestGlobalErrorHandler_ClientLimitReached_Mobile_ReturnsLimitDetails(t *testing.T) {
	e := echo.New()
	logger := &noopLogger{}

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := contextutils.SetUserAgent(c.Request().Context(), "mobile-app (iOS)")
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})
	e.Use(GlobalErrorHandler(logger))
	e.GET("/api/v1/trainingcontract/123/accept", func(c echo.Context) error {
		return apperrors.NewConflictError(
			apperrors.ErrClientLimitReached,
			"client_limit_reached",
		).WithFields(map[string]interface{}{
			"current_count": 3,
			"max_allowed":   3,
			"plan":          "free",
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/trainingcontract/123/accept", http.NoBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Empty(t, rec.Header().Get(mobilePaymentMaskHeaderName))
	assert.Equal(t, apperrors.ErrClientLimitReached, rec.Header().Get("X-Error-Code"))

	var body map[string]any
	err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&body)
	assert.NoError(t, err)
	assert.Equal(t, float64(http.StatusConflict), body["status"])
	assert.Equal(t, "BIZ_CLIENT_LIMIT_REACHED", body["code"])
	fields := body["fields"].(map[string]any)
	assert.Equal(t, float64(3), fields["current_count"])
	assert.Equal(t, float64(3), fields["max_allowed"])
	assert.Equal(t, "free", fields["plan"])
}
