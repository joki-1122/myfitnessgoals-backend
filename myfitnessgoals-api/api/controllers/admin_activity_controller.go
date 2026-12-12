package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/repositories"
)

// AdminActivityController exposes the admin activity-tracing list. The route is
// protected by RequireAdmin.
type AdminActivityController struct {
	adminActivitySvc interfaces.AdminActivityService
}

func NewAdminActivity(
	e *echo.Echo,
	adminActivitySvc interfaces.AdminActivityService,
) *AdminActivityController {
	handler := &AdminActivityController{adminActivitySvc: adminActivitySvc}

	e.GET("/api/v1/admin/activity", handler.list, middleware.RequireAdmin)

	return handler
}

func (ctrl *AdminActivityController) list(c echo.Context) error {
	var req requests.ActivityFilterRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if err := req.Validate(); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	filter := repositories.AdminActivityFilter{
		ActorId:      req.GetActorId(),
		SubjectId:    req.GetSubjectId(),
		Action:       req.Action,
		ResourceType: req.ResourceType,
		From:         req.GetFrom(),
		To:           req.GetTo(),
	}

	ctx := c.Request().Context()

	result, err := ctrl.adminActivitySvc.ListActivity(ctx, filter, req.GetPage(), req.GetPageSize())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}
