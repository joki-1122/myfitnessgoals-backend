package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type SyncService interface {
	SyncTrainers(ctx context.Context, command *commands.SyncCommand) ([]dtos.TrainerDto, error)
	SyncClients(ctx context.Context, command *commands.SyncCommand) ([]dtos.ClientDto, error)
	SyncTrainingContracts(ctx context.Context, command *commands.SyncCommand) ([]dtos.TrainingContractDto, error)
	SyncChats(ctx context.Context, command *commands.SyncCommand) ([]dtos.ChatDto, error)
	SyncMessages(ctx context.Context, command *commands.SyncMessagesCommand) ([]dtos.MessageDto, error)
	InitSyncChats(ctx context.Context) ([]dtos.ChatDto, error)
	SyncExerciseTemplates(ctx context.Context, command *commands.SyncCommand) ([]dtos.ExerciseTemplateDto, error)
	SyncRoutines(ctx context.Context, command *commands.SyncCommand) ([]dtos.RoutineDto, error)
	SyncProgramAssignments(ctx context.Context, command *commands.SyncCommand) ([]dtos.ProgramAssignmentDto, error)
	SyncScheduledSessions(ctx context.Context, command *commands.SyncCommand) ([]dtos.ScheduledSessionDto, error)
	SyncPersonalRecords(ctx context.Context, command *commands.SyncCommand) ([]dtos.PersonalRecordDto, error)
	SyncWorkouts(ctx context.Context, command *commands.SyncCommand) ([]dtos.WorkoutDto, error)
	SyncExercises(ctx context.Context, command *commands.SyncCommand) ([]dtos.ExerciseDto, error)
	SyncSets(ctx context.Context, command *commands.SyncCommand) ([]dtos.SetDto, error)
	SyncPortfolios(ctx context.Context, command *commands.SyncCommand) ([]dtos.TrainerProfileDto, error)
}
