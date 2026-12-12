package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/dtos"
)

type DashboardService interface {
	GetDashboard(ctx context.Context, performancePeriod string) (*dtos.DashboardDTO, error)
}
