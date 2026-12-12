package dtos

import (
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/repositories"
)

// AdminClientDto is the row shape returned by the admin clients list endpoint.
// AssignedTrainerId/AssignedTrainerName are nil when the client has no active
// training contract. AdditionalTrainersCount is max(active_contracts-1, 0) —
// the UI uses it to render a "+N more" indicator next to the trainer name.
type AdminClientDto struct {
	ID                      uuid.UUID  `json:"id"`
	FirstName               string     `json:"first_name"`
	LastName                string     `json:"last_name"`
	Email                   string     `json:"email"`
	Sex                     string     `json:"sex"`
	DateOfBirth             time.Time  `json:"date_of_birth"`
	CreatedAt               time.Time  `json:"created_at"`
	AssignedTrainerID       *uuid.UUID `json:"assigned_trainer_id,omitempty"`
	AssignedTrainerName     *string    `json:"assigned_trainer_name,omitempty"`
	AdditionalTrainersCount int        `json:"additional_trainers_count"`
	LastActiveAt            time.Time  `json:"last_active_at"`
	// ProfileImageURL is the client's profile picture URL, or nil when the
	// client has no profile image. Always emitted (no omitempty) so the
	// frontend can distinguish "no picture" from a missing field.
	ProfileImageURL *string `json:"profile_image_url"`
}

// AdminClientDailySignupDto is one bucket in the daily acquisition series.
type AdminClientDailySignupDto struct {
	Date  string `json:"date"` // ISO date, e.g. "2026-05-27"
	Count int    `json:"count"`
}

// AdminClientStatsDto is the rollup the stats endpoint returns. The daily
// series is gap-filled and ordered oldest → newest.
type AdminClientStatsDto struct {
	TotalClients  int64                       `json:"total_clients"`
	NewLast7Days  int                         `json:"new_last_7_days"`
	NewLast30Days int                         `json:"new_last_30_days"`
	DailySignups  []AdminClientDailySignupDto `json:"daily_signups"`
}

// ToAdminClientDto converts a repo row to the API DTO. additional = total - 1
// floored at zero, so a single-contract client reads as "no extras". Pointer
// receiver avoids copying the ~152-byte row on each call.
func ToAdminClientDto(row *repositories.AdminClientRow) AdminClientDto {
	additional := row.ActiveContractsTotal - 1
	if additional < 0 {
		additional = 0
	}
	return AdminClientDto{
		ID:                      row.Id,
		FirstName:               row.FirstName,
		LastName:                row.LastName,
		Email:                   row.Email,
		Sex:                     row.Sex,
		DateOfBirth:             row.DateOfBirth,
		CreatedAt:               row.CreatedAt,
		AssignedTrainerID:       row.AssignedTrainerId,
		AssignedTrainerName:     row.AssignedTrainerName,
		AdditionalTrainersCount: additional,
		LastActiveAt:            row.LastActiveAt,
		ProfileImageURL:         row.ProfilePictureUrl,
	}
}

// ToAdminClientDtos converts a slice of repo rows. Iterates by index to avoid
// copying each ~152-byte row.
func ToAdminClientDtos(rows []repositories.AdminClientRow) []AdminClientDto {
	out := make([]AdminClientDto, 0, len(rows))
	for i := range rows {
		out = append(out, ToAdminClientDto(&rows[i]))
	}
	return out
}

// ToAdminClientStatsDto converts the repo stats struct to the API DTO.
func ToAdminClientStatsDto(stats repositories.AdminClientStats) AdminClientStatsDto {
	daily := make([]AdminClientDailySignupDto, 0, len(stats.DailySignups))
	for _, d := range stats.DailySignups {
		daily = append(daily, AdminClientDailySignupDto{
			Date:  d.Day.Format("2006-01-02"),
			Count: d.Count,
		})
	}
	return AdminClientStatsDto{
		TotalClients:  stats.TotalClients,
		NewLast7Days:  stats.NewLast7Days,
		NewLast30Days: stats.NewLast30Days,
		DailySignups:  daily,
	}
}
