package middleware

import (
	"myfitnessgoals-api/internal/domain/utils"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"github.com/google/uuid"

	"github.com/labstack/echo/v4"
)

func AddToContext(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {

		ctx := c.Request().Context()
		header := c.Request().Header

		authToken := header.Get("Authorization")
		lang := header.Get("Accept-Language")
		requestID := header.Get("X-Request-ID")
		userAgent := header.Get("User-Agent")

		if requestID == "" {
			requestID = uuid.New().String()
		}

		var userId string
		user, err := utils.GetUserClaimsFromToken(authToken)
		if user != nil && err == nil { // Not error
			userId = user.AccountId.String()
		}

		ctx = contextutils.SetAuthToken(ctx, authToken)
		ctx = contextutils.SetLanguage(ctx, normalizeLanguage(lang))
		ctx = contextutils.SetRequestID(ctx, requestID)
		ctx = contextutils.SetUserAgent(ctx, userAgent)

		if userId != "" {
			ctx = contextutils.SetUserID(ctx, userId)
		}

		// Attach updated context
		c.SetRequest(c.Request().WithContext(ctx))

		return next(c)
	}
}
