package commands

import (
	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/valueobjects"
)

// RecordActivityCommand describes a single create/edit/delete action to record
// in the client activity trail. SubjectUserId is the client whose feed the entry
// belongs to; ActorId/ActorType is who performed it. Summary is optional.
type RecordActivityCommand struct {
	SubjectUserId uuid.UUID
	ActorId       uuid.UUID
	ActorType     string
	Action        valueobjects.ActivityAction
	ResourceType  valueobjects.ActivityResourceType
	ResourceId    uuid.UUID
	Summary       string
}
