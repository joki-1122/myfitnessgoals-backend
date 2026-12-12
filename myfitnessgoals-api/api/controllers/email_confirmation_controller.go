package controllers

import (
	"net/http"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/labstack/echo/v4"
)

type EmailConfirmationController struct {
	service interfaces.EmailConfirmationService
}

type confirmEmailRequest struct {
	Token string `json:"token"`
}

type changeEmailRequest struct {
	Email string `json:"email"`
}

// NewEmailConfirmation registers the email confirmation routes (#355).
// POST /confirm-email is public (the link works without logging in).
func NewEmailConfirmation(e *echo.Echo, service interfaces.EmailConfirmationService, resendLimiter echo.MiddlewareFunc) *EmailConfirmationController {
	handler := &EmailConfirmationController{service: service}

	prefix := "/api/v1/accounts"
	e.POST(prefix+"/confirm-email", handler.confirm)
	e.POST(prefix+"/resend-confirmation", handler.resend, resendLimiter)
	e.PATCH(prefix+"/email", handler.changeEmail, resendLimiter)
	e.GET(prefix+"/email-status", handler.status)

	return handler
}

func (ctrl *EmailConfirmationController) confirm(c echo.Context) error {
	var request confirmEmailRequest
	if err := c.Bind(&request); err != nil || request.Token == "" {
		return errors.NewInvalidRequestFormatError(err)
	}

	result, err := ctrl.service.Confirm(c.Request().Context(), request.Token)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (ctrl *EmailConfirmationController) resend(c echo.Context) error {
	if err := ctrl.service.Resend(c.Request().Context()); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (ctrl *EmailConfirmationController) changeEmail(c echo.Context) error {
	var request changeEmailRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	if err := ctrl.service.ChangeEmail(c.Request().Context(), request.Email); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (ctrl *EmailConfirmationController) status(c echo.Context) error {
	result, err := ctrl.service.Status(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}
