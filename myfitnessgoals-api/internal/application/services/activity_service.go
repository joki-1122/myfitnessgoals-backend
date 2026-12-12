package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// ActivityService records create/edit/delete actions on client training data and
// serves the per-client activity view. Recording is best-effort; reads are
// keyset-paginated newest-first. Activity is admin-only data — the read route is
// gated by RequireAdmin middleware, so this service does no caller authorization.
type ActivityService struct {
	activityRepo repositories.ActivityLogRepository
	logger       logging.UnifiedLogger
}

func NewActivity(
	activityRepo repositories.ActivityLogRepository,
	logger logging.UnifiedLogger,
) *ActivityService {
	return &ActivityService{
		activityRepo: activityRepo,
		logger:       logger,
	}
}

// Record persists a single activity entry. It is best-effort: the mutation
// services call it synchronously and swallow the returned error (logging it), so
// a recording failure never breaks the primary write.
func (s *ActivityService) Record(ctx context.Context, cmd *commands.RecordActivityCommand) error {
	log, err := entities.NewActivityLog(
		cmd.SubjectUserId,
		cmd.ActorId,
		cmd.ActorType,
		cmd.Action,
		cmd.ResourceType,
		cmd.ResourceId,
		cmd.Summary,
	)
	if err != nil {
		return err
	}

	return s.activityRepo.Create(ctx, log)
}

// ListForClient returns one keyset-paginated page of a client's activity, newest
// first. The route is admin-only (RequireAdmin), so no per-caller authorization
// is performed here.
func (s *ActivityService) ListForClient(ctx context.Context, clientId, cursor string, limit int) (*dtos.ActivityLogPageDto, error) {
	subjectId, err := uuid.Parse(clientId)
	if err != nil {
		return nil, apperrors.NewInvalidUUIDError("client_id", err)
	}

	limit = normalizeActivityPageLimit(limit)

	var cursorCreatedAt *time.Time
	var cursorId *uuid.UUID
	if cursor != "" {
		ts, id, decErr := decodeActivityCursor(cursor)
		if decErr != nil {
			s.logger.WarnContext(ctx, "Rejected invalid activity list cursor", zap.Error(decErr))
			return nil, apperrors.NewValidationError(
				apperrors.ErrInvalidRequestFormat,
				"invalid_cursor",
				map[string]interface{}{"field": "cursor"},
			)
		}
		cursorCreatedAt, cursorId = &ts, &id
	}

	// Fetch one extra row to detect whether a further page exists.
	logs, err := s.activityRepo.ListByClient(ctx, subjectId, cursorCreatedAt, cursorId, limit+1)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to list activity for client",
			zap.String("subject_user_id", subjectId.String()),
			zap.Error(err))
		return nil, err
	}

	hasMore := len(logs) > limit
	if hasMore {
		logs = logs[:limit]
	}

	page := &dtos.ActivityLogPageDto{Items: make([]dtos.ActivityLogDto, 0, len(logs)), HasMore: hasMore}
	for i := range logs {
		page.Items = append(page.Items, dtos.ToActivityLogDto(&logs[i]))
	}

	if hasMore {
		last := &logs[len(logs)-1]
		next := encodeActivityCursor(last.CreatedAt, last.Id)
		page.NextCursor = &next
	}

	s.logger.InfoContext(ctx, "Listed activity for client",
		zap.String("subject_user_id", subjectId.String()),
		zap.Int("count", len(page.Items)),
		zap.Bool("has_more", hasMore))

	return page, nil
}
