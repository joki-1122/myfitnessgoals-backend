package entities

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	TrainerAccount string = "trainer"
	ClientAccount  string = "client"
	AdminAccount   string = "admin"

	CurrentTermsVersion             = "2026-03-27"
	CurrentPrivacyPolicyVersion     = "2026-03-27"
	CurrentHealthDataConsentVersion = "2026-03-27"

	UnitSystemMetric   = "metric"
	UnitSystemImperial = "imperial"
)

type Account struct {
	Id                      uuid.UUID
	Email                   valueobjects.Email
	IsEmailConfirmed        bool
	PasswordHash            valueobjects.PasswordHash
	Type                    string
	CreatedAt               time.Time
	UpdatedAt               time.Time
	LastActiveAt            time.Time // last platform activity; seeded at registration, written via AccountRepository.UpdateLastActiveAt
	DeletedAt               *time.Time
	IsDeleted               bool
	FcmToken                *string
	FcmTokenTime            *time.Time
	DeviceLanguage          string
	UnitSystem              string
	StripeCustomerId        *string
	HasFreeAccess           bool
	CanViewInternalTrainers bool
	Country                 string

	TermsAcceptedAt   *time.Time
	PrivacyAcceptedAt *time.Time
	TermsVersion      *string
	PrivacyVersion    *string

	HealthDataConsentAt      *time.Time
	HealthDataConsentVersion *string

	// Email confirmation (#355): users can use the app before confirming.
	ConfirmationEmailSentAt   *time.Time // last confirmation email (resend throttle)
	ConfirmationRemindersSent int        // reminder emails sent so far

	Assets []AccountAsset
}

func NewAccount(email, password, accountType, country string, id uuid.UUID, termsAccepted, privacyAccepted bool) (*Account, error) {
	// Aggregate all validation errors
	validationFields := make(map[string]interface{})
	var firstError string

	// Validate consent fields
	if !termsAccepted {
		validationFields["terms_accepted"] = "terms_must_be_accepted"
		if firstError == "" {
			firstError = "terms_must_be_accepted"
		}
	}

	if !privacyAccepted {
		validationFields["privacy_accepted"] = "privacy_must_be_accepted"
		if firstError == "" {
			firstError = "privacy_must_be_accepted"
		}
	}

	// Validate account type
	if accountType != TrainerAccount && accountType != ClientAccount {
		validationFields["type"] = "invalid_client_type"
		if firstError == "" {
			firstError = "invalid_client_type"
		}
	}

	// Validate and normalize country code (ISO 3166-1 alpha-2: 2 uppercase letters)
	country = strings.ToUpper(country)
	if len(country) != 2 {
		validationFields["country"] = "invalid_country_code"
		if firstError == "" {
			firstError = "invalid_country_code"
		}
	}

	// Validate email
	validatedEmail, err := valueobjects.NewEmail(email)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			validationFields["email"] = appErr.Message
			if firstError == "" {
				firstError = appErr.Message
			}
		}
	}

	// Validate password
	hashedPassword, err := valueobjects.NewPasswordHash(password)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			validationFields["password"] = appErr.Message
			if firstError == "" {
				firstError = appErr.Message
			}
		}
	}

	// If there are validation errors, return aggregated error
	if len(validationFields) > 0 {
		return nil, errors.NewValidationError(
			errors.ErrRequiredField,
			firstError, // Use first error as main message
			validationFields,
		)
	}

	nowUtc := time.Now().UTC()
	termsVersion := CurrentTermsVersion
	privacyVersion := CurrentPrivacyPolicyVersion

	a := &Account{
		Id:                      id,
		Email:                   validatedEmail,
		PasswordHash:            hashedPassword,
		Type:                    accountType,
		Country:                 country,
		DeviceLanguage:          "en",
		UnitSystem:              UnitSystemMetric,
		IsEmailConfirmed:        false,
		IsDeleted:               false,
		HasFreeAccess:           false,
		CanViewInternalTrainers: false,
		TermsAcceptedAt:         &nowUtc,
		PrivacyAcceptedAt:       &nowUtc,
		TermsVersion:            &termsVersion,
		PrivacyVersion:          &privacyVersion,
		CreatedAt:               nowUtc,
		UpdatedAt:               nowUtc,
		LastActiveAt:            nowUtc,
	}

	return a, nil
}

func (a *Account) GrantHealthDataConsent(version string) {
	nowUtc := time.Now().UTC()
	if version == "" {
		version = CurrentHealthDataConsentVersion
	}

	a.HealthDataConsentAt = &nowUtc
	a.HealthDataConsentVersion = &version
	a.UpdatedAt = nowUtc
}

func (a *Account) WithdrawHealthDataConsent() {
	a.HealthDataConsentAt = nil
	a.HealthDataConsentVersion = nil
	a.UpdatedAt = time.Now().UTC()
}

func (a *Account) ValidatePassword(oldPassword string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(a.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.NewValidationError(
			errors.ErrInvalidCredentials,
			"passwords_mismatch",
			map[string]interface{}{
				"field": "password",
			},
		)
	}

	return nil
}

func (a *Account) IsEmailVerified() error {
	if !a.IsEmailConfirmed {
		return errors.NewValidationError(
			errors.ErrEmailNotVerified,
			"email_not_confirmed",
			map[string]interface{}{
				"field": "email",
			},
		)
	}
	return nil
}

func (a *Account) ConfirmEmail() error {
	if a.IsEmailConfirmed {
		return errors.NewValidationError(
			errors.ErrRequiredField,
			"email_already_confirmed",
			map[string]interface{}{
				"field": "email",
			},
		)
	}

	a.IsEmailConfirmed = true
	return nil
}

func (a *Account) SetFcmToken(fcmToken, deviceLanguage string) {
	fcmTokenTime := time.Now().UTC()

	// Validate device language (only "en" or "hr")
	if deviceLanguage != "en" && deviceLanguage != "hr" {
		deviceLanguage = "en" // default to English
	}

	a.FcmTokenTime = &fcmTokenTime
	a.FcmToken = &fcmToken
	a.DeviceLanguage = deviceLanguage
}

func (a *Account) ClearFcmToken() {
	a.FcmToken = nil
	a.FcmTokenTime = nil
}

func (a *Account) SetUnitSystem(unitSystem string) error {
	if unitSystem != UnitSystemMetric && unitSystem != UnitSystemImperial {
		return errors.NewValidationError(
			errors.ErrRequiredField,
			"unit_system_invalid",
			map[string]interface{}{
				"field": "unit_system",
			},
		)
	}

	a.UnitSystem = unitSystem
	a.UpdatedAt = time.Now().UTC()
	return nil
}

func (a *Account) SetCanViewInternalTrainers(canView bool) {
	a.CanViewInternalTrainers = canView
	a.UpdatedAt = time.Now().UTC()
}

func (a *Account) ChangePassword(newPassword string) error {
	hashedPassword, err := valueobjects.NewPasswordHash(newPassword)
	if err != nil {
		return err
	}

	a.PasswordHash = hashedPassword

	return nil
}

func (a *Account) CheckIsFreeAccess() bool {
	return a.Type == ClientAccount || (a.Type == TrainerAccount && a.HasFreeAccess)
}

func (a *Account) CanSubscribe() error {
	if err := a.RequireConfirmedEmail(); err != nil {
		return err
	}

	if a.Type == ClientAccount {
		return errors.NewValidationError(
			errors.ErrRequiredField,
			"client_cannot_subscribe",
			map[string]interface{}{
				"field": "type",
			},
		)
	}

	if a.Type == TrainerAccount && a.HasFreeAccess {
		return errors.NewValidationError(
			errors.ErrRequiredField,
			"account_free_access",
			map[string]interface{}{
				"field": "has_free_access",
			},
		)
	}

	return nil
}

// Anonymize replaces PII with non-identifiable placeholders for GDPR-compliant
// soft deletion. Email uses a unique GUID to avoid unique-index collisions.
// Preserves account ID for relational integrity.
func (a *Account) Anonymize() {
	nowUtc := time.Now().UTC()

	a.Email = valueobjects.Email(fmt.Sprintf("deleted-%s@deleted.local", uuid.New().String()))
	a.PasswordHash = ""
	a.FcmToken = nil
	a.FcmTokenTime = nil
	a.StripeCustomerId = nil
	a.HealthDataConsentAt = nil
	a.HealthDataConsentVersion = nil
	a.IsDeleted = true
	a.DeletedAt = &nowUtc
	a.UpdatedAt = nowUtc
}

// AnonymizedName returns a placeholder name like "Deleted 4829".
func AnonymizedName() string {
	return fmt.Sprintf("Deleted %04d", rand.Intn(10000))
}

// ConfirmationResendCooldown is the minimum time between two confirmation
// emails requested by the user.
const ConfirmationResendCooldown = time.Minute

// RequireConfirmedEmail guards actions that need a proven email address
// (payments, a public portfolio, new chats with strangers).
func (a *Account) RequireConfirmedEmail() error {
	if a.IsEmailConfirmed {
		return nil
	}
	return errors.NewForbiddenError(errors.ErrEmailNotVerified, "email_confirmation_required")
}

// CanResendConfirmation reports whether a new confirmation email may be sent now.
func (a *Account) CanResendConfirmation(now time.Time) error {
	if a.IsEmailConfirmed {
		return errors.NewValidationError(errors.ErrRequiredField, "email_already_confirmed",
			map[string]interface{}{"field": "email"})
	}
	if a.ConfirmationEmailSentAt != nil && now.Sub(*a.ConfirmationEmailSentAt) < ConfirmationResendCooldown {
		return errors.NewConflictError(errors.ErrRequiredField, "confirmation_recently_sent")
	}
	return nil
}

// RecordConfirmationEmailSent stamps when a confirmation email went out.
func (a *Account) RecordConfirmationEmailSent(now time.Time) {
	sent := now.UTC()
	a.ConfirmationEmailSentAt = &sent
	a.UpdatedAt = sent
}

// ChangeUnconfirmedEmail fixes a typo in the address before it is confirmed.
// A confirmed address can't be changed this way.
func (a *Account) ChangeUnconfirmedEmail(newEmail string, now time.Time) error {
	if a.IsEmailConfirmed {
		return errors.NewValidationError(errors.ErrRequiredField, "email_already_confirmed",
			map[string]interface{}{"field": "email"})
	}
	email, err := valueobjects.NewEmail(newEmail)
	if err != nil {
		return err
	}
	if email == a.Email {
		return errors.NewValidationError(errors.ErrRequiredField, "email_unchanged",
			map[string]interface{}{"field": "email"})
	}
	a.Email = email
	a.ConfirmationEmailSentAt = nil
	a.ConfirmationRemindersSent = 0
	a.UpdatedAt = now.UTC()
	return nil
}
