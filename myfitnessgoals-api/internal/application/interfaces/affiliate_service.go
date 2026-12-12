package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type AffiliateService interface {
	Enroll(ctx context.Context) (*dtos.AffiliateSummaryDto, error)
	AcceptInvitation(ctx context.Context) (*dtos.AffiliateSummaryDto, error)
	RejectInvitation(ctx context.Context) (*dtos.AffiliateSummaryDto, error)
	GetMe(ctx context.Context) (*dtos.AffiliateSummaryDto, error)
	GetReferrals(ctx context.Context, page, pageSize int) (dtos.PaginatedResponse[dtos.ReferralHistoryItemDto], error)
	InviteTrainer(ctx context.Context, trainerID uuid.UUID, contractTerms string, commissionPercentage float64) (*dtos.AdminAffiliateInviteDto, error)
	CancelInvitation(ctx context.Context, affiliateID uuid.UUID) error
	GetAdminInvites(ctx context.Context, page, pageSize int, search, status string) (dtos.PaginatedResponse[dtos.AdminAffiliateInviteDto], error)
}
