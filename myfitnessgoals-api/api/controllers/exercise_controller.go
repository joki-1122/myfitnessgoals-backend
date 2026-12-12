package controllers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

type ExerciseController struct {
	exerciseService interfaces.ExerciseService
}

func NewExercise(
	e *echo.Echo,
	exerciseService interfaces.ExerciseService,
) *ExerciseController {
	handler := &ExerciseController{
		exerciseService: exerciseService,
	}

	base := "/api/v1/exercises"

	e.POST(base+"/create", handler.createExercise)
	e.PATCH(base+"/:id", handler.updateExercise)
	e.DELETE(base+"/:id", handler.deleteExercise)

	return handler
}

func (wc *ExerciseController) createExercise(c echo.Context) error {
	var request requests.CreateExerciseRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToCommand()
	ctx := c.Request().Context()

	exercise, err := wc.exerciseService.Create(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, exercise)
}

func (rc *ExerciseController) updateExercise(c echo.Context) error {
	var request requests.UpdateExerciseRequest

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

	exercise, err := rc.exerciseService.Update(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, exercise)
}

func (rc *ExerciseController) deleteExercise(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()
	err = rc.exerciseService.Delete(ctx, id)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
