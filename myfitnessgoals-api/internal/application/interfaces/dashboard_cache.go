package interfaces

import (
	"context"

	"github.com/google/uuid"
)

// DashboardCache handles invalidation of cached trainer dashboard data.
type DashboardCache interface {
	InvalidateForTrainer(ctx context.Context, trainerID uuid.UUID)
}
