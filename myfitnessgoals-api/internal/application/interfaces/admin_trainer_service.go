package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type AdminTrainerService interface {
	GetTrainersPaginated(ctx context.Context, page, pageSize int, search, verificationStatus, subscriptionFilter, sort string) (dtos.PaginatedResponse[dtos.AdminTrainerDto], error)
	UpdateTrainerFreeAccess(ctx context.Context, cmd commands.UpdateTrainerFreeAccessCommand) error
	UpdateTrainerInternal(ctx context.Context, cmd commands.UpdateTrainerInternalCommand) error
	UpdateTrainerVerified(ctx context.Context, cmd commands.UpdateTrainerVerifiedCommand) error
	UpdateTrainerFeatured(ctx context.Context, cmd commands.UpdateTrainerFeaturedCommand) error
	UpdateAccountInternalTrainerAccess(ctx context.Context, cmd commands.UpdateAccountInternalTrainerAccessCommand) error
	GetActionsPaginated(ctx context.Context, page, pageSize int) (dtos.PaginatedResponse[dtos.AdminActionDto], error)
	GetStats(ctx context.Context) (dtos.AdminStatsDto, error)
}
