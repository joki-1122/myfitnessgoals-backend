package controllers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/internal/application/interfaces"
)

type ActivityController struct {
	activityService interfaces.ActivityService
}

func NewActivity(e *echo.Echo, activityService interfaces.ActivityService) *ActivityController {
	ac := &ActivityController{activityService: activityService}

	// Admin read path: a single client's activity trail, newest first,
	// keyset-paginated. Activity is admin-only — clients and trainers cannot
	// read it — so the route is gated by RequireAdmin.
	e.GET("/api/v1/clients/:clientId/activity", ac.listClientActivity, middleware.RequireAdmin)

	return ac
}

// listClientActivity returns one keyset-paginated page of the given client's
// create/edit/delete activity. Accepts ?limit= and an opaque ?cursor=.
func (ac *ActivityController) listClientActivity(c echo.Context) error {
	ctx := c.Request().Context()

	// An unparseable limit falls through to the service default (limit = 0).
	limit := 0
	if raw := c.QueryParam("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}

	page, err := ac.activityService.ListForClient(ctx, c.Param("clientId"), c.QueryParam("cursor"), limit)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, page)
}
