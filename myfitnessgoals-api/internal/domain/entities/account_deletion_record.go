package entities

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	DeletionStatusInProgress = "in_progress"
	DeletionStatusCompleted  = "completed"
	DeletionStatusPartial    = "partial"
	DeletionStatusFailed     = "failed"

	DeletionStepStripeCancel  = "stripe_cancel"
	DeletionStepDBTransaction = "db_transaction"

	// DeletionRetentionDays is how long deletion records are kept before purge.
	// Balances operational needs against GDPR storage limitation (Article 5(1)(e)).
	DeletionRetentionDays = 90

	// DeletionStaleThreshold is how long an in_progress record is tolerated before
	// it is considered stuck (server crash / unrecovered failure).
	DeletionStaleThreshold = 30 * time.Minute

	deletionErrorMaxLen = 500
)

type AccountDeletionRecord struct {
	ID           uuid.UUID
	AccountID    uuid.UUID
	AccountType  string
	EmailHash    string // SHA-256(lowercase email) — allows verification without retaining PII
	Status       string
	FailedStep   string
	ErrorMessage string
	RequestedAt  time.Time
	CompletedAt  *time.Time
	PurgeAfter   time.Time // record must be deleted after this date
}

func NewAccountDeletionRecord(accountID uuid.UUID, accountType, email string) *AccountDeletionRecord {
	now := time.Now().UTC()
	return &AccountDeletionRecord{
		ID:          uuid.New(),
		AccountID:   accountID,
		AccountType: accountType,
		EmailHash:   HashEmail(email),
		Status:      DeletionStatusInProgress,
		RequestedAt: now,
		PurgeAfter:  now.AddDate(0, 0, DeletionRetentionDays),
	}
}

// HashEmail returns the SHA-256 hex digest of the lowercase email.
// Used to verify deletion without retaining plaintext PII.
func HashEmail(email string) string {
	h := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	return fmt.Sprintf("%x", h)
}

// SanitizeErrorMessage truncates the message to avoid storing excessively long
// or potentially PII-containing error strings from external systems.
func SanitizeErrorMessage(msg string) string {
	runes := []rune(msg)
	if len(runes) > deletionErrorMaxLen {
		return string(runes[:deletionErrorMaxLen])
	}
	return msg
}
