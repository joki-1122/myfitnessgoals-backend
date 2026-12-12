package requests

import "myfitnessgoals-api/internal/application/commands"

type CreateSubscriptionRequest struct {
	Plan string `json:"plan"`
}

func (r *CreateSubscriptionRequest) ToCommand() commands.CreateSubscriptionCommand {
	return commands.CreateSubscriptionCommand{
		Plan: r.Plan,
	}
}
