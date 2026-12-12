package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type ClientService interface {
	RegisterClient(ctx context.Context, command *commands.RegisterClientCommand) (*commands.LoginResult, error)
	GetCurrentClient(context.Context) (*dtos.ClientDto, error)
	FindClientByEmail(ctx context.Context, email string) (*dtos.ClientPublicDto, error)
	UpdateMeasurements(context.Context, *commands.UpdateMeasurementsCommand) error
}
