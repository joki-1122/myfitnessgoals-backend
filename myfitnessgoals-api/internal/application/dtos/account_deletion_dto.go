package dtos

import (
	"time"

	"myfitnessgoals-api/internal/domain/entities"
)

type AccountDeletionRecordDto struct {
	ID           string     `json:"id"`
	AccountID    string     `json:"account_id"`
	AccountType  string     `json:"account_type"`
	EmailHash    string     `json:"email_hash"` // SHA-256(email) — verify via hash, not plaintext
	Status       string     `json:"status"`
	FailedStep   string     `json:"failed_step,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
	RequestedAt  time.Time  `json:"requested_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	PurgeAfter   time.Time  `json:"purge_after"`
}

func ToAccountDeletionRecordDto(e *entities.AccountDeletionRecord) AccountDeletionRecordDto {
	return AccountDeletionRecordDto{
		ID:           e.ID.String(),
		AccountID:    e.AccountID.String(),
		AccountType:  e.AccountType,
		EmailHash:    e.EmailHash,
		Status:       e.Status,
		FailedStep:   e.FailedStep,
		ErrorMessage: e.ErrorMessage,
		RequestedAt:  e.RequestedAt,
		CompletedAt:  e.CompletedAt,
		PurgeAfter:   e.PurgeAfter,
	}
}
