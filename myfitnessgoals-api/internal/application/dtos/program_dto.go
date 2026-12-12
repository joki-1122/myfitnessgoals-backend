package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"time"

	"github.com/google/uuid"
)

type ProgramDayDto struct {
	Id        uuid.UUID  `json:"id"`
	Weekday   int        `json:"weekday"`
	SlotType  string     `json:"slot_type"`
	RoutineId *uuid.UUID `json:"routine_id,omitempty"`
	Notes     *string    `json:"notes,omitempty"`
}

type ProgramWeekDto struct {
	Id                  uuid.UUID       `json:"id"`
	WeekIndex           int             `json:"week_index"`
	Label               *string         `json:"label,omitempty"`
	LoadModifierPercent *int            `json:"load_modifier_percent,omitempty"`
	IsDeload            bool            `json:"is_deload"`
	Days                []ProgramDayDto `json:"days"`
}

type ProgramDto struct {
	ID            uuid.UUID  `json:"id"`
	Title         string     `json:"title"`
	Description   *string    `json:"description,omitempty"`
	UserId        *uuid.UUID `json:"user_id,omitempty"`
	CreatedBy     uuid.UUID  `json:"created_by"`
	DurationWeeks int        `json:"duration_weeks"`

	// AssignmentId is only set when this DTO is returned from the assign-to-client
	// endpoint — it's the id the client needs to call /schedule with, which is not
	// derivable from any other field on this DTO.
	AssignmentId *uuid.UUID `json:"assignment_id,omitempty"`

	WeekTemplates []ProgramWeekDto `json:"week_templates"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func ToProgramDTO(entity *entities.Program) *ProgramDto {
	weeks := make([]ProgramWeekDto, 0, len(entity.WeekTemplates))
	for i := range entity.WeekTemplates {
		w := &entity.WeekTemplates[i]
		days := make([]ProgramDayDto, 0, len(w.Days))
		for j := range w.Days {
			d := &w.Days[j]
			days = append(days, ProgramDayDto{
				Id:        d.Id,
				Weekday:   int(d.Weekday),
				SlotType:  string(d.SlotType),
				RoutineId: d.RoutineId,
				Notes:     d.Notes,
			})
		}
		weeks = append(weeks, ProgramWeekDto{
			Id:                  w.Id,
			WeekIndex:           w.WeekIndex,
			Label:               w.Label,
			LoadModifierPercent: w.LoadModifierPercent,
			IsDeload:            w.IsDeload,
			Days:                days,
		})
	}

	return &ProgramDto{
		ID:            entity.Id,
		Title:         entity.Title,
		Description:   entity.Description,
		UserId:        entity.UserId,
		CreatedBy:     entity.CreatedBy,
		DurationWeeks: entity.DurationWeeks,
		WeekTemplates: weeks,

		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
		DeletedAt: entity.DeletedAt,
	}
}

func ToProgramDTOs(items []entities.Program) []ProgramDto {
	dtos := make([]ProgramDto, 0, len(items))
	for i := range items {
		dtos = append(dtos, *ToProgramDTO(&items[i]))
	}
	return dtos
}
