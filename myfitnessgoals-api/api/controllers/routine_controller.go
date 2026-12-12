package controllers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

type RoutineController struct {
	routineService interfaces.RoutineService
	workoutService interfaces.WorkoutService
}

func NewRoutine(
	e *echo.Echo,
	routineService interfaces.RoutineService,
	workoutService interfaces.WorkoutService,
) *RoutineController {
	handler := &RoutineController{
		routineService: routineService,
		workoutService: workoutService,
	}

	base := "/api/v1/routines"

	e.GET(base, handler.getPaginatedRoutines)
	e.POST(base+"/create", handler.createRoutine)
	e.POST(base+"/:id/assign", handler.assignRoutine)
	e.GET(base+"/:id/last-workout", handler.getLastWorkout)
	e.GET(base+"/:id", handler.getRoutine)
	e.PATCH(base+"/:id", handler.updateRoutine)
	e.DELETE(base+"/:id", handler.deleteRoutine)

	return handler
}

func (rc *RoutineController) createRoutine(c echo.Context) error {
	var request requests.CreateRoutineRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	command := request.ToCommand()

	routine, err := rc.routineService.Create(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, routine)
}

func (rc *RoutineController) assignRoutine(c echo.Context) error {
	var request requests.AssignRoutineRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()
	command := request.ToCommand(id)

	routine, err := rc.routineService.AssignToClient(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, routine)
}

func (rc *RoutineController) getRoutine(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()
	routine, err := rc.routineService.Get(ctx, id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, routine)
}

func (rc *RoutineController) updateRoutine(c echo.Context) error {
	var request requests.UpdateRoutineRequest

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

	routine, err := rc.routineService.Update(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, routine)
}

func (rc *RoutineController) deleteRoutine(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()
	err = rc.routineService.Delete(ctx, id)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (rc *RoutineController) getLastWorkout(c echo.Context) error {
	idStr := c.Param("id")
	routineId, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	clientIdStr := c.QueryParam("client_id")
	if clientIdStr == "" {
		return errors.NewValidationError(errors.ErrRequiredField, "client_id_required", map[string]interface{}{"field": "client_id"})
	}
	clientId, err := uuid.Parse(clientIdStr)
	if err != nil {
		return errors.NewInvalidUUIDError("client_id", err)
	}

	ctx := c.Request().Context()
	workout, err := rc.workoutService.GetLastForRoutine(ctx, routineId, clientId)
	if err != nil {
		return err
	}

	if workout == nil {
		return c.NoContent(http.StatusNoContent)
	}

	return c.JSON(http.StatusOK, workout)
}

func (rc *RoutineController) getPaginatedRoutines(c echo.Context) error {
	var request requests.PaginationRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	var filterUserId *uuid.UUID
	if uid := request.GetUserId(); uid != "" {
		parsed, err := uuid.Parse(uid)
		if err != nil {
			return errors.NewInvalidUUIDError("user_id", err)
		}
		filterUserId = &parsed
	}

	var filterCreatedBy *uuid.UUID
	if cb := request.GetCreatedBy(); cb != "" {
		parsed, err := uuid.Parse(cb)
		if err != nil {
			return errors.NewInvalidUUIDError("created_by", err)
		}
		filterCreatedBy = &parsed
	}

	response, err := rc.routineService.GetPaginated(
		ctx,
		request.GetPage(),
		request.GetPageSize(),
		request.GetSearch(),
		request.GetAssigned(),
		filterUserId,
		filterCreatedBy,
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response)
}
