package dtos

import (
	"myfitnessgoals-api/internal/domain/entities"
	"sort"
	"time"

	"github.com/google/uuid"
)

// WeekdayOverrideDto is one standing day-shift: the client trains the
// FromWeekday's routine on ToWeekday instead.
type WeekdayOverrideDto struct {
	FromWeekday int `json:"from_weekday"`
	ToWeekday   int `json:"to_weekday"`
}

// TrainingMaxDto is a trainer-set starting weight for one exercise within
// one routine of the assignment.
type TrainingMaxDto struct {
	RoutineId          uuid.UUID `json:"routine_id"`
	ExerciseTemplateId uuid.UUID `json:"exercise_template_id"`
	LoadInGrams        int       `json:"load_in_grams"`
}

type ProgramAssignmentDto struct {
	ID                uuid.UUID            `json:"id"`
	ProgramId         uuid.UUID            `json:"program_id"`
	ClientId          uuid.UUID            `json:"client_id"`
	TrainerId         uuid.UUID            `json:"trainer_id"`
	Status            string               `json:"status"`
	StartDate         *time.Time           `json:"start_date,omitempty"`
	ClientTimezone    string               `json:"client_timezone,omitempty"`
	WeekdayOverrides  []WeekdayOverrideDto `json:"weekday_overrides,omitempty"`
	SessionsGenerated int                  `json:"sessions_generated"`
	TrainingMaxes     []TrainingMaxDto     `json:"training_maxes"`
	// Only filled by the client assignment list, so a page of assignments can
	// be shown without fetching each program.
	ProgramTitle         string     `json:"program_title,omitempty"`
	ProgramDurationWeeks int        `json:"program_duration_weeks,omitempty"`
	UpdatedAt            time.Time  `json:"updated_at"`
	DeletedAt            *time.Time `json:"deleted_at"`
}

func toTrainingMaxDtos(maxes []entities.TrainingMax) []TrainingMaxDto {
	dtos := make([]TrainingMaxDto, 0, len(maxes))
	for _, m := range maxes {
		dtos = append(dtos, TrainingMaxDto{
			RoutineId:          m.RoutineId,
			ExerciseTemplateId: m.ExerciseTemplateId,
			LoadInGrams:        m.LoadInGrams,
		})
	}
	return dtos
}

func ToProgramAssignmentDTO(entity *entities.ProgramAssignment, sessionsGenerated int, trainingMaxes []entities.TrainingMax) *ProgramAssignmentDto {
	overrides := make([]WeekdayOverrideDto, 0, len(entity.WeekdayOverrides))
	for from, to := range entity.WeekdayOverrides {
		overrides = append(overrides, WeekdayOverrideDto{FromWeekday: int(from), ToWeekday: int(to)})
	}
	sort.Slice(overrides, func(i, j int) bool { return overrides[i].FromWeekday < overrides[j].FromWeekday })

	return &ProgramAssignmentDto{
		ID:                entity.Id,
		ProgramId:         entity.ProgramId,
		ClientId:          entity.ClientId,
		TrainerId:         entity.TrainerId,
		Status:            string(entity.Status),
		StartDate:         entity.StartDate,
		ClientTimezone:    entity.ClientTimezone,
		WeekdayOverrides:  overrides,
		SessionsGenerated: sessionsGenerated,
		TrainingMaxes:     toTrainingMaxDtos(trainingMaxes),
		UpdatedAt:         entity.UpdatedAt,
		DeletedAt:         entity.DeletedAt,
	}
}

func ToProgramAssignmentDTOs(items []entities.ProgramAssignment, trainingMaxesByAssignment map[uuid.UUID][]entities.TrainingMax) []ProgramAssignmentDto {
	dtos := make([]ProgramAssignmentDto, 0, len(items))
	for i := range items {
		dtos = append(dtos, *ToProgramAssignmentDTO(&items[i], 0, trainingMaxesByAssignment[items[i].Id]))
	}
	return dtos
}
