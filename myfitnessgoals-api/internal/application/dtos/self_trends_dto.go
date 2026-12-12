package dtos

import "time"

// SelfTrendAnalyticsDTO is the response for GET /api/v1/analytics/me/trends.
type SelfTrendAnalyticsDTO struct {
	AccountID               string                       `json:"account_id"`
	AccountType             string                       `json:"account_type"`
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
