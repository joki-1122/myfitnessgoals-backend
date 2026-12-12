package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

type AnalyticsController struct {
	analyticsService interfaces.AnalyticsService
}

func NewAnalytics(e *echo.Echo, analyticsService interfaces.AnalyticsService) *AnalyticsController {
	handler := &AnalyticsController{analyticsService: analyticsService}

	e.GET("/api/v1/analytics/clients/:client_id/trends", handler.getClientTrends)
	e.GET("/api/v1/analytics/me/trends", handler.getSelfTrends)
	e.GET("/api/v1/analytics/clients/:client_id/history-summary", handler.getClientHistorySummary)
	e.GET("/api/v1/analytics/me/history-summary", handler.getSelfHistorySummary)
	e.GET("/api/v1/analytics/me/exercises/:exercise_template_id/history", handler.getSelfExerciseHistory)
	e.GET("/api/v1/analytics/clients/:client_id/exercises/:exercise_template_id/history", handler.getClientExerciseHistory)
	e.GET("/api/v1/analytics/me/exercises/:exercise_template_id/stats", handler.getSelfExerciseStats)
	e.GET("/api/v1/analytics/clients/:client_id/exercises/:exercise_template_id/stats", handler.getClientExerciseStats)
	e.POST("/api/v1/analytics/clients/:client_id/body-metrics", handler.createBodyMeasurement)
	e.GET("/api/v1/analytics/clients/:client_id/body-metrics", handler.listBodyMeasurements)
	e.POST("/api/v1/analytics/me/body-metrics", handler.createSelfBodyMeasurement)
	e.GET("/api/v1/analytics/me/body-metrics", handler.listSelfBodyMeasurements)
	e.POST("/api/v1/analytics/me/readiness", handler.createSelfReadinessEntry)
	e.GET("/api/v1/analytics/me/readiness", handler.listSelfReadinessEntries)
	e.GET("/api/v1/analytics/clients/:client_id/readiness", handler.listReadinessEntries)
	e.POST("/api/v1/analytics/clients/:client_id/goal-phases", handler.createGoalPhase)
	e.GET("/api/v1/analytics/clients/:client_id/goal-phases", handler.listGoalPhases)
	e.POST("/api/v1/analytics/me/goal-phases", handler.createSelfGoalPhase)
	e.GET("/api/v1/analytics/me/goal-phases", handler.listSelfGoalPhases)

	return handler
}

func (ac *AnalyticsController) getClientTrends(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	var req requests.GetClientTrendsRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd := &commands.GetClientTrendsCommand{
		ClientID:    clientID,
		Granularity: req.GetGranularity(),
		Timezone:    req.GetTimezone(),
		Language:    contextutils.GetLanguage(c.Request().Context()),
	}

	if req.From != "" {
		parsed, err := parseAnalyticsDate(req.From)
		if err != nil {
			return apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_from_date",
				map[string]interface{}{"field": "from"},
			)
		}
		cmd.From = &parsed
	}

	if req.To != "" {
		parsed, err := parseAnalyticsDate(req.To)
		if err != nil {
			return apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_to_date",
				map[string]interface{}{"field": "to"},
			)
		}
		cmd.To = &parsed
	}

	if strings.TrimSpace(req.ExerciseIDs) != "" {
		parts := strings.Split(req.ExerciseIDs, ",")
		cmd.ExerciseTemplateIDs = make([]uuid.UUID, 0, len(parts))
		for _, part := range parts {
			p := strings.TrimSpace(part)
			if p == "" {
				continue
			}
			id, err := uuid.Parse(p)
			if err != nil {
				return apperrors.NewValidationError(
					apperrors.ErrInvalidUUID,
					"invalid_analytics_exercise_id",
					map[string]interface{}{"value": p},
				)
			}
			cmd.ExerciseTemplateIDs = append(cmd.ExerciseTemplateIDs, id)
		}
	}

	ctx := c.Request().Context()
	result, err := ac.analyticsService.GetClientTrends(ctx, cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) getSelfTrends(c echo.Context) error {
	var req requests.GetSelfTrendsRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd := &commands.GetSelfTrendsCommand{
		Granularity: req.GetGranularity(),
		Timezone:    req.GetTimezone(),
		Language:    contextutils.GetLanguage(c.Request().Context()),
	}

	if req.From != "" {
		parsed, err := parseAnalyticsDate(req.From)
		if err != nil {
			return apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_from_date",
				map[string]interface{}{"field": "from"},
			)
		}
		cmd.From = &parsed
	}

	if req.To != "" {
		parsed, err := parseAnalyticsDate(req.To)
		if err != nil {
			return apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_to_date",
				map[string]interface{}{"field": "to"},
			)
		}
		cmd.To = &parsed
	}

	if strings.TrimSpace(req.ExerciseIDs) != "" {
		parts := strings.Split(req.ExerciseIDs, ",")
		cmd.ExerciseTemplateIDs = make([]uuid.UUID, 0, len(parts))
		for _, part := range parts {
			p := strings.TrimSpace(part)
			if p == "" {
				continue
			}
			id, err := uuid.Parse(p)
			if err != nil {
				return apperrors.NewValidationError(
					apperrors.ErrInvalidUUID,
					"invalid_analytics_exercise_id",
					map[string]interface{}{"value": p},
				)
			}
			cmd.ExerciseTemplateIDs = append(cmd.ExerciseTemplateIDs, id)
		}
	}

	ctx := c.Request().Context()
	result, err := ac.analyticsService.GetSelfTrends(ctx, cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) getClientHistorySummary(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	var req requests.GetClientHistorySummaryRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd := &commands.GetClientHistorySummaryCommand{
		ClientID: clientID,
		Period:   req.Period,
		Timezone: req.GetTimezone(),
	}

	if req.From != "" {
		parsed, err := parseAnalyticsDate(req.From)
		if err != nil {
			return apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_from_date",
				map[string]interface{}{"field": "from"},
			)
		}
		cmd.From = &parsed
	}

	if req.To != "" {
		parsed, err := parseAnalyticsDate(req.To)
		if err != nil {
			return apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_to_date",
				map[string]interface{}{"field": "to"},
			)
		}
		cmd.To = &parsed
	}

	result, err := ac.analyticsService.GetClientHistorySummary(c.Request().Context(), cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) getSelfHistorySummary(c echo.Context) error {
	var req requests.GetSelfHistorySummaryRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd := &commands.GetSelfHistorySummaryCommand{
		Period:   req.Period,
		Timezone: req.GetTimezone(),
	}

	if req.From != "" {
		parsed, err := parseAnalyticsDate(req.From)
		if err != nil {
			return apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_from_date",
				map[string]interface{}{"field": "from"},
			)
		}
		cmd.From = &parsed
	}

	if req.To != "" {
		parsed, err := parseAnalyticsDate(req.To)
		if err != nil {
			return apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_analytics_to_date",
				map[string]interface{}{"field": "to"},
			)
		}
		cmd.To = &parsed
	}

	result, err := ac.analyticsService.GetSelfHistorySummary(c.Request().Context(), cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) getSelfExerciseHistory(c echo.Context) error {
	templateID, err := uuid.Parse(c.Param("exercise_template_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("exercise_template_id", err)
	}

	from, to, limit, err := parseRangeAndLimit(c)
	if err != nil {
		return err
	}

	result, err := ac.analyticsService.GetSelfExerciseHistory(c.Request().Context(), templateID, from, to, limit)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) getClientExerciseHistory(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	templateID, err := uuid.Parse(c.Param("exercise_template_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("exercise_template_id", err)
	}

	from, to, limit, err := parseRangeAndLimit(c)
	if err != nil {
		return err
	}

	result, err := ac.analyticsService.GetClientExerciseHistory(c.Request().Context(), clientID, templateID, from, to, limit)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) getSelfExerciseStats(c echo.Context) error {
	templateID, err := uuid.Parse(c.Param("exercise_template_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("exercise_template_id", err)
	}

	from, to, _, err := parseRangeAndLimit(c)
	if err != nil {
		return err
	}

	lang := contextutils.GetLanguage(c.Request().Context())
	result, err := ac.analyticsService.GetSelfExerciseStats(c.Request().Context(), templateID, from, to, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) getClientExerciseStats(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	templateID, err := uuid.Parse(c.Param("exercise_template_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("exercise_template_id", err)
	}

	from, to, _, err := parseRangeAndLimit(c)
	if err != nil {
		return err
	}

	lang := contextutils.GetLanguage(c.Request().Context())
	result, err := ac.analyticsService.GetClientExerciseStats(c.Request().Context(), clientID, templateID, from, to, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) createBodyMeasurement(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	var req requests.CreateClientBodyMeasurementRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd, err := req.ToCommand(clientID)
	if err != nil {
		return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_analytics_recorded_at", nil)
	}

	result, err := ac.analyticsService.AddClientBodyMeasurement(c.Request().Context(), cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ac *AnalyticsController) listBodyMeasurements(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	from, to, limit, err := parseRangeAndLimit(c)
	if err != nil {
		return err
	}

	result, err := ac.analyticsService.ListClientBodyMeasurements(c.Request().Context(), clientID, from, to, limit)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) createSelfReadinessEntry(c echo.Context) error {
	ctx := c.Request().Context()
	userIDStr := contextutils.GetUserID(ctx)
	if userIDStr == "" {
		return apperrors.NewUnauthorizedError(apperrors.ErrTokenInvalid, "user_not_found_in_context")
	}

	clientID, err := uuid.Parse(userIDStr)
	if err != nil {
		return apperrors.NewInvalidUUIDError("user_id", err)
	}

	var req requests.CreateSelfReadinessEntryRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd, err := req.ToCommand(clientID)
	if err != nil {
		return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_analytics_recorded_at", nil)
	}

	result, err := ac.analyticsService.AddSelfReadinessEntry(ctx, cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ac *AnalyticsController) listSelfReadinessEntries(c echo.Context) error {
	from, to, limit, err := parseRangeAndLimit(c)
	if err != nil {
		return err
	}

	lang := contextutils.GetLanguage(c.Request().Context())
	result, err := ac.analyticsService.ListSelfReadinessEntriesLocalized(c.Request().Context(), from, to, limit, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) listReadinessEntries(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	from, to, limit, err := parseRangeAndLimit(c)
	if err != nil {
		return err
	}

	lang := contextutils.GetLanguage(c.Request().Context())
	result, err := ac.analyticsService.ListClientReadinessEntriesLocalized(c.Request().Context(), clientID, from, to, limit, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) createGoalPhase(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	var req requests.CreateClientGoalPhaseRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd, err := req.ToCommand(clientID)
	if err != nil {
		return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_goal_phase_date", nil)
	}

	result, err := ac.analyticsService.AddClientGoalPhase(c.Request().Context(), cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ac *AnalyticsController) listGoalPhases(c echo.Context) error {
	clientID, err := uuid.Parse(c.Param("client_id"))
	if err != nil {
		return apperrors.NewInvalidUUIDError("client_id", err)
	}

	var activeOn *time.Time
	if raw := strings.TrimSpace(c.QueryParam("active_on")); raw != "" {
		parsed, err := parseAnalyticsDate(raw)
		if err != nil {
			return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_active_on_date", nil)
		}
		activeOn = &parsed
	}

	result, err := ac.analyticsService.ListClientGoalPhases(c.Request().Context(), clientID, activeOn)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) createSelfBodyMeasurement(c echo.Context) error {
	ctx := c.Request().Context()
	userIDStr := contextutils.GetUserID(ctx)
	if userIDStr == "" {
		return apperrors.NewUnauthorizedError(apperrors.ErrTokenInvalid, "user_not_found_in_context")
	}

	clientID, err := uuid.Parse(userIDStr)
	if err != nil {
		return apperrors.NewInvalidUUIDError("user_id", err)
	}

	var req requests.CreateSelfBodyMeasurementRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd, err := req.ToCommand(clientID)
	if err != nil {
		return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_analytics_recorded_at", nil)
	}

	result, err := ac.analyticsService.AddSelfBodyMeasurement(ctx, cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ac *AnalyticsController) listSelfBodyMeasurements(c echo.Context) error {
	from, to, limit, err := parseRangeAndLimit(c)
	if err != nil {
		return err
	}

	result, err := ac.analyticsService.ListSelfBodyMeasurements(c.Request().Context(), from, to, limit)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AnalyticsController) createSelfGoalPhase(c echo.Context) error {
	ctx := c.Request().Context()
	userIDStr := contextutils.GetUserID(ctx)
	if userIDStr == "" {
		return apperrors.NewUnauthorizedError(apperrors.ErrTokenInvalid, "user_not_found_in_context")
	}

	clientID, err := uuid.Parse(userIDStr)
	if err != nil {
		return apperrors.NewInvalidUUIDError("user_id", err)
	}

	var req requests.CreateSelfGoalPhaseRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd, err := req.ToCommand(clientID)
	if err != nil {
		return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_goal_phase_data", nil)
	}

	result, err := ac.analyticsService.AddSelfGoalPhase(ctx, cmd)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ac *AnalyticsController) listSelfGoalPhases(c echo.Context) error {
	var activeOn *time.Time
	if raw := strings.TrimSpace(c.QueryParam("active_on")); raw != "" {
		parsed, err := parseAnalyticsDate(raw)
		if err != nil {
			return apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_active_on_date", nil)
		}
		activeOn = &parsed
	}

	result, err := ac.analyticsService.ListSelfGoalPhases(c.Request().Context(), activeOn)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func parseAnalyticsDate(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, errors.New("invalid date")
}

func parseRangeAndLimit(c echo.Context) (from, to *time.Time, limit int, err error) {
	if raw := strings.TrimSpace(c.QueryParam("from")); raw != "" {
		parsed, err := parseAnalyticsDate(raw)
		if err != nil {
			return nil, nil, 0, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_analytics_from_date", nil)
		}
		from = &parsed
	}

	if raw := strings.TrimSpace(c.QueryParam("to")); raw != "" {
		parsed, err := parseAnalyticsDate(raw)
		if err != nil {
			return nil, nil, 0, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_analytics_to_date", nil)
		}
		to = &parsed
	}

	if from != nil && to != nil && from.After(*to) {
		return nil, nil, 0, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_analytics_date_range", nil)
	}

	limit = 100
	if raw := strings.TrimSpace(c.QueryParam("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			return nil, nil, 0, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_analytics_limit", nil)
		}
		if v > 500 {
			v = 500
		}
		limit = v
	}

	return from, to, limit, nil
}
