package commands

import (
	"time"

	"github.com/google/uuid"
)

type CreateWorkoutCommand struct {
	Title       string
	Description string
	RoutineId   *uuid.UUID
	StartTime   time.Time
	EndTime     time.Time

	Exercises []CreateExerciseCommand

	// ScheduledSessionId links this workout to a scheduled calendar session
	// (catch-up: the session's date may be in the past). Optional — most
	// workouts aren't tied to a scheduled program session.
	ScheduledSessionId *uuid.UUID
}
