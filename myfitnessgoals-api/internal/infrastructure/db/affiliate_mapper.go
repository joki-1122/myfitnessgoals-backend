package db

import "myfitnessgoals-api/internal/domain/entities"

func toDBTrainerAffiliate(affiliate *entities.TrainerAffiliate) *TrainerAffiliateDBModel {
	return &TrainerAffiliateDBModel{
		ID:                   affiliate.ID,
		TrainerID:            affiliate.TrainerID,
		AccountID:            affiliate.AccountID,
		ReferralCode:         affiliate.ReferralCode,
		IsActive:             affiliate.IsActive,
		Status:               string(affiliate.Status),
		CommissionPercentage: affiliate.CommissionPercentage,
		ContractTerms:        affiliate.ContractTerms,
		InvitedByAdminEmail:  affiliate.InvitedByAdminEmail,
		InvitedAt:            affiliate.InvitedAt,
		ContractAcceptedAt:   affiliate.ContractAcceptedAt,
		RejectedAt:           affiliate.RejectedAt,
		EnrolledAt:           affiliate.EnrolledAt,
		CreatedAt:            affiliate.CreatedAt,
		UpdatedAt:            affiliate.UpdatedAt,
	}
}

func toTrainerAffiliate(model *TrainerAffiliateDBModel) *entities.TrainerAffiliate {
	if model == nil {
		return nil
	}

	return &entities.TrainerAffiliate{
		ID:                   model.ID,
		TrainerID:            model.TrainerID,
		AccountID:            model.AccountID,
		ReferralCode:         model.ReferralCode,
		IsActive:             model.IsActive,
		Status:               entities.TrainerAffiliateStatus(model.Status),
		CommissionPercentage: model.CommissionPercentage,
		ContractTerms:        model.ContractTerms,
		InvitedByAdminEmail:  model.InvitedByAdminEmail,
		InvitedAt:            model.InvitedAt,
		ContractAcceptedAt:   model.ContractAcceptedAt,
		RejectedAt:           model.RejectedAt,
		EnrolledAt:           model.EnrolledAt,
		CreatedAt:            model.CreatedAt,
		UpdatedAt:            model.UpdatedAt,
	}
}

func toDBTrainerReferral(referral *entities.TrainerReferral) *TrainerReferralDBModel {
	return &TrainerReferralDBModel{
		ID:                   referral.ID,
		AffiliateTrainerID:   referral.AffiliateTrainerID,
		ReferredTrainerID:    referral.ReferredTrainerID,
		CodeSnapshot:         referral.CodeSnapshot,
		Status:               string(referral.Status),
		TrialStartedAt:       referral.TrialStartedAt,
		TrialEndsAt:          referral.TrialEndsAt,
		ConvertedAt:          referral.ConvertedAt,
		ExpiredAt:            referral.ExpiredAt,
		StripeSubscriptionID: referral.StripeSubscriptionID,
		CreatedAt:            referral.CreatedAt,
		UpdatedAt:            referral.UpdatedAt,
	}
}

func toTrainerReferral(model *TrainerReferralDBModel) *entities.TrainerReferral {
	if model == nil {
		return nil
	}

	return &entities.TrainerReferral{
		ID:                   model.ID,
		AffiliateTrainerID:   model.AffiliateTrainerID,
		ReferredTrainerID:    model.ReferredTrainerID,
		CodeSnapshot:         model.CodeSnapshot,
		Status:               entities.TrainerReferralStatus(model.Status),
		TrialStartedAt:       model.TrialStartedAt,
		TrialEndsAt:          model.TrialEndsAt,
		ConvertedAt:          model.ConvertedAt,
		ExpiredAt:            model.ExpiredAt,
		StripeSubscriptionID: model.StripeSubscriptionID,
		CreatedAt:            model.CreatedAt,
		UpdatedAt:            model.UpdatedAt,
	}
}
