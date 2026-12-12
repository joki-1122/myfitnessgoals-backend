package entities

import (
	"time"

	"github.com/google/uuid"
)

type MessageKeyBackup struct {
	Id                uuid.UUID `json:"id"`
	AccountId         uuid.UUID `json:"account_id"`
	WrappedKey        string    `json:"wrapped_key"`
	WrappingAlgorithm string    `json:"wrapping_algorithm"`
	KeyVersion        int       `json:"key_version"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func NewMessageKeyBackup(accountId uuid.UUID, wrappedKey, wrappingAlgorithm string, keyVersion int) *MessageKeyBackup {
	now := time.Now().UTC()

	return &MessageKeyBackup{
		Id:                uuid.New(),
		AccountId:         accountId,
		WrappedKey:        wrappedKey,
		WrappingAlgorithm: wrappingAlgorithm,
		KeyVersion:        keyVersion,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}
