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

type TrainerController struct {
	service interfaces.TrainerService
}

func NewTrainer(e *echo.Echo, service interfaces.TrainerService) *TrainerController {
	handler := &TrainerController{
		service: service,
	}

	// Rate limiter for registration (5 req/min/IP)
	registerRateLimiter := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(
		middleware.RateLimiterMemoryStoreConfig{Rate: 20, Burst: 20, ExpiresIn: 3 * time.Minute},
	))

	e.POST("/api/v1/trainers/register", handler.registerTrainerHandler, registerRateLimiter)
	e.GET("/api/v1/trainers/me", handler.getCurrentTrainerHandler)
	e.GET("/api/v1/trainers", handler.getPaginatedTrainers)

	return handler
}

func (ctrl *TrainerController) registerTrainerHandler(c echo.Context) error {
	var request requests.RegisterTrainerRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	cmd := request.ToRegisterTrainerCommand()
	ctx := c.Request().Context()

	result, err := ctrl.service.RegisterTrainer(ctx, cmd)
	if err != nil {
		return err
	}

	// #355: the new user is logged in straight away (same body as login).
	return c.JSON(http.StatusCreated, loginResponseBody(result))
}

func (ctrl *TrainerController) getCurrentTrainerHandler(c echo.Context) error {
	ctx := c.Request().Context()
	result, err := ctrl.service.GetCurrentTrainer(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *TrainerController) getPaginatedTrainers(c echo.Context) error {
	var request requests.PaginationRequest

	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	response, err := ctrl.service.GetPaginated(
		ctx,
		request.GetPage(),
		request.GetPageSize(),
		request.GetSearch(),
		resolveLanguage(c),
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response)
}
