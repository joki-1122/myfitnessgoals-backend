package dtos

import "time"

type PrivacyConsentDto struct {
	HealthDataConsent        bool       `json:"health_data_consent"`
	HealthDataConsentAt      *time.Time `json:"health_data_consent_at"`
	HealthDataConsentVersion *string    `json:"health_data_consent_version"`
	PrivacyAcceptedAt        *time.Time `json:"privacy_accepted_at"`
	PrivacyVersion           *string    `json:"privacy_version"`
	TermsAcceptedAt          *time.Time `json:"terms_accepted_at"`
	TermsVersion             *string    `json:"terms_version"`
}
