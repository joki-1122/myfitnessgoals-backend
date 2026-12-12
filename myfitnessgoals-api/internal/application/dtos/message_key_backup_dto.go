package dtos

import (
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/entities"
)

type MessageKeyBackupDto struct {
	Id                uuid.UUID `json:"id"`
	WrappedKey        string    `json:"wrapped_key"`
	WrappingAlgorithm string    `json:"wrapping_algorithm"`
	KeyVersion        int       `json:"key_version"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func ToMessageKeyBackupDto(backup *entities.MessageKeyBackup) *MessageKeyBackupDto {
	if backup == nil {
		return nil
	}

	return &MessageKeyBackupDto{
		Id:                backup.Id,
		WrappedKey:        backup.WrappedKey,
		WrappingAlgorithm: backup.WrappingAlgorithm,
		KeyVersion:        backup.KeyVersion,
		CreatedAt:         backup.CreatedAt,
		UpdatedAt:         backup.UpdatedAt,
	}
}
