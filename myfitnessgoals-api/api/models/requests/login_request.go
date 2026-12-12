package requests

import "myfitnessgoals-api/internal/application/commands"

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (req *LoginRequest) ToLoginCommand() *commands.LoginCommand {
	return &commands.LoginCommand{
		Email:    req.Email,
		Password: req.Password,
	}
}
