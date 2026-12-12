package entities

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type TrainerAffiliate struct {
	ID                   uuid.UUID
	TrainerID            uuid.UUID
	AccountID            uuid.UUID
	ReferralCode         string
	IsActive             bool
	Status               TrainerAffiliateStatus
	CommissionPercentage float64
	ContractTerms        string
	InvitedByAdminEmail  string
	InvitedAt            *time.Time
	ContractAcceptedAt   *time.Time
	RejectedAt           *time.Time
	EnrolledAt           time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type TrainerAffiliateStatus string

const (
	TrainerAffiliateStatusPending  TrainerAffiliateStatus = "pending"
	TrainerAffiliateStatusActive   TrainerAffiliateStatus = "active"
	TrainerAffiliateStatusRejected TrainerAffiliateStatus = "rejected"
)

func NewTrainerAffiliate(trainerID, accountID uuid.UUID, referralCode string) *TrainerAffiliate {
	now := time.Now().UTC()

	return &TrainerAffiliate{
		ID:                   uuid.New(),
		TrainerID:            trainerID,
		AccountID:            accountID,
		ReferralCode:         strings.ToUpper(strings.TrimSpace(referralCode)),
		IsActive:             true,
		Status:               TrainerAffiliateStatusActive,
		CommissionPercentage: 0,
		ContractAcceptedAt:   &now,
		EnrolledAt:           now,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}

func NewPendingTrainerAffiliate(trainerID, accountID uuid.UUID, referralCode string, commissionPercentage float64, contractTerms, invitedByAdminEmail string) *TrainerAffiliate {
	now := time.Now().UTC()

	return &TrainerAffiliate{
		ID:                   uuid.New(),
		TrainerID:            trainerID,
		AccountID:            accountID,
		ReferralCode:         strings.ToUpper(strings.TrimSpace(referralCode)),
		IsActive:             false,
		Status:               TrainerAffiliateStatusPending,
		CommissionPercentage: commissionPercentage,
		ContractTerms:        strings.TrimSpace(contractTerms),
		InvitedByAdminEmail:  strings.TrimSpace(invitedByAdminEmail),
		InvitedAt:            &now,
		EnrolledAt:           now,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}

func (a *TrainerAffiliate) UpdateInvitation(commissionPercentage float64, contractTerms, invitedByAdminEmail string) {
	now := time.Now().UTC()
	a.IsActive = false
	a.Status = TrainerAffiliateStatusPending
	a.CommissionPercentage = commissionPercentage
	a.ContractTerms = strings.TrimSpace(contractTerms)
	a.InvitedByAdminEmail = strings.TrimSpace(invitedByAdminEmail)
	a.InvitedAt = &now
	a.ContractAcceptedAt = nil
	a.RejectedAt = nil
	a.UpdatedAt = now
}

func (a *TrainerAffiliate) AcceptContract(now time.Time) {
	a.IsActive = true
	a.Status = TrainerAffiliateStatusActive
	a.ContractAcceptedAt = &now
	a.RejectedAt = nil
	a.UpdatedAt = now
}

func (a *TrainerAffiliate) RejectContract(now time.Time) {
	a.IsActive = false
	a.Status = TrainerAffiliateStatusRejected
	a.RejectedAt = &now
	a.ContractAcceptedAt = nil
	a.UpdatedAt = now
}
