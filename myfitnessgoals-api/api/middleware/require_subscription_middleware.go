package middleware

import (
	"errors"
	"strings"

	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/labstack/echo/v4"
)

var subscriptionSkipExactRoutes = map[string]struct{}{
	"/api/v1/subscriptions/create":       {},
	"/api/v1/subscriptions/plans":        {},
	"/api/v1/subscriptions/status":       {},
	"/api/v1/subscriptions/client-limit": {},
	"/api/v1/accounts/delete":            {},
	"/api/v1/accounts/fcmtoken":          {},
	"/api/v1/trainers/me":                {},
	"/api/v1/affiliates/enroll":          {},
	"/api/v1/affiliates/accept":          {},
	"/api/v1/affiliates/reject":          {},
	"/api/v1/affiliates/me":              {},
	"/api/v1/affiliates/referrals":       {},
}

func RequireSubscription(
	l logging.UnifiedLogger,
	subService interfaces.SubscriptionService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {

			if ShouldSkipAuth(c) || shouldSkipSubscription(c) {
				return next(c)
			}

			ctx := c.Request().Context()

			isActive, err := subService.CheckIsSubscriptionActive(ctx)

			if err != nil {
				// Preserve typed AppError values (auth, forbidden, etc.)
				var appErr *apperrors.AppError
				isAppErr := errors.As(err, &appErr)

				// Expected client-driven failures (invalid/expired session, deleted
				// user, wrong account type) are logged below ERROR so they don't drown
				// out genuine incidents; real system faults stay at ERROR.
				apperrors.LogError(ctx, l, "Subscription check failed", err)

				if isAppErr {
					return appErr
				}

				// Let global middleware produce a generic 500 for unknown failures.
				return err
			}

			if !isActive {
				return apperrors.NewPaymentRequiredError(
					apperrors.ErrSubscriptionInactive,
					"subscription_required_or_expired",
				)
			}

			// subscription valid → proceed
			return next(c)
		}
	}
}

func shouldSkipSubscription(c echo.Context) bool {
	path := c.Request().URL.Path

	if strings.HasPrefix(path, "/api/v1/admin/") {
		return true
	}

	if _, ok := subscriptionSkipExactRoutes[path]; ok {
		return true
	}

	return false
}
