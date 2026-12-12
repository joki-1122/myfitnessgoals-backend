package repositories

import (
	"context"
	"errors"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

// ErrInviteCodeTaken means a new invite code is already used by another
// trainer, as a current or previous code.
var ErrInviteCodeTaken = errors.New("invite code already taken")

// TrainerInviteRepository stores trainers' invite codes and the clients who
// joined through them (#356).
type TrainerInviteRepository interface {
	// GetByTrainerId returns nil, nil when the trainer has no invite yet.
	GetByTrainerId(ctx context.Context, trainerId uuid.UUID) (*entities.TrainerInvite, error)
	// GetByCode finds the invite by its current code or a previous one
	// (#371). It returns nil, nil for an unknown code.
	GetByCode(ctx context.Context, code string) (*entities.TrainerInvite, error)
	Create(ctx context.Context, invite *entities.TrainerInvite) error
	Update(ctx context.Context, invite *entities.TrainerInvite) error
	// ChangeCode saves the invite's new code and keeps previousCode working
	// as an alias, releasing the oldest aliases above MaxInviteCodeAliases.
	// It returns ErrInviteCodeTaken (or a unique violation, in a race) when
	// the code belongs to another trainer.
	ChangeCode(ctx context.Context, invite *entities.TrainerInvite, previousCode string) error
	CreateSignup(ctx context.Context, signup *entities.TrainerInviteSignup) error
	CountSignups(ctx context.Context, trainerId uuid.UUID) (int, error)
}
