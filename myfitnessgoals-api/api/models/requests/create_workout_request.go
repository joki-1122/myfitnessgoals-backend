package requests

import (
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"
	"time"

	"github.com/google/uuid"
)

type CreateWorkoutRequest struct {
	Title              string                  `json:"title"`
	Description        string                  `json:"description"`
	RoutineId          *string                 `json:"routine_id"`
	StartTime          time.Time               `json:"start_time"`
	EndTime            time.Time               `json:"end_time"`
	Exercises          []CreateExerciseRequest `json:"exercises"`
	ScheduledSessionId *string                 `json:"scheduled_session_id,omitempty"`
}

func (r *CreateWorkoutRequest) ToCommand() (*commands.CreateWorkoutCommand, error) {
	exercises := make([]commands.CreateExerciseCommand, len(r.Exercises))
	for i, e := range r.Exercises {
		exercises[i] = e.ToCommand()
	}

	var routineId *uuid.UUID
	if r.RoutineId != nil {
		parsed, err := uuid.Parse(*r.RoutineId)
		if err != nil {
			return nil, errors.NewInvalidUUIDError("routine_id", err)
		}
		routineId = &parsed
	}

	var scheduledSessionId *uuid.UUID
	if r.ScheduledSessionId != nil {
		parsed, err := uuid.Parse(*r.ScheduledSessionId)
		if err != nil {
			return nil, errors.NewInvalidUUIDError("scheduled_session_id", err)
		}
		scheduledSessionId = &parsed
	}

	return &commands.CreateWorkoutCommand{
		Title:              r.Title,
		Description:        r.Description,
		RoutineId:          routineId,
		StartTime:          r.StartTime,
		EndTime:            r.EndTime,
		Exercises:          exercises,
		ScheduledSessionId: scheduledSessionId,
	}, nil
}
