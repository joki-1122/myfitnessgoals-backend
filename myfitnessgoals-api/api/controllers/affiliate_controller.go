package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"

	"github.com/google/uuid"
)

type AffiliateController struct {
	service interfaces.AffiliateService
}

func NewAffiliate(e *echo.Echo, service interfaces.AffiliateService) *AffiliateController {
	handler := &AffiliateController{service: service}

	base := "/api/v1/affiliates"
	e.POST(base+"/enroll", handler.enroll)
	e.POST(base+"/accept", handler.acceptInvitation)
	e.POST(base+"/reject", handler.rejectInvitation)
	e.GET(base+"/me", handler.getMe)
	e.GET(base+"/referrals", handler.getReferrals)

	adminBase := "/api/v1/admin/affiliates"
	e.GET(adminBase, handler.getAdminInvites, middleware.RequireAdmin)
	e.POST(adminBase+"/invite", handler.inviteTrainer, middleware.RequireAdmin)
	e.DELETE(adminBase+"/:id", handler.cancelInvitation, middleware.RequireAdmin)

	return handler
}

func (ac *AffiliateController) acceptInvitation(c echo.Context) error {
	result, err := ac.service.AcceptInvitation(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AffiliateController) rejectInvitation(c echo.Context) error {
	result, err := ac.service.RejectInvitation(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AffiliateController) enroll(c echo.Context) error {
	result, err := ac.service.Enroll(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ac *AffiliateController) getMe(c echo.Context) error {
	result, err := ac.service.GetMe(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AffiliateController) getAdminInvites(c echo.Context) error {
	var request requests.PaginationRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	result, err := ac.service.GetAdminInvites(
		c.Request().Context(),
		request.GetPage(),
		request.GetPageSize(),
		c.QueryParam("search"),
		c.QueryParam("status"),
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ac *AffiliateController) inviteTrainer(c echo.Context) error {
	var request requests.InviteAffiliateRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	trainerID, err := uuid.Parse(request.TrainerID)
	if err != nil {
		return errors.NewInvalidUUIDError("trainer_id", err)
	}

	result, err := ac.service.InviteTrainer(c.Request().Context(), trainerID, request.ContractTerms, request.CommissionPercentage)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, result)
}

func (ac *AffiliateController) cancelInvitation(c echo.Context) error {
	affiliateID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return errors.NewInvalidUUIDError("id", err)
	}

	if err := ac.service.CancelInvitation(c.Request().Context(), affiliateID); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ac *AffiliateController) getReferrals(c echo.Context) error {
	var request requests.PaginationRequest
	if err := c.Bind(&request); err != nil {
		return errors.NewInvalidRequestFormatError(err)
	}

	result, err := ac.service.GetReferrals(c.Request().Context(), request.GetPage(), request.GetPageSize())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}
