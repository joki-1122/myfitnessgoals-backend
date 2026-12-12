package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"go.uber.org/zap"
)

type ProgramCompletionResult struct {
	Completed int
	Now       time.Time
}

// ProgramCompletionService ends program blocks that have run their course:
// an active assignment becomes completed once no session is left dated today
// or later in the client's timezone. Without it assignments stay "active"
// forever and the trainer's past-programs list is never filled.
type ProgramCompletionService struct {
	programRepo    repositories.ProgramRepository
	notifSvc       interfaces.NotificationService
	dashboardCache interfaces.DashboardCache
	logger         logging.UnifiedLogger
	now            func() time.Time
}

func NewProgramCompletionService(
	programRepo repositories.ProgramRepository,
	notifSvc interfaces.NotificationService,
	dashboardCache interfaces.DashboardCache,
	logger logging.UnifiedLogger,
) *ProgramCompletionService {
	return &ProgramCompletionService{
		programRepo:    programRepo,
		notifSvc:       notifSvc,
		dashboardCache: dashboardCache,
		logger:         logger,
		now:            func() time.Time { return time.Now().UTC() },
	}
}

// CompleteFinishedPrograms marks finished blocks completed and tells the
// client's and trainer's devices to re-sync their programs.
func (s *ProgramCompletionService) CompleteFinishedPrograms(ctx context.Context) (*ProgramCompletionResult, error) {
	now := s.now()

	completed, err := s.programRepo.CompleteFinishedAssignments(ctx, now)
	if err != nil {
		return nil, err
	}

	invalidated := make(map[string]bool)
	for i := range completed {
		a := &completed[i]
		_ = s.notifSvc.SilentSync(ctx, programSyncAccountIds(a.ClientId, a.TrainerId), SyncPrograms)
		if key := a.TrainerId.String(); !invalidated[key] {
			invalidated[key] = true
			s.dashboardCache.InvalidateForTrainer(ctx, a.TrainerId)
		}
	}

	if len(completed) > 0 {
		s.logger.InfoContext(ctx, "Finished programs marked completed",
			zap.Int("completed", len(completed)))
	}

	return &ProgramCompletionResult{Completed: len(completed), Now: now}, nil
}
