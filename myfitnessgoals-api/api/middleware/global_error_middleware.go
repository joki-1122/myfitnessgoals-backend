package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

// ProblemDetailsContentType is the media type for RFC 9457 Problem Details responses.
const ProblemDetailsContentType = "application/problem+json"

const (
	mobilePaymentMaskErrorCode      = "FORBIDDEN"
	mobilePaymentMaskHeaderName     = "X-Account-Review"
	mobilePaymentMaskHeaderValue    = "required"
	mobilePaymentMaskResponseDetail = "Forbidden"
)

func shouldMaskMobileError(ctx context.Context, appError *apperrors.AppError) bool {
	if !contextutils.IsMobile(ctx) {
		return false
	}

	return appError.Type == apperrors.PaymentRequiredError
}

// GlobalErrorHandler provides centralized error handling middleware.
// It converts errors to RFC 9457 Problem Details format for consistent API responses.
// All errors are logged with appropriate context for observability.
func GlobalErrorHandler(logger logging.UnifiedLogger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)
			if err == nil {
				return nil
			}

			ctx := c.Request().Context()
			requestID := contextutils.GetRequestID(ctx)
			lang := contextutils.GetLanguage(ctx)
			instance := c.Request().URL.Path

			// Handle AppError type
			var appError *apperrors.AppError
			if errors.As(err, &appError) {
				// Log using the English Message. Logging never reads DisplayMessage,
				// so Grafana/Loki stays English and searchable regardless of request language.
				appError.Log(ctx, logger,
					zap.String("path", instance),
					zap.String("method", c.Request().Method),
					zap.String("remote_ip", c.RealIP()),
					zap.String("user_agent", c.Request().UserAgent()),
				)

				// Localize only the user-facing copy. ToProblemDetails reads DisplayMessage
				// via ResponseMessage(); Message is left untouched for any further logging.
				appError.DisplayMessage = localization.Translate(lang, appError.Message)

				// Return RFC 9457 Problem Details response
				statusCode := appError.ToHTTPStatus()

				// Hide payment-required details from mobile clients to avoid
				// triggering Apple In-App Purchase requirements.
				// Returns a standard 403 Forbidden with a silent header so
				// the mobile app can identify this case without raising suspicion.
				if shouldMaskMobileError(ctx, appError) {
					statusCode = http.StatusForbidden
					c.Response().Header().Set(echo.HeaderContentType, ProblemDetailsContentType)
					c.Response().Header().Set("X-Error-Code", mobilePaymentMaskErrorCode)
					c.Response().Header().Set(mobilePaymentMaskHeaderName, mobilePaymentMaskHeaderValue)
					return c.JSON(statusCode, &apperrors.ProblemDetails{
						Type:      "https://api.myfitnessgoals.app/errors/" + mobilePaymentMaskErrorCode,
						Title:     mobilePaymentMaskResponseDetail,
						Status:    statusCode,
						Detail:    mobilePaymentMaskResponseDetail,
						Instance:  instance,
						Code:      mobilePaymentMaskErrorCode,
						RequestID: requestID,
					})
				}

				problemDetails := appError.ToProblemDetails(requestID, instance)

				// Set headers for RFC 9457 compliance
				c.Response().Header().Set(echo.HeaderContentType, ProblemDetailsContentType)
				c.Response().Header().Set("X-Error-Code", appError.Code)

				return c.JSON(statusCode, problemDetails)
			}

			// Handle echo.HTTPError errors (including Not Found, Unauthorized, etc.)
			var echoError *echo.HTTPError
			if errors.As(err, &echoError) {
				problemDetails := &apperrors.ProblemDetails{
					Type:      fmt.Sprintf("https://api.myfitnessgoals.app/errors/%d", echoError.Code),
					Title:     http.StatusText(echoError.Code),
					Status:    echoError.Code,
					Detail:    fmt.Sprintf("%v", echoError.Message),
					Instance:  instance,
					Code:      fmt.Sprintf("ECHO_%d", echoError.Code),
					RequestID: requestID,
				}
				c.Response().Header().Set(echo.HeaderContentType, ProblemDetailsContentType)
				return c.JSON(echoError.Code, problemDetails)
			}

			// Fallback for non-AppError and non-EchoError errors (truly unhandled errors)
			logger.ErrorContext(ctx, "Unhandled error",
				zap.Error(err),
				zap.String("error_type", fmt.Sprintf("%T", err)),
				zap.String("request_id", requestID),
				zap.String("path", instance),
				zap.String("method", c.Request().Method),
				zap.String("user_id", contextutils.GetUserID(ctx)),
				zap.String("remote_ip", c.RealIP()),
				zap.String("user_agent", c.Request().UserAgent()),
				zap.Stack("stacktrace"),
			)

			// Return RFC 9457 Problem Details for unhandled errors
			problemDetails := &apperrors.ProblemDetails{
				Type:      "https://api.myfitnessgoals.app/errors/INTERNAL_ERROR",
				Title:     "Internal Server Error",
				Status:    http.StatusInternalServerError,
				Detail:    "An unexpected error occurred. Please try again or contact support.",
				Instance:  instance,
				Code:      "EXT_INTERNAL_ERROR",
				RequestID: requestID,
			}

			c.Response().Header().Set(echo.HeaderContentType, ProblemDetailsContentType)
			return c.JSON(http.StatusInternalServerError, problemDetails)
		}
	}
}
