package db

import "myfitnessgoals-api/internal/domain/entities"

func toDBMessageKeyBackup(backup *entities.MessageKeyBackup) MessageKeyBackup {
	return MessageKeyBackup{
		Id:                backup.Id,
		AccountId:         backup.AccountId,
		WrappedKey:        backup.WrappedKey,
		WrappingAlgorithm: backup.WrappingAlgorithm,
		KeyVersion:        backup.KeyVersion,
		CreatedAt:         backup.CreatedAt,
		UpdatedAt:         backup.UpdatedAt,
	}
}

func toEntityMessageKeyBackup(dbBackup *MessageKeyBackup) *entities.MessageKeyBackup {
	return &entities.MessageKeyBackup{
		Id:                dbBackup.Id,
		AccountId:         dbBackup.AccountId,
		WrappedKey:        dbBackup.WrappedKey,
		WrappingAlgorithm: dbBackup.WrappingAlgorithm,
		KeyVersion:        dbBackup.KeyVersion,
		CreatedAt:         dbBackup.CreatedAt,
		UpdatedAt:         dbBackup.UpdatedAt,
	}
}
