package services

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

type MessageKeyBackupService struct {
	currentUserService interfaces.CurrentUserService
	repo               repositories.MessageKeyBackupRepository
	logger             logging.UnifiedLogger
}

func NewMessageKeyBackup(
	currentUserService interfaces.CurrentUserService,
	repo repositories.MessageKeyBackupRepository,
	logger logging.UnifiedLogger,
) interfaces.MessageKeyBackupService {
	return &MessageKeyBackupService{
		currentUserService: currentUserService,
		repo:               repo,
		logger:             logger,
	}
}

func (s *MessageKeyBackupService) Save(ctx context.Context, command *commands.CreateMessageKeyBackupCommand) (*dtos.MessageKeyBackupDto, error) {
	if command == nil {
		return nil, errors.NewValidationError(
			errors.ErrInvalidRequestFormat,
			"invalid_request_format",
			nil,
		)
	}

	wrappedKey := strings.TrimSpace(command.WrappedKey)
	if wrappedKey == "" {
		return nil, errors.NewValidationError(
			errors.ErrRequiredField,
			"required_field_missing",
			map[string]interface{}{"field": "wrapped_key"},
		)
	}

	wrappingAlgorithm := strings.TrimSpace(command.WrappingAlgorithm)
	if wrappingAlgorithm == "" {
		return nil, errors.NewValidationError(
			errors.ErrRequiredField,
			"required_field_missing",
			map[string]interface{}{"field": "wrapping_algorithm"},
		)
	}

	keyVersion := command.KeyVersion
	if keyVersion <= 0 {
		keyVersion = 1
	}

	me, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "Saving encrypted message key backup",
		zap.String("account_id", me.Id.String()),
		zap.Int("key_version", keyVersion))

	backup := entities.NewMessageKeyBackup(me.Id, wrappedKey, wrappingAlgorithm, keyVersion)
	if err := s.repo.Save(ctx, backup); err != nil {
		return nil, err
	}

	persisted, err := s.repo.GetByAccountID(ctx, me.Id)
	if err != nil {
		return nil, err
	}

	return dtos.ToMessageKeyBackupDto(persisted), nil
}

func (s *MessageKeyBackupService) Get(ctx context.Context) (*dtos.MessageKeyBackupDto, error) {
	me, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	backup, err := s.repo.GetByAccountID(ctx, me.Id)
	if err != nil {
		return nil, err
	}

	return dtos.ToMessageKeyBackupDto(backup), nil
}
