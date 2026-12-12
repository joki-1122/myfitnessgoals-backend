package services

import (
	"context"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type NotificationPreferenceService struct {
	preferenceRepo  repositories.NotificationPreferenceRepository
	notificationSvc interfaces.NotificationService
	current         interfaces.CurrentUserService
	logger          logging.UnifiedLogger
}

func NewNotificationPreferenceService(
	preferenceRepo repositories.NotificationPreferenceRepository,
	notificationSvc interfaces.NotificationService,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *NotificationPreferenceService {
	return &NotificationPreferenceService{
		preferenceRepo:  preferenceRepo,
		notificationSvc: notificationSvc,
		current:         current,
		logger:          logger,
	}
}

func (s *NotificationPreferenceService) Get(ctx context.Context) ([]dtos.NotificationPreferenceDto, error) {
	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	return s.load(ctx, user.Id, user.Type)
}

func (s *NotificationPreferenceService) Update(
	ctx context.Context,
	cmd *commands.UpdateNotificationPreferencesCommand) ([]dtos.NotificationPreferenceDto, error) {

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	if len(cmd.Values) == 0 {
		return nil, apperrors.NewValidationError(apperrors.ErrRequiredField, "notification_preferences_required",
			map[string]interface{}{"field": "preferences"})
	}

	values := make(map[valueobjects.NotificationType]bool, len(cmd.Values))
	for rawType, enabled := range cmd.Values {
		notificationType := valueobjects.NotificationType(rawType)
		if !notificationType.AppliesTo(user.Type) {
			return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_notification_type",
				map[string]interface{}{"type": rawType})
		}
		values[notificationType] = enabled
	}

	if err := s.preferenceRepo.Upsert(ctx, user.Id, values); err != nil {
		return nil, apperrors.NewInternalError(apperrors.ErrDatabaseError, "Failed to update notification preferences", err).
			WithUserID(user.Id)
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{user.Id}, SyncNotificationPreferences)

	s.logger.InfoContext(ctx, "Notification preferences updated",
		zap.String("user_id", user.Id.String()),
		zap.Int("changed", len(values)))

	return s.load(ctx, user.Id, user.Type)
}

func (s *NotificationPreferenceService) load(ctx context.Context, accountId uuid.UUID, accountType string) ([]dtos.NotificationPreferenceDto, error) {
	overrides, err := s.preferenceRepo.GetOverrides(ctx, accountId)
	if err != nil {
		return nil, apperrors.NewInternalError(apperrors.ErrDatabaseError, "Failed to load notification preferences", err).
			WithUserID(accountId)
	}

	types := valueobjects.NotificationTypesFor(accountType)
	result := make([]dtos.NotificationPreferenceDto, 0, len(types))
	for _, notificationType := range types {
		enabled, ok := overrides[notificationType]
		if !ok {
			enabled = notificationType.DefaultEnabled()
		}
		result = append(result, dtos.NotificationPreferenceDto{Type: string(notificationType), Enabled: enabled})
	}
	return result, nil
}
