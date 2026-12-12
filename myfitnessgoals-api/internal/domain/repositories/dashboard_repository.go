package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// DashboardRepository provides aggregate queries for the trainer dashboard.
type DashboardRepository interface {
	GetTrainerStats(ctx context.Context, trainerID uuid.UUID) (*TrainerStats, error)
	GetStatsComparison(ctx context.Context, trainerID uuid.UUID, currentStart, currentEnd, prevStart, prevEnd time.Time) (*StatsComparison, error)
	GetRecentActivity(ctx context.Context, trainerID uuid.UUID, limit int) ([]RecentActivityRow, error)
	GetPerformanceData(ctx context.Context, trainerID uuid.UUID, periodStart, periodEnd, prevStart, prevEnd time.Time) (*PerformanceData, error)
	GetTopClients(ctx context.Context, trainerID uuid.UUID, monthStart time.Time, limit int) ([]TopClientRow, error)
	GetClientWorkoutDates(ctx context.Context, clientIDs []uuid.UUID, since time.Time) ([]ClientWorkoutDate, error)
	GetExpiringContracts(ctx context.Context, trainerID uuid.UUID, withinDays int) ([]ExpiringContractRow, error)
	GetPendingContracts(ctx context.Context, trainerID uuid.UUID, limit int) ([]PendingContractRow, error)
	GetInactiveClients(ctx context.Context, trainerID uuid.UUID, inactiveDays int) ([]InactiveClientRow, error)
	GetUnassignedClients(ctx context.Context, trainerID uuid.UUID) ([]UnassignedClientRow, error)
	GetClientMilestones(ctx context.Context, trainerID uuid.UUID, thresholds []int) ([]ClientMilestoneRow, error)
	GetTodayStats(ctx context.Context, trainerID uuid.UUID, todayStart time.Time) (*TodayStats, error)
	GetClientOverviews(ctx context.Context, trainerID uuid.UUID, weekStart, monthStart time.Time) ([]ClientOverviewRow, error)
	GetWorkoutActivity(ctx context.Context, trainerID uuid.UUID, since time.Time) ([]DailyWorkoutCount, error)
	GetReadinessAlerts(ctx context.Context, trainerID uuid.UUID, since time.Time, maxScore int) ([]ReadinessAlertRow, error)
	GetChurnData(ctx context.Context, trainerID uuid.UUID, periodStart, periodEnd time.Time) (*ChurnData, error)
}

// TrainerStats holds aggregate counts for the stats section.
type TrainerStats struct {
	TotalClients        int64
	ActiveRoutines      int64
	ExercisesCreated    int64
	PendingContracts    int64
	TotalWorkoutsLogged int64
}

// TodayStats holds quick metrics for the current day.
type TodayStats struct {
	WorkoutsToday      int64
	ClientsActiveToday int64
	ReadinessLogsToday int64
}

// StatsComparison holds period-over-period comparison data.
type StatsComparison struct {
	ClientsCurrent   int64
	ClientsPrevious  int64
	RoutinesCurrent  int64
	RoutinesPrevious int64
	WorkoutsCurrent  int64
	WorkoutsPrevious int64
}

// ChurnData holds new vs churned client counts for a period.
type ChurnData struct {
	NewClients     int64
	ChurnedClients int64
}

// ClientOverviewRow represents a single client's dashboard summary.
type ClientOverviewRow struct {
	ClientID          uuid.UUID
	FirstName         string
	LastName          string
	ProfileImageURL   *string
	WorkoutsThisWeek  int64
	WorkoutsThisMonth int64
	LastWorkoutAt     *time.Time
	HasRoutine        bool
	GoalPhase         *string

	// Program adherence, computed from scheduled_sessions. SessionsDue is the
	// lifetime count of sessions whose date has passed; SessionsDone is how
	// many of those were completed; MissedSessions is the client's current
	// backlog of still-planned-but-overdue sessions (mirrors
	// ScheduledSession.IsMissed). All zero when the client has no assigned
	// program.
	SessionsDue    int64
	SessionsDone   int64
	MissedSessions int64
}

// DailyWorkoutCount holds workout count for a single date.
type DailyWorkoutCount struct {
	Date         time.Time
	WorkoutCount int64
}

// ReadinessAlertRow represents a client with concerning readiness scores.
type ReadinessAlertRow struct {
	ClientID     uuid.UUID
	FirstName    string
	LastName     string
	RecordedAt   time.Time
	SleepQuality int
	Soreness     int
	StressLevel  int
	EnergyLevel  int
}

// RecentActivityRow represents a single activity event from the UNION ALL query.
type RecentActivityRow struct {
	ID        uuid.UUID
	Type      string
	Title     string
	ActorName string
	CreatedAt time.Time
}

// PerformanceData holds raw counts for computing performance percentages.
type PerformanceData struct {
	TotalClientsWithContract  int64
	ClientsWithWorkoutCurrent int64
	ActiveContractsCurrent    int64
	ActiveContractsPrevious   int64
	AssignedRoutines          int64
	RoutinesWithWorkout       int64
}

// TopClientRow represents a top client ranked by workout count.
type TopClientRow struct {
	ClientID          uuid.UUID
	FirstName         string
	LastName          string
	ProfileImageURL   *string
	WorkoutsThisMonth int64
	LastWorkoutAt     *time.Time
}

// ClientWorkoutDate holds a single workout date for streak calculation.
type ClientWorkoutDate struct {
	ClientID    uuid.UUID
	WorkoutDate time.Time
}

// ExpiringContractRow represents a contract expiring soon.
type ExpiringContractRow struct {
	ContractID uuid.UUID
	ClientID   uuid.UUID
	FirstName  string
	LastName   string
	EndDate    time.Time
	DaysLeft   int
}

// PendingContractRow represents a pending contract request.
type PendingContractRow struct {
	ContractID uuid.UUID
	ClientID   uuid.UUID
	FirstName  string
	LastName   string
	CreatedAt  time.Time
}

// InactiveClientRow represents a client with no recent workouts.
type InactiveClientRow struct {
	ClientID      uuid.UUID
	FirstName     string
	LastName      string
	LastWorkoutAt *time.Time
	InactiveDays  int
}

// UnassignedClientRow represents a client with active contract but no assigned routine.
type UnassignedClientRow struct {
	ClientID  uuid.UUID
	FirstName string
	LastName  string
}

// ClientMilestoneRow represents a client who recently crossed a workout threshold.
type ClientMilestoneRow struct {
	ClientID      uuid.UUID
	FirstName     string
	LastName      string
	TotalWorkouts int64
	Milestone     int
}
