package services

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"time"

	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserService struct {
	current       interfaces.CurrentUserService
	accounts      repositories.AccountRepository
	trainers      repositories.TrainerRepository
	clients       repositories.ClientRepository
	notifications interfaces.NotificationService
	logger        logging.UnifiedLogger
}

func NewUser(
	current interfaces.CurrentUserService,
	accounts repositories.AccountRepository,
	trainers repositories.TrainerRepository,
	clients repositories.ClientRepository,
	notifications interfaces.NotificationService,
	logger logging.UnifiedLogger,
) interfaces.UserService {

	return &UserService{
		current:       current,
		accounts:      accounts,
		trainers:      trainers,
		clients:       clients,
		notifications: notifications,
		logger:        logger,
	}
}

func (s *UserService) UpdatePassword(ctx context.Context, cmd *commands.UpdatePasswordCommand) error {
	s.logger.InfoContext(ctx, "Updating user password")

	me, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	acc, err := s.accounts.GetAccountById(ctx, me.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get account",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return TranslateError(ctx, err)
	}

	if err = acc.ValidatePassword(cmd.OldPassword); err != nil {
		s.logger.WarnContext(ctx, "Old password validation failed",
			zap.String("user_id", me.Id.String()))
		return TranslateError(ctx, err)
	}

	if err = acc.ChangePassword(cmd.NewPassword); err != nil {
		s.logger.ErrorContext(ctx, "Failed to change password",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return TranslateError(ctx, err)
	}

	if err = s.accounts.Update(ctx, acc); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save updated account",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return err
	}

	s.logger.InfoContext(ctx, "Password updated successfully",
		zap.String("user_id", me.Id.String()))

	return nil
}

func (s *UserService) UpdateProfile(ctx context.Context, cmd *commands.UpdateProfileCommand) error {
	s.logger.InfoContext(ctx, "Updating user profile")

	me, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	if me.Type == "client" {
		c, err := s.current.GetCurrentClient(ctx)
		if err != nil {
			apperrors.LogError(ctx, s.logger, "Failed to get current client", err)
			return TranslateError(ctx, err)
		}

		if err = c.UpdateFirstName(cmd.FirstName); err != nil {
			s.logger.ErrorContext(ctx, "Failed to update first name", zap.Error(err))
			return TranslateError(ctx, err)
		}

		if err = c.UpdateLastName(cmd.LastName); err != nil {
			s.logger.ErrorContext(ctx, "Failed to update last name", zap.Error(err))
			return TranslateError(ctx, err)
		}

		if err = c.UpdateDateOfBirth(cmd.DateOfBirth); err != nil {
			s.logger.ErrorContext(ctx, "Failed to update date of birth", zap.Error(err))
			return TranslateError(ctx, err)
		}

		if err = s.clients.Update(ctx, c); err != nil {
			s.logger.ErrorContext(ctx, "Failed to save client profile",
				zap.String("client_id", c.Id.String()),
				zap.Error(err))
			return err
		}

		if unitErr := s.applyUnitSystem(ctx, me.Id, cmd.UnitSystem, SyncClients); unitErr != nil {
			return unitErr
		}

		s.logger.InfoContext(ctx, "Client profile updated successfully",
			zap.String("client_id", c.Id.String()))

	} else {
		t, err := s.current.GetCurrentTrainer(ctx)
		if err != nil {
			apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
			return TranslateError(ctx, err)
		}

		if err = t.UpdateFirstName(cmd.FirstName); err != nil {
			s.logger.ErrorContext(ctx, "Failed to update first name", zap.Error(err))
			return TranslateError(ctx, err)
		}

		if err = t.UpdateLastName(cmd.LastName); err != nil {
			s.logger.ErrorContext(ctx, "Failed to update last name", zap.Error(err))
			return TranslateError(ctx, err)
		}

		if err = t.UpdateDateOfBirth(cmd.DateOfBirth); err != nil {
			s.logger.ErrorContext(ctx, "Failed to update date of birth", zap.Error(err))
			return TranslateError(ctx, err)
		}

		if err = s.trainers.Update(ctx, t); err != nil {
			s.logger.ErrorContext(ctx, "Failed to save trainer profile",
				zap.String("trainer_id", t.Id.String()),
				zap.Error(err))
			return err
		}

		if unitErr := s.applyUnitSystem(ctx, me.Id, cmd.UnitSystem, SyncTrainers); unitErr != nil {
			return unitErr
		}

		s.logger.InfoContext(ctx, "Trainer profile updated successfully",
			zap.String("trainer_id", t.Id.String()))
	}

	return nil
}

func (s *UserService) applyUnitSystem(ctx context.Context, accountId uuid.UUID, unitSystem *string, syncTarget string) error {
	if unitSystem == nil {
		return nil
	}

	acc, err := s.accounts.GetAccountById(ctx, accountId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get account for unit_system update",
			zap.String("user_id", accountId.String()),
			zap.Error(err))
		return TranslateError(ctx, err)
	}

	if err = acc.SetUnitSystem(*unitSystem); err != nil {
		s.logger.WarnContext(ctx, "Invalid unit_system value",
			zap.String("user_id", accountId.String()),
			zap.String("unit_system", *unitSystem))
		return TranslateError(ctx, err)
	}

	if err = s.accounts.Update(ctx, acc); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save updated unit_system",
			zap.String("user_id", accountId.String()),
			zap.Error(err))
		return err
	}

	if syncErr := s.notifications.SilentSync(ctx, uuid.UUIDs{accountId}, syncTarget); syncErr != nil {
		s.logger.WarnContext(ctx, "Failed to send silent sync for unit_system update",
			zap.String("user_id", accountId.String()),
			zap.String("sync_target", syncTarget),
			zap.Error(syncErr))
	}

	return nil
}

func (s *UserService) GetPrivacyConsent(ctx context.Context) (*dtos.PrivacyConsentDto, error) {
	me, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	acc, err := s.accounts.GetAccountById(ctx, me.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get account for privacy consent",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	return &dtos.PrivacyConsentDto{
		HealthDataConsent:        acc.HealthDataConsentAt != nil,
		HealthDataConsentAt:      acc.HealthDataConsentAt,
		HealthDataConsentVersion: acc.HealthDataConsentVersion,
		PrivacyAcceptedAt:        acc.PrivacyAcceptedAt,
		PrivacyVersion:           acc.PrivacyVersion,
		TermsAcceptedAt:          acc.TermsAcceptedAt,
		TermsVersion:             acc.TermsVersion,
	}, nil
}

func (s *UserService) UpdatePrivacyConsent(ctx context.Context, cmd *commands.UpdatePrivacyConsentCommand) (*dtos.PrivacyConsentDto, error) {
	me, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	acc, err := s.accounts.GetAccountById(ctx, me.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get account for privacy consent update",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	now := time.Now().UTC()
	if cmd.ConsentGiven {
		acc.HealthDataConsentAt = &now
		version := entities.CurrentHealthDataConsentVersion
		acc.HealthDataConsentVersion = &version
	} else {
		acc.HealthDataConsentAt = nil
		acc.HealthDataConsentVersion = nil
	}
	acc.UpdatedAt = now

	if err := s.accounts.Update(ctx, acc); err != nil {
		s.logger.ErrorContext(ctx, "Failed to update privacy consent",
			zap.String("user_id", me.Id.String()),
			zap.Error(err))
		return nil, err
	}

	s.logger.InfoContext(ctx, "Updated privacy consent",
		zap.String("user_id", me.Id.String()),
		zap.Bool("health_data_consent", cmd.ConsentGiven))

	return &dtos.PrivacyConsentDto{
		HealthDataConsent:        acc.HealthDataConsentAt != nil,
		HealthDataConsentAt:      acc.HealthDataConsentAt,
		HealthDataConsentVersion: acc.HealthDataConsentVersion,
		PrivacyAcceptedAt:        acc.PrivacyAcceptedAt,
		PrivacyVersion:           acc.PrivacyVersion,
		TermsAcceptedAt:          acc.TermsAcceptedAt,
		TermsVersion:             acc.TermsVersion,
	}, nil
}
