package errors

import (
	"context"
	"errors"
	"testing"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
)

// mockLogger implements logging.UnifiedLogger for testing
type mockLogger struct{}

func (m *mockLogger) InfoContext(ctx context.Context, msg string, fields ...zap.Field)  {}
func (m *mockLogger) WarnContext(ctx context.Context, msg string, fields ...zap.Field)  {}
func (m *mockLogger) ErrorContext(ctx context.Context, msg string, fields ...zap.Field) {}
func (m *mockLogger) DebugContext(ctx context.Context, msg string, fields ...zap.Field) {}
func (m *mockLogger) Info(msg string, fields ...zap.Field)                              {}
func (m *mockLogger) Warn(msg string, fields ...zap.Field)                              {}
func (m *mockLogger) Error(msg string, fields ...zap.Field)                             {}
func (m *mockLogger) Debug(msg string, fields ...zap.Field)                             {}
func (m *mockLogger) With(fields ...zap.Field) logging.UnifiedLogger                    { return m }

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		appError *AppError
		want     string
	}{
		{
			name: "error without cause",
			appError: &AppError{
				Message: "validation failed",
			},
			want: "validation failed",
		},
		{
			name: "error with cause",
			appError: &AppError{
				Message: "database operation failed",
				Cause:   errors.New("connection timeout"),
			},
			want: "database operation failed: connection timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.appError.Error()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAppError_Unwrap(t *testing.T) {
	cause := errors.New("original error")
	appErr := &AppError{
		Message: "wrapped error",
		Cause:   cause,
	}

	unwrapped := appErr.Unwrap()
	assert.Equal(t, cause, unwrapped)
}

func TestAppError_ToHTTPStatus(t *testing.T) {
	appErr := &AppError{HTTPStatus: 404}
	assert.Equal(t, 404, appErr.ToHTTPStatus())
}

func TestAppError_ResponseMessage(t *testing.T) {
	t.Run("falls back to Message when not translated", func(t *testing.T) {
		appErr := &AppError{Message: "session_invalid"}
		assert.Equal(t, "session_invalid", appErr.ResponseMessage())
	})

	t.Run("prefers DisplayMessage once translated", func(t *testing.T) {
		appErr := &AppError{
			Message:        "session_invalid",
			DisplayMessage: "Vaša sesija nije valjana, molimo prijavite se ponovno",
		}
		assert.Equal(t, "Vaša sesija nije valjana, molimo prijavite se ponovno", appErr.ResponseMessage())
	})
}

// TestAppError_LogChannelsStayEnglish guards the core invariant: translating the
// user-facing copy must never change what logging sees. Error() (used by zap.Error)
// and Message (used by AppError.Log) must remain English after DisplayMessage is set.
func TestAppError_LogChannelsStayEnglish(t *testing.T) {
	appErr := &AppError{
		Code:           ErrTokenInvalid,
		Type:           UnauthorizedError,
		Message:        "session_invalid",
		DisplayMessage: "Vaša sesija nije valjana, molimo prijavite se ponovno",
	}

	assert.Equal(t, "session_invalid", appErr.Message, "log message must stay English")
	assert.Equal(t, "session_invalid", appErr.Error(), "zap.Error must emit the English message")
	// Response, on the other hand, must be localized.
	assert.Equal(t, "Vaša sesija nije valjana, molimo prijavite se ponovno", appErr.ToProblemDetails("req-1", "/x").Detail)
}

func TestAppError_ToGRPCCode(t *testing.T) {
	tests := []struct {
		name     string
		errType  ErrorType
		wantCode codes.Code
	}{
		{"validation error", ValidationError, codes.InvalidArgument},
		{"not found error", NotFoundError, codes.NotFound},
		{"unauthorized error", UnauthorizedError, codes.Unauthenticated},
		{"forbidden error", ForbiddenError, codes.PermissionDenied},
		{"conflict error", ConflictError, codes.AlreadyExists},
		{"payment required error", PaymentRequiredError, codes.FailedPrecondition},
		{"internal error", InternalError, codes.Internal},
		{"external service error", ExternalServiceError, codes.Unavailable},
		{"unknown error type", ErrorType("UNKNOWN"), codes.Unknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appErr := &AppError{Type: tt.errType}
			assert.Equal(t, tt.wantCode, appErr.ToGRPCCode())
		})
	}
}

func TestAppError_ToJSON(t *testing.T) {
	tests := []struct {
		name      string
		appError  *AppError
		requestID string
		want      map[string]interface{}
	}{
		{
			name: "error without fields",
			appError: &AppError{
				Code:    "AUTH_INVALID_CREDENTIALS",
				Type:    UnauthorizedError,
				Message: "Invalid credentials",
			},
			requestID: "req-123",
			want: map[string]interface{}{
				"error": map[string]interface{}{
					"code":       "AUTH_INVALID_CREDENTIALS",
					"type":       "UNAUTHORIZED",
					"message":    "Invalid credentials",
					"request_id": "req-123",
				},
			},
		},
		{
			name: "error with validation fields",
			appError: &AppError{
				Code:    "VAL_INVALID_EMAIL",
				Type:    ValidationError,
				Message: "Invalid email format",
				Fields: map[string]interface{}{
					"email": "test@invalid",
				},
			},
			requestID: "req-456",
			want: map[string]interface{}{
				"error": map[string]interface{}{
					"code":       "VAL_INVALID_EMAIL",
					"type":       "VALIDATION_ERROR",
					"message":    "Invalid email format",
					"request_id": "req-456",
					"fields": map[string]interface{}{
						"email": "test@invalid",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.appError.ToJSON(tt.requestID)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAppError_Log(t *testing.T) {
	logger := &mockLogger{}

	tests := []struct {
		name     string
		appError *AppError
	}{
		{
			name: "internal error logs at error level",
			appError: &AppError{
				Code:       "EXT_DATABASE_ERROR",
				Type:       InternalError,
				Message:    "Database connection failed",
				HTTPStatus: 500,
			},
		},
		{
			name: "validation error logs at warn level",
			appError: &AppError{
				Code:       "VAL_INVALID_EMAIL",
				Type:       ValidationError,
				Message:    "Invalid email format",
				HTTPStatus: 400,
			},
		},
		{
			name: "unauthorized error logs at info level",
			appError: &AppError{
				Code:       "AUTH_TOKEN_EXPIRED",
				Type:       UnauthorizedError,
				Message:    "Token has expired",
				HTTPStatus: 401,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			// Should not panic
			assert.NotPanics(t, func() {
				tt.appError.Log(ctx, logger)
			})
		})
	}
}

func TestAppError_WithContext(t *testing.T) {
	appErr := &AppError{Message: "test error"}
	result := appErr.WithContext("operation", "create_user")

	assert.Equal(t, appErr, result) // Returns same instance (fluent API)
	assert.Equal(t, "create_user", appErr.context["operation"])
}

func TestAppError_WithUserID(t *testing.T) {
	appErr := &AppError{Message: "test error"}
	userID := uuid.New()
	result := appErr.WithUserID(userID)

	assert.Equal(t, appErr, result)
	assert.Equal(t, userID.String(), appErr.context["user_id"])
}

func TestAppError_WithResourceID(t *testing.T) {
	appErr := &AppError{Message: "test error"}
	resourceID := uuid.New()
	result := appErr.WithResourceID(resourceID)

	assert.Equal(t, appErr, result)
	assert.Equal(t, resourceID.String(), appErr.context["resource_id"])
}

func TestAppError_WithCause(t *testing.T) {
	appErr := &AppError{Message: "test error"}
	cause := errors.New("root cause")
	result := appErr.WithCause(cause)

	assert.Equal(t, appErr, result)
	assert.Equal(t, cause, appErr.Cause)
}

func TestAppError_FluentChaining(t *testing.T) {
	userID := uuid.New()
	cause := errors.New("database error")

	appErr := NewInternalError(ErrDatabaseError, "Failed to save user", cause).
		WithUserID(userID).
		WithContext("operation", "create").
		WithContext("table", "users")

	assert.Equal(t, ErrDatabaseError, appErr.Code)
	assert.Equal(t, InternalError, appErr.Type)
	assert.Equal(t, 500, appErr.HTTPStatus)
	assert.Equal(t, cause, appErr.Cause)
	assert.Equal(t, userID.String(), appErr.context["user_id"])
	assert.Equal(t, "create", appErr.context["operation"])
	assert.Equal(t, "users", appErr.context["table"])
}

func TestErrorType_Constants(t *testing.T) {
	// Verify all error types are defined
	assert.Equal(t, ErrorType("VALIDATION_ERROR"), ValidationError)
	assert.Equal(t, ErrorType("NOT_FOUND"), NotFoundError)
	assert.Equal(t, ErrorType("UNAUTHORIZED"), UnauthorizedError)
	assert.Equal(t, ErrorType("FORBIDDEN"), ForbiddenError)
	assert.Equal(t, ErrorType("CONFLICT"), ConflictError)
	assert.Equal(t, ErrorType("PAYMENT_REQUIRED"), PaymentRequiredError)
	assert.Equal(t, ErrorType("INTERNAL_ERROR"), InternalError)
	assert.Equal(t, ErrorType("EXTERNAL_SERVICE_ERROR"), ExternalServiceError)
}
