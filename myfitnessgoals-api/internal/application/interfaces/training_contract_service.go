package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type TrainingContractService interface {
	New(context.Context, *commands.NewTrainingContractCommand) error
	Accept(context.Context, *commands.AcceptTrainingContractCommand) error
	Cancel(context.Context, *commands.CancelTrainingContractCommand) error
	Reject(context.Context, *commands.RejectTrainingContractCommand) error
	Withdraw(context.Context, *commands.WithdrawTrainingContractCommand) error
	// Renew sends a renewal request for an active contract and returns it.
	Renew(context.Context, *commands.RenewTrainingContractCommand) (*dtos.TrainingContractDto, error)
	// ChangeEndDate lets the trainer set, move or remove the end date of an
	// active contract and returns the updated contract.
	ChangeEndDate(context.Context, *commands.ChangeTrainingContractEndDateCommand) (*dtos.TrainingContractDto, error)
	GetPaginated(ctx context.Context, page, pageSize int, search, status string) (dtos.PaginatedResponse[dtos.TrainingContractDto], error)
}
