package services

import (
	"context"
	"errors"

	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// TestSendResult is returned by SendTestSubscriptionReminder. It reports the
// resolved account and whether the push was dispatched. TokenRegistered is best
// effort: it reflects whether the account has at least one FCM token on file,
// and is nil when token presence could not be determined.
type TestSendResult struct {
	AccountID       uuid.UUID
	Sent            bool
	TokenRegistered *bool
}

// AdminJobsService wires the reminder/cron job services plus a targeted
// test-push path behind admin-only manual triggers. It performs no scheduling;
// it only delegates to the underlying services so QA can run them on demand.
type AdminJobsService struct {
	subReminder        *SubscriptionReminderService
	weeklyMeasurement  *WeeklyMeasurementReminderService
	sessionReminder    *SessionReminderService
	portfolioCampaign  *PortfolioActivationCampaignService
	contractExpiration *ContractExpirationService
	notifSvc           interfaces.NotificationService
	accountRepo        repositories.AccountRepository
	logger             logging.UnifiedLogger

	trainerActivity *TrainerActivityNotificationService
	contractEnding  *ContractEndingReminderService

	programCompletion *ProgramCompletionService
}

// WithProgramCompletion exposes the program-completion job to the admin
// manual triggers. Required before that trigger is routed.
func (s *AdminJobsService) WithProgramCompletion(svc *ProgramCompletionService) *AdminJobsService {
	s.programCompletion = svc
	return s
}

// RunProgramCompletion manually triggers the job that marks finished program
// blocks completed.
func (s *AdminJobsService) RunProgramCompletion(ctx context.Context, adminEmail string) (*ProgramCompletionResult, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered program completion", zap.String("admin_email", adminEmail))
	return s.programCompletion.CompleteFinishedPrograms(ctx)
}

// WithRetentionJobs exposes the retention notification jobs (#357, #359) to
// the admin manual triggers. Required before those triggers are routed.
func (s *AdminJobsService) WithRetentionJobs(trainerActivity *TrainerActivityNotificationService, contractEnding *ContractEndingReminderService) *AdminJobsService {
	s.trainerActivity = trainerActivity
	s.contractEnding = contractEnding
	return s
}

// RunMissedSessionAlerts manually triggers the trainer missed-session alerts.
func (s *AdminJobsService) RunMissedSessionAlerts(ctx context.Context, adminEmail string) (*TrainerAlertResult, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered missed-session alerts", zap.String("admin_email", adminEmail))
	return s.trainerActivity.SendMissedSessionAlerts(ctx)
}

// RunInactiveClientsSummaries manually triggers the opt-in inactive-clients summary.
func (s *AdminJobsService) RunInactiveClientsSummaries(ctx context.Context, adminEmail string) (*TrainerAlertResult, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered inactive-clients summaries", zap.String("admin_email", adminEmail))
	return s.trainerActivity.SendInactiveClientsSummaries(ctx)
}

// RunContractEndingReminders manually triggers the contract-ending reminders.
func (s *AdminJobsService) RunContractEndingReminders(ctx context.Context, adminEmail string) (*ContractEndingReminderResult, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered contract-ending reminders", zap.String("admin_email", adminEmail))
	return s.contractEnding.SendReminders(ctx)
}

// NewAdminJobs creates an AdminJobsService backed by the existing job services,
// the notification service, and the account repository.
func NewAdminJobs(
	subReminder *SubscriptionReminderService,
	weeklyMeasurement *WeeklyMeasurementReminderService,
	sessionReminder *SessionReminderService,
	portfolioCampaign *PortfolioActivationCampaignService,
	contractExpiration *ContractExpirationService,
	notifSvc interfaces.NotificationService,
	accountRepo repositories.AccountRepository,
	logger logging.UnifiedLogger,
) *AdminJobsService {
	return &AdminJobsService{
		subReminder:        subReminder,
		weeklyMeasurement:  weeklyMeasurement,
		sessionReminder:    sessionReminder,
		portfolioCampaign:  portfolioCampaign,
		contractExpiration: contractExpiration,
		notifSvc:           notifSvc,
		accountRepo:        accountRepo,
		logger:             logger,
	}
}

// RunSubscriptionReminders manually triggers the subscription expiry reminder job.
func (s *AdminJobsService) RunSubscriptionReminders(ctx context.Context, adminEmail string) (*SubscriptionReminderResult, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered subscription reminders",
		zap.String("admin_email", adminEmail))
	return s.subReminder.SendReminders(ctx)
}

// RunWeeklyMeasurementReminders manually triggers the weekly measurement reminder job.
func (s *AdminJobsService) RunWeeklyMeasurementReminders(ctx context.Context, adminEmail string) (*WeeklyMeasurementReminderResult, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered weekly measurement reminders",
		zap.String("admin_email", adminEmail))
	return s.weeklyMeasurement.SendReminders(ctx)
}

// RunSessionReminders manually triggers the scheduled-session reminder job.
func (s *AdminJobsService) RunSessionReminders(ctx context.Context, adminEmail string) (*SessionReminderResult, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered session reminders",
		zap.String("admin_email", adminEmail))
	return s.sessionReminder.SendReminders(ctx)
}

// RunPortfolioActivationCampaign manually triggers the portfolio activation campaign job.
func (s *AdminJobsService) RunPortfolioActivationCampaign(ctx context.Context, adminEmail string) (*PortfolioActivationCampaignResult, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered portfolio activation campaign",
		zap.String("admin_email", adminEmail))
	return s.portfolioCampaign.Run(ctx)
}

// RunContractExpiration manually triggers the contract expiration job and returns
// the number of contracts expired.
func (s *AdminJobsService) RunContractExpiration(ctx context.Context, adminEmail string) (int, error) {
	s.logger.InfoContext(ctx, "Admin manually triggered contract expiration",
		zap.String("admin_email", adminEmail))
	return s.contractExpiration.ExpireContracts(ctx)
}

// SendTestSubscriptionReminder dispatches a subscription-expiring push to a single
// account, bypassing eligibility and without touching last_reminder_sent_at. The
// accountRef is treated as a UUID when parseable, otherwise looked up by email.
func (s *AdminJobsService) SendTestSubscriptionReminder(ctx context.Context, adminEmail, accountRef string) (*TestSendResult, error) {
	accountID, err := s.resolveAccountID(ctx, accountRef)
	if err != nil {
		return nil, err
	}

	var tokenRegistered *bool
	tokens, tokenErr := s.accountRepo.GetFcmTokensByIds(ctx, []uuid.UUID{accountID})
	if tokenErr != nil {
		s.logger.WarnContext(ctx, "Failed to check FCM tokens for test subscription reminder",
			zap.String("account_id", accountID.String()),
			zap.Error(tokenErr))
	} else {
		hasToken := len(tokens) > 0
		tokenRegistered = &hasToken
	}

	s.logger.InfoContext(ctx, "Admin manually triggered test subscription reminder",
		zap.String("admin_email", adminEmail),
		zap.String("account_id", accountID.String()))

	if err := s.notifSvc.PushSync(
		ctx,
		uuid.UUIDs{accountID},
		localization.KeySubscriptionExpiringTitle,
		localization.KeySubscriptionExpiringBody,
		SyncTrainers,
	); err != nil {
		return nil, apperrors.NewInternalError(apperrors.ErrFirebaseError, "test_reminder_send_failed", err)
	}

	return &TestSendResult{
		AccountID:       accountID,
		Sent:            true,
		TokenRegistered: tokenRegistered,
	}, nil
}

// resolveAccountID resolves accountRef to an account ID, preferring a UUID parse
// and falling back to an email lookup.
func (s *AdminJobsService) resolveAccountID(ctx context.Context, accountRef string) (uuid.UUID, error) {
	if id, err := uuid.Parse(accountRef); err == nil {
		account, lookupErr := s.accountRepo.GetAccountById(ctx, id)
		if lookupErr != nil {
			return uuid.Nil, asAccountFetchError(lookupErr)
		}
		if account == nil {
			return uuid.Nil, apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "user_not_found")
		}
		return account.Id, nil
	}

	account, err := s.accountRepo.GetAccountByEmail(ctx, accountRef)
	if err != nil {
		return uuid.Nil, asAccountFetchError(err)
	}
	if account == nil {
		return uuid.Nil, apperrors.NewNotFoundError(apperrors.ErrAccountNotFound, "user_not_found")
	}
	return account.Id, nil
}

// asAccountFetchError passes through repository errors that are already
// AppErrors (e.g. not-found) and wraps anything else as an internal error so
// the global error handler can render a structured response.
func asAccountFetchError(err error) error {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return err
	}
	return apperrors.NewInternalError(apperrors.ErrDatabaseError, "account_fetch_failed", err)
}
