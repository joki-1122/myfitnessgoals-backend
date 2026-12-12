package requests

type AdminLoginRequest struct {
	AzureToken string `json:"azure_token"`
}

type UpdateFreeAccessRequest struct {
	HasFreeAccess bool `json:"has_free_access"`
}

type UpdateTrainerInternalRequest struct {
	IsInternal bool `json:"is_internal"`
}

type UpdateTrainerVerifiedRequest struct {
	IsVerified bool `json:"is_verified"`
}

type UpdateTrainerFeaturedRequest struct {
	IsFeatured bool `json:"is_featured"`
}

type UpdateInternalTrainerAccessRequest struct {
	CanViewInternalTrainers bool `json:"can_view_internal_trainers"`
}

type UpdateInternalTrainerAccessByEmailRequest struct {
	Email                   string `json:"email"`
	CanViewInternalTrainers bool   `json:"can_view_internal_trainers"`
}

type InviteAffiliateRequest struct {
	TrainerID            string  `json:"trainer_id"`
	ContractTerms        string  `json:"contract_terms"`
	CommissionPercentage float64 `json:"commission_percentage"`
}
