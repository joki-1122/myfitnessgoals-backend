package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/utils"
	"time"

	"github.com/google/uuid"
)

type TrainerDto struct {
	Id          uuid.UUID `json:"id"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	Sex         string    `json:"sex"`
	DateOfBirth string    `json:"date_of_birth"`
	IsInternal  bool      `json:"is_internal"`
	UpdatedAt   time.Time `json:"updated_at"`
	CreatedAt   time.Time `json:"created_at"`
	IsDeleted   bool      `json:"is_deleted"`
	UnitSystem  string    `json:"unit_system"`

	// IsVerified and IsFeatured mirror the trainer's portfolio credential badge and
	// curated/featured state. They are populated on the sync and browse-list paths
	// (default false when the trainer has no portfolio) so clients — notably mobile,
	// which hydrates trainers via sync — can render the badges without a second call.
	// Not set on the masked internal-trainer sync placeholder.
	IsVerified bool `json:"is_verified"`
	IsFeatured bool `json:"is_featured"`

	Assets []AccountAssetDto `json:"assets"`

	// PortfolioPreview is a compact teaser of the trainer's published portfolio,
	// populated only on the browse list for trainers that have published one.
	// Omitted (null) otherwise, and never set on sync/admin/current-trainer responses.
	PortfolioPreview *PortfolioPreviewDto `json:"portfolio_preview,omitempty"`
}

// AdminTrainerDto extends TrainerDto with admin-only fields.
type AdminTrainerDto struct {
	TrainerDto
	CanViewInternalTrainers bool       `json:"can_view_internal_trainers"`
	Email                   string     `json:"email"`
	HasFreeAccess           bool       `json:"has_free_access"`
	Plan                    *string    `json:"plan"`
	SubscriptionStatus      *string    `json:"subscription_status"`
	CurrentPeriodEnd        *time.Time `json:"current_period_end"`
	LastPaymentAt           *time.Time `json:"last_payment_at"`
	EmailVerified           bool       `json:"email_verified"`
	VerificationStatus      string     `json:"verification_status"`
	LastActiveAt            time.Time  `json:"last_active_at"`
	// IsVerified / IsFeatured (the portfolio credential badge and curated state,
	// distinct from VerificationStatus which tracks email confirmation) are promoted
	// from the embedded TrainerDto. GetTrainersPaginated writes them through the
	// inherited field. They default to false for trainers without a portfolio.
}

func ToTrainerDTOs(items []entities.Trainer) []TrainerDto {
	dTOs := make([]TrainerDto, 0, len(items))

	for i := range items {
		dTOs = append(dTOs, *ToTrainerDto(&items[i]))
	}

	return dTOs
}

func ToTrainerDto(entity *entities.Trainer) *TrainerDto {
	unitSystem := entities.UnitSystemMetric
	if entity.Account != nil && entity.Account.UnitSystem != "" {
		unitSystem = entity.Account.UnitSystem
	}
	dto := &TrainerDto{
		Id:          entity.Id,
		FirstName:   entity.FirstName,
		LastName:    entity.LastName,
		Sex:         string(entity.Sex),
		DateOfBirth: time.Time(entity.DateOfBirth).Format(utils.DateOnlyLayout),
		IsInternal:  entity.IsInternal,
		UpdatedAt:   entity.UpdatedAt,
		CreatedAt:   entity.CreatedAt,
		IsDeleted:   entity.IsDeleted(),
		UnitSystem:  unitSystem,
		Assets: func() []AccountAssetDto {
			if entity.Account != nil {
				return ToAccountAssetDTOs(entity.Account.Assets)
			}
			return []AccountAssetDto{}
		}(),
	}
	return dto
}

func ToAdminTrainerDto(entity *entities.Trainer, sub *entities.Subscription, lastPaymentAt *time.Time) AdminTrainerDto {
	dto := AdminTrainerDto{TrainerDto: *ToTrainerDto(entity)}
	if entity.Account != nil {
		dto.Email = string(entity.Account.Email)
		dto.CanViewInternalTrainers = entity.Account.CanViewInternalTrainers
		dto.HasFreeAccess = entity.Account.HasFreeAccess
		dto.LastActiveAt = entity.Account.LastActiveAt
		dto.EmailVerified = entity.Account.IsEmailConfirmed
		if entity.Account.IsEmailConfirmed {
			dto.VerificationStatus = "verified"
		} else {
			dto.VerificationStatus = "pending"
		}
	}
	if sub != nil {
		plan := sub.Plan
		status := string(sub.Status)
		dto.Plan = &plan
		dto.SubscriptionStatus = &status
		dto.CurrentPeriodEnd = sub.CurrentPeriodEnd
	}
	dto.LastPaymentAt = lastPaymentAt
	return dto
}
