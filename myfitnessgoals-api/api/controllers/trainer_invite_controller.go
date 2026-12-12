package controllers

import (
	"net/http"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/labstack/echo/v4"
)

type TrainerInviteController struct {
	service interfaces.TrainerInviteService
}

// NewTrainerInvite registers the invite routes (#356).
//
//	GET   /api/v1/trainers/me/invite        trainer: own code, link, contract length, joined count
//	PATCH /api/v1/trainers/me/invite        trainer: change contract length and/or code
//	GET   /api/v1/invites/:code             public: who the code belongs to
//	POST  /api/v1/invites/:code/join        client: connect to that trainer
func NewTrainerInvite(e *echo.Echo, service interfaces.TrainerInviteService, lookupLimiter echo.MiddlewareFunc) *TrainerInviteController {
	handler := &TrainerInviteController{service: service}

	e.GET("/api/v1/trainers/me/invite", handler.getMine)
	e.PATCH("/api/v1/trainers/me/invite", handler.updateMine)
	e.GET("/api/v1/invites/:code", handler.lookup, lookupLimiter)
	e.POST("/api/v1/invites/:code/join", handler.join, lookupLimiter)

	return handler
}

func (ctrl *TrainerInviteController) getMine(c echo.Context) error {
	result, err := ctrl.service.GetMine(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (ctrl *TrainerInviteController) updateMine(c echo.Context) error {
	var request dtos.UpdateTrainerInviteDto
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}
	result, err := ctrl.service.UpdateMine(c.Request().Context(), request)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (ctrl *TrainerInviteController) lookup(c echo.Context) error {
	result, err := ctrl.service.Lookup(c.Request().Context(), c.Param("code"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (ctrl *TrainerInviteController) join(c echo.Context) error {
	result, err := ctrl.service.Join(c.Request().Context(), c.Param("code"))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, result)
}
