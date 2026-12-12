package services

import (
	"context"
	cryptorand "crypto/rand"
	"math"
	"math/big"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

var _ interfaces.AffiliateService = (*AffiliateService)(nil)

type AffiliateService struct {
	currentUserService interfaces.CurrentUserService
	affiliateRepo      repositories.AffiliateRepository
	referralRepo       repositories.ReferralRepository
	trainerRepo        repositories.TrainerRepository
	notificationSvc    interfaces.NotificationService
	logger             logging.UnifiedLogger
}

func NewAffiliateService(
	currentUserService interfaces.CurrentUserService,
	affiliateRepo repositories.AffiliateRepository,
	referralRepo repositories.ReferralRepository,
	trainerRepo repositories.TrainerRepository,
	notificationSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) *AffiliateService {
	return &AffiliateService{
		currentUserService: currentUserService,
		affiliateRepo:      affiliateRepo,
		referralRepo:       referralRepo,
		trainerRepo:        trainerRepo,
		notificationSvc:    notificationSvc,
		logger:             logger,
	}
}

func (s *AffiliateService) Enroll(ctx context.Context) (*dtos.AffiliateSummaryDto, error) {
	currentTrainer, err := s.currentUserService.GetCurrentTrainer(ctx)
	if err != nil {
		return nil, err
	}

	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	existing, err := s.affiliateRepo.GetByTrainerID(ctx, currentTrainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch affiliate enrollment", zap.String("trainer_id", currentTrainer.Id.String()), zap.Error(err))
		return nil, err
	}

	if existing != nil {
		if existing.Status == entities.TrainerAffiliateStatusPending && existing.ContractTerms != "" {
			summary, err := s.referralRepo.GetSummaryByAffiliateTrainerID(ctx, currentTrainer.Id)
			if err != nil {
				return nil, err
			}
			dto := dtos.ToAffiliateSummaryDto(existing, summary)
			return &dto, nil
		}
		if !existing.IsActive && existing.Status == entities.TrainerAffiliateStatusRejected {
			summary, err := s.referralRepo.GetSummaryByAffiliateTrainerID(ctx, currentTrainer.Id)
			if err != nil {
				return nil, err
			}
			dto := dtos.ToAffiliateSummaryDto(existing, summary)
			return &dto, nil
		}
		if !existing.IsActive {
			now := time.Now().UTC()
			existing.IsActive = true
			existing.Status = entities.TrainerAffiliateStatusActive
			if existing.ContractAcceptedAt == nil {
				existing.ContractAcceptedAt = &now
			}
			existing.UpdatedAt = now
			if err := s.affiliateRepo.Update(ctx, existing); err != nil {
				return nil, err
			}
			_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{currentUser.Id}, SyncTrainers)
		}
		summary, err := s.referralRepo.GetSummaryByAffiliateTrainerID(ctx, currentTrainer.Id)
		if err != nil {
			return nil, err
		}
		dto := dtos.ToAffiliateSummaryDto(existing, summary)
		return &dto, nil
	}

	referralCode, err := s.generateUniqueReferralCode(ctx)
	if err != nil {
		return nil, err
	}

	affiliate := entities.NewTrainerAffiliate(currentTrainer.Id, currentUser.Id, referralCode)
	if err := s.affiliateRepo.Create(ctx, affiliate); err != nil {
		s.logger.ErrorContext(ctx, "Failed to enroll affiliate", zap.String("trainer_id", currentTrainer.Id.String()), zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{currentUser.Id}, SyncTrainers)

	dto := dtos.ToAffiliateSummaryDto(affiliate, repositories.ReferralSummary{})
	return &dto, nil
}

func (s *AffiliateService) AcceptInvitation(ctx context.Context) (*dtos.AffiliateSummaryDto, error) {
	currentTrainer, err := s.currentUserService.GetCurrentTrainer(ctx)
	if err != nil {
		return nil, err
	}

	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	affiliate, err := s.affiliateRepo.GetByTrainerID(ctx, currentTrainer.Id)
	if err != nil {
		return nil, err
	}
	if affiliate == nil || affiliate.ContractTerms == "" {
		return nil, errors.NewNotFoundError(errors.ErrTrainerNotFound, "affiliate_invitation_not_found")
	}

	if affiliate.Status == entities.TrainerAffiliateStatusRejected {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "affiliate_invitation_already_rejected", map[string]interface{}{"field": "status"})
	}

	if affiliate.Status == entities.TrainerAffiliateStatusPending {
		affiliate.AcceptContract(time.Now().UTC())
		if err := s.affiliateRepo.Update(ctx, affiliate); err != nil {
			return nil, err
		}
		_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{currentUser.Id}, SyncTrainers)
	}

	summary, err := s.referralRepo.GetSummaryByAffiliateTrainerID(ctx, currentTrainer.Id)
	if err != nil {
		return nil, err
	}

	dto := dtos.ToAffiliateSummaryDto(affiliate, summary)
	return &dto, nil
}

func (s *AffiliateService) RejectInvitation(ctx context.Context) (*dtos.AffiliateSummaryDto, error) {
	currentTrainer, err := s.currentUserService.GetCurrentTrainer(ctx)
	if err != nil {
		return nil, err
	}

	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	affiliate, err := s.affiliateRepo.GetByTrainerID(ctx, currentTrainer.Id)
	if err != nil {
		return nil, err
	}
	if affiliate == nil || affiliate.ContractTerms == "" {
		return nil, errors.NewNotFoundError(errors.ErrTrainerNotFound, "affiliate_invitation_not_found")
	}

	if affiliate.Status == entities.TrainerAffiliateStatusPending {
		affiliate.RejectContract(time.Now().UTC())
		if err := s.affiliateRepo.Update(ctx, affiliate); err != nil {
			return nil, err
		}
		_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{currentUser.Id}, SyncTrainers)
	}

	summary, err := s.referralRepo.GetSummaryByAffiliateTrainerID(ctx, currentTrainer.Id)
	if err != nil {
		return nil, err
	}

	dto := dtos.ToAffiliateSummaryDto(affiliate, summary)
	return &dto, nil
}

func (s *AffiliateService) GetMe(ctx context.Context) (*dtos.AffiliateSummaryDto, error) {
	currentTrainer, err := s.currentUserService.GetCurrentTrainer(ctx)
	if err != nil {
		return nil, err
	}

	if _, err := s.referralRepo.ExpireOverdueByAffiliateTrainerID(ctx, currentTrainer.Id, time.Now().UTC()); err != nil {
		s.logger.ErrorContext(ctx, "Failed to expire overdue affiliate referrals", zap.String("trainer_id", currentTrainer.Id.String()), zap.Error(err))
		return nil, err
	}

	affiliate, err := s.affiliateRepo.GetByTrainerID(ctx, currentTrainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch affiliate summary", zap.String("trainer_id", currentTrainer.Id.String()), zap.Error(err))
		return nil, err
	}

	if affiliate == nil {
		dto := dtos.AffiliateSummaryDto{}
		return &dto, nil
	}

	summary, err := s.referralRepo.GetSummaryByAffiliateTrainerID(ctx, currentTrainer.Id)
	if err != nil {
		return nil, err
	}

	dto := dtos.ToAffiliateSummaryDto(affiliate, summary)
	return &dto, nil
}

func (s *AffiliateService) GetReferrals(ctx context.Context, page, pageSize int) (dtos.PaginatedResponse[dtos.ReferralHistoryItemDto], error) {
	currentTrainer, err := s.currentUserService.GetCurrentTrainer(ctx)
	if err != nil {
		return dtos.PaginatedResponse[dtos.ReferralHistoryItemDto]{}, err
	}

	if _, err := s.referralRepo.ExpireOverdueByAffiliateTrainerID(ctx, currentTrainer.Id, time.Now().UTC()); err != nil {
		return dtos.PaginatedResponse[dtos.ReferralHistoryItemDto]{}, err
	}

	items, total, err := s.referralRepo.GetByAffiliateTrainerIDPaginated(ctx, currentTrainer.Id, page, pageSize)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch affiliate referrals", zap.String("trainer_id", currentTrainer.Id.String()), zap.Error(err))
		return dtos.PaginatedResponse[dtos.ReferralHistoryItemDto]{}, err
	}

	return dtos.NewPaginatedResponse(dtos.ToReferralHistoryItemDtos(items), page, pageSize, total), nil
}

func (s *AffiliateService) InviteTrainer(ctx context.Context, trainerID uuid.UUID, contractTerms string, commissionPercentage float64) (*dtos.AdminAffiliateInviteDto, error) {
	currentUser, err := s.currentUserService.Get(ctx)
	if err != nil {
		return nil, err
	}

	contractTerms = strings.TrimSpace(contractTerms)
	if contractTerms == "" {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "affiliate_contract_terms_required", map[string]interface{}{"field": "contract_terms"})
	}
	if err := validateCommissionPercentage(commissionPercentage); err != nil {
		return nil, err
	}

	trainer, err := s.trainerRepo.GetByTrainerId(ctx, trainerID)
	if err != nil || trainer == nil {
		return nil, errors.NewNotFoundError(errors.ErrTrainerNotFound, "trainer_not_found")
	}
	if trainer.Account == nil {
		return nil, errors.NewNotFoundError(errors.ErrAccountNotFound, "account_not_found")
	}

	affiliate, err := s.affiliateRepo.GetByTrainerID(ctx, trainerID)
	if err != nil {
		return nil, err
	}

	if affiliate == nil {
		referralCode, err := s.generateUniqueReferralCode(ctx)
		if err != nil {
			return nil, err
		}
		affiliate = entities.NewPendingTrainerAffiliate(trainerID, trainer.Account.Id, referralCode, commissionPercentage, contractTerms, currentUser.Email)
		if err := s.affiliateRepo.Create(ctx, affiliate); err != nil {
			return nil, err
		}
	} else {
		if affiliate.Status == entities.TrainerAffiliateStatusActive {
			return nil, errors.NewConflictError(errors.ErrInvalidContractState, "affiliate_already_active")
		}
		affiliate.UpdateInvitation(commissionPercentage, contractTerms, currentUser.Email)
		if err := s.affiliateRepo.Update(ctx, affiliate); err != nil {
			return nil, err
		}
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{trainer.Account.Id}, SyncTrainers)

	dto := dtos.ToAdminAffiliateInviteDto(&repositories.AdminAffiliateInviteItem{
		Affiliate:    *affiliate,
		TrainerName:  strings.TrimSpace(trainer.FirstName + " " + trainer.LastName),
		TrainerEmail: string(trainer.Account.Email),
	})
	return &dto, nil
}

func validateCommissionPercentage(commissionPercentage float64) error {
	if math.IsNaN(commissionPercentage) || math.IsInf(commissionPercentage, 0) {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "affiliate_commission_percentage_invalid", map[string]interface{}{"field": "commission_percentage"})
	}

	if commissionPercentage < 0 || commissionPercentage > 20 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "affiliate_commission_percentage_invalid", map[string]interface{}{"field": "commission_percentage"})
	}

	scaled := math.Round(commissionPercentage * 100)
	if math.Abs(commissionPercentage*100-scaled) > 1e-9 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "affiliate_commission_percentage_invalid", map[string]interface{}{"field": "commission_percentage"})
	}

	return nil
}

func (s *AffiliateService) CancelInvitation(ctx context.Context, affiliateID uuid.UUID) error {
	affiliate, err := s.affiliateRepo.GetByID(ctx, affiliateID)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch affiliate for cancellation", zap.String("affiliate_id", affiliateID.String()), zap.Error(err))
		return err
	}
	if affiliate == nil {
		return errors.NewNotFoundError(errors.ErrTrainerNotFound, "affiliate_invitation_not_found")
	}

	if affiliate.Status != entities.TrainerAffiliateStatusPending {
		return errors.NewConflictError(errors.ErrInvalidContractState, "affiliate_invitation_not_pending")
	}

	if err := s.affiliateRepo.Delete(ctx, affiliate.ID); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete affiliate invitation", zap.String("affiliate_id", affiliate.ID.String()), zap.Error(err))
		return err
	}

	_ = s.notificationSvc.SilentSync(ctx, uuid.UUIDs{affiliate.AccountID}, SyncTrainers)
	return nil
}

func (s *AffiliateService) GetAdminInvites(ctx context.Context, page, pageSize int, search, status string) (dtos.PaginatedResponse[dtos.AdminAffiliateInviteDto], error) {
	items, total, err := s.affiliateRepo.GetAdminPaginated(ctx, page, pageSize, search, status)
	if err != nil {
		return dtos.PaginatedResponse[dtos.AdminAffiliateInviteDto]{}, err
	}

	return dtos.NewPaginatedResponse(dtos.ToAdminAffiliateInviteDtos(items), page, pageSize, total), nil
}

func (s *AffiliateService) generateUniqueReferralCode(ctx context.Context) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	maxIndex := big.NewInt(int64(len(alphabet)))

	for range 10 {
		code := make([]byte, 8)
		for i := range code {
			idx, err := cryptorand.Int(cryptorand.Reader, maxIndex)
			if err != nil {
				return "", errors.NewInternalError(errors.ErrDatabaseError, "affiliate_code_generation_failed", err)
			}
			code[i] = alphabet[idx.Int64()]
		}

		referralCode := string(code)
		exists, err := s.affiliateRepo.ExistsByReferralCode(ctx, referralCode)
		if err != nil {
			return "", err
		}
		if !exists {
			return referralCode, nil
		}
	}

	return "", errors.NewInternalError(errors.ErrDatabaseError, "affiliate_code_generation_failed", nil)
}
