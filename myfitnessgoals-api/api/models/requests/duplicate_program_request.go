package requests

import (
	"myfitnessgoals-api/internal/application/commands"

	"github.com/google/uuid"
)

// DuplicateProgramRequest optionally overrides the copy's title (defaults to
// "<original title> (Copy)" server-side when omitted).
type DuplicateProgramRequest struct {
	Title *string `json:"title,omitempty"`
}

func (r *DuplicateProgramRequest) ToCommand(programId uuid.UUID) commands.DuplicateProgramCommand {
	return commands.DuplicateProgramCommand{
		ProgramId: programId,
		Title:     r.Title,
	}
}
