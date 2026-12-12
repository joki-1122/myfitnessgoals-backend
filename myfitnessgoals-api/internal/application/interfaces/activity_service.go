package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

// ActivityRecorder is the write side of the activity trail, consumed by the
// mutation services (workout/routine/exercise). Recording is best-effort and
// synchronous: the error is logged and swallowed so a recording failure never
// breaks the primary write.
type ActivityRecorder interface {
	Record(ctx context.Context, cmd *commands.RecordActivityCommand) error
}

// ActivityService is the read side, consumed by the activity controller to power
// the per-client web activity view.
type ActivityService interface {
	ActivityRecorder
	ListForClient(ctx context.Context, clientId string, cursor string, limit int) (*dtos.ActivityLogPageDto, error)
}
