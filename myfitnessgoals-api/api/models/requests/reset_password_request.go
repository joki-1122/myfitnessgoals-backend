package requests

import (
	"myfitnessgoals-api/internal/application/commands"
)

type ResetPasswordRequest struct {
	ResetToken  string `json:"reset_token"`
	NewPassword string `json:"new_password"`
}

func (r *ResetPasswordRequest) ToCommand() *commands.ResetPasswordCommand {
	return &commands.ResetPasswordCommand{
		ResetToken:  r.ResetToken,
		NewPassword: r.NewPassword,
	}
}
