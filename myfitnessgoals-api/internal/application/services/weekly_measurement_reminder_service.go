package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"go.uber.org/zap"
)

type WeeklyMeasurementReminderResult struct {
	ScannedClients  int
	EligibleClients int
	NotifiedClients int
	Cutoff          time.Time
}

type WeeklyMeasurementReminderService struct {
	analyticsRepo repositories.AnalyticsRepository
	notifSvc      interfaces.NotificationService
	logger        logging.UnifiedLogger
}

func NewWeeklyMeasurementReminderService(
	analyticsRepo repositories.AnalyticsRepository,
	notifSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) *WeeklyMeasurementReminderService {
	return &WeeklyMeasurementReminderService{
		analyticsRepo: analyticsRepo,
		notifSvc:      notifSvc,
		logger:        logger,
	}
}

func (s *WeeklyMeasurementReminderService) SendReminders(ctx context.Context) (*WeeklyMeasurementReminderResult, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -7)

	clientIDs, err := s.analyticsRepo.ListActiveContractClientIDsMissingBodyMeasurementSince(ctx, cutoff)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch clients eligible for weekly measurement reminders",
			zap.Time("cutoff", cutoff),
			zap.Error(err))
		return nil, err
	}

	result := &WeeklyMeasurementReminderResult{
		ScannedClients:  len(clientIDs),
		EligibleClients: len(clientIDs),
		NotifiedClients: 0,
		Cutoff:          cutoff,
	}

	if len(clientIDs) == 0 {
		s.logger.InfoContext(ctx, "Weekly measurement reminders skipped: no eligible clients",
			zap.Time("cutoff", cutoff))
		return result, nil
	}

	if err := s.notifSvc.PushSync(
		ctx,
		clientIDs,
		localization.KeyMeasurementReminderTitle,
		localization.KeyMeasurementReminderBody,
		SyncClients,
	); err != nil {
		s.logger.WarnContext(ctx, "Failed to send weekly measurement reminder push notifications",
			zap.Int("eligible_clients", result.EligibleClients),
			zap.Time("cutoff", cutoff),
			zap.Error(err))
		return result, nil
	}

	sentAt := time.Now().UTC()
	if err := s.analyticsRepo.MarkMeasurementReminderSent(ctx, clientIDs, sentAt); err != nil {
		s.logger.WarnContext(ctx, "Push sent but failed to mark measurement reminders as delivered; clients may be re-pinged next cron run",
			zap.Int("eligible_clients", result.EligibleClients),
			zap.Time("cutoff", cutoff),
			zap.Error(err))
	}

	result.NotifiedClients = len(clientIDs)

	s.logger.InfoContext(ctx, "Weekly measurement reminders sent",
		zap.Int("scanned_clients", result.ScannedClients),
		zap.Int("eligible_clients", result.EligibleClients),
		zap.Int("notified_clients", result.NotifiedClients),
		zap.Time("cutoff", cutoff))

	return result, nil
}
