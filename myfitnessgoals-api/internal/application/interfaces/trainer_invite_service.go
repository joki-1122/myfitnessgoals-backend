package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/domain/entities"
)

// TrainerInviteService handles trainers' invite codes (#356).
type TrainerInviteService interface {
	// GetMine returns the current trainer's invite, creating it on first use.
	GetMine(ctx context.Context) (*dtos.TrainerInviteDto, error)
	// UpdateMine changes the length of contracts the invite creates and/or
	// replaces the code with a personal one (#371).
	UpdateMine(ctx context.Context, update dtos.UpdateTrainerInviteDto) (*dtos.TrainerInviteDto, error)
	// Lookup shows who a code belongs to (public).
	Lookup(ctx context.Context, code string) (*dtos.InvitePublicDto, error)
	// Join connects the current (logged-in) client to the code's trainer.
	Join(ctx context.Context, code string) (*dtos.JoinInviteResultDto, error)
}

// InvitedClientConnector connects a freshly registered client to the trainer
// whose invite code they used. It never fails registration: a bad code is
// ignored and the client simply signs up without a trainer.
type InvitedClientConnector interface {
	ConnectNewClient(ctx context.Context, code string, client *entities.Client)
}
