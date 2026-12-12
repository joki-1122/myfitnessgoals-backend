package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/dtos"
)

type PersonalRecordService interface {
	// GetAllCurrentBests returns the current user's best record per
	// (exercise, type) across every exercise they've ever trained.
	GetAllCurrentBests(ctx context.Context) ([]dtos.PersonalRecordDto, error)
}
