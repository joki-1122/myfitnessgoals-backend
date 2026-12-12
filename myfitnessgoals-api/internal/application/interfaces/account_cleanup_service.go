package interfaces

import (
	"context"

	"github.com/google/uuid"
)

type AccountCleanupService interface {
	CleanupAccount(ctx context.Context, accountID uuid.UUID, accountType, email string) error
}
