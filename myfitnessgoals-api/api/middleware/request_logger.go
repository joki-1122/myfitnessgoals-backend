package middleware

import (
	"fmt"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/fatih/color"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// RequestLogger logs each HTTP request with method, path, status, duration, and correlation ids.
func RequestLogger(l logging.UnifiedLogger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			req := c.Request()

			// Skip logging for health checks and metrics endpoints
			if req.URL.Path == "/health" || req.URL.Path == "/metrics" {
				return next(c)
			}

			// Process request
			err := next(c)

			// Log request details
			duration := time.Since(start)
			res := c.Response()
			status := res.Status

			// Prepare colored status string for console display only
			statusDisplay := fmt.Sprintf("%d", status)
			switch {
			case status >= 500:
				statusDisplay = color.RedString(statusDisplay) // Red for server errors
			case status >= 400:
				statusDisplay = color.YellowString(statusDisplay) // Yellow for client errors
			case status >= 300:
				statusDisplay = color.CyanString(statusDisplay) // Cyan for redirects
			case status >= 200:
				statusDisplay = color.GreenString(statusDisplay) // Green for success
			}

			// Log with appropriate level
			logFields := []zap.Field{
				zap.String("method", req.Method),
				zap.String("path", req.URL.Path),
				zap.Int("status", status),                   // Machine-readable status
				zap.String("status_display", statusDisplay), // Human-readable with color for console
				zap.Duration("duration", duration),
				zap.String("ip", c.RealIP()),
			}

			// Add query params if present
			if req.URL.RawQuery != "" {
				logFields = append(logFields, zap.String("query", req.URL.RawQuery))
			}

			// Log with appropriate level
			// Note: 5xx errors are already logged by GlobalErrorHandler with business context
			// RequestLogger only tracks HTTP metrics
			ctx := c.Request().Context()
			switch {
			case status >= 500:
				// Don't log 5xx errors here - GlobalErrorHandler already logged with error details
				// Just track the HTTP request metrics at INFO level
				l.InfoContext(ctx, "HTTP Request", logFields...)
			case status >= 400:
				l.WarnContext(ctx, "HTTP Client Error", logFields...)
			default:
				l.InfoContext(ctx, "HTTP Request", logFields...)
			}

			return err
		}
	}
}
