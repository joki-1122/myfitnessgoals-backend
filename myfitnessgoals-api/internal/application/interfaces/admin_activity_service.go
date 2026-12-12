package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/domain/repositories"
)

// AdminActivityService powers the admin activity-tracing view: a global,
// filterable, offset-paginated list of recorded client/trainer activity with
// initiator and affected-party names resolved.
type AdminActivityService interface {
	ListActivity(
		ctx context.Context,
		filter repositories.AdminActivityFilter,
		page, pageSize int,
	) (dtos.PaginatedResponse[dtos.AdminActivityDto], error)
}
