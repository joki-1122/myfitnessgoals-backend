package repositories

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

type ReferralSummary struct {
	TrialCount     int64
	ConvertedCount int64
	ExpiredCount   int64
}

type ReferralHistoryItem struct {
	Referral             entities.TrainerReferral
	ReferredTrainerName  string
	ReferredTrainerEmail string
}

type AdminAffiliateInviteItem struct {
	Affiliate    entities.TrainerAffiliate
	TrainerName  string
	TrainerEmail string
}

type AffiliateRepository interface {
	Create(ctx context.Context, affiliate *entities.TrainerAffiliate) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.TrainerAffiliate, error)
	GetByTrainerID(ctx context.Context, trainerID uuid.UUID) (*entities.TrainerAffiliate, error)
	GetByReferralCode(ctx context.Context, referralCode string) (*entities.TrainerAffiliate, error)
	ExistsByReferralCode(ctx context.Context, referralCode string) (bool, error)
	Update(ctx context.Context, affiliate *entities.TrainerAffiliate) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetAdminPaginated(ctx context.Context, page, pageSize int, search, status string) ([]AdminAffiliateInviteItem, int64, error)
}

type ReferralRepository interface {
	Create(ctx context.Context, referral *entities.TrainerReferral) error
	GetActiveTrialByTrainerID(ctx context.Context, trainerID uuid.UUID, now time.Time) (*entities.TrainerReferral, error)
	GetActiveTrialsByReferredTrainerIDs(ctx context.Context, trainerIDs []uuid.UUID, now time.Time) (map[uuid.UUID]*entities.TrainerReferral, error)
	GetLatestUnconvertedByReferredTrainerID(ctx context.Context, trainerID uuid.UUID) (*entities.TrainerReferral, error)
	MarkConverted(ctx context.Context, referralID uuid.UUID, stripeSubscriptionID string, convertedAt time.Time) error
	MarkExpired(ctx context.Context, referralID uuid.UUID, expiredAt time.Time) error
	ExpireOverdueByAffiliateTrainerID(ctx context.Context, affiliateTrainerID uuid.UUID, now time.Time) (int64, error)
	GetByAffiliateTrainerIDPaginated(ctx context.Context, affiliateTrainerID uuid.UUID, page, pageSize int) ([]ReferralHistoryItem, int64, error)
	GetSummaryByAffiliateTrainerID(ctx context.Context, affiliateTrainerID uuid.UUID) (ReferralSummary, error)
}
