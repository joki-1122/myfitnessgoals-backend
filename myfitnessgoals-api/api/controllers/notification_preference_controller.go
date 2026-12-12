package controllers

import (
	"net/http"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/labstack/echo/v4"
)

type NotificationPreferenceController struct {
	service interfaces.NotificationPreferenceService
}

func NewNotificationPreference(
	e *echo.Echo,
	service interfaces.NotificationPreferenceService,
) *NotificationPreferenceController {
	handler := &NotificationPreferenceController{service: service}

	e.GET("/api/v1/notification-preferences", handler.get)
	e.PATCH("/api/v1/notification-preferences", handler.update)

	return handler
}

func (ctrl *NotificationPreferenceController) get(c echo.Context) error {
	preferences, err := ctrl.service.Get(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, preferences)
}

func (ctrl *NotificationPreferenceController) update(c echo.Context) error {
	var request requests.UpdateNotificationPreferencesRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	preferences, err := ctrl.service.Update(c.Request().Context(), request.ToCommand())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, preferences)
}
