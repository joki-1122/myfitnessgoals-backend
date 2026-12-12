package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// contractEndingFirstReminderDays is the first heads-up; the second is sent
// the day before the contract ends.
const contractEndingFirstReminderDays = 7

// ContractEndingReminderResult summarises one run. Notified counts
// recipients whose reminder reached at least one device.
type ContractEndingReminderResult struct {
	ScannedContracts int
	Notified         int
}

// ContractEndingReminderService reminds both parties 7 days and 1 day before
// a contract ends (#359), with a link to the contract so they can renew.
// Contracts with a pending or scheduled (accepted) renewal are skipped by the query.
type ContractEndingReminderService struct {
	retentionRepo repositories.RetentionNotificationRepository
	deliveryRepo  repositories.NotificationDeliveryRepository
	notifSvc      interfaces.NotificationService
	logger        logging.UnifiedLogger
	now           func() time.Time
}

func NewContractEndingReminderService(
	retentionRepo repositories.RetentionNotificationRepository,
	deliveryRepo repositories.NotificationDeliveryRepository,
	notifSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) *ContractEndingReminderService {
	return &ContractEndingReminderService{
		retentionRepo: retentionRepo,
		deliveryRepo:  deliveryRepo,
		notifSvc:      notifSvc,
		logger:        logger,
		now:           func() time.Time { return time.Now().UTC() },
	}
}

// SendReminders sends each due reminder once per party. Contract end dates
// are calendar dates, compared in UTC. A contract created with fewer than 7
// days left gets the first reminder with the actual day count.
func (s *ContractEndingReminderService) SendReminders(ctx context.Context) (*ContractEndingReminderResult, error) {
	now := s.now()
	today := utcDate(now)

	contracts, err := s.retentionRepo.ListContractsEndingBetween(ctx, today, today.AddDate(0, 0, contractEndingFirstReminderDays+1))
	if err != nil {
		return nil, err
	}

	result := &ContractEndingReminderResult{ScannedContracts: len(contracts)}

	for i := range contracts {
		contract := &contracts[i]
		daysLeft := int(utcDate(contract.EndDate).Sub(today).Hours() / 24)
		if daysLeft < 1 {
			// Ends today: the expiration job takes it from here.
			continue
		}

		stage := "7d"
		if daysLeft == 1 {
			stage = "1d"
		}
		dedupeKey := contract.ContractId.String() + ":" + stage

		recipients := []struct {
			accountId uuid.UUID
			otherName string
		}{
			{contract.TrainerId, fullName(contract.ClientFirstName, contract.ClientLastName)},
			{contract.ClientId, fullName(contract.TrainerFirstName, contract.TrainerLastName)},
		}

		for _, recipient := range recipients {
			claimed, err := s.deliveryRepo.Claim(ctx, recipient.accountId, valueobjects.NotificationContractEnding, dedupeKey, now)
			if err != nil || !claimed {
				continue
			}

			contractId := contract.ContractId
			msg := &interfaces.PushMessage{
				AccountIds:  uuid.UUIDs{recipient.accountId},
				Type:        valueobjects.NotificationContractEnding,
				TitleKey:    localization.KeyContractEndingTitle,
				Action:      ActionOpenTrainingContract,
				Id:          &contractId,
				SyncTargets: []string{SyncTrainingContracts},
			}
			if daysLeft == 1 {
				msg.BodyKey = localization.KeyContractEndingBodyTomorrow
				msg.BodyArgs = []interface{}{recipient.otherName}
			} else {
				msg.BodyKey = localization.KeyContractEndingBodyDays
				msg.BodyArgs = []interface{}{recipient.otherName, daysLeft}
			}

			sent, err := s.notifSvc.PushMessage(ctx, msg)
			if err != nil {
				s.logger.WarnContext(ctx, "Failed to send contract-ending reminder; will retry next run",
					zap.String("contract_id", contract.ContractId.String()),
					zap.String("account_id", recipient.accountId.String()),
					zap.Error(err))
				releaseClaim(ctx, s.deliveryRepo, s.logger, recipient.accountId, valueobjects.NotificationContractEnding, dedupeKey)
				continue
			}
			if sent > 0 {
				result.Notified++
			}
		}
	}

	s.logger.InfoContext(ctx, "Contract-ending reminders processed",
		zap.Int("scanned_contracts", result.ScannedContracts),
		zap.Int("notified", result.Notified))

	return result, nil
}

func utcDate(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
