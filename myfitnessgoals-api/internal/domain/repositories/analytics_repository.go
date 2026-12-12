package repositories

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// AnalyticsRepository provides read models for client trend analytics.
type AnalyticsRepository interface {
	GetClientWorkouts(ctx context.Context, clientID uuid.UUID, trainerID *uuid.UUID, from, to time.Time) ([]ClientWorkoutRow, error)
	GetClientHistorySummaryStats(ctx context.Context, clientID uuid.UUID, from, to time.Time) (ClientHistorySummaryStats, error)
	GetClientExerciseRows(ctx context.Context, clientID uuid.UUID, trainerID *uuid.UUID, from, to time.Time, exerciseTemplateIDs []uuid.UUID) ([]ClientExerciseRow, error)
	GetClientSetRows(ctx context.Context, clientID uuid.UUID, trainerID *uuid.UUID, from, to time.Time, exerciseTemplateIDs []uuid.UUID) ([]ClientSetRow, error)
	ListActiveContractClientIDsMissingBodyMeasurementSince(ctx context.Context, cutoff time.Time) ([]uuid.UUID, error)
	MarkMeasurementReminderSent(ctx context.Context, clientIDs []uuid.UUID, sentAt time.Time) error
	CreateClientBodyMeasurement(ctx context.Context, measurement *entities.ClientBodyMeasurement) error
	ListClientBodyMeasurements(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int) ([]entities.ClientBodyMeasurement, error)
	CreateClientReadinessEntry(ctx context.Context, readiness *entities.ClientReadinessEntry) error
	ListClientReadinessEntries(ctx context.Context, clientID uuid.UUID, from, to *time.Time, limit int) ([]entities.ClientReadinessEntry, error)
	CreateClientGoalPhase(ctx context.Context, goalPhase *entities.ClientGoalPhase) error
	ListClientGoalPhases(ctx context.Context, clientID uuid.UUID, activeOn *time.Time) ([]entities.ClientGoalPhase, error)
}

type ClientWorkoutRow struct {
	WorkoutID        uuid.UUID
	RoutineID        *uuid.UUID
	WorkoutStartAt   time.Time
	WorkoutEndAt     time.Time
	WorkoutCreatedAt time.Time
	// HasActiveExercise is true when the workout still has at least one
	// non-deleted exercise. Empty sessions (no exercises, or all deleted
	// afterwards) must not inflate consistency counts -- see issue #293.
	HasActiveExercise bool
}

// ClientHistorySummaryStats holds pre-aggregated totals for the training
// history summary endpoint (#294). Computed as a single SQL aggregate rather
// than fetched as per-workout rows, so the on-demand summary doesn't
// materialize a client's full workout history just to sum a handful of
// scalars -- see #295 (sync-load reduction epic).
type ClientHistorySummaryStats struct {
	TotalWorkouts int
	// TotalExercises sums the active-exercise count across every active
	// workout in range.
	TotalExercises int
	// TotalDurationMinutes and DurationSampleCount together allow the caller
	// to average only over workouts with a valid (positive) duration.
	TotalDurationMinutes float64
	DurationSampleCount  int
	// CompletedSets and PlannedSets are summed only across routine-based
	// workouts whose source routine currently prescribes at least one set
	// (excludes freeform workouts and routines emptied/edited down to zero
	// sets after the fact, so neither side of the ratio is inflated alone).
	CompletedSets int
	PlannedSets   int
}

type ClientExerciseRow struct {
	WorkoutID              uuid.UUID
	RoutineID              *uuid.UUID
	WorkoutStartAt         time.Time
	WorkoutEndAt           time.Time
	WorkoutCreatedAt       time.Time
	ExerciseID             uuid.UUID
	ExerciseTemplateID     uuid.UUID
	ExerciseTemplateNameEn string
	ExerciseTemplateNameHr string
	Modality               string
	PrimaryMuscleGroups    pq.StringArray
	SecondaryMuscleGroups  pq.StringArray
}

type ClientSetRow struct {
	WorkoutID              uuid.UUID
	WorkoutTitle           string
	RoutineID              *uuid.UUID
	WorkoutStartAt         time.Time
	WorkoutEndAt           time.Time
	WorkoutCreatedAt       time.Time
	ExerciseID             uuid.UUID
	ExerciseTemplateID     uuid.UUID
	ExerciseTemplateName   string
	ExerciseTemplateNameEn string
	ExerciseTemplateNameHr string
	Modality               string
	PrimaryMuscleGroups    pq.StringArray
	SecondaryMuscleGroups  pq.StringArray
	SetIndex               int
	SetType                string
	LoadInGrams            *int
	Reps                   *int
	DistanceMillimeters    *int
	DurationSeconds        *int
	RPE                    *int
}
