package middleware

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/utils"

	apperrors "myfitnessgoals-api/internal/common/errors"

	"github.com/labstack/echo/v4"
)

const AdminClaimsKey = "admin_claims"

func RequireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authToken := c.Request().Header.Get("Authorization")

		claims, err := utils.GetUserClaimsFromToken(authToken)
		if err != nil {
			return err
		}

		if claims.Type != entities.AdminAccount {
			return apperrors.NewForbiddenError(
				apperrors.ErrAdminAccessRequired,
				"admin_access_required",
			)
		}

		c.Set(AdminClaimsKey, claims)

		return next(c)
	}
}

// GetAdminClaims retrieves the admin claims stored by RequireAdmin middleware.
// Must only be called from handlers protected by RequireAdmin.
func GetAdminClaims(c echo.Context) *utils.UserClaims {
	claims, _ := c.Get(AdminClaimsKey).(*utils.UserClaims)
	return claims
}
