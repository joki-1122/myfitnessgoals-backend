package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	"time"

	"github.com/labstack/echo/v4/middleware"
)

type ClientController struct {
	service interfaces.ClientService
}

func NewClient(e *echo.Echo, service interfaces.ClientService) *ClientController {
	handler := &ClientController{
		service: service,
	}

	// Rate limiter for registration (5 req/min/IP)
	registerRateLimiter := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(
		middleware.RateLimiterMemoryStoreConfig{Rate: 20, Burst: 20, ExpiresIn: 3 * time.Minute},
	))

	e.POST("/api/v1/clients/register", handler.registerClientHandler, registerRateLimiter)
	e.GET("/api/v1/clients/me", handler.getCurrentClientHandler)
	e.GET("/api/v1/clients/lookup", handler.lookupClientByEmail)
	e.PATCH("/api/v1/clients/me/measurements", handler.updateMeasurements)

	return handler
}

func (sc *ClientController) registerClientHandler(c echo.Context) error {
	var request requests.RegisterClientRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	command := request.ToRegisterClientCommand()
	ctx := c.Request().Context()

	result, err := sc.service.RegisterClient(ctx, command)
	if err != nil {
		return err
	}

	// #355: the new user is logged in straight away (same body as login).
	return c.JSON(http.StatusCreated, loginResponseBody(result))
}

func (sc *ClientController) getCurrentClientHandler(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := sc.service.GetCurrentClient(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (cc *ClientController) updateMeasurements(c echo.Context) error {
	var r requests.UpdateMeasurementsRequest

	if err := c.Bind(&r); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()
	cmd := r.ToCommand()

	if err := cc.service.UpdateMeasurements(ctx, cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (cc *ClientController) lookupClientByEmail(c echo.Context) error {
	email := c.QueryParam("email")
	if email == "" {
		return errors.NewValidationError(errors.ErrRequiredField, "email_required", map[string]interface{}{
			"field": "email",
		})
	}

	ctx := c.Request().Context()

	result, err := cc.service.FindClientByEmail(ctx, email)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}
