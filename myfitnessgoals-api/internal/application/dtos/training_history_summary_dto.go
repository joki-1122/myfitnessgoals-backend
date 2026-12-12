package dtos

import "time"

// TrainingHistorySummaryDTO is the response for the on-demand training
// history summary endpoints (GET .../history-summary). It lets mobile
// clients render the training history screen's summary stats without
// syncing full workout history locally.
type TrainingHistorySummaryDTO struct {
	Period                 string     `json:"period"`
	From                   *time.Time `json:"from,omitempty"`
	To                     *time.Time `json:"to,omitempty"`
	Timezone               string     `json:"timezone"`
	TotalWorkouts          int        `json:"total_workouts"`
	AverageDurationMinutes float64    `json:"average_duration_minutes"`
	TotalExercises         int        `json:"total_exercises"`
	CompletionPercentage   float64    `json:"completion_percentage"`
}
