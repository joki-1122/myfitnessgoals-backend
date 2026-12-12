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
	// The push goes out once the coach has stopped editing for this long...
	planNotificationQuietPeriod = 2 * time.Minute
	// ...but never later than this after the first change, so a long editing
	// session still produces a timely notification.
	planNotificationMaxWait = 10 * time.Minute
	// A push that failed is retried after this long...
	planNotificationRetryDelay = 5 * time.Minute
	// ...until the change is this old; then it is dropped as stale.
	planNotificationGiveUpAfter = time.Hour
)

// PlanChange describes one coach edit to a client's plan.
type PlanChange struct {
	ClientId    uuid.UUID
	TrainerId   uuid.UUID
	Variant     repositories.PlanChangeVariant
	SubjectType repositories.PlanSubjectType
	SubjectId   uuid.UUID
}

// planChangeQueuer is what the program/routine/exercise/set services need to
// report a coach edit. Implemented by PlanNotificationService.
type planChangeQueuer interface {
	QueuePlanChange(ctx context.Context, change *PlanChange)
}

// queuePlanChangeIfCoachEdit queues a plan notification when someone other
// than the client changed the client's plan. No-op without a queuer.
func queuePlanChangeIfCoachEdit(ctx context.Context, queuer planChangeQueuer, actorId uuid.UUID, clientId *uuid.UUID, variant repositories.PlanChangeVariant, subjectType repositories.PlanSubjectType, subjectId uuid.UUID) {
	if queuer == nil || clientId == nil || *clientId == uuid.Nil || *clientId == actorId {
		return
	}
	queuer.QueuePlanChange(ctx, &PlanChange{
		ClientId:    *clientId,
		TrainerId:   actorId,
		Variant:     variant,
		SubjectType: subjectType,
		SubjectId:   subjectId,
	})
}

// notifyClientOfRoutineEdit runs after a coach adds, edits or deletes an
// exercise or set inside a client's routine: it silently syncs the client's
// devices (otherwise they would only refresh via the debounced push, which the
// client may have turned off) and queues the plan notification. subjectUserId
// is the routine's client as returned by verifyExerciseParentOwnership;
// workout exercises are the client's own log and never count.
func notifyClientOfRoutineEdit(ctx context.Context, notifSvc interfaces.NotificationService, queuer planChangeQueuer, actorId uuid.UUID, exercise *entities.Exercise, subjectUserId uuid.UUID, syncTarget string) {
	if exercise == nil || exercise.RoutineId == nil || subjectUserId == uuid.Nil || subjectUserId == actorId {
		return
	}
	_ = notifSvc.SilentSync(ctx, uuid.UUIDs{subjectUserId}, syncTarget)
	queuePlanChangeIfCoachEdit(ctx, queuer, actorId, &subjectUserId, repositories.PlanChangeUpdated, repositories.PlanSubjectRoutine, *exercise.RoutineId)
}

type planProgramReader interface {
	Get(ctx context.Context, id uuid.UUID) (*entities.Program, error)
}

type planRoutineReader interface {
	GetRoutine(ctx context.Context, id uuid.UUID) (*entities.Routine, error)
}

type planTrainerReader interface {
	GetByTrainerId(ctx context.Context, id uuid.UUID) (*entities.Trainer, error)
}

// PlanFlushResult summarises one flush run. Notified counts clients whose
// push reached at least one device; Retrying counts failed pushes put back.
type PlanFlushResult struct {
	Due      int
	Notified int
	Retrying int
}

// PlanNotificationService sends clients a visible "your coach updated your
// plan" push (#358). Changes are queued per client and flushed by a cron job,
// so a burst of quick edits produces a single notification.
type PlanNotificationService struct {
	queueRepo   repositories.PlanNotificationQueueRepository
	programRepo planProgramReader
	routineRepo planRoutineReader
	trainerRepo planTrainerReader
	notifSvc    interfaces.NotificationService
	logger      logging.UnifiedLogger
	now         func() time.Time
}

func NewPlanNotificationService(
	queueRepo repositories.PlanNotificationQueueRepository,
	programRepo planProgramReader,
	routineRepo planRoutineReader,
	trainerRepo planTrainerReader,
	notifSvc interfaces.NotificationService,
	logger logging.UnifiedLogger,
) *PlanNotificationService {
	return &PlanNotificationService{
		queueRepo:   queueRepo,
		programRepo: programRepo,
		routineRepo: routineRepo,
		trainerRepo: trainerRepo,
		notifSvc:    notifSvc,
		logger:      logger,
		now:         func() time.Time { return time.Now().UTC() },
	}
}

// QueuePlanChange records the change. Best effort: a queue failure is logged
// and never fails the edit itself.
func (s *PlanNotificationService) QueuePlanChange(ctx context.Context, change *PlanChange) {
	now := s.now()
	if err := s.queueRepo.Enqueue(ctx, &repositories.PendingPlanNotification{
		ClientId:      change.ClientId,
		TrainerId:     change.TrainerId,
		Variant:       change.Variant,
		SubjectType:   change.SubjectType,
		SubjectId:     change.SubjectId,
		FirstQueuedAt: now,
		DueAt:         now.Add(planNotificationQuietPeriod),
	}, planNotificationMaxWait); err != nil {
		s.logger.WarnContext(ctx, "Failed to queue plan notification",
			zap.String("client_id", change.ClientId.String()),
			zap.String("subject_id", change.SubjectId.String()),
			zap.Error(err))
	}
}

// Flush sends every due notification. Entries are taken off the queue before
// sending (so overlapping flushes never double-send); a push that fails is put
// back and retried until the change is an hour old.
func (s *PlanNotificationService) Flush(ctx context.Context) (*PlanFlushResult, error) {
	now := s.now()
	due, err := s.queueRepo.TakeDue(ctx, now)
	if err != nil {
		return nil, err
	}

	result := &PlanFlushResult{Due: len(due)}
	for i := range due {
		pending := &due[i]
		sent, err := s.send(ctx, pending)
		switch {
		case err != nil && now.Sub(pending.FirstQueuedAt) < planNotificationGiveUpAfter:
			if requeueErr := s.queueRepo.Requeue(ctx, pending, now.Add(planNotificationRetryDelay)); requeueErr != nil {
				s.logger.WarnContext(ctx, "Failed to requeue plan notification; it is dropped",
					zap.String("client_id", pending.ClientId.String()),
					zap.Error(requeueErr))
				continue
			}
			result.Retrying++
		case err != nil:
			s.logger.WarnContext(ctx, "Dropping stale plan notification after repeated failures",
				zap.String("client_id", pending.ClientId.String()),
				zap.Error(err))
		case sent > 0:
			result.Notified++
		}
	}

	if result.Due > 0 {
		s.logger.InfoContext(ctx, "Plan notifications flushed",
			zap.Int("due", result.Due),
			zap.Int("notified", result.Notified),
			zap.Int("retrying", result.Retrying))
	}
	return result, nil
}

// send pushes one pending notification. It returns the number of devices
// reached, and an error only when FCM failed (worth retrying). A subject that
// no longer exists is skipped with (0, nil).
func (s *PlanNotificationService) send(ctx context.Context, pending *repositories.PendingPlanNotification) (int, error) {
	action, id, title, ok := s.resolveSubject(ctx, pending)
	if !ok {
		return 0, nil
	}

	msg := &interfaces.PushMessage{
		AccountIds:  uuid.UUIDs{pending.ClientId},
		Type:        valueobjects.NotificationPlanUpdated,
		Action:      action,
		Id:          &id,
		SyncTargets: []string{SyncPrograms, SyncRoutines, SyncExercises, SyncSets},
	}
	msg.TitleKey, msg.BodyKey, msg.BodyArgs = planCopy(
		pending.Variant == repositories.PlanChangeAssigned,
		s.trainerName(ctx, pending.TrainerId),
		title,
	)

	sent, err := s.notifSvc.PushMessage(ctx, msg)
	if err != nil {
		s.logger.WarnContext(ctx, "Failed to send plan notification",
			zap.String("client_id", pending.ClientId.String()),
			zap.Error(err))
	}
	return sent, err
}

// planCopy picks the title/body keys and arguments. Like the existing
// routine-assigned push, the trainer's name is included when known. Bodies
// with both values use explicit argument indexes (%[1]s trainer, %[2]s plan)
// so each language can order them naturally.
func planCopy(assigned bool, trainerName, planTitle string) (titleKey, bodyKey string, args []interface{}) {
	pick := func(assignedKey, updatedKey string) string {
		if assigned {
			return assignedKey
		}
		return updatedKey
	}

	titleKey = pick(localization.KeyPlanAssignedTitle, localization.KeyPlanUpdatedTitle)
	switch {
	case trainerName != "" && planTitle != "":
		return titleKey, pick(localization.KeyPlanAssignedBodyTrainer, localization.KeyPlanUpdatedBodyTrainer), []interface{}{trainerName, planTitle}
	case trainerName != "":
		return titleKey, pick(localization.KeyPlanAssignedBodyTrainerGeneric, localization.KeyPlanUpdatedBodyTrainerGeneric), []interface{}{trainerName}
	case planTitle != "":
		return titleKey, pick(localization.KeyPlanAssignedBody, localization.KeyPlanUpdatedBody), []interface{}{planTitle}
	default:
		return titleKey, pick(localization.KeyPlanAssignedBodyGeneric, localization.KeyPlanUpdatedBodyGeneric), nil
	}
}

// trainerName returns the trainer's display name, or "" when unknown (the
// copy then falls back to "your coach").
func (s *PlanNotificationService) trainerName(ctx context.Context, trainerId uuid.UUID) string {
	if s.trainerRepo == nil || trainerId == uuid.Nil {
		return ""
	}
	trainer, err := s.trainerRepo.GetByTrainerId(ctx, trainerId)
	if err != nil || trainer == nil {
		return ""
	}
	return strings.TrimSpace(trainer.GetFullName())
}

// resolveSubject turns the queued subject into the screen to open. A routine
// that belongs to a program opens the program. A subject that no longer
// exists (deleted meanwhile) is skipped: there is nothing left to show.
func (s *PlanNotificationService) resolveSubject(ctx context.Context, pending *repositories.PendingPlanNotification) (action string, id uuid.UUID, title string, ok bool) {
	programId := pending.SubjectId

	if pending.SubjectType == repositories.PlanSubjectRoutine {
		routine, err := s.routineRepo.GetRoutine(ctx, pending.SubjectId)
		if err != nil || routine == nil || routine.DeletedAt != nil {
			s.logger.InfoContext(ctx, "Skipping plan notification: routine not found",
				zap.String("routine_id", pending.SubjectId.String()),
				zap.Error(err))
			return "", uuid.Nil, "", false
		}
		if routine.ProgramId == nil {
			return ActionOpenRoutine, routine.Id, routine.Title, true
		}
		programId = *routine.ProgramId
	}

	program, err := s.programRepo.Get(ctx, programId)
	if err != nil || program == nil || program.DeletedAt != nil {
		s.logger.InfoContext(ctx, "Skipping plan notification: program not found",
			zap.String("program_id", programId.String()),
			zap.Error(err))
		return "", uuid.Nil, "", false
	}
	return ActionOpenProgram, program.Id, program.Title, true
}
