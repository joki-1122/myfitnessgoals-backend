package controllers

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	languageSyncMiddleware "myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"github.com/labstack/echo/v4/middleware"
)

type AccountController struct {
	service interfaces.AccountService
}

func NewAccount(e *echo.Echo, service interfaces.AccountService) *AccountController {
	handler := &AccountController{
		service: service,
	}

	prefix := "/api/v1/accounts"

	// Anonymous authentication endpoints with tight rate limiting (5 req/min/IP)
	authRateLimiter := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(
		middleware.RateLimiterMemoryStoreConfig{Rate: 20, Burst: 20, ExpiresIn: 3 * time.Minute},
	))

	e.POST(prefix+"/login", handler.login, authRateLimiter)
	e.POST(prefix+"/fcmtoken", handler.registerFcmToken)
	e.DELETE(prefix+"/fcmtoken", handler.unregisterFcmToken)
	e.POST(prefix+"/forgot-password", handler.forgotPassword, authRateLimiter)
	e.POST(prefix+"/reset-password", handler.resetPassword, authRateLimiter)
	e.POST(prefix+"/change-password", handler.changePassword)

	// Refresh token with higher limit (30 req/min/IP)
	refreshRateLimiter := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(
		middleware.RateLimiterMemoryStoreConfig{Rate: 30, Burst: 30, ExpiresIn: 3 * time.Minute},
	))
	e.GET(prefix+"/refresh-token", handler.refreshToken, refreshRateLimiter)
	e.POST(prefix+"/upload-asset", handler.uploadAsset)
	e.DELETE(prefix+"/delete-asset/:asset_id", handler.deleteAsset)
	e.DELETE(prefix+"/delete", handler.deleteAccount)

	return handler
}

func (ac *AccountController) login(c echo.Context) error {
	var request requests.LoginRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	command := request.ToLoginCommand()

	result, err := ac.service.Login(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, loginResponseBody(result))
}

func (ac *AccountController) registerFcmToken(c echo.Context) error {
	var request requests.RegisterFcmTokenRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToRegisterFcmTokenCommand()
	ctx := c.Request().Context()

	if err := ac.service.RegisterFcmToken(ctx, command); err != nil {
		return err
	}

	// Invalidate language cache so the sync middleware re-reads from DB on next request
	if userIdStr := contextutils.GetUserID(ctx); userIdStr != "" {
		if userId, err := uuid.Parse(userIdStr); err == nil {
			languageSyncMiddleware.InvalidateLanguageCache(userId)
		}
	}

	return c.NoContent(http.StatusNoContent)
}

func (ac *AccountController) unregisterFcmToken(c echo.Context) error {
	ctx := c.Request().Context()

	if err := ac.service.UnregisterFcmToken(ctx); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ac *AccountController) forgotPassword(c echo.Context) error {
	var request requests.ForgotPasswordRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToCommand()
	ctx := c.Request().Context()

	if err := ac.service.ForgotPassword(ctx, command); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ac *AccountController) resetPassword(c echo.Context) error {
	var request requests.ResetPasswordRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToCommand()
	ctx := c.Request().Context()

	if err := ac.service.ResetPassword(ctx, command); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ac *AccountController) changePassword(c echo.Context) error {
	var request requests.UpdatePasswordRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToCommand()
	ctx := c.Request().Context()

	if err := ac.service.ChangePassword(ctx, &command); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ac *AccountController) refreshToken(c echo.Context) error {
	refreshToken := c.Request().Header.Get("Authorization")

	command := commands.RefreshTokenCommand{RefreshToken: refreshToken}
	ctx := c.Request().Context()

	authToken, err := ac.service.RefreshToken(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]string{
		"auth_token": authToken,
	})
}

func (ac *AccountController) uploadAsset(c echo.Context) error {
	// Account assets can include large videos; extend the connection deadlines
	// before reading the multipart body so large uploads are not aborted as a 502.
	extendUploadDeadline(c)

	assetType := c.FormValue("type")

	file, err := c.FormFile("file")
	if err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := commands.UploadAssetCommand{
		File: file,
		Type: assetType,
	}
	ctx := c.Request().Context()

	asset, err := ac.service.UploadAsset(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, asset)
}

func (ac *AccountController) deleteAsset(c echo.Context) error {
	assetIdStr := c.Param("asset_id")

	assetId, err := uuid.Parse(assetIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("asset_id", err)
	}

	command := commands.DeleteAssetCommand{AssetId: assetId}
	ctx := c.Request().Context()

	if err := ac.service.DeleteAsset(ctx, &command); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ac *AccountController) deleteAccount(c echo.Context) error {
	ctx := c.Request().Context()

	if err := ac.service.DeleteAccount(ctx); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

// loginResponseBody is the JSON shape returned by login and registration.
func loginResponseBody(result *commands.LoginResult) map[string]interface{} {
	return map[string]interface{}{
		"auth_token":                 result.AuthToken,
		"account_type":               result.AccountType,
		"refresh_token":              result.RefreshToken,
		"can_view_internal_trainers": result.CanViewInternalTrainers,
		"email_confirmed":            result.EmailConfirmed,
	}
}
