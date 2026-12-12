package middleware

import (
	"context"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// langCache stores the last synced language per user to avoid DB lookups on every request
var langCache sync.Map // map[uuid.UUID]string

// LanguageSyncMiddleware automatically syncs device language from Accept-Language header
// This ensures the database always has the user's current language preference
// without requiring explicit API calls from the mobile app
func LanguageSyncMiddleware(accountRepo repositories.AccountRepository, currentUserService interfaces.CurrentUserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authToken := c.Request().Header.Get("Authorization")
			headerLang := c.Request().Header.Get("Accept-Language")

			// First, let the request proceed
			err := next(c)

			// After request completes, sync language in background (don't block response)
			go func(authToken, headerLang string) {
				if accountRepo == nil || currentUserService == nil {
					return
				}

				// Get language from header early — if empty, nothing to do
				if headerLang == "" || authToken == "" {
					return
				}
				lang := normalizeLanguage(headerLang)

				// Use detached context with timeout to prevent cancellation when request completes,
				// but preserve auth so CurrentUserService can still resolve the caller.
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				ctx = contextutils.SetAuthToken(ctx, authToken)

				// Get authenticated user (if any)
				user, userErr := currentUserService.Get(ctx)
				if userErr != nil {
					return // Not authenticated or error, skip sync
				}

				// Check in-memory cache first — skip DB if language hasn't changed
				if cached, ok := langCache.Load(user.Id); ok && cached == lang {
					return
				}

				// Cache miss or language changed — hit DB
				account, accErr := accountRepo.GetAccountById(ctx, user.Id)
				if accErr != nil {
					return
				}

				if account.DeviceLanguage != lang {
					account.DeviceLanguage = lang
					_ = accountRepo.Update(ctx, account)
				}

				// Update cache
				langCache.Store(user.Id, lang)
			}(authToken, headerLang)

			return err
		}
	}
}

// InvalidateLanguageCache removes a user's cached language (e.g. on account deletion or FCM token update)
func InvalidateLanguageCache(userID uuid.UUID) {
	langCache.Delete(userID)
}

// normalizeLanguage converts various Accept-Language formats to our supported codes
// Examples: "en-US" -> "en", "hr-HR" -> "hr", "en" -> "en"
func normalizeLanguage(acceptLang string) string {
	if acceptLang == "" {
		return "en"
	}

	lang := strings.TrimSpace(strings.ToLower(acceptLang))
	if commaIdx := strings.Index(lang, ","); commaIdx != -1 {
		lang = lang[:commaIdx]
	}
	if semicolonIdx := strings.Index(lang, ";"); semicolonIdx != -1 {
		lang = lang[:semicolonIdx]
	}
	if hyphenIdx := strings.Index(lang, "-"); hyphenIdx != -1 {
		lang = lang[:hyphenIdx]
	}
	if len(lang) > 2 {
		lang = lang[:2]
	}

	// Only allow supported languages
	if lang == "hr" {
		return "hr"
	}

	// Default to English
	return "en"
}
