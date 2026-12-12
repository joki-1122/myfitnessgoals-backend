package services

import (
	"context"
	stderrors "errors"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/utils"
	"myfitnessgoals-api/internal/infrastructure/email"
	"myfitnessgoals-api/internal/infrastructure/logging"
	contextutils "myfitnessgoals-api/internal/infrastructure/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	// Reminder schedule: day 2 and day 7 after sign-up, then stop.
	firstReminderAfter  = 2 * 24 * time.Hour
	secondReminderAfter = 7 * 24 * time.Hour
	// Only accounts this young get reminders, so a deploy doesn't email every
	// old unconfirmed account.
	reminderWindow = 30 * 24 * time.Hour
	// No reminder right after a manual resend.
	reminderQuietAfterSend = 24 * time.Hour

	// Abandoned unconfirmed accounts are removed (frees the email for its real
	// owner). Active users are never removed, only inactive ones.
	abandonedUnconfirmedAge      = 30 * 24 * time.Hour
	abandonedUnconfirmedInactive = 14 * 24 * time.Hour

	emailConfirmationJobBatch = 200
)

// SyncProfile tells the user's devices to re-fetch their own profile
// (e.g. after the email was confirmed or changed).
const SyncProfile = "sync_profile"

type confirmationAccountStore interface {
	GetAccountById(ctx context.Context, id uuid.UUID) (*entities.Account, error)
	Update(ctx context.Context, account *entities.Account) error
}

type confirmationNameReader interface {
	GetByTrainerId(ctx context.Context, id uuid.UUID) (*entities.Trainer, error)
}

type confirmationClientReader interface {
	GetClientById(ctx context.Context, id uuid.UUID) (*entities.Client, error)
}

type confirmationContractChecker interface {
	ExistsByClientAndTrainer(ctx context.Context, clientId, trainerId uuid.UUID) (bool, error)
}

type confirmationAccountCleaner interface {
	CleanupAccount(ctx context.Context, accountID uuid.UUID, accountType, email string) error
}

// EmailConfirmationJobResult summarises one run of a daily job.
type EmailConfirmationJobResult struct {
	Processed int
	Failed    int
}

// EmailConfirmationService implements #355: users get in right after sign-up
// and confirm their email later. It sends (and re-sends) the confirmation
// link, confirms it, lets an unconfirmed user fix a typo in the address,
// guards the few actions that need a confirmed email, and runs the reminder
// and cleanup jobs.
type EmailConfirmationService struct {
	accounts  confirmationAccountStore
	jobs      repositories.EmailConfirmationRepository
	trainers  confirmationNameReader
	clients   confirmationClientReader
	contracts confirmationContractChecker
	cleaner   confirmationAccountCleaner
	sender    email.Sender
	notifSvc  interfaces.NotificationService
	current   interfaces.CurrentUserService
	logger    logging.UnifiedLogger
	now       func() time.Time
}

var _ interfaces.EmailConfirmationService = (*EmailConfirmationService)(nil)

func NewEmailConfirmationService(
	accounts confirmationAccountStore,
	jobs repositories.EmailConfirmationRepository,
	trainers confirmationNameReader,
	clients confirmationClientReader,
	contracts confirmationContractChecker,
	cleaner confirmationAccountCleaner,
	sender email.Sender,
	notifSvc interfaces.NotificationService,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *EmailConfirmationService {
	return &EmailConfirmationService{
		accounts:  accounts,
		jobs:      jobs,
		trainers:  trainers,
		clients:   clients,
		contracts: contracts,
		cleaner:   cleaner,
		sender:    sender,
		notifSvc:  notifSvc,
		current:   current,
		logger:    logger,
		now:       func() time.Time { return time.Now().UTC() },
	}
}

// sendConfirmationEmail mails a fresh confirmation link for the account's
// current address. Used by registration, resend, reminders and forgot-password.
func sendConfirmationEmail(ctx context.Context, sender email.Sender, account *entities.Account, firstName string, now time.Time) error {
	token, err := utils.GenerateEmailConfirmationToken(account.Id, string(account.Email), now)
	if err != nil {
		return err
	}
	return sender.SendRegisterEmail(ctx, firstName, string(account.Email), token)
}

// SendFor sends a confirmation email to an account outside a user request
// (forgot-password, reminders): it uses the account's own language.
func (s *EmailConfirmationService) SendFor(ctx context.Context, account *entities.Account) error {
	ctx = contextutils.SetLanguage(ctx, normalizeNotificationLanguage(account.DeviceLanguage))
	now := s.now()
	if err := sendConfirmationEmail(ctx, s.sender, account, s.firstName(ctx, account), now); err != nil {
		return err
	}
	account.RecordConfirmationEmailSent(now)
	return s.accounts.Update(ctx, account)
}

// Resend sends a new confirmation link to the current user.
func (s *EmailConfirmationService) Resend(ctx context.Context) error {
	account, err := s.currentAccount(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	if err := account.CanResendConfirmation(now); err != nil {
		return TranslateError(ctx, err)
	}
	if err := sendConfirmationEmail(ctx, s.sender, account, s.firstName(ctx, account), now); err != nil {
		s.logger.ErrorContext(ctx, "Failed to resend confirmation email",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
		return apperrors.NewExternalServiceError(apperrors.ErrEmailServiceError, "Failed to send confirmation email", err)
	}
	account.RecordConfirmationEmailSent(now)
	if err := s.accounts.Update(ctx, account); err != nil {
		return err
	}
	s.logger.InfoContext(ctx, "Confirmation email resent", zap.String("account_id", account.Id.String()))
	return nil
}

// ChangeEmail fixes a typo in an unconfirmed address and sends a new link to it.
func (s *EmailConfirmationService) ChangeEmail(ctx context.Context, newEmail string) error {
	account, err := s.currentAccount(ctx)
	if err != nil {
		return err
	}
	now := s.now()
	if err := account.ChangeUnconfirmedEmail(newEmail, now); err != nil {
		return TranslateError(ctx, err)
	}
	if err := s.accounts.Update(ctx, account); err != nil {
		if isUniqueViolation(err) {
			return TranslateError(ctx, apperrors.NewConflictError(apperrors.ErrDuplicateEmail, "email_already_exists"))
		}
		return err
	}

	if err := sendConfirmationEmail(ctx, s.sender, account, s.firstName(ctx, account), now); err != nil {
		// The address is changed; the user can resend from the app.
		s.logger.WarnContext(ctx, "Email changed but confirmation email failed",
			zap.String("account_id", account.Id.String()),
			zap.Error(err))
	} else {
		account.RecordConfirmationEmailSent(now)
		_ = s.accounts.Update(ctx, account)
	}

	_ = s.notifSvc.SilentSync(ctx, uuid.UUIDs{account.Id}, SyncProfile)
	s.logger.InfoContext(ctx, "Unconfirmed email changed", zap.String("account_id", account.Id.String()))
	return nil
}

// Confirm marks the account's email as confirmed from a link token. No login
// is needed. A link for an address the user has since changed is rejected.
func (s *EmailConfirmationService) Confirm(ctx context.Context, token string) (*dtos.EmailConfirmationResultDto, error) {
	accountId, tokenEmail, err := utils.ParseEmailConfirmationToken(token)
	if err != nil {
		if stderrors.Is(err, utils.ErrExpiredConfirmationToken) {
			return nil, TranslateError(ctx, apperrors.NewValidationError(apperrors.ErrTokenExpired, "confirmation_link_expired", nil))
		}
		return nil, TranslateError(ctx, apperrors.NewValidationError(apperrors.ErrTokenInvalid, "confirmation_link_invalid", nil))
	}

	account, err := s.accounts.GetAccountById(ctx, accountId)
	if err != nil || account == nil || account.DeletedAt != nil ||
		!strings.EqualFold(string(account.Email), tokenEmail) {
		return nil, TranslateError(ctx, apperrors.NewValidationError(apperrors.ErrTokenInvalid, "confirmation_link_invalid", nil))
	}

	if account.IsEmailConfirmed {
		return &dtos.EmailConfirmationResultDto{AccountType: account.Type, AlreadyConfirmed: true}, nil
	}
	if err := account.ConfirmEmail(); err != nil {
		return nil, TranslateError(ctx, err)
	}
	if err := s.accounts.Update(ctx, account); err != nil {
		return nil, err
	}

	_ = s.notifSvc.SilentSync(ctx, uuid.UUIDs{account.Id}, SyncProfile)
	s.logger.InfoContext(ctx, "Email confirmed", zap.String("account_id", account.Id.String()))
	return &dtos.EmailConfirmationResultDto{AccountType: account.Type}, nil
}

// RequireConfirmed returns 403 email_confirmation_required when the account's
// email isn't confirmed. Used for payments and a public portfolio.
func (s *EmailConfirmationService) RequireConfirmed(ctx context.Context, accountId uuid.UUID) error {
	account, err := s.accounts.GetAccountById(ctx, accountId)
	if err != nil {
		return err
	}
	return TranslateError(ctx, account.RequireConfirmedEmail())
}

// RequireConfirmedUnlessConnected allows an unconfirmed user to act only
// toward someone they already have a (pending or active) contract with.
// Used for starting new chats, where spam would otherwise happen.
func (s *EmailConfirmationService) RequireConfirmedUnlessConnected(ctx context.Context, accountId, clientId, trainerId uuid.UUID) error {
	account, err := s.accounts.GetAccountById(ctx, accountId)
	if err != nil {
		return err
	}
	if account.IsEmailConfirmed {
		return nil
	}
	connected, err := s.contracts.ExistsByClientAndTrainer(ctx, clientId, trainerId)
	if err != nil {
		return err
	}
	if connected {
		return nil
	}
	return TranslateError(ctx, account.RequireConfirmedEmail())
}

// SendReminders emails unconfirmed users on day 2 and day 7 after sign-up.
func (s *EmailConfirmationService) SendReminders(ctx context.Context) (*EmailConfirmationJobResult, error) {
	now := s.now()
	result := &EmailConfirmationJobResult{}
	for _, stage := range []struct {
		sentSoFar int
		after     time.Duration
	}{{0, firstReminderAfter}, {1, secondReminderAfter}} {
		accounts, err := s.jobs.ListUnconfirmedForReminder(ctx,
			now.Add(-reminderWindow), now.Add(-stage.after), now.Add(-reminderQuietAfterSend),
			stage.sentSoFar, emailConfirmationJobBatch)
		if err != nil {
			return nil, err
		}
		for i := range accounts {
			account := &accounts[i]
			langCtx := contextutils.SetLanguage(ctx, normalizeNotificationLanguage(account.DeviceLanguage))
			if err := sendConfirmationEmail(langCtx, s.sender, account, s.firstName(ctx, account), now); err != nil {
				result.Failed++
				s.logger.WarnContext(ctx, "Failed to send confirmation reminder",
					zap.String("account_id", account.Id.String()),
					zap.Error(err))
				continue
			}
			if err := s.jobs.MarkConfirmationReminderSent(ctx, account, stage.sentSoFar+1, now); err != nil {
				result.Failed++
				continue
			}
			result.Processed++
		}
	}
	s.logger.InfoContext(ctx, "Confirmation reminders processed",
		zap.Int("sent", result.Processed), zap.Int("failed", result.Failed))
	return result, nil
}

// RemoveAbandonedUnconfirmed anonymizes unconfirmed accounts that are older
// than 30 days and inactive for 14, freeing the email for its real owner.
func (s *EmailConfirmationService) RemoveAbandonedUnconfirmed(ctx context.Context) (*EmailConfirmationJobResult, error) {
	now := s.now()
	accounts, err := s.jobs.ListAbandonedUnconfirmed(ctx, now.Add(-abandonedUnconfirmedAge), now.Add(-abandonedUnconfirmedInactive), emailConfirmationJobBatch)
	if err != nil {
		return nil, err
	}
	result := &EmailConfirmationJobResult{}
	for i := range accounts {
		account := &accounts[i]
		if err := s.cleaner.CleanupAccount(ctx, account.Id, account.Type, string(account.Email)); err != nil {
			result.Failed++
			s.logger.WarnContext(ctx, "Failed to remove abandoned unconfirmed account",
				zap.String("account_id", account.Id.String()),
				zap.Error(err))
			continue
		}
		result.Processed++
	}
	s.logger.InfoContext(ctx, "Abandoned unconfirmed accounts processed",
		zap.Int("removed", result.Processed), zap.Int("failed", result.Failed))
	return result, nil
}

// Status returns the current user's email and whether it is confirmed.
func (s *EmailConfirmationService) Status(ctx context.Context) (*dtos.EmailStatusDto, error) {
	account, err := s.currentAccount(ctx)
	if err != nil {
		return nil, err
	}
	return &dtos.EmailStatusDto{Email: string(account.Email), EmailConfirmed: account.IsEmailConfirmed}, nil
}

func (s *EmailConfirmationService) currentAccount(ctx context.Context) (*entities.Account, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		return nil, err
	}
	return s.accounts.GetAccountById(ctx, user.Id)
}

// firstName returns the greeting name for the email, or "" when unknown.
func (s *EmailConfirmationService) firstName(ctx context.Context, account *entities.Account) string {
	switch account.Type {
	case entities.TrainerAccount:
		if t, err := s.trainers.GetByTrainerId(ctx, account.Id); err == nil && t != nil {
			return t.FirstName
		}
	case entities.ClientAccount:
		if c, err := s.clients.GetClientById(ctx, account.Id); err == nil && c != nil {
			return c.FirstName
		}
	}
	return ""
}
