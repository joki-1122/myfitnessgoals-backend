package entities

import (
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

// ActivityLog is an append-only record of a create/edit/delete action on a
// client's training data. It captures who performed the action (actor), which
// client it concerns (subject), what was affected, and when. Entries are never
// updated or deleted — there is no UpdatedAt/DeletedAt by design.
type ActivityLog struct {
	Id            uuid.UUID
	SubjectUserId uuid.UUID // The client whose activity feed this entry belongs to
	ActorId       uuid.UUID // The account that performed the action
	ActorType     string    // entities.TrainerAccount or entities.ClientAccount
	Action        valueobjects.ActivityAction
	ResourceType  valueobjects.ActivityResourceType
	ResourceId    uuid.UUID
	Summary       string // Optional human-readable label (e.g. the resource title)
	CreatedAt     time.Time
}

// NewActivityLog builds a validated activity entry. The summary is optional and
// trimmed; everything else is required.
func NewActivityLog(
	subjectUserId uuid.UUID,
	actorId uuid.UUID,
	actorType string,
	action valueobjects.ActivityAction,
	resourceType valueobjects.ActivityResourceType,
	resourceId uuid.UUID,
	summary string,
) (*ActivityLog, error) {
	if subjectUserId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "subject_user_id_required", map[string]interface{}{"field": "subjectUserId"})
	}
	if actorId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "actor_id_required", map[string]interface{}{"field": "actorId"})
	}
	if actorType != TrainerAccount && actorType != ClientAccount {
		return nil, errors.NewValidationError(errors.ErrInvalidRequestFormat, "invalid_actor_type", map[string]interface{}{"field": "actorType", "value": actorType})
	}
	if action == "" {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "action_required", map[string]interface{}{"field": "action"})
	}
	if resourceType == "" {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "resource_type_required", map[string]interface{}{"field": "resourceType"})
	}
	if resourceId == uuid.Nil {
		return nil, errors.NewValidationError(errors.ErrRequiredField, "resource_id_required", map[string]interface{}{"field": "resourceId"})
	}

	return &ActivityLog{
		Id:            uuid.New(),
		SubjectUserId: subjectUserId,
		ActorId:       actorId,
		ActorType:     actorType,
		Action:        action,
		ResourceType:  resourceType,
		ResourceId:    resourceId,
		Summary:       trimSummary(summary),
		CreatedAt:     time.Now().UTC(),
	}, nil
}

func trimSummary(s string) string {
	const maxSummary = 255
	runes := []rune(s)
	if len(runes) > maxSummary {
		return string(runes[:maxSummary])
	}
	return s
}
