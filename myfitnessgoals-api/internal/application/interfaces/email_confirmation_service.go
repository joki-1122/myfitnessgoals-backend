package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/dtos"
)

// EmailConfirmationService confirms emails after sign-up (#355).
type EmailConfirmationService interface {
	// Confirm marks the email confirmed from a link token (no login needed).
	Confirm(ctx context.Context, token string) (*dtos.EmailConfirmationResultDto, error)
	// Resend sends a new confirmation link to the current user.
	Resend(ctx context.Context) error
	// ChangeEmail fixes a typo in the current user's unconfirmed address.
	ChangeEmail(ctx context.Context, newEmail string) error
	// Status returns the current user's email and whether it is confirmed.
	Status(ctx context.Context) (*dtos.EmailStatusDto, error)
}
