package services

import (
	"context"
	"strings"
	"time"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	// A workout logged long after it happened (manual backfill) is history,
	// not news, so trainers aren't pinged for it.
	workoutCompletedMaxAge = 48 * time.Hour
	// Missed sessions older than this are never alerted (bounds the scan and
	// keeps a first run or a long outage from flooding trainers).
	missedSessionLookbackDays = 2
	// A client is "quiet" after this many days without a workout.
	inactiveClientDays = 5
)

// inactiveClientsReader is the slice of the dashboard repository the daily
// summary needs.
type inactiveClientsReader interface {
	GetInactiveClients(ctx context.Context, trainerID uuid.UUID, inactiveDays int) ([]repositories.InactiveClientRow, error)
}

// TrainerAlertResult summarises one run of a trainer alert job. Notified
// counts trainers whose push reached at least one device.
type TrainerAlertResult struct {
	Scanned  int
	Notified int
}

// TrainerActivityNotificationService tells trainers what their clients are
// doing (#357): a push when a client finishes a workout, a daily alert about
// missed scheduled sessions, and an opt-in morning summary of quiet clients.
type TrainerActivityNotificationService struct {
	retentionRepo  repositories.RetentionNotificationRepository
	deliveryRepo   repositories.NotificationDeliveryRepository
	preferenceRepo repositories.NotificationPreferenceRepository
	inactiveRepo   inactiveClientsReader
	notifSvc       interfaces.NotificationService
	logger         logging.UnifiedLogger
	now            func() time.Time
}

func NewTrainerActivityNotificationService(
	retentionRepo repositories.RetentionNotificationRepository,
	deliveryRepo repositories.NotificationDeliveryRepository,
	preferenceRepo repositories.NotificationPreferenceRepository,
	inactiveRepo inactiveClientsReader,
	notifSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) *TrainerActivityNotificationService {
	return &TrainerActivityNotificationService{
		retentionRepo:  retentionRepo,
		deliveryRepo:   deliveryRepo,
		preferenceRepo: preferenceRepo,
		inactiveRepo:   inactiveRepo,
		notifSvc:       notifSvc,
		logger:         logger,
		now:            func() time.Time { return time.Now().UTC() },
	}
}

// NotifyWorkoutCompleted pushes "<client> finished a workout" to every trainer
// with an active contract with the client. Best effort: failures are logged
// and never surface to the client who logged the workout. WorkoutService runs
// it in the background so the request never waits on FCM.
func (s *TrainerActivityNotificationService) NotifyWorkoutCompleted(ctx context.Context, workout *entities.Workout) {
	if workout == nil || s.now().Sub(workout.StartTime) > workoutCompletedMaxAge {
		return
	}

	trainers, err := s.retentionRepo.ListActiveTrainersForClient(ctx, workout.UserId)
	if err != nil {
		s.logger.WarnContext(ctx, "Skipping workout-completed push: failed to load client's trainers",
			zap.String("client_id", workout.UserId.String()),
			zap.Error(err))
		return
	}
	if len(trainers) == 0 {
		return
	}

	trainerIds := make(uuid.UUIDs, 0, len(trainers))
	for _, row := range trainers {
		trainerIds = append(trainerIds, row.TrainerId)
	}

	clientId := workout.UserId
	if _, err := s.notifSvc.PushMessage(ctx, &interfaces.PushMessage{
		AccountIds:  trainerIds,
		Type:        valueobjects.NotificationClientWorkoutCompleted,
		TitleKey:    localization.KeyClientWorkoutCompletedTitle,
		TitleArgs:   []interface{}{fullName(trainers[0].ClientFirstName, trainers[0].ClientLastName)},
		BodyKey:     localization.KeyClientWorkoutCompletedBody,
		BodyArgs:    []interface{}{workout.Title},
		Action:      ActionOpenClient,
		Id:          &clientId,
		SyncTargets: []string{SyncWorkouts},
	}); err != nil {
		s.logger.WarnContext(ctx, "Failed to send workout-completed push to trainers",
			zap.String("client_id", clientId.String()),
			zap.String("workout_id", workout.Id.String()),
			zap.Error(err))
	}
}

// SendMissedSessionAlerts notifies each trainer once per missed session. A
// trainer with one affected client gets that client's name and a link to
// them; several clients collapse into one push linking to the client list.
// If the push fails, the claims are released so the next run retries.
func (s *TrainerActivityNotificationService) SendMissedSessionAlerts(ctx context.Context) (*TrainerAlertResult, error) {
	now := s.now()

	sessions, err := s.retentionRepo.ListRecentlyMissedSessions(ctx, now, missedSessionLookbackDays)
	if err != nil {
		return nil, err
	}

	result := &TrainerAlertResult{Scanned: len(sessions)}

	type trainerMisses struct {
		sessionKeys []string
		clientIds   []uuid.UUID
		names       map[uuid.UUID]string
	}
	byTrainer := make(map[uuid.UUID]*trainerMisses)
	trainerOrder := make([]uuid.UUID, 0)

	for i := range sessions {
		session := &sessions[i]
		key := session.SessionId.String()
		claimed, err := s.deliveryRepo.Claim(ctx, session.TrainerId, valueobjects.NotificationClientMissedSession, key, now)
		if err != nil || !claimed {
			continue
		}

		misses, ok := byTrainer[session.TrainerId]
		if !ok {
			misses = &trainerMisses{names: make(map[uuid.UUID]string)}
			byTrainer[session.TrainerId] = misses
			trainerOrder = append(trainerOrder, session.TrainerId)
		}
		misses.sessionKeys = append(misses.sessionKeys, key)
		if _, seen := misses.names[session.ClientId]; !seen {
			misses.clientIds = append(misses.clientIds, session.ClientId)
			misses.names[session.ClientId] = fullName(session.ClientFirstName, session.ClientLastName)
		}
	}

	for _, trainerId := range trainerOrder {
		misses := byTrainer[trainerId]
		msg := &interfaces.PushMessage{
			AccountIds:  uuid.UUIDs{trainerId},
			Type:        valueobjects.NotificationClientMissedSession,
			TitleKey:    localization.KeyClientMissedSessionTitle,
			SyncTargets: []string{SyncPrograms},
		}
		if len(misses.clientIds) == 1 {
			clientId := misses.clientIds[0]
			msg.BodyKey = localization.KeyClientMissedSessionBody
			msg.BodyArgs = []interface{}{misses.names[clientId]}
			msg.Action = ActionOpenClient
			msg.Id = &clientId
		} else {
			msg.BodyKey = localization.KeyClientMissedSessionsBody
			msg.BodyArgs = []interface{}{len(misses.clientIds)}
			msg.Action = ActionOpenClients
		}

		sent, err := s.notifSvc.PushMessage(ctx, msg)
		if err != nil {
			s.logger.WarnContext(ctx, "Failed to send missed-session push; will retry next run",
				zap.String("trainer_id", trainerId.String()),
				zap.Error(err))
			for _, key := range misses.sessionKeys {
				releaseClaim(ctx, s.deliveryRepo, s.logger, trainerId, valueobjects.NotificationClientMissedSession, key)
			}
			continue
		}
		if sent > 0 {
			result.Notified++
		}
	}

	s.logger.InfoContext(ctx, "Missed-session alerts processed",
		zap.Int("scanned_sessions", result.Scanned),
		zap.Int("notified_trainers", result.Notified))

	return result, nil
}

// SendInactiveClientsSummaries sends the opt-in morning summary to every
// trainer who enabled it and has at least one client inactive for 5+ days.
// At most one summary per trainer per (UTC) day; a failed push is retried on
// the next run that day.
func (s *TrainerActivityNotificationService) SendInactiveClientsSummaries(ctx context.Context) (*TrainerAlertResult, error) {
	now := s.now()
	day := now.Format("2006-01-02")

	trainerIds, err := s.preferenceRepo.ListAccountsWithEnabled(ctx, valueobjects.NotificationInactiveClientsSummary)
	if err != nil {
		return nil, err
	}

	result := &TrainerAlertResult{Scanned: len(trainerIds)}

	for _, trainerId := range trainerIds {
		clients, err := s.inactiveRepo.GetInactiveClients(ctx, trainerId, inactiveClientDays)
		if err != nil {
			s.logger.WarnContext(ctx, "Skipping inactive-clients summary: failed to load clients",
				zap.String("trainer_id", trainerId.String()),
				zap.Error(err))
			continue
		}
		if len(clients) == 0 {
			continue
		}

		claimed, err := s.deliveryRepo.Claim(ctx, trainerId, valueobjects.NotificationInactiveClientsSummary, day, now)
		if err != nil || !claimed {
			continue
		}

		// Rows come ordered by inactive_days DESC: the first is the quietest.
		first := clients[0]
		msg := &interfaces.PushMessage{
			AccountIds:  uuid.UUIDs{trainerId},
			Type:        valueobjects.NotificationInactiveClientsSummary,
			TitleKey:    localization.KeyInactiveClientsSummaryTitle,
			SyncTargets: []string{SyncClients},
		}
		if len(clients) == 1 {
			clientId := first.ClientID
			msg.BodyKey = localization.KeyInactiveClientsSummaryBodyOne
			msg.BodyArgs = []interface{}{fullName(first.FirstName, first.LastName), first.InactiveDays}
			msg.Action = ActionOpenClient
			msg.Id = &clientId
		} else {
			msg.BodyKey = localization.KeyInactiveClientsSummaryBodyMany
			msg.BodyArgs = []interface{}{len(clients), fullName(first.FirstName, first.LastName)}
			msg.Action = ActionOpenClients
		}

		sent, err := s.notifSvc.PushMessage(ctx, msg)
		if err != nil {
			s.logger.WarnContext(ctx, "Failed to send inactive-clients summary; will retry next run",
				zap.String("trainer_id", trainerId.String()),
				zap.Error(err))
			releaseClaim(ctx, s.deliveryRepo, s.logger, trainerId, valueobjects.NotificationInactiveClientsSummary, day)
			continue
		}
		if sent > 0 {
			result.Notified++
		}
	}

	s.logger.InfoContext(ctx, "Inactive-clients summaries processed",
		zap.Int("opted_in_trainers", result.Scanned),
		zap.Int("notified_trainers", result.Notified))

	return result, nil
}

// releaseClaim undoes a delivery claim after a failed push. If the release
// itself fails the notification is skipped (never duplicated).
func releaseClaim(ctx context.Context, repo repositories.NotificationDeliveryRepository, logger logging.UnifiedLogger, accountId uuid.UUID, notificationType valueobjects.NotificationType, key string) {
	if err := repo.Release(ctx, accountId, notificationType, key); err != nil {
		logger.WarnContext(ctx, "Failed to release notification claim; it will not be retried",
			zap.String("account_id", accountId.String()),
			zap.String("notification_type", string(notificationType)),
			zap.String("dedupe_key", key),
			zap.Error(err))
	}
}

// fullName formats a name from raw query columns. For loaded entities use
// strings.TrimSpace(entity.GetFullName()) like the existing notifications.
func fullName(first, last string) string {
	return strings.TrimSpace(strings.TrimSpace(first) + " " + strings.TrimSpace(last))
}
