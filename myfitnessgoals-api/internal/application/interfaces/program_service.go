package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"

	"github.com/google/uuid"
)

type ProgramService interface {
	Create(context.Context, *commands.CreateProgramCommand) (*dtos.ProgramDto, error)
	Get(context.Context, uuid.UUID) (*dtos.ProgramDto, error)
	Update(context.Context, *commands.UpdateProgramCommand) (*dtos.ProgramDto, error)
	Delete(context.Context, uuid.UUID) error
	GetPaginated(ctx context.Context, page, pageSize int, search string) (dtos.PaginatedResponse[dtos.ProgramDto], error)
	AssignToClient(context.Context, *commands.AssignProgramToClientCommand) (*dtos.ProgramDto, error)
	Duplicate(context.Context, *commands.DuplicateProgramCommand) (*dtos.ProgramDto, error)
	Schedule(context.Context, *commands.ScheduleProgramCommand) (*dtos.ProgramAssignmentDto, error)
	RescheduleSession(context.Context, *commands.RescheduleSessionCommand) (*dtos.ScheduledSessionDto, error)
	MoveScheduledWeekday(context.Context, *commands.MoveScheduledWeekdayCommand) (*dtos.ProgramAssignmentDto, error)
	SetTrainingMaxes(context.Context, *commands.SetTrainingMaxesCommand) (*dtos.ProgramAssignmentDto, error)
	ListClientAssignments(ctx context.Context, clientId uuid.UUID, page, pageSize int) (dtos.PaginatedResponse[dtos.ProgramAssignmentDto], error)
	CancelAssignment(ctx context.Context, assignmentId uuid.UUID) (*dtos.ProgramAssignmentDto, error)
	ListAssignmentSessions(ctx context.Context, assignmentId uuid.UUID) ([]dtos.ScheduledSessionDto, error)
}
