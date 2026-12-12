package services

import (
	"context"

	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// recordActivity records a create/edit/delete action to the client activity
// trail. It is best-effort, not fire-and-forget: the write runs synchronously on
// the caller's goroutine (a single indexed INSERT, consistent with the sibling
// SilentSync call in the same methods), but any error is logged and swallowed —
// activity recording must never break or fail the primary write. A nil recorder
// is a no-op, which keeps struct-literal tests that don't wire it safe.
func recordActivity(
	ctx context.Context,
	rec interfaces.ActivityRecorder,
	logger logging.UnifiedLogger,
	cmd *commands.RecordActivityCommand,
) {
	if rec == nil {
		return
	}
	if err := rec.Record(ctx, cmd); err != nil {
		logger.WarnContext(ctx, "Failed to record activity",
			zap.String("resource_type", string(cmd.ResourceType)),
			zap.String("resource_id", cmd.ResourceId.String()),
			zap.String("action", string(cmd.Action)),
			zap.Error(err))
	}
}
