package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/internal/application/interfaces"
)

type DashboardController struct {
	dashboardService interfaces.DashboardService
}

func NewDashboard(
	e *echo.Echo,
	dashboardService interfaces.DashboardService,
) *DashboardController {
	handler := &DashboardController{
		dashboardService: dashboardService,
	}

	e.GET("/api/v1/dashboard", handler.getDashboard)

	return handler
}

func (dc *DashboardController) getDashboard(c echo.Context) error {
	performancePeriod := c.QueryParam("performance_period")
	if performancePeriod == "" {
		performancePeriod = "month"
	}

	ctx := c.Request().Context()

	dashboard, err := dc.dashboardService.GetDashboard(ctx, performancePeriod)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, dashboard)
}
