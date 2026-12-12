package controllers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
)

type AdminExerciseTemplateController struct {
	adminExerciseTemplateSvc interfaces.AdminExerciseTemplateService
}

func NewAdminExerciseTemplate(
	e *echo.Echo,
	adminExerciseTemplateSvc interfaces.AdminExerciseTemplateService,
) *AdminExerciseTemplateController {
	handler := &AdminExerciseTemplateController{
		adminExerciseTemplateSvc: adminExerciseTemplateSvc,
	}

	base := "/api/v1/admin/exercises/template"

	e.GET(base, handler.getPaginated, middleware.RequireAdmin)
	e.POST(base, handler.create, middleware.RequireAdmin)
	e.PATCH(base+"/:id", handler.update, middleware.RequireAdmin)
	e.DELETE(base+"/:id", handler.delete, middleware.RequireAdmin)
	e.POST(base+"/:id/image", handler.uploadImage, middleware.RequireAdmin)

	return handler
}

func (ctrl *AdminExerciseTemplateController) getPaginated(c echo.Context) error {
	var req requests.PaginationRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	response, err := ctrl.adminExerciseTemplateSvc.GetPaginatedSystemTemplates(
		ctx,
		req.GetPage(),
		req.GetPageSize(),
		req.GetSearch(),
		req.GetMuscleGroup(),
		req.GetEquipment(),
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response)
}

func (ctrl *AdminExerciseTemplateController) create(c echo.Context) error {
	var req requests.CreateSystemExerciseTemplateRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	id, err := ctrl.adminExerciseTemplateSvc.CreateSystemTemplate(ctx, req.ToCommand())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id})
}

func (ctrl *AdminExerciseTemplateController) update(c echo.Context) error {
	var req requests.UpdateSystemExerciseTemplateRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	cmd := req.ToCommand(id)
	if err := ctrl.adminExerciseTemplateSvc.UpdateSystemTemplate(ctx, &cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *AdminExerciseTemplateController) delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	if err := ctrl.adminExerciseTemplateSvc.DeleteSystemTemplate(ctx, id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *AdminExerciseTemplateController) uploadImage(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	file, err := c.FormFile("file")
	if err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	imageUrl, err := ctrl.adminExerciseTemplateSvc.UploadTemplateImage(ctx, id, file)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]string{"image_url": imageUrl})
}
