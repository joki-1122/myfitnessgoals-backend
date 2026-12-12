package requests

import "myfitnessgoals-api/internal/application/commands"

type RegisterFcmTokenRequest struct {
	FcmToken       string `json:"fcm_token" validate:"required"`
	DeviceLanguage string `json:"device_language" validate:"required,oneof=en hr"`
}

func (r *RegisterFcmTokenRequest) ToRegisterFcmTokenCommand() *commands.RegisterFcmTokenCommand {
	return &commands.RegisterFcmTokenCommand{
		FcmToken:       r.FcmToken,
		DeviceLanguage: r.DeviceLanguage,
	}
}
