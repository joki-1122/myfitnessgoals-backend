package services

import (
	"context"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ContractExpirationService struct {
	contractRepo   repositories.TrainingContractRepository
	notifSvc       interfaces.NotificationService
	dashboardCache interfaces.DashboardCache
	subscriptions  interfaces.SubscriptionService
	logger         logging.UnifiedLogger
}

func NewContractExpirationService(
	contractRepo repositories.TrainingContractRepository,
	notifSvc interfaces.NotificationService,
	dashboardCache interfaces.DashboardCache,
	subscriptions interfaces.SubscriptionService,
	logger logging.UnifiedLogger,
) *ContractExpirationService {
	return &ContractExpirationService{
		contractRepo:   contractRepo,
		notifSvc:       notifSvc,
		dashboardCache: dashboardCache,
		subscriptions:  subscriptions,
		logger:         logger,
	}
}

func (s *ContractExpirationService) ExpireContracts(ctx context.Context) (int, error) {
	contracts, err := s.contractRepo.GetExpiredActiveContracts(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to query expired active contracts",
			zap.Error(err))
		return 0, err
	}

	if len(contracts) == 0 {
		return 0, nil
	}

	invalidatedTrainers := make(map[uuid.UUID]struct{})
	expired := 0
	for i := range contracts {
		contract := &contracts[i]
		if err := contract.Expire(); err != nil {
			s.logger.WarnContext(ctx, "Skipping contract: expire validation failed",
				zap.String("contract_id", contract.Id.String()),
				zap.Error(err))
			continue
		}

		renewal, err := s.contractRepo.GetOpenRenewal(ctx, contract.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to look up renewal of expired contract; will retry next run",
				zap.String("contract_id", contract.Id.String()),
				zap.Error(err))
			continue
		}

		// A scheduled renewal takes over in the same transaction, so the pair
		// is never without (or with two) running contracts (#392).
		takesOver := renewal != nil && renewal.ContractStatus == valueobjects.Scheduled
		if takesOver {
			if err := renewal.Activate(); err != nil {
				s.logger.WarnContext(ctx, "Skipping contract: renewal activation failed",
					zap.String("contract_id", contract.Id.String()),
					zap.String("renewal_id", renewal.Id.String()),
					zap.Error(err))
				continue
			}
			err = s.contractRepo.UpdateAll(ctx, contract, renewal)
		} else {
			err = s.contractRepo.Update(ctx, contract)
		}
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to update expired contract",
				zap.String("contract_id", contract.Id.String()),
				zap.Error(err))
			continue
		}
		expired++

		if _, done := invalidatedTrainers[contract.TrainerId]; !done {
			s.dashboardCache.InvalidateForTrainer(ctx, contract.TrainerId)
			if s.subscriptions != nil {
				s.subscriptions.InvalidateSubscriptionCache(ctx, contract.TrainerId)
			}
			invalidatedTrainers[contract.TrainerId] = struct{}{}
		}

		if takesOver {
			// Nothing ended for the users: they keep training under the renewal,
			// so only sync, without the "contract expired" push.
			if err := s.notifSvc.SilentSync(ctx, []uuid.UUID{contract.ClientId, contract.TrainerId}, SyncTrainingContracts); err != nil {
				s.logger.WarnContext(ctx, "Failed to send silent sync for renewal takeover",
					zap.Error(err))
			}
			continue
		}
		s.sendNotifications(ctx, contract.ClientId, contract.TrainerId)
	}

	s.logger.InfoContext(ctx, "Expired training contracts",
		zap.Int("count", expired))
	return expired, nil
}

func (s *ContractExpirationService) sendNotifications(ctx context.Context, clientId, trainerId uuid.UUID) {
	parties := []uuid.UUID{clientId, trainerId}

	if err := s.notifSvc.SilentSync(ctx, parties, SyncTrainingContracts); err != nil {
		s.logger.WarnContext(ctx, "Failed to send silent sync for expired contract",
			zap.Error(err))
	}

	if err := s.notifSvc.PushSync(ctx, parties,
		localization.KeyTrainingContractExpiredTitle,
		localization.KeyTrainingContractExpiredBody,
		SyncTrainingContracts,
	); err != nil {
		s.logger.WarnContext(ctx, "Failed to send push notification for expired contract",
			zap.Error(err))
	}
}
