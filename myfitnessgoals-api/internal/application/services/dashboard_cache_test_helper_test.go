package services

import (
	"context"

	"github.com/google/uuid"
)

// noopDashboardCache is a shared test stub that satisfies interfaces.DashboardCache.
type noopDashboardCache struct{}

func (n *noopDashboardCache) InvalidateForTrainer(_ context.Context, _ uuid.UUID) {}

// spyDashboardCache records every trainer ID it was asked to invalidate.
type spyDashboardCache struct {
	invalidated []uuid.UUID
}

func (s *spyDashboardCache) InvalidateForTrainer(_ context.Context, trainerID uuid.UUID) {
	s.invalidated = append(s.invalidated, trainerID)
}
