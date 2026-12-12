package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/dtos"
)

type AccountService interface {
	Login(context.Context, *commands.LoginCommand) (*commands.LoginResult, error)
	RegisterFcmToken(context.Context, *commands.RegisterFcmTokenCommand) error
	UnregisterFcmToken(context.Context) error
	ForgotPassword(context.Context, *commands.ForgotPasswordCommand) error
	ResetPassword(context.Context, *commands.ResetPasswordCommand) error
	ChangePassword(context.Context, *commands.UpdatePasswordCommand) error
	RefreshToken(context.Context, *commands.RefreshTokenCommand) (string, error)
	UploadAsset(context.Context, *commands.UploadAssetCommand) (*dtos.AccountAssetDto, error)
	DeleteAsset(context.Context, *commands.DeleteAssetCommand) error
	DeleteAccount(context.Context) error
}
