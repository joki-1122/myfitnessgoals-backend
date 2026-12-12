package requests

import "myfitnessgoals-api/internal/application/commands"

type UpdatePrivacyConsentRequest struct {
	HealthDataConsent bool `json:"health_data_consent"`
}

func (r *UpdatePrivacyConsentRequest) ToCommand() *commands.UpdatePrivacyConsentCommand {
	return &commands.UpdatePrivacyConsentCommand{
		ConsentGiven: r.HealthDataConsent,
	}
}
