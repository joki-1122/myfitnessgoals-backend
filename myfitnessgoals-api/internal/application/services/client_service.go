package services

import (
	"context"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/email"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ClientService struct {
	clients         repositories.ClientRepository
	accounts        repositories.AccountRepository
	analyticsRepo   repositories.AnalyticsRepository
	notificationSvc interfaces.NotificationService
	current         interfaces.CurrentUserService
	emailSender     email.Sender
	logger          logging.UnifiedLogger
	invites         interfaces.InvitedClientConnector
}

// WithInvites lets clients sign up with a trainer's invite code (#356).
func (cs *ClientService) WithInvites(invites interfaces.InvitedClientConnector) *ClientService {
	cs.invites = invites
	return cs
}

func NewClient(
	clients repositories.ClientRepository,
	accounts repositories.AccountRepository,
	analyticsRepo repositories.AnalyticsRepository,
	notificationSvc interfaces.NotificationService,
	current interfaces.CurrentUserService,
	emailSender email.Sender,
	logger logging.UnifiedLogger,
) interfaces.ClientService {
	return &ClientService{
		clients:         clients,
		accounts:        accounts,
		analyticsRepo:   analyticsRepo,
		notificationSvc: notificationSvc,
		current:         current,
		emailSender:     emailSender,
		logger:          logger,
	}
}

// isUniqueViolation checks if the error is a database unique constraint violation
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	errMsg := strings.ToLower(err.Error())
	// PostgreSQL unique violation error codes and messages
	return strings.Contains(errMsg, "unique constraint") ||
		strings.Contains(errMsg, "duplicate key") ||
		strings.Contains(errMsg, "23505") // PostgreSQL unique violation error code
}

func (cs *ClientService) RegisterClient(ctx context.Context, command *commands.RegisterClientCommand) (*commands.LoginResult, error) {
	command.Email = valueobjects.NormalizeEmail(command.Email)

	cs.logger.InfoContext(ctx, "Registering client",
		zap.String("email", command.Email),
		zap.String("first_name", command.FirstName))

	country := strings.TrimSpace(strings.ToUpper(command.Country))
	if country == "" {
		cs.logger.WarnContext(ctx, "Registration attempted without country",
			zap.String("email", command.Email))
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "country_required", nil)
	}

	if _, err := valueobjects.NewEmail(command.Email); err != nil {
		cs.logger.WarnContext(ctx, "Invalid email format",
			zap.String("email", command.Email),
			zap.Error(err))
		return nil, err
	}

	client, err := entities.NewClient(
		command.FirstName,
		command.LastName,
		command.Sex,
		command.WeightInGrams,
		command.HeightInMillimeters,
		command.DateOfBirth)

	if err != nil {
		apperrors.LogError(ctx, cs.logger, "Failed to create client entity", err)
		return nil, err
	}

	account, err := entities.NewAccount(command.Email, command.Password, entities.ClientAccount, country, client.Id, command.TermsAccepted, command.PrivacyAccepted)
	if err != nil {
		cs.logger.ErrorContext(ctx, "Failed to create account entity", zap.Error(err))
		return nil, err
	}

	if !command.HealthDataConsent {
		cs.logger.WarnContext(ctx, "Client registration missing health data consent",
			zap.String("email", command.Email))
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "health_data_consent_required", map[string]interface{}{
			"field": "health_data_consent",
		})
	}
	account.GrantHealthDataConsent(entities.CurrentHealthDataConsentVersion)

	// Use transaction to ensure atomic creation of both client and account
	// Database unique constraint on email ensures no duplicates
	err = cs.accounts.TransactionWithClient(ctx, func(txCtx context.Context, txAccountRepo repositories.AccountRepository, txClientRepo repositories.ClientRepository) error {
		if err := txClientRepo.Create(txCtx, client); err != nil {
			cs.logger.ErrorContext(txCtx, "Failed to create client",
				zap.String("client_id", client.Id.String()),
				zap.Error(err))
			return err
		}

		if err := txAccountRepo.Create(txCtx, account); err != nil {
			// Check if error is due to duplicate email (unique constraint violation)
			if isUniqueViolation(err) {
				cs.logger.WarnContext(txCtx, "Duplicate email registration attempt",
					zap.String("email", command.Email))
				return apperrors.NewConflictError(
					apperrors.ErrDuplicateEmail,
					"email_already_exists",
				)
			}
			cs.logger.ErrorContext(txCtx, "Failed to create account",
				zap.String("account_id", account.Id.String()),
				zap.Error(err))
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	cs.logger.InfoContext(ctx, "Client registered successfully",
		zap.String("client_id", client.Id.String()),
		zap.String("account_id", account.Id.String()))

	// Send registration email after successful account creation
	// Email failure does not fail registration - user is already registered
	if err = sendConfirmationEmail(ctx, cs.emailSender, account, client.FirstName, time.Now().UTC()); err != nil {
		cs.logger.WarnContext(ctx, "Failed to send registration email",
			zap.String("client_id", client.Id.String()),
			zap.String("email", command.Email),
			zap.Error(err))
	}

	// #356: a valid invite code connects the client to the trainer with a
	// pending contract. A bad code never fails registration.
	if cs.invites != nil && command.InviteCode != "" {
		cs.invites.ConnectNewClient(ctx, command.InviteCode, client)
	}

	// #355: the new user is logged in straight away and confirms later.
	return newLoginResult(account)
}

func (cs *ClientService) GetCurrentClient(ctx context.Context) (*dtos.ClientDto, error) {
	cs.logger.InfoContext(ctx, "Fetching current client")

	currentClient, err := cs.current.GetCurrentClient(ctx)
	if err != nil {
		apperrors.LogError(ctx, cs.logger, "Failed to get current client", err)
		return nil, err
	}

	dto := dtos.ToClientDto(currentClient)

	return dto, nil
}

func (cs *ClientService) FindClientByEmail(ctx context.Context, emailAddress string) (*dtos.ClientPublicDto, error) {
	cs.logger.InfoContext(ctx, "Trainer looking up client by email")

	emailAddress = valueobjects.NormalizeEmail(emailAddress)

	if _, err := cs.current.GetCurrentTrainer(ctx); err != nil {
		cs.logger.ErrorContext(ctx, "Failed to verify trainer", zap.Error(err))
		return nil, err
	}

	if _, err := valueobjects.NewEmail(emailAddress); err != nil {
		cs.logger.WarnContext(ctx, "Invalid email format for client lookup",
			zap.String("email", emailAddress),
			zap.Error(err))
		return nil, err
	}

	client, err := cs.clients.GetClientByEmail(ctx, emailAddress)
	if err != nil {
		return nil, err
	}

	return dtos.ToClientPublicDto(client), nil
}

func (cs *ClientService) UpdateMeasurements(ctx context.Context, cmd *commands.UpdateMeasurementsCommand) error {
	cs.logger.InfoContext(ctx, "Updating client measurements")

	c, err := cs.current.GetCurrentClient(ctx)
	if err != nil {
		apperrors.LogError(ctx, cs.logger, "Failed to get current client", err)
		return TranslateError(ctx, err)
	}

	if err := c.UpdateHeight(cmd.HeightInMillimeters); err != nil {
		cs.logger.ErrorContext(ctx, "Failed to update height", zap.Error(err))
		return TranslateError(ctx, err)
	}

	if err := c.UpdateWeight(cmd.WeightInGrams); err != nil {
		cs.logger.ErrorContext(ctx, "Failed to update weight", zap.Error(err))
		return TranslateError(ctx, err)
	}

	if err := cs.clients.Update(ctx, c); err != nil {
		cs.logger.ErrorContext(ctx, "Failed to save updated measurements",
			zap.String("client_id", c.Id.String()),
			zap.Error(err))
		return err
	}

	cs.syncToAnalytics(ctx, c.Id, cmd.WeightInGrams)

	_ = cs.notificationSvc.SilentSync(ctx, uuid.UUIDs{c.Id}, SyncClients)

	cs.logger.InfoContext(ctx, "Measurements updated successfully",
		zap.String("client_id", c.Id.String()))

	return nil
}

func (cs *ClientService) syncToAnalytics(ctx context.Context, clientID uuid.UUID, weightInGrams int) {
	measurement, err := entities.NewClientBodyMeasurement(
		clientID,
		clientID,
		time.Now().UTC(),
		&weightInGrams,
		nil,
		nil,
		nil,
		"",
	)
	if err != nil {
		cs.logger.ErrorContext(ctx, "Failed to create analytics measurement record",
			zap.String("client_id", clientID.String()),
			zap.Error(err))
		return
	}

	if err := cs.analyticsRepo.CreateClientBodyMeasurement(ctx, measurement); err != nil {
		cs.logger.ErrorContext(ctx, "Failed to save analytics measurement record",
			zap.String("client_id", clientID.String()),
			zap.Error(err))
		return
	}

	cs.logger.InfoContext(ctx, "Synced profile measurement to analytics",
		zap.String("client_id", clientID.String()))
}
