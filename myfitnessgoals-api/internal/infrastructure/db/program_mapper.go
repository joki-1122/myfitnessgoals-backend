package db

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"myfitnessgoals-api/internal/domain/entities"
)

var errInvalidWeekdayKey = errors.New("invalid weekday key")

// overridesToJSON encodes the client's weekday-override map as a JSON object
// string (keys are the original weekday as a string, since JSON object keys
// must be strings), or nil when there are no overrides.
func overridesToJSON(overrides map[time.Weekday]time.Weekday) *string {
	if len(overrides) == 0 {
		return nil
	}
	raw := make(map[string]int, len(overrides))
	for from, to := range overrides {
		raw[weekdayKey(from)] = int(to)
	}
	bytes, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	str := string(bytes)
	return &str
}

// overridesFromJSON decodes the JSON object string produced by overridesToJSON.
func overridesFromJSON(raw *string) map[time.Weekday]time.Weekday {
	if raw == nil || *raw == "" {
		return nil
	}
	var decoded map[string]int
	if err := json.Unmarshal([]byte(*raw), &decoded); err != nil {
		return nil
	}
	overrides := make(map[time.Weekday]time.Weekday, len(decoded))
	for key, to := range decoded {
		from, err := parseWeekdayKey(key)
		if err != nil {
			continue
		}
		overrides[from] = time.Weekday(to)
	}
	return overrides
}

func weekdayKey(w time.Weekday) string {
	return strconv.Itoa(int(w))
}

func parseWeekdayKey(key string) (time.Weekday, error) {
	n, err := strconv.Atoi(key)
	if err != nil || n < 0 || n > 6 {
		return 0, errInvalidWeekdayKey
	}
	return time.Weekday(n), nil
}

func toDbProgram(entity *entities.Program) *Program {
	return &Program{
		Id:            entity.Id,
		Title:         entity.Title,
		Description:   entity.Description,
		UserId:        entity.UserId,
		CreatedBy:     entity.CreatedBy,
		DurationWeeks: entity.DurationWeeks,
		WeekTemplates: toDbProgramWeeks(entity.WeekTemplates),

		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		DeletedAt: entity.DeletedAt,
	}
}

func toDbProgramWeeks(weeks []entities.ProgramWeek) []ProgramWeek {
	dbWeeks := make([]ProgramWeek, 0, len(weeks))
	for i := range weeks {
		w := &weeks[i]
		dbWeeks = append(dbWeeks, ProgramWeek{
			Id:                  w.Id,
			ProgramId:           w.ProgramId,
			WeekIndex:           w.WeekIndex,
			Label:               w.Label,
			LoadModifierPercent: w.LoadModifierPercent,
			IsDeload:            w.IsDeload,
			Days:                toDbProgramDays(w.Days),
			CreatedAt:           w.CreatedAt,
			UpdatedAt:           w.UpdatedAt,
			DeletedAt:           w.DeletedAt,
		})
	}
	return dbWeeks
}

func toDbProgramDays(days []entities.ProgramDay) []ProgramDay {
	dbDays := make([]ProgramDay, 0, len(days))
	for i := range days {
		d := &days[i]
		dbDays = append(dbDays, ProgramDay{
			Id:            d.Id,
			ProgramWeekId: d.ProgramWeekId,
			Weekday:       int(d.Weekday),
			SlotType:      string(d.SlotType),
			RoutineId:     d.RoutineId,
			Notes:         d.Notes,
			CreatedAt:     d.CreatedAt,
			UpdatedAt:     d.UpdatedAt,
			DeletedAt:     d.DeletedAt,
		})
	}
	return dbDays
}

func toProgram(dbProgram *Program) *entities.Program {
	return &entities.Program{
		Id:            dbProgram.Id,
		Title:         dbProgram.Title,
		Description:   dbProgram.Description,
		UserId:        dbProgram.UserId,
		CreatedBy:     dbProgram.CreatedBy,
		DurationWeeks: dbProgram.DurationWeeks,
		WeekTemplates: toProgramWeeks(dbProgram.WeekTemplates),

		CreatedAt: dbProgram.CreatedAt,
		UpdatedAt: dbProgram.UpdatedAt,
		DeletedAt: dbProgram.DeletedAt,
	}
}

func toProgramWeeks(dbWeeks []ProgramWeek) []entities.ProgramWeek {
	weeks := make([]entities.ProgramWeek, 0, len(dbWeeks))
	for i := range dbWeeks {
		w := &dbWeeks[i]
		weeks = append(weeks, entities.ProgramWeek{
			Id:                  w.Id,
			ProgramId:           w.ProgramId,
			WeekIndex:           w.WeekIndex,
			Label:               w.Label,
			LoadModifierPercent: w.LoadModifierPercent,
			IsDeload:            w.IsDeload,
			Days:                toProgramDays(w.Days),
			CreatedAt:           w.CreatedAt,
			UpdatedAt:           w.UpdatedAt,
			DeletedAt:           w.DeletedAt,
		})
	}
	return weeks
}

func toProgramDays(dbDays []ProgramDay) []entities.ProgramDay {
	days := make([]entities.ProgramDay, 0, len(dbDays))
	for i := range dbDays {
		d := &dbDays[i]
		days = append(days, entities.ProgramDay{
			Id:            d.Id,
			ProgramWeekId: d.ProgramWeekId,
			Weekday:       time.Weekday(d.Weekday),
			SlotType:      entities.ProgramDaySlotType(d.SlotType),
			RoutineId:     d.RoutineId,
			Notes:         d.Notes,
			CreatedAt:     d.CreatedAt,
			UpdatedAt:     d.UpdatedAt,
			DeletedAt:     d.DeletedAt,
		})
	}
	return days
}

func toPrograms(dbPrograms []Program) []entities.Program {
	programs := make([]entities.Program, 0, len(dbPrograms))
	for i := range dbPrograms {
		programs = append(programs, *toProgram(&dbPrograms[i]))
	}
	return programs
}

func toDbProgramAssignment(entity *entities.ProgramAssignment) *ProgramAssignment {
	return &ProgramAssignment{
		Id:               entity.Id,
		ProgramId:        entity.ProgramId,
		ClientId:         entity.ClientId,
		TrainerId:        entity.TrainerId,
		Status:           string(entity.Status),
		StartDate:        entity.StartDate,
		ClientTimezone:   entity.ClientTimezone,
		WeekdayOverrides: overridesToJSON(entity.WeekdayOverrides),
		CreatedAt:        entity.CreatedAt,
		UpdatedAt:        entity.UpdatedAt,
		DeletedAt:        entity.DeletedAt,
	}
}

func toProgramAssignment(dbAssignment *ProgramAssignment) *entities.ProgramAssignment {
	return &entities.ProgramAssignment{
		Id:               dbAssignment.Id,
		ProgramId:        dbAssignment.ProgramId,
		ClientId:         dbAssignment.ClientId,
		TrainerId:        dbAssignment.TrainerId,
		Status:           entities.ProgramAssignmentStatus(dbAssignment.Status),
		StartDate:        dbAssignment.StartDate,
		ClientTimezone:   dbAssignment.ClientTimezone,
		WeekdayOverrides: overridesFromJSON(dbAssignment.WeekdayOverrides),
		CreatedAt:        dbAssignment.CreatedAt,
		UpdatedAt:        dbAssignment.UpdatedAt,
		DeletedAt:        dbAssignment.DeletedAt,
	}
}

func toProgramAssignments(dbAssignments []ProgramAssignment) []entities.ProgramAssignment {
	assignments := make([]entities.ProgramAssignment, 0, len(dbAssignments))
	for i := range dbAssignments {
		assignments = append(assignments, *toProgramAssignment(&dbAssignments[i]))
	}
	return assignments
}

func toTrainingMax(dbMax *ProgramAssignmentTrainingMax) entities.TrainingMax {
	return entities.TrainingMax{
		RoutineId:          dbMax.RoutineId,
		ExerciseTemplateId: dbMax.ExerciseTemplateId,
		LoadInGrams:        dbMax.LoadInGrams,
	}
}

func toTrainingMaxes(dbMaxes []ProgramAssignmentTrainingMax) []entities.TrainingMax {
	maxes := make([]entities.TrainingMax, 0, len(dbMaxes))
	for i := range dbMaxes {
		maxes = append(maxes, toTrainingMax(&dbMaxes[i]))
	}
	return maxes
}

func toScheduledSession(dbSession *ScheduledSession) *entities.ScheduledSession {
	return &entities.ScheduledSession{
		Id:                  dbSession.Id,
		AssignmentId:        dbSession.AssignmentId,
		ClientId:            dbSession.ClientId,
		TrainerId:           dbSession.TrainerId,
		RoutineId:           dbSession.RoutineId,
		ScheduledDate:       dbSession.ScheduledDate,
		Status:              entities.ScheduledSessionStatus(dbSession.Status),
		Notes:               dbSession.Notes,
		LoadModifierPercent: dbSession.LoadModifierPercent,
		IsDeload:            dbSession.IsDeload,
		CompletedWorkoutId:  dbSession.CompletedWorkoutId,
		OriginalDate:        dbSession.OriginalDate,
		ReminderSentAt:      dbSession.ReminderSentAt,
		CreatedAt:           dbSession.CreatedAt,
		UpdatedAt:           dbSession.UpdatedAt,
		DeletedAt:           dbSession.DeletedAt,
	}
}

func toScheduledSessions(dbSessions []ScheduledSession) []entities.ScheduledSession {
	sessions := make([]entities.ScheduledSession, 0, len(dbSessions))
	for i := range dbSessions {
		sessions = append(sessions, *toScheduledSession(&dbSessions[i]))
	}
	return sessions
}

func toDbScheduledSession(entity *entities.ScheduledSession) *ScheduledSession {
	return &ScheduledSession{
		Id:                  entity.Id,
		AssignmentId:        entity.AssignmentId,
		ClientId:            entity.ClientId,
		TrainerId:           entity.TrainerId,
		RoutineId:           entity.RoutineId,
		ScheduledDate:       entity.ScheduledDate,
		Status:              string(entity.Status),
		Notes:               entity.Notes,
		LoadModifierPercent: entity.LoadModifierPercent,
		IsDeload:            entity.IsDeload,
		CompletedWorkoutId:  entity.CompletedWorkoutId,
		OriginalDate:        entity.OriginalDate,
		ReminderSentAt:      entity.ReminderSentAt,
		CreatedAt:           entity.CreatedAt,
		UpdatedAt:           entity.UpdatedAt,
		DeletedAt:           entity.DeletedAt,
	}
}
