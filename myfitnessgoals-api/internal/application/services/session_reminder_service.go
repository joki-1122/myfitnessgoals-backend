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

type SessionReminderResult struct {
	ScannedSessions  int
	NotifiedSessions int
	Now              time.Time
}

// SessionReminderService pushes a "workout tomorrow" reminder for scheduled
// sessions, mirroring WeeklyMeasurementReminderService's query -> push -> mark
// shape.
type SessionReminderService struct {
	programRepo repositories.ProgramRepository
	notifSvc    interfaces.NotificationService
	logger      logging.UnifiedLogger
}

func NewSessionReminderService(
	programRepo repositories.ProgramRepository,
	notifSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) *SessionReminderService {
	return &SessionReminderService{
		programRepo: programRepo,
		notifSvc:    notifSvc,
		logger:      logger,
	}
}

// SendReminders finds every planned, not-yet-reminded session scheduled for
// "tomorrow" in its client's own timezone, pushes one notification per
// distinct client, and stamps reminder_sent_at on every session sent so a
// later run never double-notifies. A push failure is logged but doesn't fail
// the run — the affected sessions stay unmarked and are retried next time.
func (s *SessionReminderService) SendReminders(ctx context.Context) (*SessionReminderResult, error) {
	now := time.Now().UTC()

	sessions, err := s.programRepo.ListSessionsNeedingReminder(ctx, now)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch sessions eligible for reminders",
			zap.Time("now", now),
			zap.Error(err))
		return nil, err
	}

	result := &SessionReminderResult{
		ScannedSessions: len(sessions),
		Now:             now,
	}

	if len(sessions) == 0 {
		s.logger.InfoContext(ctx, "Session reminders skipped: no eligible sessions", zap.Time("now", now))
		return result, nil
	}

	clientIds := make(uuid.UUIDs, 0, len(sessions))
	sessionIds := make([]uuid.UUID, 0, len(sessions))
	seenClients := make(map[uuid.UUID]bool, len(sessions))
	for i := range sessions {
		session := &sessions[i]
		sessionIds = append(sessionIds, session.Id)
		if !seenClients[session.ClientId] {
			seenClients[session.ClientId] = true
			clientIds = append(clientIds, session.ClientId)
		}
	}

	if err := s.notifSvc.PushSync(
		ctx,
		clientIds,
		localization.KeySessionReminderTitle,
		localization.KeySessionReminderBody,
		SyncPrograms,
	); err != nil {
		s.logger.WarnContext(ctx, "Failed to send session reminder push notifications",
			zap.Int("eligible_sessions", result.ScannedSessions),
			zap.Time("now", now),
			zap.Error(err))
		return result, nil
	}

	sentAt := time.Now().UTC()
	if err := s.programRepo.MarkSessionsReminded(ctx, sessionIds, sentAt); err != nil {
		s.logger.WarnContext(ctx, "Push sent but failed to mark session reminders as delivered; sessions may be re-pinged next cron run",
			zap.Int("eligible_sessions", result.ScannedSessions),
			zap.Time("now", now),
			zap.Error(err))
	}

	result.NotifiedSessions = len(sessions)

	s.logger.InfoContext(ctx, "Session reminders sent",
		zap.Int("scanned_sessions", result.ScannedSessions),
		zap.Int("notified_sessions", result.NotifiedSessions),
		zap.Time("now", now))

	return result, nil
}
