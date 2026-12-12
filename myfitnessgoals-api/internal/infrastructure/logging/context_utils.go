package logging

import "context"

type contextKey string

const (
	requestIDKey contextKey = "request_id"
	userIDKey    contextKey = "user_id"
	traceIDKey   contextKey = "trace_id"
)

// GetRequestID extracts request ID from context.
// Returns empty string if not found or if the value is not a string.
func GetRequestID(ctx context.Context) string {
	if val := ctx.Value(requestIDKey); val != nil {
		if id, ok := val.(string); ok {
			return id
		}
	}
	return ""
}

// GetUserID extracts user ID from context.
// Returns empty string if not found or if the value is not a string.
func GetUserID(ctx context.Context) string {
	if val := ctx.Value(userIDKey); val != nil {
		if id, ok := val.(string); ok {
			return id
		}
	}
	return ""
}

// GetTraceID extracts trace ID from context.
// Returns empty string if not found or if the value is not a string.
func GetTraceID(ctx context.Context) string {
	if val := ctx.Value(traceIDKey); val != nil {
		if id, ok := val.(string); ok {
			return id
		}
	}
	return ""
}

// SetRequestID sets request ID in context using string key for cross-package compatibility
func SetRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// SetUserID sets user ID in context using string key for cross-package compatibility
func SetUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// SetTraceID sets trace ID in context using string key for cross-package compatibility
func SetTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}
