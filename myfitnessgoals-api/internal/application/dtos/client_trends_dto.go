package dtos

import "time"

// ClientTrendAnalyticsDTO is the response for GET /api/v1/analytics/clients/:client_id/trends.
type ClientTrendAnalyticsDTO struct {
	ClientID                string                       `json:"client_id"`
	Granularity             string                       `json:"granularity"`
	Timezone                string                       `json:"timezone"`
	From                    *time.Time                   `json:"from,omitempty"`
	To                      *time.Time                   `json:"to,omitempty"`
	Consistency             []ConsistencyPointDTO        `json:"consistency"`
	Workload                []WorkloadPointDTO           `json:"workload"`
	StrengthProgress        []StrengthProgressSeriesDTO  `json:"strength_progress"`
	ModalitySplit           []ModalitySplitPointDTO      `json:"modality_split"`
	Intensity               []IntensityPointDTO          `json:"intensity"`
	Variation               []VariationPointDTO          `json:"variation"`
	RoutineExecution        []RoutineExecutionPointDTO   `json:"routine_execution"`
	MuscleGroupDistribution []MuscleGroupDistributionDTO `json:"muscle_group_distribution"`
	MovementSplit           []MovementSplitDTO           `json:"movement_split"`
	ModalityDistribution    []ModalityDistributionDTO    `json:"modality_distribution"`
	TopExercises            []TopExerciseDTO             `json:"top_exercises"`
	UncategorizedCount      int                          `json:"uncategorized_count"`
	Signals                 []AnalyticsSignalDTO         `json:"signals,omitempty"`
}

type ConsistencyPointDTO struct {
	PeriodStart time.Time `json:"period_start"`
	Workouts    int       `json:"workouts"`
	ActiveDays  int       `json:"active_days"`
}

type WorkloadPointDTO struct {
	PeriodStart time.Time `json:"period_start"`
	SessionLoad float64   `json:"session_load"`
	RollingBase float64   `json:"rolling_baseline"`
	Monotony    float64   `json:"monotony"`
	Strain      float64   `json:"strain"`
}

type StrengthProgressSeriesDTO struct {
	ExerciseTemplateID string                     `json:"exercise_template_id"`
	ExerciseName       string                     `json:"exercise_name"`
	Points             []StrengthProgressPointDTO `json:"points"`
}

type StrengthProgressPointDTO struct {
	PeriodStart time.Time `json:"period_start"`
	TopLoadKg   *float64  `json:"top_load_kg,omitempty"`
	TopReps     *int      `json:"top_reps,omitempty"`
}

type ModalitySplitPointDTO struct {
	PeriodStart        time.Time `json:"period_start"`
	StrengthVolumeLoad float64   `json:"strength_volume_load"`
	DurationMinutes    float64   `json:"duration_minutes"`
	DistanceKilometers float64   `json:"distance_kilometers"`
	TotalRepetitions   int       `json:"total_repetitions"`
}

type IntensityPointDTO struct {
	PeriodStart        time.Time `json:"period_start"`
	MeanRPE            float64   `json:"mean_rpe"`
	HighIntensityShare float64   `json:"high_intensity_share"`
	RPELowCount        int       `json:"rpe_low_count"`
	RPEModerateCount   int       `json:"rpe_moderate_count"`
	RPEHighCount       int       `json:"rpe_high_count"`
}

type VariationPointDTO struct {
	PeriodStart time.Time `json:"period_start"`
	Monotony    float64   `json:"monotony"`
	Strain      float64   `json:"strain"`
}

type RoutineExecutionPointDTO struct {
	PeriodStart time.Time `json:"period_start"`
	Ratio       float64   `json:"ratio"`
}

type AnalyticsSignalDTO struct {
	Type     string `json:"type"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Priority int    `json:"priority"`
}

type MuscleGroupDistributionDTO struct {
	MuscleGroup         string  `json:"muscle_group"`
	Sessions            int     `json:"sessions"`
	ExerciseOccurrences int     `json:"exercise_occurrences"`
	Share               float64 `json:"share"`
}

type MovementSplitDTO struct {
	Movement            string  `json:"movement"`
	Sessions            int     `json:"sessions"`
	ExerciseOccurrences int     `json:"exercise_occurrences"`
	Share               float64 `json:"share"`
}

type ModalityDistributionDTO struct {
	Modality            string  `json:"modality"`
	Sessions            int     `json:"sessions"`
	ExerciseOccurrences int     `json:"exercise_occurrences"`
	Share               float64 `json:"share"`
}

type TopExerciseDTO struct {
	ExerciseTemplateID  string    `json:"exercise_template_id"`
	ExerciseName        string    `json:"exercise_name"`
	Sessions            int       `json:"sessions"`
	ExerciseOccurrences int       `json:"exercise_occurrences"`
	LastPerformedAt     time.Time `json:"last_performed_at"`
}
