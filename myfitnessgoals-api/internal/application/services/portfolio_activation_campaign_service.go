package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	PortfolioActivationAccountAgeDays = 7
	PortfolioActivationCooldownDays   = 30
)

type PortfolioActivationCampaignResult struct {
	ScannedTrainers  int
	EligibleTrainers int
	NotifiedTrainers int
}

type PortfolioActivationCampaignService struct {
	trainerRepo repositories.TrainerRepository
	notifSvc    interfaces.NotificationService
	logger      logging.UnifiedLogger
}

func NewPortfolioActivationCampaignService(
	trainerRepo repositories.TrainerRepository,
	notifSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) *PortfolioActivationCampaignService {
	return &PortfolioActivationCampaignService{
		trainerRepo: trainerRepo,
		notifSvc:    notifSvc,
		logger:      logger,
	}
}

func (s *PortfolioActivationCampaignService) Run(ctx context.Context) (*PortfolioActivationCampaignResult, error) {
	now := time.Now().UTC()
	accountAgeCutoff := now.AddDate(0, 0, -PortfolioActivationAccountAgeDays)
	lastNotifiedCutoff := now.AddDate(0, 0, -PortfolioActivationCooldownDays)

	trainerIDs, err := s.trainerRepo.ListEligibleForActivationCampaign(ctx, accountAgeCutoff, lastNotifiedCutoff)
	if err != nil {
		s.logger.ErrorContext(ctx, "Portfolio activation campaign: failed to fetch eligible trainers",
			zap.Time("account_age_cutoff", accountAgeCutoff),
			zap.Time("last_notified_cutoff", lastNotifiedCutoff),
			zap.Error(err))
		return nil, err
	}

	result := &PortfolioActivationCampaignResult{
		ScannedTrainers:  len(trainerIDs),
		EligibleTrainers: len(trainerIDs),
	}

	if len(trainerIDs) == 0 {
		s.logger.InfoContext(ctx, "Portfolio activation campaign: no eligible trainers",
			zap.Time("account_age_cutoff", accountAgeCutoff),
			zap.Time("last_notified_cutoff", lastNotifiedCutoff))
		return result, nil
	}

	if err := s.notifSvc.PushAction(
		ctx,
		uuid.UUIDs(trainerIDs),
		localization.KeyPortfolioActivationTitle,
		localization.KeyPortfolioActivationBody,
		ActionPortfolioActivation,
		SyncTrainers,
	); err != nil {
		s.logger.WarnContext(ctx, "Portfolio activation campaign: failed to send push notifications",
			zap.Int("eligible_trainers", result.EligibleTrainers),
			zap.Error(err))
		return result, nil
	}

	notifiedAt := time.Now().UTC()
	if err := s.trainerRepo.MarkActivationCampaignNotified(ctx, trainerIDs, notifiedAt); err != nil {
		s.logger.WarnContext(ctx, "Portfolio activation campaign: push sent but failed to record notification timestamp; trainers may be re-pinged next run",
			zap.Int("eligible_trainers", result.EligibleTrainers),
			zap.Error(err))
	}

	result.NotifiedTrainers = len(trainerIDs)

	s.logger.InfoContext(ctx, "Portfolio activation campaign: notifications sent",
		zap.Int("scanned_trainers", result.ScannedTrainers),
		zap.Int("eligible_trainers", result.EligibleTrainers),
		zap.Int("notified_trainers", result.NotifiedTrainers),
		zap.Time("account_age_cutoff", accountAgeCutoff),
		zap.Time("last_notified_cutoff", lastNotifiedCutoff))

	return result, nil
}
