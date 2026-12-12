package services

import (
	"context"

	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

var _ interfaces.AdminActivityService = (*AdminActivityService)(nil)

// AdminActivityService is the application-layer service behind the admin
// activity-tracing page. Authorization is enforced upstream by the RequireAdmin
// middleware, so this service does no contract/ownership checks — it just
// composes the filtered repository read into the paginated DTO the API exposes.
type AdminActivityService struct {
	activityRepo repositories.ActivityLogRepository
	logger       logging.UnifiedLogger
}

func NewAdminActivity(
	activityRepo repositories.ActivityLogRepository,
	logger logging.UnifiedLogger,
) *AdminActivityService {
	return &AdminActivityService{
		activityRepo: activityRepo,
		logger:       logger,
	}
}

// ListActivity returns one page of platform activity matching the filter,
// newest first, with initiator/affected names resolved for display.
func (s *AdminActivityService) ListActivity(
	ctx context.Context,
	filter repositories.AdminActivityFilter,
	page, pageSize int,
) (dtos.PaginatedResponse[dtos.AdminActivityDto], error) {
	s.logger.InfoContext(ctx, "Admin listing activity",
		zap.Int("page", page),
		zap.Int("page_size", pageSize),
		zap.Bool("has_actor_filter", filter.ActorId != nil),
		zap.Bool("has_subject_filter", filter.SubjectId != nil),
		zap.String("action", filter.Action),
		zap.String("resource_type", filter.ResourceType))

	rows, total, err := s.activityRepo.ListForAdmin(ctx, filter, page, pageSize)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to list admin activity", zap.Error(err))
		return dtos.PaginatedResponse[dtos.AdminActivityDto]{}, err
	}

	items := dtos.ToAdminActivityDtos(rows)
	return dtos.NewPaginatedResponse(items, page, pageSize, total), nil
}
