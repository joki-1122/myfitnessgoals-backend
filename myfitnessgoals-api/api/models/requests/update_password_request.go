package requests

import "myfitnessgoals-api/internal/application/commands"

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (r *UpdatePasswordRequest) ToCommand() commands.UpdatePasswordCommand {
	return commands.UpdatePasswordCommand{
		OldPassword: r.OldPassword,
		NewPassword: r.NewPassword,
	}
}
