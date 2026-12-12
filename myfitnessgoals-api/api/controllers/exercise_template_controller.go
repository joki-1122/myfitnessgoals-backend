package controllers

import (
	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ExerciseTemplateController struct {
	exerciseService interfaces.ExerciseTemplateService
}

func NewExerciseTemplate(
	e *echo.Echo,
	exerciseService interfaces.ExerciseTemplateService,
) *ExerciseTemplateController {
	handler := &ExerciseTemplateController{
		exerciseService: exerciseService,
	}

	base := "/api/v1/exercises"

	e.GET(base+"/template", handler.getPaginatedExerciseTemplates)
	e.POST(base+"/template", handler.createExerciseTemplate)
	e.PATCH(base+"/template/:id", handler.updateExerciseTemplate)
	e.DELETE(base+"/template/:id", handler.deleteExerciseTemplate)

	return handler
}

func (ec *ExerciseTemplateController) createExerciseTemplate(c echo.Context) error {
	var request requests.CreateExerciseTemplateRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToCommand()
	ctx := c.Request().Context()

	id, err := ec.exerciseService.CreateExerciseTemplate(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(201, map[string]any{
		"id": id,
	})
}

func (ec *ExerciseTemplateController) updateExerciseTemplate(c echo.Context) error {
	var request requests.UpdateExerciseTemplateRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToCommand(id)
	ctx := c.Request().Context()

	err = ec.exerciseService.UpdateExerciseTemplate(ctx, &command)
	if err != nil {
		return err
	}

	return c.NoContent(204)
}

func (ec *ExerciseTemplateController) deleteExerciseTemplate(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	err = ec.exerciseService.DeleteExerciseTemplate(ctx, id)
	if err != nil {
		return err
	}

	return c.NoContent(204)
}

func (ec *ExerciseTemplateController) getPaginatedExerciseTemplates(c echo.Context) error {
	var request requests.PaginationRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	response, err := ec.exerciseService.GetPaginated(
		ctx,
		request.GetPage(),
		request.GetPageSize(),
		request.GetSearch(),
		request.GetMuscleGroup(),
		request.GetEquipment(),
		request.GetMine(),
	)
	if err != nil {
		return err
	}

	return c.JSON(200, response)
}
