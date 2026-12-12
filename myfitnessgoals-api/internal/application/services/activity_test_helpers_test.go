package services

import (
	"context"

	"myfitnessgoals-api/internal/application/commands"
)

// noopActivityRecorder is a do-nothing ActivityRecorder for service tests that
// don't assert on activity recording.
type noopActivityRecorder struct{}

func (noopActivityRecorder) Record(_ context.Context, _ *commands.RecordActivityCommand) error {
	return nil
}

// spyActivityRecorder captures the commands it is asked to record so tests can
// assert that the right activity entries are produced.
type spyActivityRecorder struct {
	recorded []commands.RecordActivityCommand
	err      error
}

func (s *spyActivityRecorder) Record(_ context.Context, cmd *commands.RecordActivityCommand) error {
	s.recorded = append(s.recorded, *cmd)
	return s.err
}
