package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ProgramService struct {
	programRepo     repositories.ProgramRepository
	routineRepo     repositories.RoutineRepository
	contractRepo    repositories.TrainingContractRepository
	notificationSvc interfaces.NotificationService
	activityRec     interfaces.ActivityRecorder
	dashboardCache  interfaces.DashboardCache
	current         interfaces.CurrentUserService
	logger          logging.UnifiedLogger
	planQueuer      planChangeQueuer
}

// WithPlanNotifier enables the debounced "your coach updated your plan" push
// when a coach changes a client's plan. Optional: without it only silent syncs
// are sent.
func (s *ProgramService) WithPlanNotifier(queuer planChangeQueuer) *ProgramService {
	s.planQueuer = queuer
	return s
}

func NewProgramService(
	programRepo repositories.ProgramRepository,
	routineRepo repositories.RoutineRepository,
	contractRepo repositories.TrainingContractRepository,
	notificationSvc interfaces.NotificationService,
	activityRec interfaces.ActivityRecorder,
	dashboardCache interfaces.DashboardCache,
	current interfaces.CurrentUserService,
	logger logging.UnifiedLogger,
) *ProgramService {
	return &ProgramService{
		programRepo:     programRepo,
		routineRepo:     routineRepo,
		contractRepo:    contractRepo,
		notificationSvc: notificationSvc,
		activityRec:     activityRec,
		dashboardCache:  dashboardCache,
		current:         current,
		logger:          logger,
	}
}

func (s *ProgramService) Create(
	ctx context.Context,
	cmd *commands.CreateProgramCommand) (*dtos.ProgramDto, error) {

	s.logger.InfoContext(ctx, "Creating program",
		zap.String("title", cmd.Title),
		zap.Int("week_templates_count", len(cmd.WeekTemplates)))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	program, err := entities.NewProgram(cmd.Title, cmd.Description, cmd.ClientId, user.Id, cmd.DurationWeeks, cmd.WeekTemplates)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to create program entity", zap.Error(err))
		return nil, err
	}

	if err := s.programRepo.Create(ctx, program); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save program",
			zap.String("program_id", program.Id.String()),
			zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id, program.CreatedBy, uuidOrNil(program.UserId)), SyncPrograms)

	s.logger.InfoContext(ctx, "Program created successfully",
		zap.String("program_id", program.Id.String()),
		zap.String("created_by", user.Id.String()))

	return dtos.ToProgramDTO(program), nil
}

func (s *ProgramService) Get(ctx context.Context, id uuid.UUID) (*dtos.ProgramDto, error) {
	s.logger.InfoContext(ctx, "Fetching program", zap.String("program_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	program, err := s.programRepo.Get(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch program",
			zap.String("program_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	if err := verifyProgramOwnership(user, program); err != nil {
		return nil, err
	}

	return dtos.ToProgramDTO(program), nil
}

func (s *ProgramService) Update(
	ctx context.Context,
	cmd *commands.UpdateProgramCommand) (*dtos.ProgramDto, error) {

	s.logger.InfoContext(ctx, "Updating program", zap.String("program_id", cmd.Id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	program, err := s.programRepo.Get(ctx, cmd.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch program for update",
			zap.String("program_id", cmd.Id.String()),
			zap.Error(err))
		return nil, err
	}

	if err := verifyProgramOwnership(user, program); err != nil {
		return nil, err
	}

	// A client copy that is already on the calendar keeps its structure:
	// saving a new layout would not move the generated sessions, so the
	// calendar would silently stop matching the program.
	if !program.IsTemplate() && program.ChangesSchedule(cmd.DurationWeeks, cmd.WeekTemplates) {
		scheduled, err := s.programRepo.HasActiveAssignmentForProgram(ctx, program.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to check program assignment before update",
				zap.String("program_id", program.Id.String()),
				zap.Error(err))
			return nil, err
		}
		if scheduled {
			return nil, apperrors.NewConflictError(apperrors.ErrProgramStructureLocked, "program_structure_locked")
		}
	}

	if err := program.Update(cmd.Title, cmd.Description, cmd.DurationWeeks, cmd.WeekTemplates); err != nil {
		s.logger.ErrorContext(ctx, "Failed to apply program update", zap.Error(err))
		return nil, err
	}

	if err := s.programRepo.Update(ctx, program); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save program update",
			zap.String("program_id", program.Id.String()),
			zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id, program.CreatedBy, uuidOrNil(program.UserId)), SyncPrograms)
	queuePlanChangeIfCoachEdit(ctx, s.planQueuer, user.Id, program.UserId, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, program.Id)

	return dtos.ToProgramDTO(program), nil
}

func (s *ProgramService) Delete(ctx context.Context, id uuid.UUID) error {
	s.logger.InfoContext(ctx, "Deleting program", zap.String("program_id", id.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return err
	}

	program, err := s.programRepo.Get(ctx, id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch program for delete",
			zap.String("program_id", id.String()),
			zap.Error(err))
		return err
	}

	if err := verifyProgramOwnership(user, program); err != nil {
		return err
	}

	// A client copy that backs a running or not-yet-started assignment stays:
	// deleting it would leave that client's calendar pointing at a program
	// that no longer exists. Cancel or replace the assignment first.
	if !program.IsTemplate() {
		inUse, err := s.programRepo.HasOpenAssignmentForProgram(ctx, program.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to check program assignment before delete",
				zap.String("program_id", program.Id.String()),
				zap.Error(err))
			return err
		}
		if inUse {
			return apperrors.NewConflictError(apperrors.ErrProgramStructureLocked, "program_delete_locked")
		}
	}

	if err := s.programRepo.Delete(ctx, id); err != nil {
		s.logger.ErrorContext(ctx, "Failed to delete program",
			zap.String("program_id", id.String()),
			zap.Error(err))
		return err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id, program.CreatedBy, uuidOrNil(program.UserId)), SyncPrograms)

	return nil
}

func (s *ProgramService) GetPaginated(
	ctx context.Context,
	page, pageSize int,
	search string) (dtos.PaginatedResponse[dtos.ProgramDto], error) {

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return dtos.PaginatedResponse[dtos.ProgramDto]{}, err
	}

	programs, total, err := s.programRepo.GetPaginated(ctx, user.Id, user.Type, page, pageSize, search)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to get paginated programs",
			zap.String("user_id", user.Id.String()),
			zap.Error(err))
		return dtos.PaginatedResponse[dtos.ProgramDto]{}, err
	}

	return dtos.NewPaginatedResponse(dtos.ToProgramDTOs(programs), page, pageSize, total), nil
}

// AssignToClient snapshots a program to a client as a private copy: it copies the
// program and every routine referenced by a routine day into client-owned
// copies, and creates an assignment in pending_selection. Trainer edits to the
// master never disturb the client's copy. The whole copy is persisted atomically.
func (s *ProgramService) AssignToClient(
	ctx context.Context,
	cmd *commands.AssignProgramToClientCommand) (*dtos.ProgramDto, error) {

	s.logger.InfoContext(ctx, "Assigning program to client",
		zap.String("program_id", cmd.ProgramId.String()),
		zap.String("client_id", cmd.ClientId.String()))

	trainer, err := s.current.GetCurrentTrainer(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current trainer", err)
		return nil, err
	}

	// Trainer must have an active contract with the client.
	hasContract, err := s.contractRepo.HasActiveContract(ctx, cmd.ClientId, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check trainer-client contract",
			zap.String("trainer_id", trainer.Id.String()),
			zap.String("client_id", cmd.ClientId.String()),
			zap.Error(err))
		return nil, err
	}
	if !hasContract {
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedContractAccess, "no_active_contract_with_client")
	}

	source, err := s.programRepo.Get(ctx, cmd.ProgramId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch source program",
			zap.String("program_id", cmd.ProgramId.String()),
			zap.Error(err))
		return nil, err
	}
	if err := verifyProgramOwnership(&shared.CurrentUser{Id: trainer.Id, Type: entities.TrainerAccount}, source); err != nil {
		return nil, err
	}

	// Batch-fetch every distinct routine referenced by a routine day, across
	// every week template, in one round trip instead of one GetRoutine call per
	// routine.
	memberRoutineIds := distinctRoutineIds(source.WeekTemplates)
	sourceRoutines, err := s.routineRepo.GetRoutines(ctx, memberRoutineIds)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to batch fetch program member routines", zap.Error(err))
		return nil, err
	}

	// Build client-owned routine copies, collecting an old-id -> new-id map so
	// the copied week templates can point at the copies.
	routineCopies := make([]*entities.Routine, 0, len(memberRoutineIds))
	routineIdMap := make(map[uuid.UUID]uuid.UUID, len(memberRoutineIds))
	for _, routineId := range memberRoutineIds {
		sourceRoutine, ok := sourceRoutines[routineId]
		if !ok {
			s.logger.ErrorContext(ctx, "Program member routine not found",
				zap.String("routine_id", routineId.String()))
			return nil, apperrors.NewNotFoundError(apperrors.ErrRoutineNotFound, "resource_not_found")
		}

		copyRoutine, err := entities.NewRoutine(sourceRoutine.Title, &cmd.ClientId, trainer.Id, routineToExerciseCommands(sourceRoutine))
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to build routine copy", zap.Error(err))
			return nil, err
		}
		routineCopies = append(routineCopies, copyRoutine)
		routineIdMap[routineId] = copyRoutine.Id
	}

	// Build the client-owned program copy, remapping each routine day's
	// RoutineId through routineIdMap; rest days copy unchanged.
	weekCommands := programWeeksToCommands(source.WeekTemplates, routineIdMap)
	programCopy, err := entities.NewProgram(source.Title, source.Description, &cmd.ClientId, trainer.Id, source.DurationWeeks, weekCommands)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to build program copy", zap.Error(err))
		return nil, err
	}
	// Tag each routine copy as a private program-member so it stays out of the
	// client's standalone routine list.
	for _, rc := range routineCopies {
		rc.ProgramId = &programCopy.Id
	}

	assignment, err := entities.NewProgramAssignment(programCopy.Id, cmd.ClientId, trainer.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to build program assignment", zap.Error(err))
		return nil, err
	}

	if err := s.programRepo.AssignCopy(ctx, programCopy, routineCopies, assignment); err != nil {
		return nil, err
	}

	// Sync notifications (forward-compatible: mobile ignores unknown targets until
	// program sync is wired) + activity log for the trainer's web-origin action.
	// Both parties need to hear about it: the client's new assignment, and the
	// trainer whose own device may be viewing this client's calendar.
	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(trainer.Id, cmd.ClientId), SyncPrograms)
	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(trainer.Id, cmd.ClientId), SyncRoutines)
	queuePlanChangeIfCoachEdit(ctx, s.planQueuer, trainer.Id, &cmd.ClientId, repositories.PlanChangeAssigned, repositories.PlanSubjectProgram, programCopy.Id)
	s.dashboardCache.InvalidateForTrainer(ctx, trainer.Id)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: cmd.ClientId,
		ActorId:       trainer.Id,
		ActorType:     entities.TrainerAccount,
		Action:        valueobjects.ActivityActionCreated,
		ResourceType:  valueobjects.ActivityResourceProgram,
		ResourceId:    programCopy.Id,
		Summary:       programCopy.Title,
	})

	s.logger.InfoContext(ctx, "Program assigned to client successfully",
		zap.String("program_copy_id", programCopy.Id.String()),
		zap.String("assignment_id", assignment.Id.String()),
		zap.String("client_id", cmd.ClientId.String()))

	result := dtos.ToProgramDTO(programCopy)
	result.AssignmentId = &assignment.Id
	return result, nil
}

// Duplicate deep-copies one of the trainer's own master templates into a new,
// independent template. Duplicating a client-assigned private copy is out of
// scope — copies are a one-way snapshot, same as AssignToClient treats them.
func (s *ProgramService) Duplicate(
	ctx context.Context,
	cmd *commands.DuplicateProgramCommand) (*dtos.ProgramDto, error) {

	s.logger.InfoContext(ctx, "Duplicating program", zap.String("program_id", cmd.ProgramId.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	source, err := s.programRepo.Get(ctx, cmd.ProgramId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch program for duplication",
			zap.String("program_id", cmd.ProgramId.String()),
			zap.Error(err))
		return nil, err
	}

	if err := verifyProgramOwnership(user, source); err != nil {
		return nil, err
	}
	if !source.IsTemplate() {
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "cannot_duplicate_assigned_copy")
	}

	title := source.Title + " (Copy)"
	if cmd.Title != nil && *cmd.Title != "" {
		title = *cmd.Title
	}

	weekCommands := programWeeksToCommands(source.WeekTemplates, nil)
	programCopy, err := entities.NewProgram(title, source.Description, nil, user.Id, source.DurationWeeks, weekCommands)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to build duplicated program", zap.Error(err))
		return nil, err
	}

	if err := s.programRepo.Create(ctx, programCopy); err != nil {
		s.logger.ErrorContext(ctx, "Failed to save duplicated program",
			zap.String("program_id", programCopy.Id.String()),
			zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id), SyncPrograms)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: user.Id,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionCreated,
		ResourceType:  valueobjects.ActivityResourceProgram,
		ResourceId:    programCopy.Id,
		Summary:       programCopy.Title,
	})

	s.logger.InfoContext(ctx, "Program duplicated successfully",
		zap.String("source_program_id", source.Id.String()),
		zap.String("copy_program_id", programCopy.Id.String()))

	return dtos.ToProgramDTO(programCopy), nil
}

// Schedule generates the dated session block from the program's week
// templates. Callable by the owning client (self-adjust) or the assignment's
// trainer (with an active contract). Generation and the assignment transition
// are atomic.
func (s *ProgramService) Schedule(
	ctx context.Context,
	cmd *commands.ScheduleProgramCommand) (*dtos.ProgramAssignmentDto, error) {

	s.logger.InfoContext(ctx, "Scheduling program assignment",
		zap.String("assignment_id", cmd.AssignmentId.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	assignment, err := s.programRepo.GetAssignment(ctx, cmd.AssignmentId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch assignment for scheduling",
			zap.String("assignment_id", cmd.AssignmentId.String()),
			zap.Error(err))
		return nil, err
	}

	// The owning client may self-schedule; otherwise the assignment's trainer with
	// an active contract may set a default schedule.
	if user.Id != assignment.ClientId {
		hasContract, err := s.contractRepo.HasActiveContract(ctx, assignment.ClientId, user.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to check contract for scheduling", zap.Error(err))
			return nil, err
		}
		if !hasContract || user.Id != assignment.TrainerId {
			return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
		}
	}

	// The client's copied program provides the week templates and block duration.
	program, err := s.programRepo.Get(ctx, assignment.ProgramId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch program for scheduling",
			zap.String("program_id", assignment.ProgramId.String()),
			zap.Error(err))
		return nil, err
	}

	loc, err := time.LoadLocation(cmd.ClientTimezone)
	if err != nil {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_timezone", map[string]interface{}{"timezone": cmd.ClientTimezone})
	}
	startDate := time.Date(cmd.StartDate.Year(), cmd.StartDate.Month(), cmd.StartDate.Day(), 0, 0, 0, 0, loc)

	if err := assignment.Schedule(startDate, cmd.ClientTimezone); err != nil {
		return nil, err
	}

	sessions, err := entities.BuildScheduledSessions(
		assignment.Id, assignment.ClientId, assignment.TrainerId,
		program.WeekTemplates, assignment.WeekdayOverrides, startDate, program.DurationWeeks,
	)
	if err != nil {
		return nil, err
	}

	if err := s.programRepo.ScheduleBlock(ctx, assignment, sessions); err != nil {
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id, assignment.ClientId, assignment.TrainerId), SyncPrograms)
	s.dashboardCache.InvalidateForTrainer(ctx, assignment.TrainerId)
	queuePlanChangeIfCoachEdit(ctx, s.planQueuer, user.Id, &assignment.ClientId, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, assignment.ProgramId)

	s.logger.InfoContext(ctx, "Program assignment scheduled",
		zap.String("assignment_id", assignment.Id.String()),
		zap.Int("session_count", len(sessions)))

	trainingMaxes, err := s.programRepo.GetTrainingMaxes(ctx, assignment.Id)
	if err != nil {
		return nil, err
	}

	return dtos.ToProgramAssignmentDTO(assignment, len(sessions), trainingMaxes), nil
}

// RescheduleSession moves a still-planned session to a new date. Callable by
// the owning client (self-adjust, "reschedule freely") or the assignment's
// trainer with an active contract, mirroring Schedule's ownership rule.
func (s *ProgramService) RescheduleSession(
	ctx context.Context,
	cmd *commands.RescheduleSessionCommand) (*dtos.ScheduledSessionDto, error) {

	s.logger.InfoContext(ctx, "Rescheduling session", zap.String("session_id", cmd.SessionId.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	session, err := s.programRepo.GetScheduledSession(ctx, cmd.SessionId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch session for reschedule",
			zap.String("session_id", cmd.SessionId.String()),
			zap.Error(err))
		return nil, err
	}

	if user.Id != session.ClientId {
		hasContract, err := s.contractRepo.HasActiveContract(ctx, session.ClientId, user.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to check contract for reschedule", zap.Error(err))
			return nil, err
		}
		if !hasContract || user.Id != session.TrainerId {
			return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
		}
	}

	assignment, err := s.programRepo.GetAssignment(ctx, session.AssignmentId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch assignment for reschedule",
			zap.String("assignment_id", session.AssignmentId.String()),
			zap.Error(err))
		return nil, err
	}

	loc, err := time.LoadLocation(assignment.ClientTimezone)
	if err != nil {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_timezone", map[string]interface{}{"timezone": assignment.ClientTimezone})
	}
	newDate := time.Date(cmd.NewDate.Year(), cmd.NewDate.Month(), cmd.NewDate.Day(), 0, 0, 0, 0, loc)

	hasConflict, err := s.programRepo.HasPlannedSessionOnDate(ctx, session.AssignmentId, newDate, session.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check session date conflict", zap.Error(err))
		return nil, err
	}
	if hasConflict {
		return nil, apperrors.NewConflictError(apperrors.ErrSessionDateConflict, "session_already_scheduled_on_date")
	}

	if err := session.Reschedule(newDate); err != nil {
		s.logger.ErrorContext(ctx, "Failed to reschedule session entity",
			zap.String("session_id", session.Id.String()),
			zap.Error(err))
		return nil, TranslateError(ctx, err)
	}

	if err := s.programRepo.UpdateScheduledSession(ctx, session); err != nil {
		s.logger.ErrorContext(ctx, "Failed to persist rescheduled session",
			zap.String("session_id", session.Id.String()),
			zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id, session.ClientId, session.TrainerId), SyncPrograms)
	s.dashboardCache.InvalidateForTrainer(ctx, session.TrainerId)
	queuePlanChangeIfCoachEdit(ctx, s.planQueuer, user.Id, &session.ClientId, repositories.PlanChangeUpdated, repositories.PlanSubjectRoutine, session.RoutineId)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: session.ClientId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionUpdated,
		ResourceType:  valueobjects.ActivityResourceProgram,
		ResourceId:    session.Id,
		Summary:       "Session rescheduled",
	})

	s.logger.InfoContext(ctx, "Session rescheduled successfully",
		zap.String("session_id", session.Id.String()),
		zap.Time("new_date", newDate))

	return dtos.ToScheduledSessionDTO(session), nil
}

// MoveScheduledWeekday shifts one training weekday of an active assignment to
// a different weekday for the rest of the block (e.g. Fri -> Sat), without
// changing which routine runs or how many training days exist. Callable by
// the owning client or the assignment's trainer with an active contract,
// mirroring Schedule's ownership rule. One-off single-occurrence moves remain
// covered by RescheduleSession.
func (s *ProgramService) MoveScheduledWeekday(
	ctx context.Context,
	cmd *commands.MoveScheduledWeekdayCommand) (*dtos.ProgramAssignmentDto, error) {

	s.logger.InfoContext(ctx, "Moving scheduled weekday",
		zap.String("assignment_id", cmd.AssignmentId.String()),
		zap.Int("from_weekday", int(cmd.FromWeekday)),
		zap.Int("to_weekday", int(cmd.ToWeekday)))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	assignment, err := s.programRepo.GetAssignment(ctx, cmd.AssignmentId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch assignment for weekday move",
			zap.String("assignment_id", cmd.AssignmentId.String()),
			zap.Error(err))
		return nil, err
	}

	if user.Id != assignment.ClientId {
		hasContract, err := s.contractRepo.HasActiveContract(ctx, assignment.ClientId, user.Id)
		if err != nil {
			s.logger.ErrorContext(ctx, "Failed to check contract for weekday move", zap.Error(err))
			return nil, err
		}
		if !hasContract || user.Id != assignment.TrainerId {
			return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
		}
	}

	program, err := s.programRepo.Get(ctx, assignment.ProgramId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch program for weekday move",
			zap.String("program_id", assignment.ProgramId.String()),
			zap.Error(err))
		return nil, err
	}

	if err := assignment.MoveTrainingDay(program.WeekTemplates, cmd.FromWeekday, cmd.ToWeekday); err != nil {
		s.logger.ErrorContext(ctx, "Failed to apply weekday move", zap.Error(err))
		return nil, err
	}

	loc, err := time.LoadLocation(assignment.ClientTimezone)
	if err != nil {
		return nil, apperrors.NewValidationError(apperrors.ErrInvalidRequestFormat, "invalid_timezone", map[string]interface{}{"timezone": assignment.ClientTimezone})
	}
	now := time.Now()
	today := time.Date(now.In(loc).Year(), now.In(loc).Month(), now.In(loc).Day(), 0, 0, 0, 0, loc)

	shiftedCount, err := s.programRepo.MoveScheduledWeekday(ctx, assignment, cmd.FromWeekday, cmd.ToWeekday, today)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to persist weekday move",
			zap.String("assignment_id", assignment.Id.String()),
			zap.Error(err))
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id, assignment.ClientId, assignment.TrainerId), SyncPrograms)
	s.dashboardCache.InvalidateForTrainer(ctx, assignment.TrainerId)
	queuePlanChangeIfCoachEdit(ctx, s.planQueuer, user.Id, &assignment.ClientId, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, assignment.ProgramId)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: assignment.ClientId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionUpdated,
		ResourceType:  valueobjects.ActivityResourceProgram,
		ResourceId:    assignment.Id,
		Summary:       "Training day moved",
	})

	s.logger.InfoContext(ctx, "Scheduled weekday moved successfully",
		zap.String("assignment_id", assignment.Id.String()),
		zap.Int("sessions_shifted", shiftedCount))

	trainingMaxes, err := s.programRepo.GetTrainingMaxes(ctx, assignment.Id)
	if err != nil {
		return nil, err
	}

	return dtos.ToProgramAssignmentDTO(assignment, shiftedCount, trainingMaxes), nil
}

// SetTrainingMaxes records the trainer's starting weight per (routine,
// exercise) pair for a program assignment, used client-side as the base for
// %1RM prescriptions. Trainer-only: unlike MoveScheduledWeekday, the client
// is never permitted to call this — training maxes are trainer-authored.
func (s *ProgramService) SetTrainingMaxes(
	ctx context.Context,
	cmd *commands.SetTrainingMaxesCommand) (*dtos.ProgramAssignmentDto, error) {

	s.logger.InfoContext(ctx, "Setting training maxes",
		zap.String("assignment_id", cmd.AssignmentId.String()),
		zap.Int("count", len(cmd.TrainingMaxes)))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	assignment, err := s.programRepo.GetAssignment(ctx, cmd.AssignmentId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch assignment for training maxes",
			zap.String("assignment_id", cmd.AssignmentId.String()),
			zap.Error(err))
		return nil, err
	}

	if user.Id != assignment.TrainerId {
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
	}
	// A former trainer keeps trainer_id on old assignments; only a trainer who
	// still coaches the client may change their prescriptions.
	hasContract, err := s.contractRepo.HasActiveContract(ctx, assignment.ClientId, user.Id)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to check contract for training maxes", zap.Error(err))
		return nil, err
	}
	if !hasContract {
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
	}

	trainingMaxInputs := make([]entities.TrainingMax, len(cmd.TrainingMaxes))
	for i, m := range cmd.TrainingMaxes {
		trainingMaxInputs[i] = entities.TrainingMax{
			RoutineId:          m.RoutineId,
			ExerciseTemplateId: m.ExerciseTemplateId,
			LoadInGrams:        m.LoadInGrams,
		}
	}

	if err := s.programRepo.UpsertTrainingMaxes(ctx, assignment.Id, trainingMaxInputs); err != nil {
		s.logger.ErrorContext(ctx, "Failed to upsert training maxes",
			zap.String("assignment_id", assignment.Id.String()),
			zap.Error(err))
		return nil, err
	}

	trainingMaxes, err := s.programRepo.GetTrainingMaxes(ctx, assignment.Id)
	if err != nil {
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id, assignment.ClientId, assignment.TrainerId), SyncPrograms)
	queuePlanChangeIfCoachEdit(ctx, s.planQueuer, user.Id, &assignment.ClientId, repositories.PlanChangeUpdated, repositories.PlanSubjectProgram, assignment.ProgramId)

	s.logger.InfoContext(ctx, "Training maxes set successfully",
		zap.String("assignment_id", assignment.Id.String()),
		zap.Int("count", len(trainingMaxes)))

	return dtos.ToProgramAssignmentDTO(assignment, 0, trainingMaxes), nil
}

// ListClientAssignments pages a client's program assignments, newest first.
// A trainer sees only the assignments they made for that client (including
// past ones, so no active contract is required to read history). A client may
// list only their own assignments, from every trainer.
func (s *ProgramService) ListClientAssignments(
	ctx context.Context,
	clientId uuid.UUID,
	page, pageSize int) (dtos.PaginatedResponse[dtos.ProgramAssignmentDto], error) {

	empty := dtos.PaginatedResponse[dtos.ProgramAssignmentDto]{}

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return empty, err
	}

	var trainerFilter *uuid.UUID
	switch {
	case user.Type == entities.TrainerAccount:
		trainerFilter = &user.Id
	case user.Id != clientId:
		return empty, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
	}

	assignments, total, err := s.programRepo.ListClientAssignments(ctx, clientId, trainerFilter, page, pageSize)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to list client program assignments",
			zap.String("client_id", clientId.String()),
			zap.Error(err))
		return empty, err
	}

	assignmentIds := make([]uuid.UUID, len(assignments))
	programIds := make([]uuid.UUID, len(assignments))
	for i := range assignments {
		assignmentIds[i] = assignments[i].Id
		programIds[i] = assignments[i].ProgramId
	}
	trainingMaxes, err := s.programRepo.GetTrainingMaxesForAssignments(ctx, assignmentIds)
	if err != nil {
		return empty, err
	}
	summaries, err := s.programRepo.GetProgramSummaries(ctx, programIds)
	if err != nil {
		return empty, err
	}

	items := dtos.ToProgramAssignmentDTOs(assignments, trainingMaxes)
	for i := range items {
		if summary, ok := summaries[items[i].ProgramId]; ok {
			items[i].ProgramTitle = summary.Title
			items[i].ProgramDurationWeeks = summary.DurationWeeks
		}
	}

	return dtos.NewPaginatedResponse(items, page, pageSize, total), nil
}

// ListAssignmentSessions returns one assignment's calendar, ordered by date.
// Readable by the assignment's trainer (no active contract needed, as for the
// assignment list) or by the owning client.
func (s *ProgramService) ListAssignmentSessions(
	ctx context.Context,
	assignmentId uuid.UUID) ([]dtos.ScheduledSessionDto, error) {

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	assignment, err := s.programRepo.GetAssignment(ctx, assignmentId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch assignment for session list",
			zap.String("assignment_id", assignmentId.String()),
			zap.Error(err))
		return nil, err
	}

	if user.Id != assignment.TrainerId && user.Id != assignment.ClientId {
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
	}

	sessions, err := s.programRepo.ListAssignmentSessions(ctx, assignmentId)
	if err != nil {
		return nil, err
	}
	return dtos.ToScheduledSessionDTOs(sessions), nil
}

// CancelAssignment ends a pending or active assignment and removes its
// still-planned sessions from the client's calendar; done sessions stay as
// history. Callable by the assignment's trainer (no active contract needed, so
// a trainer can clean up after a contract ends) or by the owning client.
func (s *ProgramService) CancelAssignment(
	ctx context.Context,
	assignmentId uuid.UUID) (*dtos.ProgramAssignmentDto, error) {

	s.logger.InfoContext(ctx, "Cancelling program assignment",
		zap.String("assignment_id", assignmentId.String()))

	user, err := s.current.Get(ctx)
	if err != nil {
		apperrors.LogError(ctx, s.logger, "Failed to get current user", err)
		return nil, err
	}

	assignment, err := s.programRepo.GetAssignment(ctx, assignmentId)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to fetch assignment for cancellation",
			zap.String("assignment_id", assignmentId.String()),
			zap.Error(err))
		return nil, err
	}

	if user.Id != assignment.TrainerId && user.Id != assignment.ClientId {
		return nil, apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
	}

	if err := assignment.Cancel(); err != nil {
		return nil, TranslateError(ctx, err)
	}

	removed, err := s.programRepo.CancelAssignment(ctx, assignment)
	if err != nil {
		return nil, err
	}

	_ = s.notificationSvc.SilentSync(ctx, programSyncAccountIds(user.Id, assignment.ClientId, assignment.TrainerId), SyncPrograms)
	s.dashboardCache.InvalidateForTrainer(ctx, assignment.TrainerId)

	recordActivity(ctx, s.activityRec, s.logger, &commands.RecordActivityCommand{
		SubjectUserId: assignment.ClientId,
		ActorId:       user.Id,
		ActorType:     user.Type,
		Action:        valueobjects.ActivityActionUpdated,
		ResourceType:  valueobjects.ActivityResourceProgram,
		ResourceId:    assignment.Id,
		Summary:       "Program cancelled",
	})

	s.logger.InfoContext(ctx, "Program assignment cancelled",
		zap.String("assignment_id", assignment.Id.String()),
		zap.Int("sessions_removed", removed))

	trainingMaxes, err := s.programRepo.GetTrainingMaxes(ctx, assignment.Id)
	if err != nil {
		return nil, err
	}

	return dtos.ToProgramAssignmentDTO(assignment, 0, trainingMaxes), nil
}

// distinctRoutineIds collects every distinct routine referenced by a routine
// day, across every week template, in first-seen order.
func distinctRoutineIds(weeks []entities.ProgramWeek) []uuid.UUID {
	seen := make(map[uuid.UUID]bool)
	ids := make([]uuid.UUID, 0)
	for wi := range weeks {
		week := &weeks[wi]
		for di := range week.Days {
			day := &week.Days[di]
			if day.SlotType != entities.ProgramDaySlotRoutine || day.RoutineId == nil {
				continue
			}
			if seen[*day.RoutineId] {
				continue
			}
			seen[*day.RoutineId] = true
			ids = append(ids, *day.RoutineId)
		}
	}
	return ids
}

// programWeeksToCommands converts entity week templates into construction
// commands for entities.NewProgram/Update, remapping each routine day's
// RoutineId through routineIdMap when provided (nil = no remap, used when
// duplicating a program in place without touching its routines).
func programWeeksToCommands(weeks []entities.ProgramWeek, routineIdMap map[uuid.UUID]uuid.UUID) []commands.ProgramWeekCommand {
	result := make([]commands.ProgramWeekCommand, 0, len(weeks))
	for wi := range weeks {
		week := &weeks[wi]
		days := make([]commands.ProgramDayCommand, 0, len(week.Days))
		for di := range week.Days {
			day := &week.Days[di]
			routineId := day.RoutineId
			if routineId != nil && routineIdMap != nil {
				if mapped, ok := routineIdMap[*routineId]; ok {
					routineId = &mapped
				}
			}
			days = append(days, commands.ProgramDayCommand{
				Weekday:   int(day.Weekday),
				SlotType:  string(day.SlotType),
				RoutineId: routineId,
				Notes:     day.Notes,
			})
		}
		result = append(result, commands.ProgramWeekCommand{
			Label:               week.Label,
			LoadModifierPercent: week.LoadModifierPercent,
			IsDeload:            week.IsDeload,
			Days:                days,
		})
	}
	return result
}

// routineToExerciseCommands converts a routine's exercises/sets into create
// commands so the routine can be deep-copied via entities.NewRoutine.
func routineToExerciseCommands(routine *entities.Routine) []commands.CreateExerciseCommand {
	exerciseCommands := make([]commands.CreateExerciseCommand, len(routine.Exercises))
	for i := range routine.Exercises {
		exercise := &routine.Exercises[i]
		setCommands := make([]commands.CreateSetCommand, len(exercise.Sets))
		for j := range exercise.Sets {
			set := &exercise.Sets[j]

			var loadGrams *int
			if set.LoadInGrams != nil {
				v := int(*set.LoadInGrams)
				loadGrams = &v
			}
			var distanceMillimeters *int
			if set.DistanceInMillimeters != nil {
				v := int(*set.DistanceInMillimeters)
				distanceMillimeters = &v
			}
			var rpe *int
			if set.RPE != nil {
				v := int(*set.RPE)
				rpe = &v
			}

			var prescribedWeightGrams *int
			if set.PrescribedWeightInGrams != nil {
				v := int(*set.PrescribedWeightInGrams)
				prescribedWeightGrams = &v
			}
			prescriptionTargetType := string(set.PrescriptionTargetType)

			setCommands[j] = commands.CreateSetCommand{
				Index:               set.Index,
				Type:                string(set.Type),
				ExerciseId:          exercise.Id,
				LoadGrams:           loadGrams,
				Reps:                set.Reps,
				DistanceMillimeters: distanceMillimeters,
				DurationSeconds:     set.DurationInSeconds,
				RPE:                 rpe,

				PrescriptionTargetType: &prescriptionTargetType,
				PrescribedWeightGrams:  prescribedWeightGrams,
				PrescribedMinReps:      set.PrescribedMinReps,
				PrescribedMaxReps:      set.PrescribedMaxReps,
				PrescribedPercent1RM:   set.PrescribedPercent1RM,
			}
		}

		exerciseCommands[i] = commands.CreateExerciseCommand{
			Index:              exercise.Index,
			Title:              exercise.Title,
			Notes:              exercise.Notes,
			RestSeconds:        exercise.RestSeconds,
			ExerciseTemplateId: exercise.ExerciseTemplateId,
			Sets:               setCommands,
		}
	}
	return exerciseCommands
}

// programSyncAccountIds returns the distinct accounts whose devices must
// re-sync after a program/assignment/session mutation: the user who made the
// change plus every other id passed in (trainer, client), deduplicated and
// with uuid.Nil dropped. Mirrors routineSyncAccountIds' rationale: without
// notifying both parties, one side only re-syncs on its next full poll.
func programSyncAccountIds(actorId uuid.UUID, ids ...uuid.UUID) uuid.UUIDs {
	result := uuid.UUIDs{}
	seen := make(map[uuid.UUID]bool)
	add := func(id uuid.UUID) {
		if id == uuid.Nil || seen[id] {
			return
		}
		seen[id] = true
		result = append(result, id)
	}

	add(actorId)
	for _, id := range ids {
		add(id)
	}

	return result
}

// uuidOrNil returns *id, or uuid.Nil if id is nil, so an optional client id
// can be passed straight into programSyncAccountIds (which drops uuid.Nil).
func uuidOrNil(id *uuid.UUID) uuid.UUID {
	if id == nil {
		return uuid.Nil
	}
	return *id
}

// verifyProgramOwnership allows the authoring trainer or the owning client (of a
// private copy) to access a program; everyone else is forbidden.
func verifyProgramOwnership(user *shared.CurrentUser, program *entities.Program) error {
	if program.CreatedBy == user.Id {
		return nil
	}
	if !program.IsTemplate() && *program.UserId == user.Id {
		return nil
	}
	return apperrors.NewForbiddenError(apperrors.ErrUnauthorizedProgramAccess, "unauthorized_program_access")
}
