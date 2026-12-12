package middleware

import (
	"context"
	"strings"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"

	"github.com/labstack/echo/v4"
)

// defaultActivityThrottleInterval bounds how often a single account's last_active_at is
// written: at most once per interval regardless of request volume.
const defaultActivityThrottleInterval = 15 * time.Minute

// LastActivityMiddleware records that the authenticated caller was active by writing
// last_active_at, throttled per account.
//
//	request ──▶ next(c) ──▶ response
//	                 │
//	                 └─▶ claims from JWT (no DB)
//	                     │  client/trainer? ──no──▶ skip
//	                     │  throttle stale?  ──no──▶ skip
//	                     └─▶ goroutine: UpdateLastActiveAt (detached ctx, errors ignored)
//
// The account ID comes from the JWT claims already on the request, so there is no
// extra DB read on the hot path. The write runs in a detached goroutine after the
// response, so it never blocks the request and a DB hiccup never surfaces to the user
// (last_active_at is a best-effort engagement signal, not request-critical state).
//
// Only real platform users (clients, trainers) are tracked, and pure-noise routes that
// fire from background tasks (FCM token refresh, health checks) are skipped so they do
// not read as user activity.
func LastActivityMiddleware(accountRepo repositories.AccountRepository) echo.MiddlewareFunc {
	throttle := NewActivityThrottle(defaultActivityThrottleInterval)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)

			if accountRepo == nil || skipActivityTracking(c) {
				return err
			}

			claims, claimsErr := utils.GetUserClaimsFromToken(c.Request().Header.Get("Authorization"))
			if claimsErr != nil || claims == nil {
				return err // anonymous or invalid token: nothing to track
			}
			if claims.Type != entities.ClientAccount && claims.Type != entities.TrainerAccount {
				return err // admins and other token types have no tracked last_active_at
			}

			now := time.Now().UTC()
			if !throttle.ShouldTouch(claims.AccountId, now) {
				return err
			}

			id := claims.AccountId
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = accountRepo.UpdateLastActiveAt(ctx, id, now)
			}()

			return err
		}
	}
}

// skipActivityTracking excludes routes that are not meaningful user activity: health
// checks and FCM token registration (which the mobile app fires from background push
// refresh, not from the user opening the app).
func skipActivityTracking(c echo.Context) bool {
	switch c.Request().URL.Path {
	case "/", "/health", "/panic":
		return true
	case "/api/v1/accounts/fcmtoken":
		return true
	}
	// Image bytes are served on a hot, cacheable path that does not indicate engagement.
	return strings.HasPrefix(c.Request().URL.Path, "/api/v1/images")
}
