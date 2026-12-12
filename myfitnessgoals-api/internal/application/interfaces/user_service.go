package interfaces

import (
	"context"
	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type UserService interface {
	UpdatePassword(context.Context, *commands.UpdatePasswordCommand) error
	UpdateProfile(context.Context, *commands.UpdateProfileCommand) error
	GetPrivacyConsent(context.Context) (*dtos.PrivacyConsentDto, error)
	UpdatePrivacyConsent(context.Context, *commands.UpdatePrivacyConsentCommand) (*dtos.PrivacyConsentDto, error)
}
