package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

type UsersController struct {
	userSvc interfaces.UserService
}

func NewUsers(e *echo.Echo, userSvc interfaces.UserService) *UsersController {
	handler := &UsersController{
		userSvc: userSvc,
	}

	prefix := "api/v1/me"

	e.PATCH(prefix+"/password", handler.updatePassword)
	e.PATCH(prefix, handler.updateProfile)
	e.GET(prefix+"/privacy-consent", handler.getPrivacyConsent)
	e.PATCH(prefix+"/privacy-consent", handler.updatePrivacyConsent)

	return handler
}

func (uc *UsersController) updatePassword(c echo.Context) error {
	var r requests.UpdatePasswordRequest

	if err := c.Bind(&r); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	cmd := r.ToCommand()

	if err := uc.userSvc.UpdatePassword(ctx, &cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (uc *UsersController) updateProfile(c echo.Context) error {
	var r requests.UpdateProfileRequest

	if err := c.Bind(&r); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	cmd := r.ToCommand()

	if err := uc.userSvc.UpdateProfile(ctx, &cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (uc *UsersController) getPrivacyConsent(c echo.Context) error {
	ctx := c.Request().Context()
	result, err := uc.userSvc.GetPrivacyConsent(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (uc *UsersController) updatePrivacyConsent(c echo.Context) error {
	var r requests.UpdatePrivacyConsentRequest

	if err := c.Bind(&r); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	result, err := uc.userSvc.UpdatePrivacyConsent(ctx, r.ToCommand())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}
