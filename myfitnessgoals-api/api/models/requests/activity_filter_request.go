package requests

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/valueobjects"
)

var validActivityActions = map[string]bool{
	string(valueobjects.ActivityActionCreated): true,
	string(valueobjects.ActivityActionUpdated): true,
	string(valueobjects.ActivityActionDeleted): true,
}

var validActivityResourceTypes = map[string]bool{
	string(valueobjects.ActivityResourceWorkout):  true,
	string(valueobjects.ActivityResourceRoutine):  true,
	string(valueobjects.ActivityResourceExercise): true,
}

// ActivityFilterRequest is the query for the admin activity-tracing list. Every
// filter is optional. ActorId narrows to a single initiator, SubjectId to a
// single affected party; From/To bound the time range (Unix milliseconds,
// half-open [From, To)).
type ActivityFilterRequest struct {
	Page         int    `query:"page"`
	PageSize     int    `query:"page_size"`
	ActorId      string `query:"actor_id"`
	SubjectId    string `query:"subject_id"`
	Action       string `query:"action"`        // created | updated | deleted
	ResourceType string `query:"resource_type"` // workout | routine | exercise
	From         *int64 `query:"from"`          // Unix milliseconds, inclusive
	To           *int64 `query:"to"`            // Unix milliseconds, exclusive
}

func (r *ActivityFilterRequest) GetPage() int {
	if r.Page < 1 {
		return 1
	}
	return r.Page
}

func (r *ActivityFilterRequest) GetPageSize() int {
	if r.PageSize < 1 {
		return 20
	}
	if r.PageSize > 100 {
		return 100
	}
	return r.PageSize
}

func (r *ActivityFilterRequest) GetFrom() *time.Time {
	if r.From == nil {
		return nil
	}
	t := time.UnixMilli(*r.From).UTC()
	return &t
}

func (r *ActivityFilterRequest) GetTo() *time.Time {
	if r.To == nil {
		return nil
	}
	t := time.UnixMilli(*r.To).UTC()
	return &t
}

// GetActorId / GetSubjectId parse the user filters once Validate has confirmed
// they are well-formed; an empty param yields nil ("no constraint").
func (r *ActivityFilterRequest) GetActorId() *uuid.UUID {
	return parseOptionalUUID(r.ActorId)
}

func (r *ActivityFilterRequest) GetSubjectId() *uuid.UUID {
	return parseOptionalUUID(r.SubjectId)
}

func parseOptionalUUID(raw string) *uuid.UUID {
	if raw == "" {
		return nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return &id
}

func (r *ActivityFilterRequest) Validate() error {
	if r.ActorId != "" {
		if _, err := uuid.Parse(r.ActorId); err != nil {
			return errors.New("invalid actor_id: must be a UUID")
		}
	}
	if r.SubjectId != "" {
		if _, err := uuid.Parse(r.SubjectId); err != nil {
			return errors.New("invalid subject_id: must be a UUID")
		}
	}
	if r.Action != "" && !validActivityActions[r.Action] {
		return errors.New("invalid action: must be created, updated, or deleted")
	}
	if r.ResourceType != "" && !validActivityResourceTypes[r.ResourceType] {
		return errors.New("invalid resource_type: must be workout, routine, or exercise")
	}
	if r.From != nil && r.To != nil && *r.From >= *r.To {
		return errors.New("from must be before to")
	}
	return nil
}
