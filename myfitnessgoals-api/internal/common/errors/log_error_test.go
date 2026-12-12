package errors

import (
	"context"
	stderrors "errors"
	"testing"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// recordingLogger captures the level and message of the last context log call so
// tests can assert the severity chosen by LogError.
type recordingLogger struct {
	logging.UnifiedLogger
	level  string
	msg    string
	fields []zap.Field
}

func (r *recordingLogger) WarnContext(ctx context.Context, msg string, fields ...zap.Field) {
	r.level = "warn"
	r.msg = msg
	r.fields = fields
}

func (r *recordingLogger) ErrorContext(ctx context.Context, msg string, fields ...zap.Field) {
	r.level = "error"
	r.msg = msg
	r.fields = fields
}

func TestIsClientError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"validation", NewValidationError(ErrInvalidWeight, "weight_validation", nil), true},
		{"unauthorized", NewUnauthorizedError(ErrTokenInvalid, "session_invalid"), true},
		{"forbidden", NewForbiddenError(ErrTrainerOnlyAction, "trainer_only_action"), true},
		{"not_found", NewNotFoundError(ErrClientNotFound, "client_not_found"), true},
		{"conflict", NewConflictError(ErrDuplicateEmail, "duplicate_email"), true},
		{"payment_required", NewPaymentRequiredError(ErrSubscriptionInactive, "subscription_required"), true},
		{"internal", NewInternalError(ErrDatabaseError, "db_error", stderrors.New("boom")), false},
		{"external", NewExternalServiceError(ErrStripeError, "stripe_error", stderrors.New("boom")), false},
		{"plain_error", stderrors.New("boom"), false},
		{"nil", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsClientError(tt.err))
		})
	}
}

func TestLogError_ClientErrorsLogAtWarn(t *testing.T) {
	logger := &recordingLogger{}
	err := NewForbiddenError(ErrTrainerOnlyAction, "trainer_only_action")

	LogError(context.Background(), logger, "Failed to get current trainer", err)

	assert.Equal(t, "warn", logger.level)
	assert.Equal(t, "Failed to get current trainer", logger.msg)
}

func TestLogError_SystemFaultsLogAtError(t *testing.T) {
	logger := &recordingLogger{}
	err := NewInternalError(ErrDatabaseError, "db_error", stderrors.New("connection refused"))

	LogError(context.Background(), logger, "Failed to fetch routine", err)

	assert.Equal(t, "error", logger.level)
}

func TestLogError_NonAppErrorLogsAtError(t *testing.T) {
	logger := &recordingLogger{}

	LogError(context.Background(), logger, "Unexpected failure", stderrors.New("boom"))

	assert.Equal(t, "error", logger.level)
}

func TestLogError_PreservesCallerFields(t *testing.T) {
	logger := &recordingLogger{}
	err := NewUnauthorizedError(ErrTokenInvalid, "session_invalid")

	LogError(context.Background(), logger, "Subscription check failed", err,
		zap.String("path", "/api/v1/sync/trainers"))

	// caller field + zap.Error + error_code + error_type
	assert.Len(t, logger.fields, 4)
	assert.Equal(t, "warn", logger.level)
}

func TestLogError_AttachesErrorCodeAndType(t *testing.T) {
	logger := &recordingLogger{}
	err := NewForbiddenError(ErrTrainerOnlyAction, "trainer_only_action")

	LogError(context.Background(), logger, "Failed to get current trainer", err)

	fields := map[string]string{}
	for _, f := range logger.fields {
		if f.Type == zapcore.StringType {
			fields[f.Key] = f.String
		}
	}
	assert.Equal(t, ErrTrainerOnlyAction, fields["error_code"])
	assert.Equal(t, string(ForbiddenError), fields["error_type"])
}

func TestLogError_NonAppErrorOmitsStructuredFields(t *testing.T) {
	logger := &recordingLogger{}

	LogError(context.Background(), logger, "Unexpected failure", stderrors.New("boom"))

	// only the appended zap.Error, no error_code/error_type
	assert.Len(t, logger.fields, 1)
	assert.Equal(t, "error", logger.level)
}
