package logging

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	otellog "go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/embedded"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// stubOTELLogger is a non-nil otel log.Logger so bridgeToOTEL does not early-return.
type stubOTELLogger struct{ embedded.Logger }

func (stubOTELLogger) Emit(context.Context, otellog.Record)                    {}
func (stubOTELLogger) Enabled(context.Context, otellog.EnabledParameters) bool { return true }

// TestBridgeToOTEL_CallerPointsAtCallSite locks in issue #310: the caller captured
// for Loki must be the code that called the *Context method, not one frame above it.
// Under the old runtime.Caller(3) the caller would resolve to the testing framework
// (testing.go); with the fix it resolves to this test file (the real call site).
func TestBridgeToOTEL_CallerPointsAtCallSite(t *testing.T) {
	bridge := &zapOTELBridge{
		zapLogger:  zap.NewNop(),
		otelLogger: stubOTELLogger{},
		level:      zapcore.InfoLevel,
		otelChan:   make(chan *otelLogRecord, 1),
		otelDone:   make(chan struct{}),
	}

	bridge.ErrorContext(context.Background(), "boom") // <- this line is the expected caller

	select {
	case rec := <-bridge.otelChan:
		assert.True(t, strings.HasPrefix(rec.caller, "unified_logger_test.go:"),
			"caller should point at the ErrorContext call site, got %q", rec.caller)
	default:
		t.Fatal("expected a record to be queued for OTEL emission")
	}
}

func TestNewUnifiedLogger(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		expectError bool
	}{
		{
			name: "valid config",
			config: Config{
				ServiceName: "test-service",
				Environment: "test",
				LogLevel:    "Info",
			},
			expectError: false,
		},
		{
			name: "missing service name",
			config: Config{
				Environment: "test",
			},
			expectError: true,
		},
		{
			name: "missing environment",
			config: Config{
				ServiceName: "test-service",
			},
			expectError: true,
		},
		{
			name: "default log level",
			config: Config{
				ServiceName: "test-service",
				Environment: "test",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, cleanup, err := NewUnifiedLogger(tt.config)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, logger)
			} else {
				require.NoError(t, err)
				require.NotNil(t, logger)
				require.NotNil(t, cleanup)
				defer cleanup()

				// Test that logger can log without panicking
				logger.Info("test message", zap.String("key", "value"))
				logger.InfoContext(context.Background(), "test context message")
			}
		})
	}
}

func TestContextExtraction(t *testing.T) {
	cfg := Config{
		ServiceName: "test-service",
		Environment: "test",
		LogLevel:    "Debug",
	}

	logger, cleanup, err := NewUnifiedLogger(cfg)
	require.NoError(t, err)
	defer cleanup()

	ctx := context.Background()
	ctx = SetRequestID(ctx, "test-request-123")
	ctx = SetUserID(ctx, "test-user-456")

	// Verify context values are set
	assert.Equal(t, "test-request-123", GetRequestID(ctx))
	assert.Equal(t, "test-user-456", GetUserID(ctx))

	// Test logging with context (should not panic)
	logger.InfoContext(ctx, "test with context",
		zap.String("test_field", "test_value"))
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: Config{
				ServiceName: "api-service",
				Environment: "production",
			},
			expectError: false,
		},
		{
			name: "empty service name",
			config: Config{
				Environment: "production",
			},
			expectError: true,
			errorMsg:    "ServiceName is required",
		},
		{
			name: "empty environment",
			config: Config{
				ServiceName: "api-service",
			},
			expectError: true,
			errorMsg:    "environment is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
