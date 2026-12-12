package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

type MessageKeyBackupController struct {
	service interfaces.MessageKeyBackupService
}

func NewMessageKeyBackup(e *echo.Echo, service interfaces.MessageKeyBackupService) *MessageKeyBackupController {
	handler := &MessageKeyBackupController{
		service: service,
	}

	base := "/api/v1/message-key-backups"
	e.PUT(base, handler.save)
	e.GET(base, handler.get)

	return handler
}

func (c *MessageKeyBackupController) save(ctx echo.Context) error {
	var req requests.CreateMessageKeyBackupRequest
	if err := ctx.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	dto, err := c.service.Save(ctx.Request().Context(), req.ToCommand())
	if err != nil {
		return err
	}

	return ctx.JSON(http.StatusOK, dto)
}

func (c *MessageKeyBackupController) get(ctx echo.Context) error {
	dto, err := c.service.Get(ctx.Request().Context())
	if err != nil {
		return err
	}

	return ctx.JSON(http.StatusOK, dto)
}
