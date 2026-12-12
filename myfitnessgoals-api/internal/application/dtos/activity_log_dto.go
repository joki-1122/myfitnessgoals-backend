package dtos

import (
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/entities"
)

// ActivityLogDto is a read model for one client-activity entry. Action and
// resource_type are stable machine-readable enums ("created"/"updated"/"deleted"
// and "workout"/"routine"/"exercise"/"set") that the web app renders/translates.
type ActivityLogDto struct {
	Id            uuid.UUID `json:"id"`
	SubjectUserId uuid.UUID `json:"subject_user_id"`
	ActorId       uuid.UUID `json:"actor_id"`
	ActorType     string    `json:"actor_type"`
	Action        string    `json:"action"`
	ResourceType  string    `json:"resource_type"`
	ResourceId    uuid.UUID `json:"resource_id"`
	Summary       string    `json:"summary"`
	CreatedAt     time.Time `json:"created_at"`
}

// ActivityLogPageDto is one keyset-paginated page of a client's activity.
// NextCursor is nil when there are no further pages (HasMore == false); pass it
// back as the `cursor` query param to fetch the next page. Items is never nil.
type ActivityLogPageDto struct {
	Items      []ActivityLogDto `json:"items"`
	NextCursor *string          `json:"next_cursor"`
	HasMore    bool             `json:"has_more"`
}

func ToActivityLogDto(log *entities.ActivityLog) ActivityLogDto {
	return ActivityLogDto{
		Id:            log.Id,
		SubjectUserId: log.SubjectUserId,
		ActorId:       log.ActorId,
		ActorType:     log.ActorType,
		Action:        string(log.Action),
		ResourceType:  string(log.ResourceType),
		ResourceId:    log.ResourceId,
		Summary:       log.Summary,
		CreatedAt:     log.CreatedAt,
	}
}
