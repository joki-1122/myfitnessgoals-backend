package errors

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"

	"myfitnessgoals-api/internal/infrastructure/logging"
)

// ErrorType represents the category of an error
type ErrorType string

const (
	ValidationError      ErrorType = "VALIDATION_ERROR"
	NotFoundError        ErrorType = "NOT_FOUND"
	UnauthorizedError    ErrorType = "UNAUTHORIZED"
	ForbiddenError       ErrorType = "FORBIDDEN"
	ConflictError        ErrorType = "CONFLICT"
	PaymentRequiredError ErrorType = "PAYMENT_REQUIRED"
	InternalError        ErrorType = "INTERNAL_ERROR"
	ExternalServiceError ErrorType = "EXTERNAL_SERVICE_ERROR"
)

// AppError represents a standardized error with context for logging and HTTP responses
type AppError struct {
	Code           string                 // Machine-readable error code (e.g., "AUTH_INVALID_CREDENTIALS")
	Type           ErrorType              // Error category for classification
	Message        string                 // Stable English message/key — used for logging; never localized
	DisplayMessage string                 // Localized, user-facing message for API responses (empty until translated)
	HTTPStatus     int                    // HTTP status code for this error
	Fields         map[string]interface{} // Field-level validation details (optional)
	Cause          error                  // Underlying error cause (logged, not exposed to clients)
	context        map[string]interface{} // Additional context for logging (not exposed to clients)
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

// Unwrap enables errors.Is and errors.As for error chain inspection
func (e *AppError) Unwrap() error {
	return e.Cause
}

// ResponseMessage returns the message intended for the API consumer: the localized
// DisplayMessage when translation has run, otherwise the stable English Message.
// Logging always uses Message directly so logs stay English regardless of request
// language; only client responses go through this helper.
func (e *AppError) ResponseMessage() string {
	if e.DisplayMessage != "" {
		return e.DisplayMessage
	}
	return e.Message
}

// ToHTTPStatus returns the HTTP status code for this error
func (e *AppError) ToHTTPStatus() int {
	return e.HTTPStatus
}

// ToGRPCCode converts the error type to a gRPC status code
func (e *AppError) ToGRPCCode() codes.Code {
	switch e.Type {
	case ValidationError:
		return codes.InvalidArgument
	case NotFoundError:
		return codes.NotFound
	case UnauthorizedError:
		return codes.Unauthenticated
	case ForbiddenError:
		return codes.PermissionDenied
	case ConflictError:
		return codes.AlreadyExists
	case PaymentRequiredError:
		return codes.FailedPrecondition
	case InternalError:
		return codes.Internal
	case ExternalServiceError:
		return codes.Unavailable
	default:
		return codes.Unknown
	}
}

// ProblemDetails represents RFC 9457 Problem Details for HTTP APIs.
// This is the standard format for error responses in production APIs.
// See: https://www.rfc-editor.org/rfc/rfc9457.html
type ProblemDetails struct {
	// Type is a URI reference that identifies the problem type.
	// When dereferenced, it should provide human-readable documentation.
	Type string `json:"type"`

	// Title is a short, human-readable summary of the problem type.
	// It SHOULD NOT change between occurrences of the same problem.
	Title string `json:"title"`

	// Status is the HTTP status code for this occurrence.
	Status int `json:"status"`

	// Detail is a human-readable explanation specific to this occurrence.
	Detail string `json:"detail"`

	// Instance is a URI reference that identifies the specific occurrence.
	// This is typically the request path or a unique error instance URI.
	Instance string `json:"instance,omitempty"`

	// Code is a machine-readable error code (extension member).
	Code string `json:"code"`

	// RequestID is the unique request identifier for tracing (extension member).
	RequestID string `json:"request_id"`

	// Fields contains field-level validation details (extension member).
	// Only present for validation errors.
	Fields map[string]interface{} `json:"fields,omitempty"`
}

// ToProblemDetails converts the error to RFC 9457 Problem Details format.
// This is the recommended format for production API error responses.
func (e *AppError) ToProblemDetails(requestID, instance string) *ProblemDetails {
	pd := &ProblemDetails{
		Type:      e.problemTypeURI(),
		Title:     e.problemTitle(),
		Status:    e.HTTPStatus,
		Detail:    e.ResponseMessage(),
		Instance:  instance,
		Code:      e.Code,
		RequestID: requestID,
	}

	// Include field-level validation details if present
	if len(e.Fields) > 0 {
		pd.Fields = e.Fields
	}

	return pd
}

// problemTypeURI returns a URI that identifies the problem type.
// In production, these should be actual URLs with documentation.
func (e *AppError) problemTypeURI() string {
	// Use a standardized URI pattern for error types
	// In production, replace with actual documentation URLs
	return "https://api.myfitnessgoals.app/errors/" + string(e.Type)
}

// problemTitle returns a human-readable title for the problem type.
func (e *AppError) problemTitle() string {
	switch e.Type {
	case ValidationError:
		return "Validation Error"
	case NotFoundError:
		return "Resource Not Found"
	case UnauthorizedError:
		return "Authentication Required"
	case ForbiddenError:
		return "Access Denied"
	case ConflictError:
		return "Resource Conflict"
	case PaymentRequiredError:
		return "Payment Required"
	case InternalError:
		return "Internal Server Error"
	case ExternalServiceError:
		return "Service Unavailable"
	default:
		return "Unknown Error"
	}
}

// ToJSON serializes the error for API response (legacy format).
//
// Deprecated: Use ToProblemDetails for RFC 9457 compliant responses.
func (e *AppError) ToJSON(requestID string) map[string]interface{} {
	result := map[string]interface{}{
		"code":       e.Code,
		"type":       string(e.Type),
		"message":    e.ResponseMessage(),
		"request_id": requestID,
	}

	// Include field-level validation details if present
	if len(e.Fields) > 0 {
		result["fields"] = e.Fields
	}

	return map[string]interface{}{
		"error": result,
	}
}

// sensitivePatterns contains patterns that should be redacted from error logs.
// These patterns help prevent accidental leakage of sensitive data.
var sensitivePatterns = []string{
	"password",
	"token",
	"secret",
	"api_key",
	"apikey",
	"auth",
	"bearer",
	"credential",
	"private",
}

// redactSensitiveData sanitizes error messages and causes to prevent sensitive data leakage.
func redactSensitiveData(err error) string {
	if err == nil {
		return ""
	}

	errStr := err.Error()

	// Check if error message might contain sensitive data
	errLower := strings.ToLower(errStr)
	for _, pattern := range sensitivePatterns {
		if strings.Contains(errLower, pattern) {
			// Return a generic message instead of potentially sensitive data
			return "[REDACTED: error may contain sensitive data]"
		}
	}

	return errStr
}

// Log writes the error to the logger with appropriate level and context.
// Sensitive data is automatically redacted from error causes.
// Additional fields can be passed for extra context (e.g., path, method, remote_ip).
func (e *AppError) Log(ctx context.Context, logger logging.UnifiedLogger, additionalFields ...zap.Field) {
	fields := []zap.Field{
		zap.String("error_code", e.Code),
		zap.String("error_type", string(e.Type)),
		zap.Int("http_status", e.HTTPStatus),
	}

	// Add any additional fields passed by caller
	fields = append(fields, additionalFields...)

	// Add context fields for logging
	for k, v := range e.context {
		fields = append(fields, zap.Any(k, v))
	}

	// Add field validation details if present
	if len(e.Fields) > 0 {
		fields = append(fields, zap.Any("validation_fields", e.Fields))
	}

	// Add underlying cause if present (with redaction for safety)
	if e.Cause != nil {
		redactedCause := redactSensitiveData(e.Cause)
		fields = append(fields, zap.String("cause", redactedCause))
	}

	// Log at appropriate level based on error type
	switch e.Type {
	case InternalError, ExternalServiceError:
		logger.ErrorContext(ctx, e.Message, fields...)
	case ValidationError, NotFoundError, UnauthorizedError, ForbiddenError, ConflictError:
		logger.WarnContext(ctx, e.Message, fields...)
	default:
		logger.InfoContext(ctx, e.Message, fields...)
	}
}

// IsClientError reports whether the error represents an expected, client-driven
// outcome (bad input, missing auth, forbidden action, not found, conflict, payment
// required) rather than a genuine system fault. Such outcomes belong below ERROR
// severity so they don't drown out real incidents in the log stream.
func IsClientError(err error) bool {
	var appErr *AppError
	if !stderrors.As(err, &appErr) {
		return false
	}
	switch appErr.Type {
	case InternalError, ExternalServiceError:
		return false
	default:
		return true
	}
}

// LogError logs err with the caller's contextual message, choosing the severity from
// the error's category: expected client-driven failures (validation, auth, forbidden,
// not-found, conflict, payment) are logged at WARN, while genuine system faults
// (internal, external) and non-AppError errors are logged at ERROR. The error is
// attached via zap.Error, which serializes the stable English Message — never the
// localized DisplayMessage — so the structured error field stays language-independent.
//
// When err is an *AppError it also attaches error_code and error_type (mirroring
// AppError.Log) so the WARN stream stays groupable by error category in Grafana
// without parsing the error string.
func LogError(ctx context.Context, logger logging.UnifiedLogger, msg string, err error, fields ...zap.Field) {
	all := make([]zap.Field, 0, len(fields)+3)
	all = append(all, fields...)
	all = append(all, zap.Error(err))

	var appErr *AppError
	if stderrors.As(err, &appErr) {
		all = append(all,
			zap.String("error_code", appErr.Code),
			zap.String("error_type", string(appErr.Type)))

		switch appErr.Type {
		case InternalError, ExternalServiceError:
			logger.ErrorContext(ctx, msg, all...)
		default:
			logger.WarnContext(ctx, msg, all...)
		}
		return
	}

	logger.ErrorContext(ctx, msg, all...)
}

// WithContext adds arbitrary context for logging (fluent API)
func (e *AppError) WithContext(key string, value interface{}) *AppError {
	if e.context == nil {
		e.context = make(map[string]interface{})
	}
	e.context[key] = value
	return e
}

// WithFields adds response fields for client consumption (fluent API).
func (e *AppError) WithFields(fields map[string]interface{}) *AppError {
	e.Fields = fields
	return e
}

// WithUserID adds user_id to logging context (fluent API)
func (e *AppError) WithUserID(userID uuid.UUID) *AppError {
	return e.WithContext("user_id", userID.String())
}

// WithResourceID adds resource_id to logging context (fluent API)
func (e *AppError) WithResourceID(resourceID uuid.UUID) *AppError {
	return e.WithContext("resource_id", resourceID.String())
}

// WithCause wraps an underlying error as the cause (fluent API)
func (e *AppError) WithCause(cause error) *AppError {
	e.Cause = cause
	return e
}

// WithResourceType adds resource type to logging context (fluent API).
// Use this to identify what kind of resource the error relates to.
// Example: .WithResourceType("training_contract")
func (e *AppError) WithResourceType(resourceType string) *AppError {
	return e.WithContext("resource_type", resourceType)
}

// WithOperation adds the operation name to logging context (fluent API).
// Use this to identify what operation was being performed.
// Example: .WithOperation("create_contract")
func (e *AppError) WithOperation(operation string) *AppError {
	return e.WithContext("operation", operation)
}
