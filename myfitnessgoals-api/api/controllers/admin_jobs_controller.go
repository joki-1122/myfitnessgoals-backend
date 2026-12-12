package controllers

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"myfitnessgoals-api/api/middleware"
	"myfitnessgoals-api/api/models/requests"
	"myfitnessgoals-api/internal/application/services"
	apperrors "myfitnessgoals-api/internal/common/errors"
)

// Response DTOs decouple the wire format from the internal job result structs;
// the admin frontend is built against these exact snake_case shapes.
type subscriptionRemindersJobResponse struct {
	Scanned  int `json:"scanned"`
	Notified int `json:"notified"`
	Failed   int `json:"failed"`
}

type weeklyMeasurementRemindersJobResponse struct {
	ScannedClients  int    `json:"scanned_clients"`
	EligibleClients int    `json:"eligible_clients"`
	NotifiedClients int    `json:"notified_clients"`
	Cutoff          string `json:"cutoff"`
}

type sessionRemindersJobResponse struct {
	ScannedSessions  int `json:"scanned_sessions"`
	NotifiedSessions int `json:"notified_sessions"`
}

type portfolioActivationCampaignJobResponse struct {
	ScannedTrainers  int `json:"scanned_trainers"`
	EligibleTrainers int `json:"eligible_trainers"`
	NotifiedTrainers int `json:"notified_trainers"`
}

type contractExpirationJobResponse struct {
	Count int `json:"count"`
}

type retentionJobResponse struct {
	Scanned  int `json:"scanned"`
	Notified int `json:"notified"`
}

type testSubscriptionReminderResponse struct {
	AccountID       string `json:"account_id"`
	Sent            bool   `json:"sent"`
	TokenRegistered *bool  `json:"token_registered,omitempty"`
}

type AdminJobsController struct {
	adminJobsSvc *services.AdminJobsService
}

func NewAdminJobs(
	e *echo.Echo,
	adminJobsSvc *services.AdminJobsService,
) *AdminJobsController {
	handler := &AdminJobsController{
		adminJobsSvc: adminJobsSvc,
	}

	base := "/api/v1/admin/jobs"

	e.POST(base+"/subscription-reminders", handler.runSubscriptionReminders, middleware.RequireAdmin)
	e.POST(base+"/weekly-measurement-reminders", handler.runWeeklyMeasurementReminders, middleware.RequireAdmin)
	e.POST(base+"/session-reminders", handler.runSessionReminders, middleware.RequireAdmin)
	e.POST(base+"/portfolio-activation-campaign", handler.runPortfolioActivationCampaign, middleware.RequireAdmin)
	e.POST(base+"/contract-expiration", handler.runContractExpiration, middleware.RequireAdmin)
	e.POST(base+"/test-subscription-reminder", handler.sendTestSubscriptionReminder, middleware.RequireAdmin)
	e.POST(base+"/missed-session-alerts", handler.runMissedSessionAlerts, middleware.RequireAdmin)
	e.POST(base+"/program-completion", handler.runProgramCompletion, middleware.RequireAdmin)
	e.POST(base+"/inactive-clients-summaries", handler.runInactiveClientsSummaries, middleware.RequireAdmin)
	e.POST(base+"/contract-ending-reminders", handler.runContractEndingReminders, middleware.RequireAdmin)

	return handler
}

func (ctrl *AdminJobsController) runSubscriptionReminders(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := ctrl.adminJobsSvc.RunSubscriptionReminders(ctx, middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, subscriptionRemindersJobResponse{
		Scanned:  result.Scanned,
		Notified: result.Notified,
		Failed:   result.Failed,
	})
}

func (ctrl *AdminJobsController) runWeeklyMeasurementReminders(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := ctrl.adminJobsSvc.RunWeeklyMeasurementReminders(ctx, middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, weeklyMeasurementRemindersJobResponse{
		ScannedClients:  result.ScannedClients,
		EligibleClients: result.EligibleClients,
		NotifiedClients: result.NotifiedClients,
		Cutoff:          result.Cutoff.Format(time.RFC3339),
	})
}

func (ctrl *AdminJobsController) runSessionReminders(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := ctrl.adminJobsSvc.RunSessionReminders(ctx, middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, sessionRemindersJobResponse{
		ScannedSessions:  result.ScannedSessions,
		NotifiedSessions: result.NotifiedSessions,
	})
}

func (ctrl *AdminJobsController) runPortfolioActivationCampaign(c echo.Context) error {
	ctx := c.Request().Context()

	result, err := ctrl.adminJobsSvc.RunPortfolioActivationCampaign(ctx, middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, portfolioActivationCampaignJobResponse{
		ScannedTrainers:  result.ScannedTrainers,
		EligibleTrainers: result.EligibleTrainers,
		NotifiedTrainers: result.NotifiedTrainers,
	})
}

func (ctrl *AdminJobsController) runContractExpiration(c echo.Context) error {
	ctx := c.Request().Context()

	expired, err := ctrl.adminJobsSvc.RunContractExpiration(ctx, middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, contractExpirationJobResponse{Count: expired})
}

func (ctrl *AdminJobsController) sendTestSubscriptionReminder(c echo.Context) error {
	var req requests.TestSubscriptionReminderRequest

	if err := c.Bind(&req); err != nil {
		return apperrors.NewInvalidRequestFormatError(err)
	}

	accountID := strings.TrimSpace(req.AccountID)
	email := strings.TrimSpace(req.Email)

	if (accountID == "") == (email == "") {
		return apperrors.NewValidationError(
			apperrors.ErrRequiredField,
			"exactly_one_of_account_id_or_email_required",
			map[string]interface{}{
				"account_id": req.AccountID,
				"email":      req.Email,
			},
		)
	}

	accountRef := accountID
	if accountRef == "" {
		accountRef = email
	}

	ctx := c.Request().Context()

	result, err := ctrl.adminJobsSvc.SendTestSubscriptionReminder(
		ctx,
		middleware.GetAdminClaims(c).Email,
		accountRef,
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, testSubscriptionReminderResponse{
		AccountID:       result.AccountID.String(),
		Sent:            result.Sent,
		TokenRegistered: result.TokenRegistered,
	})
}

type programCompletionJobResponse struct {
	Completed int `json:"completed"`
}

func (ctrl *AdminJobsController) runProgramCompletion(c echo.Context) error {
	result, err := ctrl.adminJobsSvc.RunProgramCompletion(c.Request().Context(), middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, programCompletionJobResponse{Completed: result.Completed})
}

func (ctrl *AdminJobsController) runMissedSessionAlerts(c echo.Context) error {
	result, err := ctrl.adminJobsSvc.RunMissedSessionAlerts(c.Request().Context(), middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, retentionJobResponse{Scanned: result.Scanned, Notified: result.Notified})
}

func (ctrl *AdminJobsController) runInactiveClientsSummaries(c echo.Context) error {
	result, err := ctrl.adminJobsSvc.RunInactiveClientsSummaries(c.Request().Context(), middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, retentionJobResponse{Scanned: result.Scanned, Notified: result.Notified})
}

func (ctrl *AdminJobsController) runContractEndingReminders(c echo.Context) error {
	result, err := ctrl.adminJobsSvc.RunContractEndingReminders(c.Request().Context(), middleware.GetAdminClaims(c).Email)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, retentionJobResponse{Scanned: result.ScannedContracts, Notified: result.Notified})
}
