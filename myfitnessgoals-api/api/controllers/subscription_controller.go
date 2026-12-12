package controllers

import (
	"io"
	"net/http"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"
)

type SubscriptionController struct {
	subscriptionService interfaces.SubscriptionService
}

func NewSubscription(
	e *echo.Echo,
	subscriptionService interfaces.SubscriptionService,
) *SubscriptionController {
	handler := &SubscriptionController{
		subscriptionService: subscriptionService,
	}

	base := "/api/v1/subscriptions"

	e.POST(base+"/create", handler.createSubscription)
	e.GET(base+"/plans", handler.getPlans)
	e.GET(base+"/client-limit", handler.getClientLimit)
	e.GET(base+"/status", handler.getStatus)
	e.POST(base+"/webhook", handler.handleWebhook)

	return handler
}

func (sc *SubscriptionController) getStatus(c echo.Context) error {
	ctx := c.Request().Context()

	if contextutils.IsMobile(ctx) {
		return apperrors.NewNotFoundError(
			apperrors.ErrAccountNotFound,
			"resource_not_found",
		)
	}

	result, err := sc.subscriptionService.GetSubscriptionStatus(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SubscriptionController) createSubscription(c echo.Context) error {
	ctx := c.Request().Context()

	if contextutils.IsMobile(ctx) {
		return apperrors.NewNotFoundError(
			apperrors.ErrAccountNotFound,
			"resource_not_found",
		)
	}

	var request requests.CreateSubscriptionRequest

	if err := c.Bind(&request); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	cmd := request.ToCommand()
	url, err := sc.subscriptionService.Create(ctx, &cmd)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]string{"checkout_url": *url})
}

func (sc *SubscriptionController) getPlans(c echo.Context) error {
	ctx := c.Request().Context()

	if contextutils.IsMobile(ctx) {
		return apperrors.NewNotFoundError(
			apperrors.ErrAccountNotFound,
			"resource_not_found",
		)
	}

	plans, err := sc.subscriptionService.GetPlans(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, plans)
}

func (sc *SubscriptionController) getClientLimit(c echo.Context) error {
	ctx := c.Request().Context()

	if contextutils.IsMobile(ctx) {
		return apperrors.NewNotFoundError(
			apperrors.ErrAccountNotFound,
			"resource_not_found",
		)
	}

	result, err := sc.subscriptionService.GetTrainerClientLimit(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (sc *SubscriptionController) handleWebhook(c echo.Context) error {
	const MaxBodyBytes = int64(65536) // prevent huge payloads
	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, MaxBodyBytes)

	payload, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	signature := c.Request().Header.Get("Stripe-Signature")
	if signature == "" {
		return apperrors.NewValidationError(
			apperrors.ErrRequiredField,
			"stripe_signature_required",
			map[string]interface{}{"field": "Stripe-Signature", "location": "header"},
		)
	}

	if err := sc.subscriptionService.ProcessWebhook(c.Request().Context(), payload, signature); err != nil {
		return err
	}
	return c.NoContent(http.StatusOK)
}
