package dtos

import (
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/repositories"
)

// AdminActivityActorDto identifies who initiated an action. Name/Email are empty
// and PhotoUrl is null when the account has since been hard-deleted (the activity
// row outlives it) or the user has no profile image.
type AdminActivityActorDto struct {
	Id       uuid.UUID `json:"id"`
	Type     string    `json:"type"` // trainer | client
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	PhotoUrl *string   `json:"photo_url"`
}

// AdminActivityAffectedDto identifies whose data an action concerned (the
// affected party). Name/Email are empty and PhotoUrl is null when the account has
// been hard-deleted or the user has no profile image.
type AdminActivityAffectedDto struct {
	Id       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	PhotoUrl *string   `json:"photo_url"`
}

// AdminActivityDto is one row of the admin activity-tracing view. Action and
// resource_type stay machine-readable enums ("created"/"updated"/"deleted" and
// "workout"/"routine"/"exercise") that the dashboard renders into a sentence;
// initiator and affected names are resolved server-side so the table is readable
// without extra lookups. Summary is the affected resource's title, when known.
type AdminActivityDto struct {
	Id           uuid.UUID                `json:"id"`
	Action       string                   `json:"action"`
	ResourceType string                   `json:"resource_type"`
	ResourceId   uuid.UUID                `json:"resource_id"`
	Summary      string                   `json:"summary"`
	Actor        AdminActivityActorDto    `json:"actor"`
	Affected     AdminActivityAffectedDto `json:"affected"`
	CreatedAt    time.Time                `json:"created_at"`
}

// ToAdminActivityDto converts a denormalized repo row to the API DTO. Pointer
// receiver avoids copying the row on each call.
func ToAdminActivityDto(row *repositories.AdminActivityRow) AdminActivityDto {
	return AdminActivityDto{
		Id:           row.Id,
		Action:       row.Action,
		ResourceType: row.ResourceType,
		ResourceId:   row.ResourceId,
		Summary:      row.Summary,
		Actor: AdminActivityActorDto{
			Id:       row.ActorId,
			Type:     row.ActorType,
			Name:     row.ActorName,
			Email:    row.ActorEmail,
			PhotoUrl: row.ActorPhotoUrl,
		},
		Affected: AdminActivityAffectedDto{
			Id:       row.SubjectId,
			Name:     row.SubjectName,
			Email:    row.SubjectEmail,
			PhotoUrl: row.SubjectPhotoUrl,
		},
		CreatedAt: row.CreatedAt,
	}
}

// ToAdminActivityDtos converts a slice of repo rows, iterating by index to avoid
// copying each row.
func ToAdminActivityDtos(rows []repositories.AdminActivityRow) []AdminActivityDto {
	out := make([]AdminActivityDto, 0, len(rows))
	for i := range rows {
		out = append(out, ToAdminActivityDto(&rows[i]))
	}
	return out
}
