package controllers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type WorkoutController struct {
	workoutService       interfaces.WorkoutService
	workoutImportService interfaces.WorkoutImportService
}

func NewWorkout(
	e *echo.Echo,
	workoutService interfaces.WorkoutService,
	workoutImportService interfaces.WorkoutImportService,
) *WorkoutController {
	handler := &WorkoutController{
		workoutService:       workoutService,
		workoutImportService: workoutImportService,
	}

	base := "/api/v1/workouts"

	e.GET(base, handler.getPaginatedWorkouts)
	e.POST(base+"/create", handler.createWorkout)
	e.POST(base+"/import", handler.importWorkouts)
	e.GET(base+"/:id", handler.getWorkout)
	e.PATCH(base+"/:id", handler.updateWorkout)
	e.DELETE(base+"/:id", handler.deleteWorkout)

	return handler
}

type exerciseMappingRequest struct {
	CsvName    string    `json:"csv_name"`
	TemplateId uuid.UUID `json:"template_id"`
}

func (wc *WorkoutController) importWorkouts(c echo.Context) error {
	c.Request().Body = http.MaxBytesReader(c.Response().Writer, c.Request().Body, 10<<20)

	file, _, err := c.Request().FormFile("file")
	if err != nil {
		return errors.NewValidationError(errors.ErrRequiredField, "file_required", map[string]interface{}{"field": "file"})
	}
	defer func() {
		_ = file.Close()
	}()

	exerciseMappings := map[string]uuid.UUID{}
	if raw := strings.TrimSpace(c.FormValue("exercise_mappings")); raw != "" {
		var mappings []exerciseMappingRequest
		if err := json.Unmarshal([]byte(raw), &mappings); err != nil {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_exercise_mappings", map[string]interface{}{"field": "exercise_mappings"})
		}
		for _, m := range mappings {
			exerciseMappings[m.CsvName] = m.TemplateId
		}
	}

	// IANA timezone the CSV times were recorded in (e.g. "Europe/Zagreb"); form field or query param.
	timezone := strings.TrimSpace(c.FormValue("timezone"))
	if timezone == "" {
		timezone = strings.TrimSpace(c.QueryParam("timezone"))
	}

	dryRun := c.QueryParam("dry_run") == "true"
	result, err := wc.workoutImportService.ImportFromCSV(c.Request().Context(), file, exerciseMappings, timezone, dryRun)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (wc *WorkoutController) createWorkout(c echo.Context) error {
	var request requests.CreateWorkoutRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command, err := request.ToCommand()
	if err != nil {
		return err
	}
	ctx := c.Request().Context()

	workout, err := wc.workoutService.Create(ctx, command)
	if err != nil {
		return err
	}

	return c.JSON(201, workout)
}

func (rc *WorkoutController) updateWorkout(c echo.Context) error {
	var request requests.UpdateWorkoutRequest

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

	workout, err := rc.workoutService.Update(ctx, &command)
	if err != nil {
		return err
	}

	return c.JSON(200, workout)
}

func (rc *WorkoutController) deleteWorkout(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	err = rc.workoutService.Delete(ctx, id)
	if err != nil {
		return err
	}

	return c.NoContent(204)
}

func (wc *WorkoutController) getWorkout(c echo.Context) error {
	idStr := c.Param("id")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	workout, err := wc.workoutService.Get(ctx, id)
	if err != nil {
		return err
	}

	return c.JSON(200, workout)
}

func (wc *WorkoutController) getPaginatedWorkouts(c echo.Context) error {
	var request requests.PaginationRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	// Parse optional user_id query param
	var userId *uuid.UUID
	if userIdStr := request.GetUserId(); userIdStr != "" {
		parsedId, err := uuid.Parse(userIdStr)
		if err != nil {
			return errors.NewInvalidUUIDError("user_id", err)
		}
		userId = &parsedId
	}

	// Parse optional date filters
	var dateFrom, dateTo *time.Time
	if df := request.GetDateFrom(); df != "" {
		parsed, err := time.Parse("2006-01-02", df)
		if err != nil {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_date_from", map[string]interface{}{"field": "date_from"})
		}
		dateFrom = &parsed
	}
	if dt := request.GetDateTo(); dt != "" {
		parsed, err := time.Parse("2006-01-02", dt)
		if err != nil {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_date_to", map[string]interface{}{"field": "date_to"})
		}
		endOfDay := parsed.Add(24*time.Hour - time.Nanosecond)
		dateTo = &endOfDay
	}

	response, err := wc.workoutService.GetPaginated(
		ctx,
		request.GetPage(),
		request.GetPageSize(),
		request.GetSearch(),
		userId,
		dateFrom,
		dateTo,
	)
	if err != nil {
		return err
	}

	return c.JSON(200, response)
}
