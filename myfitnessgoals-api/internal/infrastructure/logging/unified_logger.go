package logging

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// UnifiedLogger provides a single interface for all logging needs
type UnifiedLogger interface {
	InfoContext(ctx context.Context, msg string, fields ...zap.Field)
	WarnContext(ctx context.Context, msg string, fields ...zap.Field)
	ErrorContext(ctx context.Context, msg string, fields ...zap.Field)
	DebugContext(ctx context.Context, msg string, fields ...zap.Field)

	// Non-context versions for backward compatibility (startup/initialization only)
	Info(msg string, fields ...zap.Field)
	Warn(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
	Debug(msg string, fields ...zap.Field)

	// Utility methods
	With(fields ...zap.Field) UnifiedLogger
}

const (
	// otelBufferSize is the size of the buffered channel for OTEL log records.
	// With 10,000 capacity, this can handle ~5 seconds of logs at 2000 logs/sec.
	otelBufferSize = 10000

	// otelWorkerCount is the number of worker goroutines processing OTEL emissions.
	// 2 workers provide redundancy without excessive resource usage.
	otelWorkerCount = 2

	// otelEmitTimeout is the maximum time to wait for a single OTEL emit operation.
	otelEmitTimeout = 5 * time.Second

	// contextFieldCapacity is the expected number of context fields (trace_id, span_id, request_id, user_id).
	contextFieldCapacity = 4
)

// otelLogRecord represents a log record to be sent to OTEL
type otelLogRecord struct {
	severity  log.Severity
	msg       string
	zapFields []zap.Field
	timestamp time.Time
	caller    string
}

// zapOTELBridge implements UnifiedLogger by bridging Zap to OTEL
type zapOTELBridge struct {
	zapLogger   *zap.Logger
	otelLogger  log.Logger
	level       zapcore.Level
	fields      []zap.Field
	serviceName string // Full service name (e.g., "api-service-production")

	// OTEL emission channel and workers for bounded goroutine usage
	otelChan chan *otelLogRecord
	otelDone chan struct{}
}

// NewUnifiedLogger creates a new unified logger with Zap + OTEL bridge
func NewUnifiedLogger(cfg Config) (UnifiedLogger, func(), error) {
	// Validate config
	if err := cfg.Validate(); err != nil {
		return nil, nil, err
	}

	// Build full service name
	serviceName := fmt.Sprintf("%s-%s", cfg.ServiceName, cfg.Environment)

	// Configure Zap logger
	var zapConfig zap.Config
	if cfg.Environment == "local" {
		zapConfig = zap.NewDevelopmentConfig()
	} else {
		zapConfig = zap.NewProductionConfig()
	}

	// Custom encoder config for better formatting
	// Use color encoding only in local environment to avoid ANSI codes in production logs
	encodeLevel := zapcore.CapitalLevelEncoder
	if cfg.Environment == "local" {
		encodeLevel = zapcore.CapitalColorLevelEncoder
	}

	zapConfig.EncoderConfig = zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    encodeLevel,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Enable stack traces for error-level logs only (production mode default)
	zapConfig.DisableStacktrace = false

	// Build the logger
	zapLogger, err := zapConfig.Build(zap.AddCallerSkip(1))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create zap logger: %w", err)
	}

	// Create OTEL logger for Loki
	otelLogger, otelCleanup := NewOTELLokiLogger(serviceName, cfg.Environment)

	// Determine log level
	level := zapcore.InfoLevel
	if cfg.LogLevel != "" {
		switch cfg.LogLevel {
		case "Debug":
			level = zapcore.DebugLevel
		case "Info":
			level = zapcore.InfoLevel
		case "Warn":
			level = zapcore.WarnLevel
		case "Error":
			level = zapcore.ErrorLevel
		}
	}

	bridge := &zapOTELBridge{
		zapLogger:   zapLogger,
		otelLogger:  otelLogger,
		level:       level,
		fields:      []zap.Field{},
		serviceName: serviceName,
		otelChan:    make(chan *otelLogRecord, otelBufferSize),
		otelDone:    make(chan struct{}),
	}

	// Start OTEL worker pool if OTEL is enabled
	if otelLogger != nil {
		for i := 0; i < otelWorkerCount; i++ {
			go bridge.otelWorker()
		}
	}

	// Combined cleanup function
	cleanup := func() {
		// Stop OTEL workers gracefully
		close(bridge.otelDone)

		// Drain remaining logs from channel with timeout
		drainTimeout := time.After(2 * time.Second)
	drainLoop:
		for {
			select {
			case <-bridge.otelChan:
				// Continue draining
			case <-drainTimeout:
				// Timeout reached, stop draining
				break drainLoop
			default:
				// Channel empty
				break drainLoop
			}
		}

		_ = zapLogger.Sync()
		otelCleanup()
	}

	return bridge, cleanup, nil
}

// InfoContext logs at info level with context
func (l *zapOTELBridge) InfoContext(ctx context.Context, msg string, fields ...zap.Field) {
	if l.level > zapcore.InfoLevel {
		return
	}

	// Pre-allocate with capacity to reduce allocations (4 = trace_id, span_id, request_id, user_id)
	allFields := make([]zap.Field, len(l.fields), len(l.fields)+len(fields)+contextFieldCapacity)
	copy(allFields, l.fields)
	allFields = append(allFields, fields...)
	allFields = l.addContextFields(ctx, allFields)

	// Log to Zap (console/local)
	l.zapLogger.Info(msg, allFields...)

	// Bridge to OTEL (Loki/external)
	l.bridgeToOTEL(ctx, log.SeverityInfo, msg, allFields...)
}

// WarnContext logs at warn level with context
func (l *zapOTELBridge) WarnContext(ctx context.Context, msg string, fields ...zap.Field) {
	if l.level > zapcore.WarnLevel {
		return
	}

	// Pre-allocate with capacity to reduce allocations (4 = trace_id, span_id, request_id, user_id)
	allFields := make([]zap.Field, len(l.fields), len(l.fields)+len(fields)+contextFieldCapacity)
	copy(allFields, l.fields)
	allFields = append(allFields, fields...)
	allFields = l.addContextFields(ctx, allFields)

	l.zapLogger.Warn(msg, allFields...)
	l.bridgeToOTEL(ctx, log.SeverityWarn, msg, allFields...)
}

// ErrorContext logs at error level with context
func (l *zapOTELBridge) ErrorContext(ctx context.Context, msg string, fields ...zap.Field) {
	if l.level > zapcore.ErrorLevel {
		return
	}

	// Pre-allocate with capacity to reduce allocations (4 = trace_id, span_id, request_id, user_id)
	allFields := make([]zap.Field, len(l.fields), len(l.fields)+len(fields)+contextFieldCapacity)
	copy(allFields, l.fields)
	allFields = append(allFields, fields...)
	allFields = l.addContextFields(ctx, allFields)

	l.zapLogger.Error(msg, allFields...)
	l.bridgeToOTEL(ctx, log.SeverityError, msg, allFields...)
}

// DebugContext logs at debug level with context
func (l *zapOTELBridge) DebugContext(ctx context.Context, msg string, fields ...zap.Field) {
	if l.level > zapcore.DebugLevel {
		return
	}

	// Pre-allocate with capacity to reduce allocations (4 = trace_id, span_id, request_id, user_id)
	allFields := make([]zap.Field, len(l.fields), len(l.fields)+len(fields)+contextFieldCapacity)
	copy(allFields, l.fields)
	allFields = append(allFields, fields...)
	allFields = l.addContextFields(ctx, allFields)

	l.zapLogger.Debug(msg, allFields...)
	l.bridgeToOTEL(ctx, log.SeverityDebug, msg, allFields...)
}

// Non-context versions for backward compatibility
func (l *zapOTELBridge) Info(msg string, fields ...zap.Field) {
	l.InfoContext(context.Background(), msg, fields...)
}

func (l *zapOTELBridge) Warn(msg string, fields ...zap.Field) {
	l.WarnContext(context.Background(), msg, fields...)
}

func (l *zapOTELBridge) Error(msg string, fields ...zap.Field) {
	l.ErrorContext(context.Background(), msg, fields...)
}

func (l *zapOTELBridge) Debug(msg string, fields ...zap.Field) {
	l.DebugContext(context.Background(), msg, fields...)
}

// With creates a new logger with additional fields
func (l *zapOTELBridge) With(fields ...zap.Field) UnifiedLogger {
	// Force new allocation to avoid shared state bugs
	newFields := make([]zap.Field, len(l.fields), len(l.fields)+len(fields))
	copy(newFields, l.fields)
	newFields = append(newFields, fields...)

	return &zapOTELBridge{
		zapLogger:   l.zapLogger,
		otelLogger:  l.otelLogger,
		level:       l.level,
		fields:      newFields,
		serviceName: l.serviceName,
		otelChan:    l.otelChan, // Share channel with parent logger
		otelDone:    l.otelDone, // Share done signal with parent logger
	}
}

// otelWorker processes OTEL log records from the channel
func (l *zapOTELBridge) otelWorker() {
	for {
		select {
		case <-l.otelDone:
			// Shutdown signal received
			return
		case record := <-l.otelChan:
			if record == nil {
				continue
			}
			l.emitToOTEL(record)
		}
	}
}

// emitToOTEL sends a log record to OTEL/Loki
func (l *zapOTELBridge) emitToOTEL(logRecord *otelLogRecord) {
	// Create OTEL log record
	var record log.Record
	record.SetTimestamp(logRecord.timestamp)
	record.SetObservedTimestamp(logRecord.timestamp)
	record.SetSeverity(logRecord.severity)
	record.SetSeverityText(severityToText(logRecord.severity))
	record.SetBody(attribute.StringValue(logRecord.msg))

	// Convert Zap fields to OTEL attributes
	otelAttrs := l.convertZapFieldsToOTEL(logRecord.zapFields)

	// Add caller info if available
	if logRecord.caller != "" {
		otelAttrs = append(otelAttrs, attribute.String("caller", logRecord.caller))
	}

	record.AddAttributes(otelAttrs...)

	// Emit with timeout to prevent blocking indefinitely
	emitCtx, cancel := context.WithTimeout(context.Background(), otelEmitTimeout)
	defer cancel()
	l.otelLogger.Emit(emitCtx, record)
}

// addContextFields extracts useful fields from context
func (l *zapOTELBridge) addContextFields(ctx context.Context, fields []zap.Field) []zap.Field {
	// Caller already pre-allocates capacity, so this check is redundant.
	// Trust the caller's allocation strategy for optimal performance.

	// Add trace information if available
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		fields = append(fields,
			zap.String("trace_id", span.SpanContext().TraceID().String()),
			zap.String("span_id", span.SpanContext().SpanID().String()),
		)
	}

	// Add request ID if available (using commons context_utils)
	if requestID := GetRequestID(ctx); requestID != "" {
		fields = append(fields, zap.String("request_id", requestID))
	}

	// Add user ID if available (using commons context_utils)
	if userID := GetUserID(ctx); userID != "" {
		fields = append(fields, zap.String("user_id", userID))
	}

	return fields
}

// bridgeToOTEL queues a log record for async emission to OTEL
func (l *zapOTELBridge) bridgeToOTEL(_ context.Context, severity log.Severity, msg string, zapFields ...zap.Field) {
	// Skip if OTEL logger is not available (e.g., missing API key)
	if l.otelLogger == nil {
		return
	}

	// Capture caller info. runtime.Caller skip counts frames from this call site:
	// 0 = bridgeToOTEL, 1 = the *Context wrapper (e.g. ErrorContext), 2 = user code.
	// This mirrors the Zap side's zap.AddCallerSkip(1) so console and Loki agree.
	var caller string
	if _, file, line, ok := runtime.Caller(2); ok {
		caller = fmt.Sprintf("%s:%d", filepath.Base(file), line)
	}

	// Copy zapFields to avoid data races (Zap may reuse the slice)
	fieldsCopy := make([]zap.Field, len(zapFields))
	copy(fieldsCopy, zapFields)

	record := &otelLogRecord{
		severity:  severity,
		msg:       msg,
		zapFields: fieldsCopy,
		timestamp: time.Now(),
		caller:    caller,
	}

	// Non-blocking send to channel with drop-on-full policy
	// This prevents blocking the caller if OTEL is slow or buffer is full
	select {
	case l.otelChan <- record:
		// Successfully queued
	default:
		// Channel full - drop log to maintain performance
		// In production, this is acceptable for observability logs
	}
}

// convertZapFieldsToOTEL converts Zap fields to OTEL key-value pairs
func (l *zapOTELBridge) convertZapFieldsToOTEL(zapFields []zap.Field) []attribute.KeyValue {
	// Pre-allocate with exact capacity to avoid reallocation
	otelAttrs := make([]attribute.KeyValue, 0, len(zapFields))

	for _, field := range zapFields {
		switch field.Type {
		case zapcore.StringType:
			otelAttrs = append(otelAttrs, attribute.String(field.Key, field.String))
		case zapcore.Int64Type, zapcore.Int32Type, zapcore.Int16Type, zapcore.Int8Type:
			otelAttrs = append(otelAttrs, attribute.Int64(field.Key, field.Integer))
		case zapcore.Uint64Type, zapcore.Uint32Type, zapcore.Uint16Type, zapcore.Uint8Type:
			otelAttrs = append(otelAttrs, attribute.Int64(field.Key, field.Integer))
		case zapcore.Float64Type, zapcore.Float32Type:
			// Zap stores float64 as bits in the Integer field
			// Reference: https://github.com/uber-go/zap/blob/master/field.go#L108
			otelAttrs = append(otelAttrs, attribute.Float64(field.Key, math.Float64frombits(uint64(field.Integer))))
		case zapcore.BoolType:
			otelAttrs = append(otelAttrs, attribute.Bool(field.Key, field.Integer == 1))
		case zapcore.DurationType:
			otelAttrs = append(otelAttrs, attribute.String(field.Key, time.Duration(field.Integer).String()))
		case zapcore.ErrorType:
			if field.Interface != nil {
				if err, ok := field.Interface.(error); ok {
					otelAttrs = append(otelAttrs, attribute.String(field.Key, err.Error()))
				} else {
					otelAttrs = append(otelAttrs, attribute.String(field.Key, fmt.Sprintf("%v", field.Interface)))
				}
			}
		default:
			// For other types, convert to string
			otelAttrs = append(otelAttrs, attribute.String(field.Key, fmt.Sprintf("%v", field.Interface)))
		}
	}

	return otelAttrs
}

// severityToText converts OTEL severity enum to human-readable text
func severityToText(severity log.Severity) string {
	switch severity {
	case log.SeverityDebug:
		return "DEBUG"
	case log.SeverityInfo:
		return "INFO"
	case log.SeverityWarn:
		return "WARN"
	case log.SeverityError:
		return "ERROR"
	default:
		return "INFO"
	}
}
