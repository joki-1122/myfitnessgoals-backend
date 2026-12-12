package dtos

import "time"

// ExercisePersonalRecordDTO captures a single best-effort record together with
// the session it was achieved in.
type ExercisePersonalRecordDTO struct {
	ValueKg      *float64   `json:"value_kg,omitempty"`
	Reps         *int       `json:"reps,omitempty"`
	OccurredAt   *time.Time `json:"occurred_at,omitempty"`
	WorkoutID    string     `json:"workout_id,omitempty"`
	WorkoutTitle string     `json:"workout_title,omitempty"`
}

// ExerciseVolumePointDTO is the total training volume (Σ load × reps) for one
// exercise across a single workout session.
type ExerciseVolumePointDTO struct {
	WorkoutID     string    `json:"workout_id"`
	WorkoutTitle  string    `json:"workout_title"`
	PerformedAt   time.Time `json:"performed_at"`
	TotalVolumeKg float64   `json:"total_volume_kg"`
	TopSetLoadKg  *float64  `json:"top_set_load_kg,omitempty"`
}

// ExerciseStatsDTO is the response for GET
// /api/v1/analytics/{me|clients/:client_id}/exercises/:exercise_template_id/stats.
// It summarizes personal records, estimated one-rep-max (Epley), and per-session
// training volume for one exercise over the requested time range.
type ExerciseStatsDTO struct {
	ExerciseTemplateID     string                     `json:"exercise_template_id"`
	ExerciseName           string                     `json:"exercise_name"`
	From                   *time.Time                 `json:"from,omitempty"`
	To                     *time.Time                 `json:"to,omitempty"`
	TotalSessions          int                        `json:"total_sessions"`
	TotalSets              int                        `json:"total_sets"`
	EstimatedOneRepMaxKg   *float64                   `json:"estimated_one_rep_max_kg,omitempty"`
	HeaviestLoad           *ExercisePersonalRecordDTO `json:"heaviest_load,omitempty"`
	MostReps               *ExercisePersonalRecordDTO `json:"most_reps,omitempty"`
	BestVolumeSet          *ExercisePersonalRecordDTO `json:"best_volume_set,omitempty"`
	BestEstimatedOneRepMax *ExercisePersonalRecordDTO `json:"best_estimated_one_rep_max,omitempty"`
	VolumeSeries           []ExerciseVolumePointDTO   `json:"volume_series"`
}
