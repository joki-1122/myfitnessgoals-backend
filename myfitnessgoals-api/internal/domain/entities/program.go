package entities

import (
	"fmt"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/common/errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ProgramDaySlotType discriminates a ProgramDay row: either a specific routine
// to perform, or an explicit rest day (used only to carry a note — a weekday
// with no row at all is implicitly rest).
type ProgramDaySlotType string

const (
	ProgramDaySlotRoutine ProgramDaySlotType = "routine"
	ProgramDaySlotRest    ProgramDaySlotType = "rest"
)

// Program is a trainer-authored blueprint: an optional description plus one or
// more week templates. A Program is assigned to a client as a private copy (see
// the assign flow), so trainer edits to a master Program never disturb a
// client mid-plan.
//
//	Program ──┬─ ProgramWeek(index 0) ─┬─ ProgramDay(Mon) ─▶ Routine
//	          │                        └─ ProgramDay(Wed) ─▶ Routine
//	          └─ ProgramWeek(index 1) ─── ProgramDay(Mon) ─▶ Routine
//
// WeekTemplates cycle to fill DurationWeeks: calendar week n uses template
// n % len(WeekTemplates). One template repeats every week; several templates
// support periodized/deload blocks.
type Program struct {
	Id            uuid.UUID
	Title         string
	Description   *string
	UserId        *uuid.UUID // client owner when assigned as a private copy; nil for the trainer master
	CreatedBy     uuid.UUID  // trainer who created this program
	DurationWeeks int
	WeekTemplates []ProgramWeek // ordered by WeekIndex

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// ProgramWeek is one week of a program's repeating pattern (not a calendar
// week — WeekIndex is the 0-based position within the cycle).
type ProgramWeek struct {
	Id                  uuid.UUID
	ProgramId           uuid.UUID
	WeekIndex           int
	Label               *string // optional coaching label, e.g. "Deload"
	LoadModifierPercent *int    // signed delta %, e.g. -25; range -100..100; nil=unset, 0=explicit no-adjustment; resolved client-side
	IsDeload            bool    // explicit coach flag, never inferred from LoadModifierPercent
	Days                []ProgramDay

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

// ProgramDay is a single weekday's slot within a ProgramWeek. A weekday with
// no row is implicitly rest; an explicit rest row exists only to carry Notes.
type ProgramDay struct {
	Id            uuid.UUID
	ProgramWeekId uuid.UUID
	Weekday       time.Weekday
	SlotType      ProgramDaySlotType
	RoutineId     *uuid.UUID // set when SlotType is routine; nil for rest
	Notes         *string

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewProgram(
	title string,
	description *string,
	userId *uuid.UUID,
	createdBy uuid.UUID,
	durationWeeks int,
	weekCommands []commands.ProgramWeekCommand,
) (*Program, error) {

	if err := isTitleValid(title); err != nil {
		return nil, err
	}

	// userId is optional - set only when assigned to a client as a private copy.
	if userId != nil && *userId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "user_id_invalid", map[string]interface{}{"field": "userId"})
	}

	if createdBy == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "created_by_required", map[string]interface{}{"field": "createdBy"})
	}

	if durationWeeks <= 0 {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "duration_weeks_must_be_positive", map[string]interface{}{"duration_weeks": durationWeeks})
	}

	now := time.Now().UTC()
	program := &Program{
		Id:            uuid.New(),
		Title:         title,
		Description:   description,
		UserId:        userId,
		CreatedBy:     createdBy,
		DurationWeeks: durationWeeks,

		CreatedAt: now,
		UpdatedAt: now,
	}

	weekTemplates, err := newWeekTemplates(program.Id, weekCommands)
	if err != nil {
		return nil, err
	}
	program.WeekTemplates = weekTemplates

	return program, nil
}

// Update replaces the program's title, description, duration, and week
// templates. Validation runs against the proposed new templates before any
// field is mutated, so a rejected update leaves the program untouched.
func (p *Program) Update(title string, description *string, durationWeeks int, weekCommands []commands.ProgramWeekCommand) error {
	if err := isTitleValid(title); err != nil {
		return err
	}

	if durationWeeks <= 0 {
		return errors.NewValidationError(errors.ErrInvalidRequestFormat, "duration_weeks_must_be_positive", map[string]interface{}{"duration_weeks": durationWeeks})
	}

	weekTemplates, err := newWeekTemplates(p.Id, weekCommands)
	if err != nil {
		return err
	}

	p.Title = title
	p.Description = description
	p.DurationWeeks = durationWeeks
	p.WeekTemplates = weekTemplates
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// newWeekTemplates builds and validates the ordered week/day structure from
// command input, stamping ProgramId once the templates pass validation.
func newWeekTemplates(programId uuid.UUID, weekCommands []commands.ProgramWeekCommand) ([]ProgramWeek, error) {
	weeks := buildWeekTemplates(weekCommands)

	if err := validateWeekTemplates(weeks); err != nil {
		return nil, err
	}

	for i := range weeks {
		weeks[i].ProgramId = programId
	}
	return weeks, nil
}

// buildWeekTemplates assigns fresh ids and WeekIndex by position; it performs
// no validation (that's validateWeekTemplates' job) so it can run before we
// know whether the input is acceptable.
func buildWeekTemplates(weekCommands []commands.ProgramWeekCommand) []ProgramWeek {
	now := time.Now().UTC()
	weeks := make([]ProgramWeek, 0, len(weekCommands))
	for i, wc := range weekCommands {
		weekId := uuid.New()
		days := make([]ProgramDay, 0, len(wc.Days))
		for _, dc := range wc.Days {
			days = append(days, ProgramDay{
				Id:            uuid.New(),
				ProgramWeekId: weekId,
				Weekday:       time.Weekday(dc.Weekday),
				SlotType:      ProgramDaySlotType(dc.SlotType),
				RoutineId:     dc.RoutineId,
				Notes:         dc.Notes,
				CreatedAt:     now,
				UpdatedAt:     now,
			})
		}
		weeks = append(weeks, ProgramWeek{
			Id:                  weekId,
			WeekIndex:           i,
			Label:               wc.Label,
			LoadModifierPercent: wc.LoadModifierPercent,
			IsDeload:            wc.IsDeload,
			Days:                days,
			CreatedAt:           now,
			UpdatedAt:           now,
		})
	}
	return weeks
}

// validateWeekTemplates enforces: at least one week template; no duplicate
// weekday rows within a week; a routine row needs a routine id, a rest row
// must not have one; and at least one routine row somewhere across the whole
// program (an individual week may be entirely rest — a deload week).
func validateWeekTemplates(weeks []ProgramWeek) error {
	if len(weeks) == 0 {
		return errors.NewValidationError(errors.ErrRequiredField, "program_requires_at_least_one_week", map[string]interface{}{"field": "weekTemplates"})
	}

	hasRoutineDay := false
	for wi := range weeks {
		week := &weeks[wi]
		if week.LoadModifierPercent != nil && (*week.LoadModifierPercent < -100 || *week.LoadModifierPercent > 100) {
			return errors.NewValidationError(errors.ErrInvalidRequestFormat, "load_modifier_percent_out_of_range", map[string]interface{}{"week_index": week.WeekIndex, "load_modifier_percent": *week.LoadModifierPercent})
		}

		seenWeekdays := make(map[time.Weekday]bool, len(week.Days))
		for di := range week.Days {
			day := &week.Days[di]
			if day.Weekday < time.Sunday || day.Weekday > time.Saturday {
				return errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_weekday", map[string]interface{}{"weekday": int(day.Weekday)})
			}
			if seenWeekdays[day.Weekday] {
				return errors.NewValidationError(errors.ErrInvalidRequestFormat, "program_day_duplicate_weekday", map[string]interface{}{"weekday": int(day.Weekday), "week_index": week.WeekIndex})
			}
			seenWeekdays[day.Weekday] = true

			switch day.SlotType {
			case ProgramDaySlotRoutine:
				if day.RoutineId == nil || *day.RoutineId == uuid.Nil {
					return errors.NewValidationError(errors.ErrRequiredField, "routine_id_required_for_routine_day", map[string]interface{}{"weekday": int(day.Weekday), "week_index": week.WeekIndex})
				}
				hasRoutineDay = true
			case ProgramDaySlotRest:
				if day.RoutineId != nil {
					return errors.NewValidationError(errors.ErrInvalidRequestFormat, "routine_id_must_be_nil_for_rest_day", map[string]interface{}{"weekday": int(day.Weekday), "week_index": week.WeekIndex})
				}
			default:
				return errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_program_day_slot_type", map[string]interface{}{"slot_type": string(day.SlotType)})
			}
		}
	}

	if !hasRoutineDay {
		return errors.NewValidationError(errors.ErrRequiredField, "program_requires_at_least_one_routine_day", map[string]interface{}{"field": "weekTemplates"})
	}

	return nil
}

// ChangesSchedule reports whether applying this update would change anything
// the client's calendar was generated from: the block length, the number and
// order of week templates, a week's load modifier or deload flag, or any day's
// weekday, slot, routine or note (sessions snapshot notes and modifiers).
// Title, description and week labels are display-only and never count.
func (p *Program) ChangesSchedule(durationWeeks int, weekCommands []commands.ProgramWeekCommand) bool {
	if durationWeeks != p.DurationWeeks {
		return true
	}
	current := make([]ProgramWeek, 0, len(p.WeekTemplates))
	for i := range p.WeekTemplates {
		if p.WeekTemplates[i].DeletedAt == nil {
			current = append(current, p.WeekTemplates[i])
		}
	}
	sort.SliceStable(current, func(a, b int) bool { return current[a].WeekIndex < current[b].WeekIndex })
	proposed := buildWeekTemplates(weekCommands)
	if len(current) != len(proposed) {
		return true
	}
	for i := range current {
		if weekScheduleKey(&current[i]) != weekScheduleKey(&proposed[i]) {
			return true
		}
	}
	return false
}

// weekScheduleKey is a stable, comparable fingerprint of the parts of a week
// template that feed session generation, independent of day order and ids.
func weekScheduleKey(w *ProgramWeek) string {
	days := make([]string, 0, len(w.Days))
	for i := range w.Days {
		d := &w.Days[i]
		if d.DeletedAt != nil {
			continue
		}
		routine := ""
		if d.RoutineId != nil {
			routine = d.RoutineId.String()
		}
		notes := ""
		if d.Notes != nil {
			notes = *d.Notes
		}
		days = append(days, fmt.Sprintf("%d|%s|%s|%q", d.Weekday, d.SlotType, routine, notes))
	}
	sort.Strings(days)
	modifier := "nil"
	if w.LoadModifierPercent != nil {
		modifier = strconv.Itoa(*w.LoadModifierPercent)
	}
	return fmt.Sprintf("%s|%t|%s", modifier, w.IsDeload, strings.Join(days, ";"))
}

// IsTemplate reports whether this is the trainer's reusable master program,
// as opposed to a client-assigned private copy (see AssignToClient). This is
// the canonical check for the distinction — repository queries and ownership
// checks that need it (e.g. GetPaginated's trainer program listing) should
// mirror this definition (UserId == nil) rather than re-deriving it.
func (p *Program) IsTemplate() bool {
	return p.UserId == nil
}

// SoftDelete marks the program and its week templates/days as deleted.
func (p *Program) SoftDelete() {
	now := time.Now().UTC()
	p.DeletedAt = &now
	for i := range p.WeekTemplates {
		p.WeekTemplates[i].DeletedAt = &now
		for j := range p.WeekTemplates[i].Days {
			p.WeekTemplates[i].Days[j].DeletedAt = &now
		}
	}
}

// FilterDeleted drops soft-deleted week templates/days from the in-memory tree.
func (p *Program) FilterDeleted() {
	active := make([]ProgramWeek, 0, len(p.WeekTemplates))
	for i := range p.WeekTemplates {
		if p.WeekTemplates[i].DeletedAt == nil {
			p.WeekTemplates[i].filterDeletedDays()
			active = append(active, p.WeekTemplates[i])
		}
	}
	p.WeekTemplates = active
}

func (w *ProgramWeek) filterDeletedDays() {
	active := make([]ProgramDay, 0, len(w.Days))
	for i := range w.Days {
		if w.Days[i].DeletedAt == nil {
			active = append(active, w.Days[i])
		}
	}
	w.Days = active
}
