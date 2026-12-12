package controllers

import (
	"net/http"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/labstack/echo/v4"
)

type SyncController struct {
	service interfaces.SyncService
}

func NewSync(e *echo.Echo, service interfaces.SyncService) *SyncController {
	handler := &SyncController{
		service: service,
	}

	e.GET("/api/v1/sync/trainers", handler.syncTrainers)
	e.GET("/api/v1/sync/clients", handler.syncClients)
	e.GET("/api/v1/sync/trainingcontracts", handler.syncTrainingContracts)
	e.GET("/api/v1/sync/chats", handler.syncChats)
	e.GET("/api/v1/sync/messages", handler.syncMessages)
	e.GET("api/v1/sync/init/chats", handler.initSyncChats)
	e.GET("api/v1/sync/exercise-templates", handler.syncExerciseTemplates)
	e.GET("api/v1/sync/routines", handler.syncRoutines)
	e.GET("api/v1/sync/program-assignments", handler.syncProgramAssignments)
	e.GET("api/v1/sync/scheduled-sessions", handler.syncScheduledSessions)
	e.GET("api/v1/sync/personal-records", handler.syncPersonalRecords)
	e.GET("api/v1/sync/workouts", handler.syncWorkouts)
	e.GET("api/v1/sync/exercises", handler.syncExercises)
	e.GET("api/v1/sync/sets", handler.syncSets)
	e.GET("api/v1/sync/portfolios", handler.syncPortfolios)

	return handler
}

func (sc *SyncController) syncTrainers(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()

	result, err := sc.service.SyncTrainers(c.Request().Context(), command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncClients(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()
	result, err := sc.service.SyncClients(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncTrainingContracts(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()
	result, err := sc.service.SyncTrainingContracts(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncChats(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()

	result, err := sc.service.SyncChats(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncMessages(c echo.Context) error {
	req := requests.SyncMessagesRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()

	result, err := sc.service.SyncMessages(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) initSyncChats(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := sc.service.InitSyncChats(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncExerciseTemplates(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()

	result, err := sc.service.SyncExerciseTemplates(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncRoutines(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()

	result, err := sc.service.SyncRoutines(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncProgramAssignments(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	result, err := sc.service.SyncProgramAssignments(ctx, req.ToSyncCommand())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncScheduledSessions(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	result, err := sc.service.SyncScheduledSessions(ctx, req.ToSyncCommand())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncPersonalRecords(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	result, err := sc.service.SyncPersonalRecords(ctx, req.ToSyncCommand())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncWorkouts(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()

	result, err := sc.service.SyncWorkouts(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncExercises(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()

	result, err := sc.service.SyncExercises(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncSets(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()

	result, err := sc.service.SyncSets(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SyncController) syncPortfolios(c echo.Context) error {
	req := requests.SyncRequest{}

	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := req.ToSyncCommand()
	ctx := c.Request().Context()

	result, err := sc.service.SyncPortfolios(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}
