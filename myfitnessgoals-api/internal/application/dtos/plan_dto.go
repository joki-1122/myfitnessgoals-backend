package dtos

import (
	"time"

	"myfitnessgoals-api/internal/domain/gateway"
)

type PlanDTO struct {
	Name        string `json:"name"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Interval    string `json:"interval"`
	ClientLimit int    `json:"client_limit"`
}

type TrainerClientLimitDTO struct {
	Plan               string `json:"plan"`
	CurrentClientCount int    `json:"current_client_count"`
	// MaxAllowed is the active-client ceiling for the trainer's plan, or -1
	// when the trainer has admin-granted free access (use HasFreeAccess to
	// branch the UI; do not compare CurrentClientCount against -1).
	MaxAllowed    int  `json:"max_allowed"`
	HasFreeAccess bool `json:"has_free_access"`
}

// SubscriptionStatusDTO is the post-login bootstrap payload the mobile app uses to
// decide whether to render the regular dashboard or the paywall screen.
type SubscriptionStatusDTO struct {
	Plan               string     `json:"plan"`
	SubscriptionStatus string     `json:"subscription_status"`
	IsActive           bool       `json:"is_active"`
	IsTrial            bool       `json:"is_trial"`
	HasFreeAccess      bool       `json:"has_free_access"`
	TrialEndsAt        *time.Time `json:"trial_ends_at,omitempty"`
	CurrentPeriodEnd   *time.Time `json:"current_period_end,omitempty"`
	CurrentClientCount int        `json:"current_client_count"`
	MaxAllowedClients  int        `json:"max_allowed_clients"`
	RequiresUpgrade    bool       `json:"requires_upgrade"`
}

func ToPlanDTO(model gateway.PlanModel) PlanDTO {
	return PlanDTO{
		Name:        model.Name,
		Amount:      model.Amount,
		Currency:    model.Currency,
		Interval:    model.Interval,
		ClientLimit: model.ClientLimit,
	}
}

func ToPlanDTOs(models []gateway.PlanModel) []PlanDTO {
	dtos := make([]PlanDTO, len(models))
	for i, m := range models {
		dtos[i] = ToPlanDTO(m)
	}
	return dtos
}
