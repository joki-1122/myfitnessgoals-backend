package dtos

import "time"

// ExerciseHistorySetDTO is a single performed set inside a history session.
type ExerciseHistorySetDTO struct {
	Index              int      `json:"index"`
	Type               string   `json:"type"`
	LoadKg             *float64 `json:"load_kg,omitempty"`
	Reps               *int     `json:"reps,omitempty"`
	RPE                *int     `json:"rpe,omitempty"`
	DistanceKilometers *float64 `json:"distance_kilometers,omitempty"`
	DurationSeconds    *int     `json:"duration_seconds,omitempty"`
}

// ExerciseHistorySessionDTO is one past occurrence of an exercise (a single
// exercise instance inside a workout), with the sets performed for it. This is
// the response for GET /api/v1/analytics/{me|clients/:client_id}/exercises/:exercise_template_id/history,
// ordered newest first.
type ExerciseHistorySessionDTO struct {
	ExerciseID   string                  `json:"exercise_id"`
	WorkoutID    string                  `json:"workout_id"`
	WorkoutTitle string                  `json:"workout_title"`
	PerformedAt  time.Time               `json:"performed_at"`
	Sets         []ExerciseHistorySetDTO `json:"sets"`
}
