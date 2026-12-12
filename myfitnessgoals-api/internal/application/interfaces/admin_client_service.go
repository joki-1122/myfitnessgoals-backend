package interfaces

import (
	"context"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/application/dtos"
)

// AdminClientService backs the admin /clients page: browse + acquisition
// stats. Read-only.
type AdminClientService interface {
	GetPaginatedClients(
		ctx context.Context,
		page, pageSize int,
		search string,
		trainerId *uuid.UUID,
		unassignedOnly bool,
		sort string,
	) (dtos.PaginatedResponse[dtos.AdminClientDto], error)

	GetClientStats(ctx context.Context, days int) (dtos.AdminClientStatsDto, error)
}
