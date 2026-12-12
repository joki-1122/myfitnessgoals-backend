package controllers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

type ProgramController struct {
	programService interfaces.ProgramService
}

func NewProgram(
	e *echo.Echo,
	programService interfaces.ProgramService,
) *ProgramController {
	handler := &ProgramController{
		programService: programService,
	}

	base := "/api/v1/programs"

	e.GET(base, handler.getPaginatedPrograms)
	e.POST(base+"/create", handler.createProgram)
	e.POST(base+"/:id/assign", handler.assignProgram)
	e.POST(base+"/:id/duplicate", handler.duplicateProgram)
	e.GET(base+"/:id", handler.getProgram)
	e.PATCH(base+"/:id", handler.updateProgram)
	e.DELETE(base+"/:id", handler.deleteProgram)

	e.POST("/api/v1/program-assignments/:id/schedule", handler.scheduleProgram)
	e.PATCH("/api/v1/program-assignments/:id/move-day", handler.moveScheduledWeekday)
	e.PATCH("/api/v1/program-assignments/:id/training-maxes", handler.setTrainingMaxes)
	e.PATCH("/api/v1/program-assignments/:id/cancel", handler.cancelAssignment)
	e.GET("/api/v1/program-assignments/:id/sessions", handler.listAssignmentSessions)
	e.PATCH("/api/v1/scheduled-sessions/:id/reschedule", handler.rescheduleSession)
	e.GET("/api/v1/clients/:clientId/program-assignments", handler.listClientAssignments)

	return handler
}

func (pc *ProgramController) scheduleProgram(c echo.Context) error {
	var request requests.ScheduleProgramRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	command, err := request.ToCommand(id)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	result, err := pc.programService.Schedule(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (pc *ProgramController) rescheduleSession(c echo.Context) error {
	var request requests.RescheduleSessionRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	command, err := request.ToCommand(id)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	result, err := pc.programService.RescheduleSession(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (pc *ProgramController) createProgram(c echo.Context) error {
	var request requests.CreateProgramRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command, err := request.ToCommand()
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	program, err := pc.programService.Create(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, program)
}

func (pc *ProgramController) assignProgram(c echo.Context) error {
	var request requests.AssignProgramRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	command, err := request.ToCommand(id)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	program, err := pc.programService.AssignToClient(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, program)
}

func (pc *ProgramController) duplicateProgram(c echo.Context) error {
	var request requests.DuplicateProgramRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	command := request.ToCommand(id)

	ctx := c.Request().Context()
	program, err := pc.programService.Duplicate(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, program)
}

func (pc *ProgramController) moveScheduledWeekday(c echo.Context) error {
	var request requests.MoveScheduledWeekdayRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	command, err := request.ToCommand(id)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	result, err := pc.programService.MoveScheduledWeekday(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (pc *ProgramController) setTrainingMaxes(c echo.Context) error {
	var request requests.SetTrainingMaxesRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	command, err := request.ToCommand(id)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	result, err := pc.programService.SetTrainingMaxes(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (pc *ProgramController) getProgram(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()
	program, err := pc.programService.Get(ctx, id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, program)
}

func (pc *ProgramController) updateProgram(c echo.Context) error {
	var request requests.UpdateProgramRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	command, err := request.ToCommand(id)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	program, err := pc.programService.Update(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, program)
}

func (pc *ProgramController) deleteProgram(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()
	if err := pc.programService.Delete(ctx, id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (pc *ProgramController) getPaginatedPrograms(c echo.Context) error {
	var request requests.PaginationRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	response, err := pc.programService.GetPaginated(
		ctx,
		request.GetPage(),
		request.GetPageSize(),
		request.GetSearch(),
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response)
}

func (pc *ProgramController) cancelAssignment(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	result, err := pc.programService.CancelAssignment(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (pc *ProgramController) listAssignmentSessions(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	result, err := pc.programService.ListAssignmentSessions(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (pc *ProgramController) listClientAssignments(c echo.Context) error {
	var request requests.PaginationRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	clientId, err := uuid.Parse(c.Param("clientId"))
	if err != nil {
		return errors.NewInvalidUUIDError("clientId", err)
	}

	response, err := pc.programService.ListClientAssignments(
		c.Request().Context(),
		clientId,
		request.GetPage(),
		request.GetPageSize(),
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response)
}
