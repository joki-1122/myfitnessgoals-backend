package requests

import "myfitnessgoals-api/internal/application/commands"

type CreateMessageKeyBackupRequest struct {
	WrappedKey        string `json:"wrapped_key"`
	WrappingAlgorithm string `json:"wrapping_algorithm"`
	KeyVersion        int    `json:"key_version"`
}

func (r *CreateMessageKeyBackupRequest) ToCommand() *commands.CreateMessageKeyBackupCommand {
	return &commands.CreateMessageKeyBackupCommand{
		WrappedKey:        r.WrappedKey,
		WrappingAlgorithm: r.WrappingAlgorithm,
		KeyVersion:        r.KeyVersion,
	}
}
