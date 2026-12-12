package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type MessageKeyBackupService interface {
	Save(ctx context.Context, command *commands.CreateMessageKeyBackupCommand) (*dtos.MessageKeyBackupDto, error)
	Get(ctx context.Context) (*dtos.MessageKeyBackupDto, error)
}
