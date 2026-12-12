package requests

import "myfitnessgoals-api/internal/application/commands"

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

func (r *ForgotPasswordRequest) ToCommand() *commands.ForgotPasswordCommand {
	return &commands.ForgotPasswordCommand{
		Email: r.Email,
	}
}
