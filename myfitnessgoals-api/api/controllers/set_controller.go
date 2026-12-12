package controllers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

type SetController struct {
	setService interfaces.SetService
}

func NewSet(
	e *echo.Echo,
	setService interfaces.SetService,
) *SetController {
	handler := &SetController{
		setService: setService,
	}

	base := "/api/v1/sets"

	e.POST(base+"/create", handler.createSet)
	e.PATCH(base+"/:id", handler.updateSet)
	e.DELETE(base+"/:id", handler.deleteSet)

	return handler
}

func (wc *SetController) createSet(c echo.Context) error {
	var request requests.CreateSetRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToCommand()
	ctx := c.Request().Context()

	set, err := wc.setService.Create(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, set)
}

func (rc *SetController) updateSet(c echo.Context) error {
	var request requests.UpdateSetRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	command := request.ToCommand(id)
	ctx := c.Request().Context()

	set, err := rc.setService.Update(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, set)
}

func (rc *SetController) deleteSet(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()
	err = rc.setService.Delete(ctx, id)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
