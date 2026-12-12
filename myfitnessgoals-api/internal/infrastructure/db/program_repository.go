package db

import (
	"context"
	"errors"
	"time"

	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GormProgramRepository struct {
	db     *gorm.DB
	logger logging.UnifiedLogger
}

func NewProgramRepository(db *gorm.DB, logger logging.UnifiedLogger) repositories.ProgramRepository {
	return &GormProgramRepository{db: db, logger: logger}
}

func (repo *GormProgramRepository) Create(ctx context.Context, program *entities.Program) error {
	dbProgram := toDbProgram(program)

	if err := repo.db.WithContext(ctx).Create(dbProgram).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to create program",
			zap.String("program_id", program.Id.String()),
			zap.String("title", program.Title),
			zap.Error(err))
		return err
	}

	return nil
}

func (repo *GormProgramRepository) Get(ctx context.Context, id uuid.UUID) (*entities.Program, error) {
	var dbProgram Program

	if err := repo.db.WithContext(ctx).
		Preload("WeekTemplates", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("week_index ASC")
		}).
		Preload("WeekTemplates.Days", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("weekday ASC")
		}).
		Where("id = ?", id).
		First(&dbProgram).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(apperrors.ErrProgramNotFound, "program_not_found")
		}
		repo.logger.ErrorContext(ctx, "Failed to get program",
			zap.String("program_id", id.String()),
			zap.Error(err))
		return nil, err
	}

	return toProgram(&dbProgram), nil
}

func (repo *GormProgramRepository) Update(ctx context.Context, program *entities.Program) error {
	dbProgram := toDbProgram(program)

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Update the program's own fields.
		if err := tx.Model(&Program{}).Where("id = ?", dbProgram.Id).Updates(map[string]interface{}{
			"title":          dbProgram.Title,
			"description":    dbProgram.Description,
			"user_id":        dbProgram.UserId,
			"duration_weeks": dbProgram.DurationWeeks,
			"updated_at":     dbProgram.UpdatedAt,
		}).Error; err != nil {
			return err
		}

		// 2. Replace week templates: drop existing weeks (and their days, since
		// there's no DB-level cascade) then insert the new ordered set.
		var oldWeekIds []uuid.UUID
		if err := tx.Model(&ProgramWeek{}).Where("program_id = ?", dbProgram.Id).Pluck("id", &oldWeekIds).Error; err != nil {
			return err
		}
		if len(oldWeekIds) > 0 {
			if err := tx.Where("program_week_id IN ?", oldWeekIds).Delete(&ProgramDay{}).Error; err != nil {
				return err
			}
			if err := tx.Where("program_id = ?", dbProgram.Id).Delete(&ProgramWeek{}).Error; err != nil {
				return err
			}
		}

		if len(dbProgram.WeekTemplates) > 0 {
			if err := tx.Create(&dbProgram.WeekTemplates).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update program",
			zap.String("program_id", program.Id.String()),
			zap.Error(err))
	}
	return err
}

func (repo *GormProgramRepository) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Program{}).Where("id = ? AND deleted_at IS NULL", id).
			Update("deleted_at", now).Error; err != nil {
			return err
		}

		var weekIds []uuid.UUID
		if err := tx.Model(&ProgramWeek{}).Where("program_id = ? AND deleted_at IS NULL", id).Pluck("id", &weekIds).Error; err != nil {
			return err
		}
		if err := tx.Model(&ProgramWeek{}).Where("program_id = ? AND deleted_at IS NULL", id).
			Update("deleted_at", now).Error; err != nil {
			return err
		}
		if len(weekIds) > 0 {
			if err := tx.Model(&ProgramDay{}).Where("program_week_id IN ? AND deleted_at IS NULL", weekIds).
				Update("deleted_at", now).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to delete program",
			zap.String("program_id", id.String()),
			zap.Error(err))
	}
	return err
}

func (repo *GormProgramRepository) GetAssignment(ctx context.Context, id uuid.UUID) (*entities.ProgramAssignment, error) {
	var dbAssignment ProgramAssignment
	if err := repo.db.WithContext(ctx).Where("id = ?", id).First(&dbAssignment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(apperrors.ErrProgramAssignmentNotFound, "program_assignment_not_found")
		}
		repo.logger.ErrorContext(ctx, "Failed to get program assignment",
			zap.String("assignment_id", id.String()),
			zap.Error(err))
		return nil, err
	}
	return toProgramAssignment(&dbAssignment), nil
}

func (repo *GormProgramRepository) ListClientAssignments(
	ctx context.Context,
	clientId uuid.UUID,
	trainerId *uuid.UUID,
	page, pageSize int) ([]entities.ProgramAssignment, int64, error) {

	q := repo.db.WithContext(ctx).Model(&ProgramAssignment{}).
		Where("client_id = ? AND deleted_at IS NULL", clientId)
	if trainerId != nil {
		q = q.Where("trainer_id = ?", *trainerId)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to count client program assignments",
			zap.String("client_id", clientId.String()),
			zap.Error(err))
		return nil, 0, err
	}

	var rows []ProgramAssignment
	if err := q.Order("created_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list client program assignments",
			zap.String("client_id", clientId.String()),
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}
	return toProgramAssignments(rows), total, nil
}

func (repo *GormProgramRepository) GetProgramSummaries(ctx context.Context, programIds []uuid.UUID) (map[uuid.UUID]repositories.ProgramSummary, error) {
	result := make(map[uuid.UUID]repositories.ProgramSummary, len(programIds))
	if len(programIds) == 0 {
		return result, nil
	}

	type summaryRow struct {
		Id            uuid.UUID
		Title         string
		DurationWeeks int
	}
	var rows []summaryRow
	if err := repo.db.WithContext(ctx).
		Raw(`SELECT id, title, duration_weeks FROM programs WHERE id IN ?`, programIds).
		Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get program summaries",
			zap.Int("count", len(programIds)),
			zap.Error(err))
		return nil, err
	}

	for _, r := range rows {
		result[r.Id] = repositories.ProgramSummary{Title: r.Title, DurationWeeks: r.DurationWeeks}
	}
	return result, nil
}

func (repo *GormProgramRepository) ListAssignmentSessions(ctx context.Context, assignmentId uuid.UUID) ([]entities.ScheduledSession, error) {
	var rows []ScheduledSession
	if err := repo.db.WithContext(ctx).
		Where("assignment_id = ? AND deleted_at IS NULL", assignmentId).
		Order("scheduled_date ASC, id ASC").
		Find(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list assignment sessions",
			zap.String("assignment_id", assignmentId.String()),
			zap.Error(err))
		return nil, err
	}
	return toScheduledSessions(rows), nil
}

func (repo *GormProgramRepository) HasActiveAssignmentForProgram(ctx context.Context, programId uuid.UUID) (bool, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&ProgramAssignment{}).
		Where("program_id = ? AND status = ? AND deleted_at IS NULL", programId, string(entities.ProgramAssignmentActive)).
		Limit(1).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check active assignment for program",
			zap.String("program_id", programId.String()),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

func (repo *GormProgramRepository) HasOpenAssignmentForProgram(ctx context.Context, programId uuid.UUID) (bool, error) {
	var count int64
	if err := repo.db.WithContext(ctx).Model(&ProgramAssignment{}).
		Where("program_id = ? AND status IN ? AND deleted_at IS NULL", programId,
			[]string{string(entities.ProgramAssignmentActive), string(entities.ProgramAssignmentPendingSelection)}).
		Limit(1).
		Count(&count).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check open assignment for program",
			zap.String("program_id", programId.String()),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

func (repo *GormProgramRepository) CancelAssignment(ctx context.Context, assignment *entities.ProgramAssignment) (int, error) {
	removed := 0

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Guard against a concurrent cancel or a block that just completed.
		res := tx.Model(&ProgramAssignment{}).
			Where("id = ? AND status IN ?", assignment.Id, []string{
				string(entities.ProgramAssignmentPendingSelection),
				string(entities.ProgramAssignmentActive),
			}).
			Updates(map[string]interface{}{
				"status":     string(assignment.Status),
				"updated_at": assignment.UpdatedAt,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return apperrors.NewConflictError(apperrors.ErrProgramAssignmentNotCancellable, "program_assignment_not_cancellable")
		}

		// Soft-delete (not hard-delete) so the deleted pass of mobile sync tells
		// devices to drop the sessions from their calendar.
		now := time.Now().UTC()
		sessions := tx.Model(&ScheduledSession{}).
			Where("assignment_id = ? AND status = ? AND deleted_at IS NULL",
				assignment.Id, string(entities.ScheduledSessionPlanned)).
			Updates(map[string]interface{}{
				"deleted_at": now,
				"updated_at": now,
			})
		if sessions.Error != nil {
			return sessions.Error
		}
		removed = int(sessions.RowsAffected)
		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to cancel program assignment",
			zap.String("assignment_id", assignment.Id.String()),
			zap.Error(err))
	}
	return removed, err
}

func (repo *GormProgramRepository) CompleteFinishedAssignments(ctx context.Context, now time.Time) ([]entities.ProgramAssignment, error) {
	type completedRow struct {
		Id        uuid.UUID
		ClientId  uuid.UUID
		TrainerId uuid.UUID
	}
	var rows []completedRow

	// A session dated today or later (in the client's own timezone) keeps the
	// block running. Missed sessions don't: they stay completable as catch-up
	// after the program is marked completed.
	if err := repo.db.WithContext(ctx).Raw(`
		UPDATE program_assignments pa
		SET status = ?, updated_at = ?
		WHERE pa.status = ?
		  AND pa.deleted_at IS NULL
		  AND NOT EXISTS (
		      SELECT 1 FROM scheduled_sessions ss
		      WHERE ss.assignment_id = pa.id
		        AND ss.deleted_at IS NULL
		        AND ss.scheduled_date >= (?::timestamptz AT TIME ZONE COALESCE(pa.client_timezone, 'UTC'))::date
		  )
		RETURNING pa.id, pa.client_id, pa.trainer_id
	`, string(entities.ProgramAssignmentCompleted), now, string(entities.ProgramAssignmentActive), now).
		Scan(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to complete finished program assignments",
			zap.Time("now", now),
			zap.Error(err))
		return nil, err
	}

	result := make([]entities.ProgramAssignment, len(rows))
	for i, r := range rows {
		result[i] = entities.ProgramAssignment{
			Id:        r.Id,
			ClientId:  r.ClientId,
			TrainerId: r.TrainerId,
			Status:    entities.ProgramAssignmentCompleted,
			UpdatedAt: now,
		}
	}
	return result, nil
}

func (repo *GormProgramRepository) ScheduleBlock(
	ctx context.Context,
	assignment *entities.ProgramAssignment,
	sessions []*entities.ScheduledSession) error {

	dbAssignment := toDbProgramAssignment(assignment)

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Idempotency: only a still-pending assignment transitions to active. A
		// concurrent/duplicate schedule affects 0 rows and is rejected.
		res := tx.Model(&ProgramAssignment{}).
			Where("id = ? AND status = ?", dbAssignment.Id, string(entities.ProgramAssignmentPendingSelection)).
			Updates(map[string]interface{}{
				"start_date":      dbAssignment.StartDate,
				"client_timezone": dbAssignment.ClientTimezone,
				"status":          dbAssignment.Status,
				"updated_at":      dbAssignment.UpdatedAt,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return apperrors.NewConflictError(apperrors.ErrProgramAlreadyScheduled, "program_already_scheduled")
		}

		if len(sessions) > 0 {
			dbSessions := make([]*ScheduledSession, 0, len(sessions))
			for _, s := range sessions {
				dbSessions = append(dbSessions, toDbScheduledSession(s))
			}
			if err := tx.Create(&dbSessions).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to schedule program block",
			zap.String("assignment_id", assignment.Id.String()),
			zap.Int("session_count", len(sessions)),
			zap.Error(err))
	}
	return err
}

func (repo *GormProgramRepository) GetScheduledSession(ctx context.Context, id uuid.UUID) (*entities.ScheduledSession, error) {
	var dbSession ScheduledSession
	if err := repo.db.WithContext(ctx).Where("id = ?", id).First(&dbSession).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NewNotFoundError(apperrors.ErrScheduledSessionNotFound, "scheduled_session_not_found")
		}
		repo.logger.ErrorContext(ctx, "Failed to get scheduled session",
			zap.String("session_id", id.String()),
			zap.Error(err))
		return nil, err
	}
	return toScheduledSession(&dbSession), nil
}

func (repo *GormProgramRepository) UpdateScheduledSession(ctx context.Context, session *entities.ScheduledSession) error {
	dbSession := toDbScheduledSession(session)

	if err := repo.db.WithContext(ctx).Model(&ScheduledSession{}).Where("id = ?", dbSession.Id).Updates(map[string]interface{}{
		"scheduled_date":       dbSession.ScheduledDate,
		"status":               dbSession.Status,
		"completed_workout_id": dbSession.CompletedWorkoutId,
		"original_date":        dbSession.OriginalDate,
		"reminder_sent_at":     dbSession.ReminderSentAt,
		"updated_at":           dbSession.UpdatedAt,
	}).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to update scheduled session",
			zap.String("session_id", session.Id.String()),
			zap.Error(err))
		return err
	}
	return nil
}

func (repo *GormProgramRepository) HasPlannedSessionOnDate(ctx context.Context, assignmentId uuid.UUID, date time.Time, excludeSessionId uuid.UUID) (bool, error) {
	var count int64
	err := repo.db.WithContext(ctx).Model(&ScheduledSession{}).
		Where("assignment_id = ? AND scheduled_date = ? AND status = ? AND id != ? AND deleted_at IS NULL",
			assignmentId, date, string(entities.ScheduledSessionPlanned), excludeSessionId).
		Count(&count).Error
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to check scheduled session date conflict",
			zap.String("assignment_id", assignmentId.String()),
			zap.Time("date", date),
			zap.Error(err))
		return false, err
	}
	return count > 0, nil
}

// MoveScheduledWeekday atomically persists the assignment's updated
// WeekdayOverrides and shifts every still-planned session on fromWeekday
// (scheduled on or after notBefore) to toWeekday, clearing reminder_sent_at so
// the reminder cron reconsiders each session against its new date. Sessions
// before notBefore (history — done or missed) are left untouched. Rejects the
// whole move (all-or-nothing) if any target date is already occupied by
// another planned session in the assignment — e.g. one left over from an
// earlier single-session reschedule that the template-level check in
// entities.ProgramAssignment.MoveTrainingDay can't see. Returns the number of
// sessions shifted.
func (repo *GormProgramRepository) MoveScheduledWeekday(
	ctx context.Context,
	assignment *entities.ProgramAssignment,
	fromWeekday, toWeekday time.Weekday,
	notBefore time.Time,
) (int, error) {
	dbAssignment := toDbProgramAssignment(assignment)
	shiftedCount := 0

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dbSessions []ScheduledSession
		if err := tx.Where("assignment_id = ? AND status = ? AND scheduled_date >= ? AND deleted_at IS NULL",
			assignment.Id, string(entities.ScheduledSessionPlanned), notBefore).
			Find(&dbSessions).Error; err != nil {
			return err
		}

		delta := int(toWeekday) - int(fromWeekday)
		type plannedShift struct {
			id      uuid.UUID
			newDate time.Time
		}
		shifts := make([]plannedShift, 0, len(dbSessions))
		for i := range dbSessions {
			s := &dbSessions[i]
			if s.ScheduledDate.Weekday() != fromWeekday {
				continue
			}
			newDate := s.ScheduledDate.AddDate(0, 0, delta)
			// Moving to an earlier weekday can land this week's session on a day
			// that has already passed; leave that one in place instead of
			// creating a session that is missed the moment it's moved.
			if civilDate(newDate).Before(civilDate(notBefore)) {
				continue
			}
			shifts = append(shifts, plannedShift{id: s.Id, newDate: newDate})
		}

		for _, sh := range shifts {
			var count int64
			if err := tx.Model(&ScheduledSession{}).
				Where("assignment_id = ? AND scheduled_date = ? AND status = ? AND id != ? AND deleted_at IS NULL",
					assignment.Id, sh.newDate, string(entities.ScheduledSessionPlanned), sh.id).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return apperrors.NewConflictError(apperrors.ErrSessionDateConflict, "session_already_scheduled_on_date")
			}
		}

		if err := tx.Model(&ProgramAssignment{}).Where("id = ?", dbAssignment.Id).Updates(map[string]interface{}{
			"weekday_overrides": dbAssignment.WeekdayOverrides,
			"updated_at":        dbAssignment.UpdatedAt,
		}).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		for _, sh := range shifts {
			if err := tx.Model(&ScheduledSession{}).Where("id = ?", sh.id).Updates(map[string]interface{}{
				"scheduled_date":   sh.newDate,
				"reminder_sent_at": nil,
				"updated_at":       now,
			}).Error; err != nil {
				return err
			}
			shiftedCount++
		}
		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to move scheduled weekday",
			zap.String("assignment_id", assignment.Id.String()),
			zap.Error(err))
	}
	return shiftedCount, err
}

// UpsertTrainingMaxes inserts or updates the load for each (routine,
// exercise) pair on the assignment, keyed on the table's 3-column unique
// constraint.
func (repo *GormProgramRepository) UpsertTrainingMaxes(ctx context.Context, assignmentId uuid.UUID, maxes []entities.TrainingMax) error {
	if len(maxes) == 0 {
		return nil
	}

	rows := make([]ProgramAssignmentTrainingMax, len(maxes))
	for i, m := range maxes {
		rows[i] = ProgramAssignmentTrainingMax{
			Id:                  uuid.New(),
			ProgramAssignmentId: assignmentId,
			RoutineId:           m.RoutineId,
			ExerciseTemplateId:  m.ExerciseTemplateId,
			LoadInGrams:         m.LoadInGrams,
		}
	}

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "program_assignment_id"}, {Name: "routine_id"}, {Name: "exercise_template_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"load_in_grams", "updated_at"}),
		}).Create(&rows).Error; err != nil {
			return err
		}
		return tx.Model(&ProgramAssignment{}).
			Where("id = ?", assignmentId).
			Update("updated_at", time.Now().UTC()).Error
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to upsert training maxes",
			zap.String("assignment_id", assignmentId.String()),
			zap.Int("count", len(maxes)),
			zap.Error(err))
	}
	return err
}

func (repo *GormProgramRepository) GetTrainingMaxes(ctx context.Context, assignmentId uuid.UUID) ([]entities.TrainingMax, error) {
	var dbMaxes []ProgramAssignmentTrainingMax
	if err := repo.db.WithContext(ctx).
		Where("program_assignment_id = ?", assignmentId).
		Find(&dbMaxes).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get training maxes",
			zap.String("assignment_id", assignmentId.String()),
			zap.Error(err))
		return nil, err
	}
	return toTrainingMaxes(dbMaxes), nil
}

func (repo *GormProgramRepository) GetTrainingMaxesForAssignments(ctx context.Context, assignmentIds []uuid.UUID) (map[uuid.UUID][]entities.TrainingMax, error) {
	result := make(map[uuid.UUID][]entities.TrainingMax, len(assignmentIds))
	if len(assignmentIds) == 0 {
		return result, nil
	}

	var dbMaxes []ProgramAssignmentTrainingMax
	if err := repo.db.WithContext(ctx).
		Where("program_assignment_id IN ?", assignmentIds).
		Find(&dbMaxes).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get training maxes for assignments",
			zap.Int("assignment_count", len(assignmentIds)),
			zap.Error(err))
		return nil, err
	}

	for i := range dbMaxes {
		id := dbMaxes[i].ProgramAssignmentId
		result[id] = append(result[id], toTrainingMax(&dbMaxes[i]))
	}
	return result, nil
}

// ListSessionsNeedingReminder finds planned, not-yet-reminded sessions
// scheduled for "tomorrow" in each session's own assignment's client
// timezone, relative to now.
func (repo *GormProgramRepository) ListSessionsNeedingReminder(ctx context.Context, now time.Time) ([]entities.ScheduledSession, error) {
	var dbSessions []ScheduledSession
	err := repo.db.WithContext(ctx).
		Table("scheduled_sessions AS ss").
		Select("ss.*").
		Joins("JOIN program_assignments AS pa ON pa.id = ss.assignment_id").
		Where("ss.status = ? AND ss.reminder_sent_at IS NULL AND ss.deleted_at IS NULL", string(entities.ScheduledSessionPlanned)).
		Where("ss.scheduled_date = ((?::timestamptz AT TIME ZONE pa.client_timezone)::date + 1)", now).
		Find(&dbSessions).Error
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to list sessions needing reminder",
			zap.Time("now", now),
			zap.Error(err))
		return nil, err
	}
	return toScheduledSessions(dbSessions), nil
}

// MarkSessionsReminded stamps reminder_sent_at so a later cron run never
// double-notifies the same session.
func (repo *GormProgramRepository) MarkSessionsReminded(ctx context.Context, sessionIds []uuid.UUID, sentAt time.Time) error {
	if len(sessionIds) == 0 {
		return nil
	}
	if err := repo.db.WithContext(ctx).Model(&ScheduledSession{}).
		Where("id IN ?", sessionIds).
		Update("reminder_sent_at", sentAt).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to mark sessions reminded",
			zap.Int("count", len(sessionIds)),
			zap.Error(err))
		return err
	}
	return nil
}

// applyKeysetSync builds the keyset-paginated sync query: ownership + deleted
// filter + a composite (updated_at, id) cursor so a batch of rows sharing
// updated_at is never skipped at a page boundary.
func applyKeysetSync(q *gorm.DB, updatedAt time.Time, lastId *uuid.UUID, isDeleted *bool, ownershipCol string, userId uuid.UUID, chunk int) *gorm.DB {
	q = q.Where(ownershipCol+" = ?", userId)

	if isDeleted != nil && *isDeleted {
		q = q.Where("deleted_at IS NOT NULL")
	} else {
		q = q.Where("deleted_at IS NULL")
	}

	if lastId != nil {
		q = q.Where("(updated_at > ? OR (updated_at = ? AND id > ?))", updatedAt, updatedAt, *lastId)
	} else {
		q = q.Where("updated_at > ?", updatedAt)
	}

	return q.Order("updated_at ASC, id ASC").Limit(chunk)
}

func syncOwnershipColumn(userType string) string {
	if userType == "trainer" {
		return "trainer_id"
	}
	return "client_id"
}

func (repo *GormProgramRepository) SyncAssignments(
	ctx context.Context,
	updatedAt time.Time,
	lastId *uuid.UUID,
	chunk int,
	isDeleted *bool,
	userId uuid.UUID,
	userType string) ([]entities.ProgramAssignment, error) {

	var rows []ProgramAssignment
	q := applyKeysetSync(repo.db.WithContext(ctx).Model(&ProgramAssignment{}), updatedAt, lastId, isDeleted, syncOwnershipColumn(userType), userId, chunk)
	if err := q.Find(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync program assignments",
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, err
	}
	return toProgramAssignments(rows), nil
}

func (repo *GormProgramRepository) SyncScheduledSessions(
	ctx context.Context,
	updatedAt time.Time,
	lastId *uuid.UUID,
	chunk int,
	isDeleted *bool,
	userId uuid.UUID,
	userType string) ([]entities.ScheduledSession, error) {

	var rows []ScheduledSession
	q := applyKeysetSync(repo.db.WithContext(ctx).Model(&ScheduledSession{}), updatedAt, lastId, isDeleted, syncOwnershipColumn(userType), userId, chunk)
	if err := q.Find(&rows).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to sync scheduled sessions",
			zap.String("user_id", userId.String()),
			zap.Error(err))
		return nil, err
	}
	return toScheduledSessions(rows), nil
}

func (repo *GormProgramRepository) AssignCopy(
	ctx context.Context,
	programCopy *entities.Program,
	routineCopies []*entities.Routine,
	assignment *entities.ProgramAssignment) error {

	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Client-owned routine copies (with their exercises/sets), inserted as
		// one batch instead of one round trip per routine.
		if len(routineCopies) > 0 {
			dbRoutines := make([]*Routine, len(routineCopies))
			for i, rc := range routineCopies {
				dbRoutines[i] = toDbRoutine(rc)
			}
			if err := tx.Create(&dbRoutines).Error; err != nil {
				return err
			}
		}
		// 2. Client-owned program copy (with week templates/days).
		if err := tx.Create(toDbProgram(programCopy)).Error; err != nil {
			return err
		}
		// 3. The assignment record.
		if err := tx.Create(toDbProgramAssignment(assignment)).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to assign program copy",
			zap.String("program_copy_id", programCopy.Id.String()),
			zap.String("client_id", assignment.ClientId.String()),
			zap.Error(err))
	}
	return err
}

func (repo *GormProgramRepository) GetPaginated(
	ctx context.Context,
	userId uuid.UUID,
	userType string,
	page, pageSize int,
	search string) ([]entities.Program, int64, error) {

	var dbPrograms []Program

	builder := NewQueryBuilder(repo.db.WithContext(ctx))

	// Trainers browse their reusable master templates (user_id IS NULL, i.e.
	// entities.Program.IsTemplate()) — this is the program library, not a feed
	// of every per-client assigned copy, which would otherwise duplicate one
	// master N times across N clients. Clients see their own assigned copies.
	// Keep this predicate in sync with Program.IsTemplate()'s definition.
	if userType == "trainer" {
		builder.db = builder.db.Where("created_by = ? AND user_id IS NULL", userId)
	} else {
		builder.db = builder.db.Where("user_id = ?", userId)
	}

	isDeleted := false
	builder.IsDeleted(&isDeleted, "")

	if search != "" {
		builder.db = builder.db.Where("title ILIKE ?", "%"+search+"%")
	}

	paginationInfo, err := builder.GetPaginationInfo(&Program{})
	if err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get pagination info for programs",
			zap.String("user_id", userId.String()),
			zap.String("user_type", userType),
			zap.Error(err))
		return nil, 0, err
	}

	if err := builder.
		Paginate(page, pageSize).
		db.
		Preload("WeekTemplates", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("week_index ASC")
		}).
		Preload("WeekTemplates.Days", func(db *gorm.DB) *gorm.DB {
			return db.Where("deleted_at IS NULL").Order("weekday ASC")
		}).
		Order("created_at DESC").
		Find(&dbPrograms).Error; err != nil {
		repo.logger.ErrorContext(ctx, "Failed to get paginated programs",
			zap.String("user_id", userId.String()),
			zap.String("user_type", userType),
			zap.Int("page", page),
			zap.Int("page_size", pageSize),
			zap.Error(err))
		return nil, 0, err
	}

	return toPrograms(dbPrograms), paginationInfo.TotalItems, nil
}

// civilDate drops the time and location, keeping only the calendar date.
// scheduled_date is a Postgres DATE (read back as UTC midnight) while
// "today" is computed in the client's timezone, so the two can only be
// compared by their year/month/day.
func civilDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
