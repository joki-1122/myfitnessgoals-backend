package dtos

import (
	"time"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"

	"github.com/google/uuid"
)

type AffiliateSummaryDto struct {
	IsEnrolled           bool       `json:"is_enrolled"`
	ReferralCode         string     `json:"referral_code,omitempty"`
	IsActive             bool       `json:"is_active"`
	Status               string     `json:"status"`
	CommissionPercentage float64    `json:"commission_percentage"`
	ContractTerms        string     `json:"contract_terms,omitempty"`
	InvitedAt            *time.Time `json:"invited_at,omitempty"`
	ContractAcceptedAt   *time.Time `json:"contract_accepted_at,omitempty"`
	RejectedAt           *time.Time `json:"rejected_at,omitempty"`
	TrialCount           int64      `json:"trial_count"`
	ConvertedCount       int64      `json:"converted_count"`
	ExpiredCount         int64      `json:"expired_count"`
}

type AdminAffiliateInviteDto struct {
	ID                   uuid.UUID  `json:"id"`
	TrainerID            uuid.UUID  `json:"trainer_id"`
	TrainerName          string     `json:"trainer_name"`
	TrainerEmail         string     `json:"trainer_email"`
	ReferralCode         string     `json:"referral_code,omitempty"`
	IsActive             bool       `json:"is_active"`
	Status               string     `json:"status"`
	CommissionPercentage float64    `json:"commission_percentage"`
	ContractTerms        string     `json:"contract_terms"`
	InvitedByAdminEmail  string     `json:"invited_by_admin_email"`
	InvitedAt            *time.Time `json:"invited_at,omitempty"`
	ContractAcceptedAt   *time.Time `json:"contract_accepted_at,omitempty"`
	RejectedAt           *time.Time `json:"rejected_at,omitempty"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type ReferralHistoryItemDto struct {
	ID                uuid.UUID  `json:"id"`
	ReferredTrainerID uuid.UUID  `json:"referred_trainer_id"`
	ReferredName      string     `json:"referred_name"`
	Status            string     `json:"status"`
	RegisteredAt      time.Time  `json:"registered_at"`
	TrialEndsAt       time.Time  `json:"trial_ends_at"`
	ConvertedAt       *time.Time `json:"converted_at"`
	ExpiredAt         *time.Time `json:"expired_at"`
}

func ToAffiliateSummaryDto(affiliate *entities.TrainerAffiliate, summary repositories.ReferralSummary) AffiliateSummaryDto {
	if affiliate == nil {
		return AffiliateSummaryDto{}
	}

	return AffiliateSummaryDto{
		IsEnrolled:           true,
		ReferralCode:         affiliate.ReferralCode,
		IsActive:             affiliate.IsActive,
		Status:               string(affiliate.Status),
		CommissionPercentage: affiliate.CommissionPercentage,
		ContractTerms:        affiliate.ContractTerms,
		InvitedAt:            affiliate.InvitedAt,
		ContractAcceptedAt:   affiliate.ContractAcceptedAt,
		RejectedAt:           affiliate.RejectedAt,
		TrialCount:           summary.TrialCount,
		ConvertedCount:       summary.ConvertedCount,
		ExpiredCount:         summary.ExpiredCount,
	}
}

func ToAdminAffiliateInviteDto(item *repositories.AdminAffiliateInviteItem) AdminAffiliateInviteDto {
	referralCode := ""
	if item.Affiliate.Status == entities.TrainerAffiliateStatusActive {
		referralCode = item.Affiliate.ReferralCode
	}

	return AdminAffiliateInviteDto{
		ID:                   item.Affiliate.ID,
		TrainerID:            item.Affiliate.TrainerID,
		TrainerName:          item.TrainerName,
		TrainerEmail:         item.TrainerEmail,
		ReferralCode:         referralCode,
		IsActive:             item.Affiliate.IsActive,
		Status:               string(item.Affiliate.Status),
		CommissionPercentage: item.Affiliate.CommissionPercentage,
		ContractTerms:        item.Affiliate.ContractTerms,
		InvitedByAdminEmail:  item.Affiliate.InvitedByAdminEmail,
		InvitedAt:            item.Affiliate.InvitedAt,
		ContractAcceptedAt:   item.Affiliate.ContractAcceptedAt,
		RejectedAt:           item.Affiliate.RejectedAt,
		UpdatedAt:            item.Affiliate.UpdatedAt,
	}
}

func ToAdminAffiliateInviteDtos(items []repositories.AdminAffiliateInviteItem) []AdminAffiliateInviteDto {
	result := make([]AdminAffiliateInviteDto, 0, len(items))
	for i := range items {
		result = append(result, ToAdminAffiliateInviteDto(&items[i]))
	}
	return result
}

func ToReferralHistoryItemDtos(items []repositories.ReferralHistoryItem) []ReferralHistoryItemDto {
	result := make([]ReferralHistoryItemDto, 0, len(items))
	for i := range items {
		item := items[i]
		result = append(result, ReferralHistoryItemDto{
			ID:                item.Referral.ID,
			ReferredTrainerID: item.Referral.ReferredTrainerID,
			ReferredName:      item.ReferredTrainerName,
			Status:            string(item.Referral.Status),
			RegisteredAt:      item.Referral.TrialStartedAt,
			TrialEndsAt:       item.Referral.TrialEndsAt,
			ConvertedAt:       item.Referral.ConvertedAt,
			ExpiredAt:         item.Referral.ExpiredAt,
		})
	}
	return result
}
