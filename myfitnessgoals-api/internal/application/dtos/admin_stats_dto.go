package dtos

type AdminStatsDto struct {
	TotalTrainers            int64 `json:"total_trainers"`
	FreeAccessCount          int64 `json:"free_access_count"`
	ActiveSubscriptionsCount int64 `json:"active_subscriptions_count"`
	TrialingCount            int64 `json:"trialing_count"`
	ProPlanCount             int64 `json:"pro_plan_count"`
	ExpiringSoonCount        int64 `json:"expiring_soon_count"`
	NewTrainersThisMonth     int64 `json:"new_trainers_this_month"`
	PendingVerificationCount int64 `json:"pending_verification_count"`
	VerifiedThisMonthCount   int64 `json:"verified_this_month_count"`
	FailedDeletionsCount     int64 `json:"failed_deletions_count"`
	PartialDeletionsCount    int64 `json:"partial_deletions_count"`
	StaleInProgressDeletions int64 `json:"stale_in_progress_deletions"` // in_progress > 30m — likely stuck
}
