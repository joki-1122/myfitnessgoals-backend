package dtos

// EmailConfirmationResultDto is the outcome of following a confirmation link.
type EmailConfirmationResultDto struct {
	AccountType      string `json:"account_type"`
	AlreadyConfirmed bool   `json:"already_confirmed"`
}

// EmailStatusDto tells the app whether to show the "confirm your email" banner.
type EmailStatusDto struct {
	Email          string `json:"email"`
	EmailConfirmed bool   `json:"email_confirmed"`
}
