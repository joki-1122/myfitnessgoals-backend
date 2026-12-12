package controllers

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

// --- Request structs ---

type CreateTagRequest struct {
	Slug      string `json:"slug"`
	NameEn    string `json:"name_en"`
	NameHr    string `json:"name_hr"`
	Category  string `json:"category"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
}

type UpdateTagRequest struct {
	Slug      string `json:"slug"`
	NameEn    string `json:"name_en"`
	NameHr    string `json:"name_hr"`
	Category  string `json:"category"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
}

// --- Controller ---

type AdminTagController struct {
	service interfaces.AdminTagService
}

func NewAdminTag(e *echo.Echo, service interfaces.AdminTagService) *AdminTagController {
	ctrl := &AdminTagController{service: service}

	e.GET("/api/v1/admin/trainer-tags", ctrl.getAllTags, middleware.RequireAdmin)
	e.POST("/api/v1/admin/trainer-tags", ctrl.createTag, middleware.RequireAdmin)
	e.PUT("/api/v1/admin/trainer-tags/:id", ctrl.updateTag, middleware.RequireAdmin)
	e.DELETE("/api/v1/admin/trainer-tags/:id", ctrl.deleteTag, middleware.RequireAdmin)

	return ctrl
}

// --- Handlers ---

func (ctrl *AdminTagController) getAllTags(c echo.Context) error {
	ctx := c.Request().Context()
	result, err := ctrl.service.GetAllTags(ctx)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (ctrl *AdminTagController) createTag(c echo.Context) error {
	var req CreateTagRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.service.CreateTag(ctx, req.Slug, req.NameEn, req.NameHr, req.Category, req.Icon, req.SortOrder)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ctrl *AdminTagController) updateTag(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	var req UpdateTagRequest
	if err := c.Bind(&req); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.service.UpdateTag(ctx, id, req.Slug, req.NameEn, req.NameHr, req.Category, req.Icon, req.SortOrder)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *AdminTagController) deleteTag(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	ctx := c.Request().Context()

	if err := ctrl.service.DeleteTag(ctx, id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
