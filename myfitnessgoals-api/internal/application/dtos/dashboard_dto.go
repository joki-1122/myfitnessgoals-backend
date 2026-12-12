package dtos

import (
	"time"
)

// DashboardDTO is the top-level response for GET /api/v1/dashboard.
type DashboardDTO struct {
	Trainer         DashboardTrainerDTO          `json:"trainer"`
	Today           DashboardTodayDTO            `json:"today"`
	Stats           DashboardStatsDTO            `json:"stats"`
	StatsComparison DashboardStatsComparisonDTO  `json:"stats_comparison"`
	Clients         []DashboardClientOverviewDTO `json:"clients"`
	WorkoutActivity DashboardWorkoutActivityDTO  `json:"workout_activity"`
	ReadinessAlerts []DashboardReadinessAlertDTO `json:"readiness_alerts"`
	RecentActivity  []DashboardActivityDTO       `json:"recent_activity"`
	Performance     DashboardPerformanceDTO      `json:"performance"`
	Upcoming        DashboardUpcomingSectionDTO  `json:"upcoming"`
}

type DashboardTrainerDTO struct {
	FirstName       string  `json:"first_name"`
	LastName        string  `json:"last_name"`
	ProfileImageURL *string `json:"profile_image_url"`
	MemberSince     string  `json:"member_since"`
}

type DashboardTodayDTO struct {
	WorkoutsToday      int64 `json:"workouts_today"`
	ClientsActiveToday int64 `json:"clients_active_today"`
	ReadinessLogsToday int64 `json:"readiness_logs_today"`
}

type DashboardStatsDTO struct {
	TotalClients        int64 `json:"total_clients"`
	ActiveRoutines      int64 `json:"active_routines"`
	ExercisesCreated    int64 `json:"exercises_created"`
	PendingContracts    int64 `json:"pending_contracts"`
	TotalWorkoutsLogged int64 `json:"total_workouts_logged"`
}

type DashboardStatsComparisonDTO struct {
	ClientsChange                int64   `json:"clients_change"`
	ClientsChangePercent         float64 `json:"clients_change_percent"`
	RoutinesChange               int64   `json:"routines_change"`
	RoutinesChangePercent        float64 `json:"routines_change_percent"`
	WorkoutsChange               int64   `json:"workouts_change"`
	WorkoutsChangePercent        float64 `json:"workouts_change_percent"`
	AvgWorkoutsPerClient         float64 `json:"avg_workouts_per_client"`
	AvgWorkoutsPerClientPrevious float64 `json:"avg_workouts_per_client_previous"`
	NewClients                   int64   `json:"new_clients"`
	ChurnedClients               int64   `json:"churned_clients"`
	Period                       string  `json:"period"`
}

type DashboardClientOverviewDTO struct {
	ID                string     `json:"id"`
	FirstName         string     `json:"first_name"`
	LastName          string     `json:"last_name"`
	ProfileImageURL   *string    `json:"profile_image_url"`
	Status            string     `json:"status"` // "active", "needs_attention", "inactive"
	WorkoutsThisWeek  int64      `json:"workouts_this_week"`
	WorkoutsThisMonth int64      `json:"workouts_this_month"`
	StreakDays        int        `json:"streak_days"`
	LastWorkoutAt     *time.Time `json:"last_workout_at"`
	HasRoutine        bool       `json:"has_routine"`
	GoalPhase         *string    `json:"goal_phase"`

	// AdherenceRate is null when the client has no assigned program (no
	// scheduled sessions yet) — distinct from a real 0% completion rate.
	AdherenceRate  *float64 `json:"adherence_rate"`
	MissedSessions int64    `json:"missed_sessions"`
}

type DashboardWorkoutActivityDTO struct {
	TotalWorkouts  int64                      `json:"total_workouts"`
	AvgPerWeek     float64                    `json:"avg_per_client_per_week"`
	DailyBreakdown []DashboardDailyWorkoutDTO `json:"daily_breakdown"`
}

type DashboardDailyWorkoutDTO struct {
	Date         string `json:"date"`
	WorkoutCount int64  `json:"workout_count"`
}

type DashboardReadinessAlertDTO struct {
	ClientID   string    `json:"client_id"`
	ClientName string    `json:"client_name"`
	RecordedAt time.Time `json:"recorded_at"`
	AvgScore   float64   `json:"avg_score"`
	LowFactors []string  `json:"low_factors"`
}

type DashboardActivityDTO struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ActorName   string    `json:"actor_name"`
	CreatedAt   time.Time `json:"created_at"`
}

type DashboardPerformanceMetricDTO struct {
	Value       int    `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type DashboardPerformanceDTO struct {
	Period            string                        `json:"period"`
	ClientEngagement  DashboardPerformanceMetricDTO `json:"client_engagement"`
	RetentionRate     DashboardPerformanceMetricDTO `json:"retention_rate"`
	RoutineCompletion DashboardPerformanceMetricDTO `json:"routine_completion"`
}

type DashboardUpcomingSectionDTO struct {
	TotalCount int                    `json:"total_count"`
	Items      []DashboardUpcomingDTO `json:"items"`
}

type DashboardUpcomingDTO struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueDate     *time.Time `json:"due_date"`
	Priority    string     `json:"priority"`
}
