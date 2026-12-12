package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type NotificationPreferenceService interface {
	// Get returns every notification type that applies to the current user's
	// role with its effective value (stored override or default).
	Get(ctx context.Context) ([]dtos.NotificationPreferenceDto, error)
	// Update stores the given values and returns the full, updated list.
	Update(ctx context.Context, cmd *commands.UpdateNotificationPreferencesCommand) ([]dtos.NotificationPreferenceDto, error)
}
