package entities

import (
	"time"

	"github.com/google/uuid"
)

type TrainerReferralStatus string

const (
	TrainerReferralStatusTrial     TrainerReferralStatus = "trial"
	TrainerReferralStatusConverted TrainerReferralStatus = "converted"
	TrainerReferralStatusExpired   TrainerReferralStatus = "expired"
)

type TrainerReferral struct {
	ID                   uuid.UUID
	AffiliateTrainerID   uuid.UUID
	ReferredTrainerID    uuid.UUID
	CodeSnapshot         string
	Status               TrainerReferralStatus
	TrialStartedAt       time.Time
	TrialEndsAt          time.Time
	ConvertedAt          *time.Time
	ExpiredAt            *time.Time
	StripeSubscriptionID *string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func NewTrainerReferral(affiliateTrainerID, referredTrainerID uuid.UUID, codeSnapshot string, now time.Time) *TrainerReferral {
	trialEndsAt := now.Add(30 * 24 * time.Hour)

	return &TrainerReferral{
		ID:                 uuid.New(),
		AffiliateTrainerID: affiliateTrainerID,
		ReferredTrainerID:  referredTrainerID,
		CodeSnapshot:       codeSnapshot,
		Status:             TrainerReferralStatusTrial,
		TrialStartedAt:     now,
		TrialEndsAt:        trialEndsAt,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
}

func (r *TrainerReferral) IsTrialActive(now time.Time) bool {
	return r.Status == TrainerReferralStatusTrial && r.TrialEndsAt.After(now)
}

func (r *TrainerReferral) MarkExpired(now time.Time) {
	r.Status = TrainerReferralStatusExpired
	r.ExpiredAt = &now
	r.UpdatedAt = now
}

func (r *TrainerReferral) MarkConverted(now time.Time, stripeSubscriptionID string) {
	r.Status = TrainerReferralStatusConverted
	r.ConvertedAt = &now
	r.ExpiredAt = nil
	r.StripeSubscriptionID = &stripeSubscriptionID
	r.UpdatedAt = now
}
