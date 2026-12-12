package db

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGetClientWorkouts_ScansHasActiveExercise verifies the
// EXISTS(...) AS has_active_exercise projection maps to the
// ClientWorkoutRow.HasActiveExercise field. A scan/alias mismatch here fails
// silently -- the bool would default to false and buildConsistency would then
// drop every workout, zeroing out consistency for all users (see issue #293).
func TestGetClientWorkouts_ScansHasActiveExercise(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewAnalyticsRepository(db, &mockLogger{})

	clientID := uuid.New()
	routineID := uuid.New()
	w1ID := uuid.New()
	w2ID := uuid.New()
	start := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	end := start.Add(45 * time.Minute)
	createdAt := start

	// w1 has an active exercise (true), w2 is empty (false).
	mock.ExpectQuery(`has_active_exercise`).
		WillReturnRows(sqlmock.NewRows([]string{
			"workout_id", "routine_id", "workout_start_at", "workout_end_at",
			"workout_created_at", "has_active_exercise",
		}).
			AddRow(w1ID, routineID, start, end, createdAt, true).
			AddRow(w2ID, nil, start, end, createdAt, false))

	rows, err := repo.GetClientWorkouts(context.Background(), clientID, nil, time.Time{}, time.Time{})

	require.NoError(t, err)
	require.Len(t, rows, 2)

	assert.Equal(t, w1ID, rows[0].WorkoutID)
	require.NotNil(t, rows[0].RoutineID)
	assert.Equal(t, routineID, *rows[0].RoutineID)
	assert.True(t, rows[0].HasActiveExercise, "workout with a live exercise must scan to true")

	assert.Equal(t, w2ID, rows[1].WorkoutID)
	assert.Nil(t, rows[1].RoutineID)
	assert.False(t, rows[1].HasActiveExercise, "empty workout must scan to false")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetClientHistorySummaryStats_ScansAggregateRow verifies the single
// aggregate row returned for the training history summary endpoint (#294)
// maps onto ClientHistorySummaryStats. This query intentionally returns one
// row of scalars rather than per-workout rows -- see #295 (sync-load
// reduction epic).
func TestGetClientHistorySummaryStats_ScansAggregateRow(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewAnalyticsRepository(db, &mockLogger{})

	clientID := uuid.New()

	mock.ExpectQuery(`scoped_workouts`).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_workouts", "total_exercises", "total_duration_minutes",
			"duration_sample_count", "completed_sets", "planned_sets",
		}).
			AddRow(2, 5, 100.0, 2, 9, 12))

	stats, err := repo.GetClientHistorySummaryStats(context.Background(), clientID, time.Time{}, time.Time{})

	require.NoError(t, err)
	assert.Equal(t, 2, stats.TotalWorkouts)
	assert.Equal(t, 5, stats.TotalExercises)
	assert.Equal(t, 100.0, stats.TotalDurationMinutes)
	assert.Equal(t, 2, stats.DurationSampleCount)
	assert.Equal(t, 9, stats.CompletedSets)
	assert.Equal(t, 12, stats.PlannedSets)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetClientHistorySummaryStats_AppliesDateRangeFilters verifies the
// from/to bounds are only appended to the query when non-zero, matching the
// same optional-range convention as GetClientWorkouts.
func TestGetClientHistorySummaryStats_AppliesDateRangeFilters(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewAnalyticsRepository(db, &mockLogger{})

	clientID := uuid.New()
	from := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`COALESCE\(w\.start_time, w\.created_at\) >= .+ AND COALESCE\(w\.start_time, w\.created_at\) <= `).
		WithArgs(clientID, from, to).
		WillReturnRows(sqlmock.NewRows([]string{
			"total_workouts", "total_exercises", "total_duration_minutes",
			"duration_sample_count", "completed_sets", "planned_sets",
		}).
			AddRow(0, 0, 0.0, 0, 0, 0))

	_, err := repo.GetClientHistorySummaryStats(context.Background(), clientID, from, to)

	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetClientWorkouts_TrainerScopeKeepsDeletedRoutineHistory guards #338:
// deleting a routine soft-deletes it, but workouts performed from it remain
// part of the client's history and must stay visible to the authoring trainer.
func TestGetClientWorkouts_TrainerScopeKeepsDeletedRoutineHistory(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewAnalyticsRepository(db, &mockLogger{})

	clientID := uuid.New()
	trainerID := uuid.New()

	mock.ExpectQuery(`JOIN routines r ON r\.id = w\.routine_id WHERE .*r\.created_by = `).
		WillReturnRows(sqlmock.NewRows([]string{
			"workout_id", "routine_id", "workout_start_at", "workout_end_at",
			"workout_created_at", "has_active_exercise",
		}))

	_, err := repo.GetClientWorkouts(context.Background(), clientID, &trainerID, time.Time{}, time.Time{})

	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
