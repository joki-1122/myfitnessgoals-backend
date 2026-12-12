package controllers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/infrastructure/azuread"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// adminNamespace is a private random namespace for deriving deterministic admin UUIDs from email.
// Must not be changed after first deployment — doing so would rotate all admin IDs.
var adminNamespace = uuid.MustParse("f3a2c1e7-4b8d-4f9a-b2e6-1d5c7a3f9e02")

type AdminController struct {
	adminSvc       interfaces.AdminTrainerService
	webhookSvc     interfaces.AdminWebhookService
	paymentSvc     interfaces.AdminPaymentService
	deletionSvc    interfaces.AdminDeletionService
	azureValidator azuread.AzureADValidator
	logger         logging.UnifiedLogger
}

func NewAdmin(
	e *echo.Echo,
	adminSvc interfaces.AdminTrainerService,
	webhookSvc interfaces.AdminWebhookService,
	paymentSvc interfaces.AdminPaymentService,
	deletionSvc interfaces.AdminDeletionService,
	azureValidator azuread.AzureADValidator,
	logger logging.UnifiedLogger,
) *AdminController {
	handler := &AdminController{
		adminSvc:       adminSvc,
		webhookSvc:     webhookSvc,
		paymentSvc:     paymentSvc,
		deletionSvc:    deletionSvc,
		azureValidator: azureValidator,
		logger:         logger,
	}

	e.POST("/api/v1/admin/auth", handler.login)
	e.GET("/api/v1/admin/trainers", handler.getTrainers, middleware.RequireAdmin)
	e.PATCH("/api/v1/admin/trainers/:id/free-access", handler.updateTrainerFreeAccess, middleware.RequireAdmin)
	e.PATCH("/api/v1/admin/trainers/:id/internal", handler.updateTrainerInternal, middleware.RequireAdmin)
	e.PATCH("/api/v1/admin/trainers/:id/verification", handler.updateTrainerVerified, middleware.RequireAdmin)
	e.PATCH("/api/v1/admin/trainers/:id/featured", handler.updateTrainerFeatured, middleware.RequireAdmin)
	e.PATCH("/api/v1/admin/accounts/internal-trainer-access", handler.updateAccountInternalTrainerAccessByEmail, middleware.RequireAdmin)
	e.PATCH("/api/v1/admin/accounts/:id/internal-trainer-access", handler.updateAccountInternalTrainerAccess, middleware.RequireAdmin)
	e.GET("/api/v1/admin/actions", handler.getActions, middleware.RequireAdmin)
	e.GET("/api/v1/admin/stats", handler.getStats, middleware.RequireAdmin)
	e.GET("/api/v1/admin/webhooks", handler.getWebhooks, middleware.RequireAdmin)
	e.GET("/api/v1/admin/webhooks/stats", handler.getWebhookStats, middleware.RequireAdmin)
	e.GET("/api/v1/admin/payments/queue", handler.getPaymentQueue, middleware.RequireAdmin)
	e.GET("/api/v1/admin/invoices", handler.getInvoices, middleware.RequireAdmin)
	e.GET("/api/v1/admin/invoices/:id", handler.getInvoiceByID, middleware.RequireAdmin)
	e.GET("/api/v1/admin/trainers/:id/invoices", handler.getTrainerInvoices, middleware.RequireAdmin)
	e.GET("/api/v1/admin/deletions", handler.getDeletions, middleware.RequireAdmin)

	return handler
}

func (ctrl *AdminController) login(c echo.Context) error {
	var req requests.AdminLoginRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if req.AzureToken == "" {
		return apperrors.NewValidationError(
			apperrors.ErrRequiredField,
			"azure_token_required",
			map[string]interface{}{"field": "azure_token"},
		)
	}

	ctx := c.Request().Context()

	adminEmail, err := ctrl.azureValidator.ValidateToken(req.AzureToken)
	if err != nil {
		ctrl.logger.InfoContext(ctx, "Azure AD token validation failed", zap.Error(err))
		return apperrors.NewUnauthorizedError(
			apperrors.ErrTokenInvalid,
			"azure_token_invalid",
		)
	}

	adminID := uuid.NewSHA1(adminNamespace, []byte(adminEmail))
	token, err := utils.GenerateAuthToken(adminID, adminEmail, entities.AdminAccount, false)
	if err != nil {
		ctrl.logger.ErrorContext(ctx, "Failed to generate admin JWT", zap.Error(err))
		return apperrors.NewInternalError("SYS_INTERNAL", "token_generation_failed", err)
	}

	return c.JSON(http.StatusOK, map[string]string{"token": token})
}

var validTrainerVerificationStatuses = map[string]bool{
	"pending":  true,
	"verified": true,
}

var validSubscriptionFilters = map[string]bool{
	"active":   true,
	"inactive": true,
}

func (ctrl *AdminController) getTrainers(c echo.Context) error {
	var req requests.PaginationRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if req.Status != "" && !validTrainerVerificationStatuses[req.Status] {
		return apperrors.NewInvalidRequestFormatError(errors.New("invalid status: must be pending or verified"))
	}

	if req.SubscriptionFilter != "" && !validSubscriptionFilters[req.SubscriptionFilter] {
		return apperrors.NewInvalidRequestFormatError(errors.New("invalid subscription_filter: must be active or inactive"))
	}

	ctx := c.Request().Context()

	result, err := ctrl.adminSvc.GetTrainersPaginated(ctx, req.GetPage(), req.GetPageSize(), req.GetSearch(), req.GetStatus(), req.GetSubscriptionFilter(), c.QueryParam("sort"))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *AdminController) updateTrainerFreeAccess(c echo.Context) error {
	trainerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewValidationError(
			apperrors.ErrInvalidUUID,
			"invalid_trainer_id",
			map[string]interface{}{"field": "id"},
		)
	}

	var req requests.UpdateFreeAccessRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	claims := middleware.GetAdminClaims(c)

	ctx := c.Request().Context()

	cmd := commands.UpdateTrainerFreeAccessCommand{
		TrainerID:     trainerID,
		HasFreeAccess: req.HasFreeAccess,
		AdminEmail:    claims.Email,
	}

	if err := ctrl.adminSvc.UpdateTrainerFreeAccess(ctx, cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *AdminController) updateTrainerInternal(c echo.Context) error {
	trainerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewValidationError(
			apperrors.ErrInvalidUUID,
			"invalid_trainer_id",
			map[string]interface{}{"field": "id"},
		)
	}

	var req requests.UpdateTrainerInternalRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	claims := middleware.GetAdminClaims(c)
	ctx := c.Request().Context()

	cmd := commands.UpdateTrainerInternalCommand{
		TrainerID:  trainerID,
		IsInternal: req.IsInternal,
		AdminEmail: claims.Email,
	}

	if err := ctrl.adminSvc.UpdateTrainerInternal(ctx, cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *AdminController) updateTrainerVerified(c echo.Context) error {
	trainerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewValidationError(
			apperrors.ErrInvalidUUID,
			"invalid_trainer_id",
			map[string]interface{}{"field": "id"},
		)
	}

	var req requests.UpdateTrainerVerifiedRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	claims := middleware.GetAdminClaims(c)
	ctx := c.Request().Context()

	cmd := commands.UpdateTrainerVerifiedCommand{
		TrainerID:  trainerID,
		IsVerified: req.IsVerified,
		AdminEmail: claims.Email,
	}

	if err := ctrl.adminSvc.UpdateTrainerVerified(ctx, cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *AdminController) updateTrainerFeatured(c echo.Context) error {
	trainerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewValidationError(
			apperrors.ErrInvalidUUID,
			"invalid_trainer_id",
			map[string]interface{}{"field": "id"},
		)
	}

	var req requests.UpdateTrainerFeaturedRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	claims := middleware.GetAdminClaims(c)
	ctx := c.Request().Context()

	cmd := commands.UpdateTrainerFeaturedCommand{
		TrainerID:  trainerID,
		IsFeatured: req.IsFeatured,
		AdminEmail: claims.Email,
	}

	if err := ctrl.adminSvc.UpdateTrainerFeatured(ctx, cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *AdminController) updateAccountInternalTrainerAccess(c echo.Context) error {
	accountID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewValidationError(
			apperrors.ErrInvalidUUID,
			"invalid_account_id",
			map[string]interface{}{"field": "id"},
		)
	}

	var req requests.UpdateInternalTrainerAccessRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	claims := middleware.GetAdminClaims(c)
	ctx := c.Request().Context()

	cmd := commands.UpdateAccountInternalTrainerAccessCommand{
		AccountID:               accountID,
		CanViewInternalTrainers: req.CanViewInternalTrainers,
		AdminEmail:              claims.Email,
	}

	if err := ctrl.adminSvc.UpdateAccountInternalTrainerAccess(ctx, cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *AdminController) updateAccountInternalTrainerAccessByEmail(c echo.Context) error {
	var req requests.UpdateInternalTrainerAccessByEmailRequest
	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if strings.TrimSpace(req.Email) == "" {
		return apperrors.NewValidationError(
			apperrors.ErrRequiredField,
			"email_required",
			map[string]interface{}{"field": "email"},
		)
	}

	claims := middleware.GetAdminClaims(c)
	ctx := c.Request().Context()

	cmd := commands.UpdateAccountInternalTrainerAccessCommand{
		AccountEmail:            req.Email,
		CanViewInternalTrainers: req.CanViewInternalTrainers,
		AdminEmail:              claims.Email,
	}

	if err := ctrl.adminSvc.UpdateAccountInternalTrainerAccess(ctx, cmd); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (ctrl *AdminController) getStats(c echo.Context) error {
	ctx := c.Request().Context()

	stats, err := ctrl.adminSvc.GetStats(ctx)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, stats)
}

func (ctrl *AdminController) getActions(c echo.Context) error {
	var req requests.PaginationRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.adminSvc.GetActionsPaginated(ctx, req.GetPage(), req.GetPageSize())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *AdminController) getWebhooks(c echo.Context) error {
	var req requests.WebhookFilterRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if err := req.Validate(); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.webhookSvc.GetWebhookEventsPaginated(ctx, req.GetPage(), req.GetPageSize(), req.GetFrom(), req.GetTo(), req.Category)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *AdminController) getWebhookStats(c echo.Context) error {
	var req requests.WebhookFilterRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if err := req.Validate(); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	stats, err := ctrl.webhookSvc.GetWebhookStats(ctx, req.GetFrom(), req.GetTo())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, stats)
}

func (ctrl *AdminController) getPaymentQueue(c echo.Context) error {
	var req requests.PaymentQueueRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if err := req.Validate(); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.paymentSvc.GetPaymentQueue(ctx, req.GetPage(), req.GetPageSize(), req.GetStatuses(), strings.TrimSpace(req.Search), req.GetFrom(), req.GetTo())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *AdminController) getInvoices(c echo.Context) error {
	var req requests.InvoiceListRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if err := req.Validate(); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.paymentSvc.GetPaymentQueue(ctx, req.GetPage(), req.GetPageSize(), req.GetStatuses(), strings.TrimSpace(req.Search), req.GetFrom(), req.GetTo())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *AdminController) getInvoiceByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewValidationError(
			apperrors.ErrInvalidUUID,
			"invalid_invoice_id",
			map[string]interface{}{"field": "id"},
		)
	}

	ctx := c.Request().Context()

	item, err := ctrl.paymentSvc.GetInvoiceByID(ctx, id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, item)
}

func (ctrl *AdminController) getTrainerInvoices(c echo.Context) error {
	trainerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return apperrors.NewValidationError(
			apperrors.ErrInvalidUUID,
			"invalid_trainer_id",
			map[string]interface{}{"field": "id"},
		)
	}

	var req requests.TrainerInvoicesRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if err := req.Validate(); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.paymentSvc.GetTrainerInvoices(ctx, trainerID, req.GetPage(), req.GetPageSize(), req.GetStatuses(), req.GetFrom(), req.GetTo())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

func (ctrl *AdminController) getDeletions(c echo.Context) error {
	var req requests.DeletionFilterRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	if err := req.Validate(); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	ctx := c.Request().Context()

	result, err := ctrl.deletionSvc.GetDeletionRecordsPaginated(ctx, req.GetPage(), req.GetPageSize(), req.Status, req.AccountType, strings.TrimSpace(req.Search), req.GetFrom(), req.GetTo())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}
