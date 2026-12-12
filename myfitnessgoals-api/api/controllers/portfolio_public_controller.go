package controllers

import (
	"net/http"
	"regexp"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
)

var portfolioSlugRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$`)

// PortfolioPublicController handles public (no-auth) portfolio endpoints.
type PortfolioPublicController struct {
	service interfaces.PortfolioService
}

func NewPortfolioPublic(publicGroup *echo.Group, service interfaces.PortfolioService) *PortfolioPublicController {
	ctrl := &PortfolioPublicController{service: service}

	publicGroup.GET("/api/v1/trainers/:id/portfolio", ctrl.getPublicProfile)
	publicGroup.GET("/api/v1/trainers/by-slug/:slug/portfolio", ctrl.getPublicProfileBySlug)
	publicGroup.GET("/api/v1/trainer-tags", ctrl.getAllTags)

	return ctrl
}

func (ctrl *PortfolioPublicController) getPublicProfile(c echo.Context) error {
	trainerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	lang := resolveLanguage(c)
	ctx := c.Request().Context()

	result, err := ctrl.service.GetPublicProfileById(ctx, trainerID, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioPublicController) getPublicProfileBySlug(c echo.Context) error {
	slug := c.Param("slug")
	if !portfolioSlugRegex.MatchString(slug) {
		return errors.NewValidationError(errors.ErrRequiredField, "slug_invalid_format", map[string]interface{}{"field": "slug"})
	}

	lang := resolveLanguage(c)
	ctx := c.Request().Context()

	result, err := ctrl.service.GetPublicProfile(ctx, slug, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *PortfolioPublicController) getAllTags(c echo.Context) error {
	lang := resolveLanguage(c)
	ctx := c.Request().Context()

	result, err := ctrl.service.GetAllTags(ctx, lang)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}
