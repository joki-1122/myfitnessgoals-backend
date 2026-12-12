package controllers

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
)

// AdminClientController exposes the admin clients browse + acquisition stats
// endpoints. Routes are protected by RequireAdmin.
type AdminClientController struct {
	adminClientSvc interfaces.AdminClientService
}

func NewAdminClient(
	e *echo.Echo,
	adminClientSvc interfaces.AdminClientService,
) *AdminClientController {
	handler := &AdminClientController{adminClientSvc: adminClientSvc}

	base := "/api/v1/admin/clients"

	e.GET(base, handler.getPaginated, middleware.RequireAdmin)
	e.GET(base+"/stats", handler.getStats, middleware.RequireAdmin)

	return handler
}

func (ctrl *AdminClientController) getPaginated(c echo.Context) error {
	var req requests.PaginationRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	// Parse the trainer_id query param into a *uuid.UUID. Empty string means
	// "no filter". Anything else must parse cleanly.
	var trainerID *uuid.UUID
	if raw := req.GetTrainerId(); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return apperrors.NewInvalidRequestFormatError(err)
		}
		trainerID = &id
	}

	ctx := c.Request().Context()

	response, err := ctrl.adminClientSvc.GetPaginatedClients(
		ctx,
		req.GetPage(),
		req.GetPageSize(),
		req.GetSearch(),
		trainerID,
		req.GetUnassigned(),
		c.QueryParam("sort"),
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response)
}

func (ctrl *AdminClientController) getStats(c echo.Context) error {
	// `days` is optional — defaults to 30 in the repo if missing or invalid.
	days := 30
	if raw := c.QueryParam("days"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			days = parsed
		}
	}

	ctx := c.Request().Context()

	stats, err := ctrl.adminClientSvc.GetClientStats(ctx, days)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, stats)
}
