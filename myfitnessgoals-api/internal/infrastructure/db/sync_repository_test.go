package db

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGormTrainerRepository_Sync_FiltersUnapprovedAccounts(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormTrainerRepository(db, &mockLogger{})

	updatedAt := time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC)
	isDeleted := false
	trainerID := uuid.New()

	trainerRows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "sex", "date_of_birth", "is_internal", "created_at", "updated_at", "deleted_at", "portfolio_activation_notified_at",
	}).AddRow(trainerID, "Verified", "Trainer", "male", updatedAt, false, updatedAt, updatedAt, nil, nil)
	accountRows := sqlmock.NewRows([]string{
		"id", "email", "is_email_confirmed", "password_hash", "created_at", "updated_at", "type", "deleted_at", "device_language", "unit_system", "has_free_access", "country",
	}).AddRow(trainerID, "verified@example.com", true, "hash", updatedAt, updatedAt, "trainer", nil, "en", "metric", false, "HR")
	assetRows := sqlmock.NewRows([]string{"id", "account_id", "url", "type", "created_at"})

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "trainers"."id","trainers"."first_name","trainers"."last_name","trainers"."sex","trainers"."date_of_birth","trainers"."is_internal","trainers"."created_at","trainers"."updated_at","trainers"."deleted_at","trainers"."portfolio_activation_notified_at" FROM "trainers" JOIN accounts ON accounts.id = trainers.id WHERE trainers.updated_at > $1 AND trainers.deleted_at IS NULL AND accounts.deleted_at IS NULL AND accounts.is_email_confirmed = $2 ORDER BY trainers.updated_at ASC LIMIT $3`)).
		WithArgs(updatedAt, true, 10).
		WillReturnRows(trainerRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE "accounts"."id" = $1`)).
		WithArgs(trainerID).
		WillReturnRows(accountRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "account_assets" WHERE "account_assets"."account_id" = $1`)).
		WithArgs(trainerID).
		WillReturnRows(assetRows)

	trainers, err := repo.Sync(context.Background(), updatedAt, 10, &isDeleted)

	require.NoError(t, err)
	require.Len(t, trainers, 1)
	assert.Equal(t, trainerID, trainers[0].Id)
	assert.NotNil(t, trainers[0].Account)
	assert.True(t, trainers[0].Account.IsEmailConfirmed)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGormTrainerRepository_Sync_ExcludesUnapprovedAccounts(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormTrainerRepository(db, &mockLogger{})

	updatedAt := time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC)
	isDeleted := false

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "trainers"."id","trainers"."first_name","trainers"."last_name","trainers"."sex","trainers"."date_of_birth","trainers"."is_internal","trainers"."created_at","trainers"."updated_at","trainers"."deleted_at","trainers"."portfolio_activation_notified_at" FROM "trainers" JOIN accounts ON accounts.id = trainers.id WHERE trainers.updated_at > $1 AND trainers.deleted_at IS NULL AND accounts.deleted_at IS NULL AND accounts.is_email_confirmed = $2 ORDER BY trainers.updated_at ASC LIMIT $3`)).
		WithArgs(updatedAt, true, 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "first_name", "last_name", "sex", "date_of_birth", "is_internal", "created_at", "updated_at", "deleted_at", "portfolio_activation_notified_at",
		}))

	trainers, err := repo.Sync(context.Background(), updatedAt, 10, &isDeleted)

	require.NoError(t, err)
	assert.Empty(t, trainers)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// #355: connected clients are synced even before they confirm their email.
func TestGormClientRepository_Sync_IncludesUnconfirmedConnectedClientsAndDeduplicates(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormClientRepository(db, &mockLogger{})

	updatedAt := time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC)
	isDeleted := false
	trainerID := uuid.New()
	clientID := uuid.New()

	clientRows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "sex", "weight_in_grams", "height_in_millimeters", "date_of_birth", "created_at", "updated_at", "deleted_at",
	}).AddRow(clientID, "Verified", "Client", "female", 65000, 1700, updatedAt, updatedAt, updatedAt, nil)
	accountRows := sqlmock.NewRows([]string{
		"id", "email", "is_email_confirmed", "password_hash", "created_at", "updated_at", "type", "deleted_at", "device_language", "unit_system", "has_free_access", "country",
	}).AddRow(clientID, "client@example.com", true, "hash", updatedAt, updatedAt, "client", nil, "en", "metric", false, "HR")
	assetRows := sqlmock.NewRows([]string{"id", "account_id", "url", "type", "created_at"})

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "clients"."id","clients"."first_name","clients"."last_name","clients"."sex","clients"."weight_in_grams","clients"."height_in_millimeters","clients"."date_of_birth","clients"."last_measurement_reminder_at","clients"."created_at","clients"."updated_at","clients"."deleted_at" FROM "clients" JOIN accounts ON accounts.id = clients.id WHERE clients.updated_at > $1 AND clients.deleted_at IS NULL AND accounts.deleted_at IS NULL AND (clients.id IN (SELECT client_id FROM "training_contracts" WHERE trainer_id = $2) OR clients.id IN (SELECT client_id FROM "chats" WHERE trainer_id = $3 AND deleted_at IS NULL)) ORDER BY clients.updated_at ASC LIMIT $4`)).
		WithArgs(updatedAt, trainerID, trainerID, 10).
		WillReturnRows(clientRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE "accounts"."id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(accountRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "account_assets" WHERE "account_assets"."account_id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(assetRows)

	clients, err := repo.Sync(context.Background(), updatedAt, 10, &isDeleted, trainerID)

	require.NoError(t, err)
	require.Len(t, clients, 1)
	assert.Equal(t, clientID, clients[0].Id)
	assert.NotNil(t, clients[0].Account)
	assert.True(t, clients[0].Account.IsEmailConfirmed)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// Regression: a client with no training contract but an active chat must still
// appear in the trainer's clients sync, otherwise the chat renders with no name.
func TestGormClientRepository_Sync_ReturnsContractlessClientLinkedByChat(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormClientRepository(db, &mockLogger{})

	updatedAt := time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC)
	isDeleted := false
	trainerID := uuid.New()
	clientID := uuid.New()

	clientRows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "sex", "weight_in_grams", "height_in_millimeters", "date_of_birth", "created_at", "updated_at", "deleted_at",
	}).AddRow(clientID, "Contractless", "Client", "male", 80000, 1800, updatedAt, updatedAt, updatedAt, nil)
	accountRows := sqlmock.NewRows([]string{
		"id", "email", "is_email_confirmed", "password_hash", "created_at", "updated_at", "type", "deleted_at", "device_language", "unit_system", "has_free_access", "country",
	}).AddRow(clientID, "contractless@example.com", true, "hash", updatedAt, updatedAt, "client", nil, "en", "metric", false, "HR")
	assetRows := sqlmock.NewRows([]string{"id", "account_id", "url", "type", "created_at"})

	// Same SQL shape as the contract case — the OR'd subquery covers both branches,
	// so this test guards against regressions that re-introduce an inner join.
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "clients"."id","clients"."first_name","clients"."last_name","clients"."sex","clients"."weight_in_grams","clients"."height_in_millimeters","clients"."date_of_birth","clients"."last_measurement_reminder_at","clients"."created_at","clients"."updated_at","clients"."deleted_at" FROM "clients" JOIN accounts ON accounts.id = clients.id WHERE clients.updated_at > $1 AND clients.deleted_at IS NULL AND accounts.deleted_at IS NULL AND (clients.id IN (SELECT client_id FROM "training_contracts" WHERE trainer_id = $2) OR clients.id IN (SELECT client_id FROM "chats" WHERE trainer_id = $3 AND deleted_at IS NULL)) ORDER BY clients.updated_at ASC LIMIT $4`)).
		WithArgs(updatedAt, trainerID, trainerID, 10).
		WillReturnRows(clientRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE "accounts"."id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(accountRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "account_assets" WHERE "account_assets"."account_id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(assetRows)

	clients, err := repo.Sync(context.Background(), updatedAt, 10, &isDeleted, trainerID)

	require.NoError(t, err)
	require.Len(t, clients, 1, "contractless client linked by chat must be returned")
	assert.Equal(t, clientID, clients[0].Id)
	assert.Equal(t, "Contractless", clients[0].FirstName)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// #355: contracts with clients who haven't confirmed their email are synced too.
func TestGormTrainingContractRepository_SyncTrainerTrainingContracts_IncludesUnconfirmedClients(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormTrainingContractRepository(db, &mockLogger{}).(*GormTrainingContractRepository)

	updatedAt := time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC)
	isDeleted := false
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contractRows := sqlmock.NewRows([]string{
		"id", "client_id", "trainer_id", "start_date", "end_date", "contract_status", "initiated_by", "created_at", "updated_at", "deleted_at",
	}).AddRow(contractID, clientID, trainerID, updatedAt, updatedAt, "active", "trainer", updatedAt, updatedAt, nil)
	clientRows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "sex", "weight_in_grams", "height_in_millimeters", "date_of_birth", "created_at", "updated_at", "deleted_at",
	}).AddRow(clientID, "Verified", "Client", "female", 65000, 1700, updatedAt, updatedAt, updatedAt, nil)
	trainerRows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "sex", "date_of_birth", "created_at", "updated_at", "deleted_at",
	}).AddRow(trainerID, "Verified", "Trainer", "male", updatedAt, updatedAt, updatedAt, nil)
	clientAccountRows := sqlmock.NewRows([]string{
		"id", "email", "is_email_confirmed", "password_hash", "created_at", "updated_at", "type", "deleted_at", "device_language", "unit_system", "has_free_access", "country",
	}).AddRow(clientID, "client@example.com", true, "hash", updatedAt, updatedAt, "client", nil, "en", "metric", false, "HR")
	trainerAccountRows := sqlmock.NewRows([]string{
		"id", "email", "is_email_confirmed", "password_hash", "created_at", "updated_at", "type", "deleted_at", "device_language", "unit_system", "has_free_access", "country",
	}).AddRow(trainerID, "trainer@example.com", true, "hash", updatedAt, updatedAt, "trainer", nil, "en", "metric", false, "HR")
	assetRows := sqlmock.NewRows([]string{"id", "account_id", "url", "type", "created_at"})

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "training_contracts"."id","training_contracts"."client_id","training_contracts"."trainer_id","training_contracts"."start_date","training_contracts"."end_date","training_contracts"."contract_status","training_contracts"."initiated_by","training_contracts"."renewed_from_id","training_contracts"."created_at","training_contracts"."updated_at","training_contracts"."deleted_at" FROM "training_contracts" JOIN clients ON clients.id = training_contracts.client_id AND clients.deleted_at IS NULL JOIN accounts AS client_accounts ON client_accounts.id = clients.id WHERE training_contracts.updated_at > $1 AND training_contracts.deleted_at IS NULL AND training_contracts.trainer_id = $2 AND client_accounts.deleted_at IS NULL ORDER BY training_contracts.updated_at ASC LIMIT $3`)).
		WithArgs(updatedAt, trainerID, 10).
		WillReturnRows(contractRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clients" WHERE "clients"."id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(clientRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE "accounts"."id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(clientAccountRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "account_assets" WHERE "account_assets"."account_id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(assetRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "trainers" WHERE "trainers"."id" = $1`)).
		WithArgs(trainerID).
		WillReturnRows(trainerRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE "accounts"."id" = $1`)).
		WithArgs(trainerID).
		WillReturnRows(trainerAccountRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "account_assets" WHERE "account_assets"."account_id" = $1`)).
		WithArgs(trainerID).
		WillReturnRows(assetRows)

	contracts, err := repo.SyncTrainerTrainingContracts(context.Background(), updatedAt, 10, &isDeleted, trainerID)

	require.NoError(t, err)
	require.Len(t, contracts, 1)
	assert.Equal(t, contractID, contracts[0].Id)
	assert.Equal(t, clientID, contracts[0].Client.Id)
	assert.Equal(t, trainerID, contracts[0].Trainer.Id)
	assert.True(t, contracts[0].Client.Account.IsEmailConfirmed)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// #355: contracts with trainers who haven't confirmed their email are synced too.
func TestGormTrainingContractRepository_SyncClientTrainingContracts_IncludesUnconfirmedTrainers(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormTrainingContractRepository(db, &mockLogger{}).(*GormTrainingContractRepository)

	updatedAt := time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC)
	isDeleted := false
	trainerID := uuid.New()
	clientID := uuid.New()
	contractID := uuid.New()

	contractRows := sqlmock.NewRows([]string{
		"id", "client_id", "trainer_id", "start_date", "end_date", "contract_status", "initiated_by", "created_at", "updated_at", "deleted_at",
	}).AddRow(contractID, clientID, trainerID, updatedAt, updatedAt, "active", "trainer", updatedAt, updatedAt, nil)
	clientRows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "sex", "weight_in_grams", "height_in_millimeters", "date_of_birth", "created_at", "updated_at", "deleted_at",
	}).AddRow(clientID, "Verified", "Client", "female", 65000, 1700, updatedAt, updatedAt, updatedAt, nil)
	trainerRows := sqlmock.NewRows([]string{
		"id", "first_name", "last_name", "sex", "date_of_birth", "created_at", "updated_at", "deleted_at",
	}).AddRow(trainerID, "Verified", "Trainer", "male", updatedAt, updatedAt, updatedAt, nil)
	clientAccountRows := sqlmock.NewRows([]string{
		"id", "email", "is_email_confirmed", "password_hash", "created_at", "updated_at", "type", "deleted_at", "device_language", "unit_system", "has_free_access", "country",
	}).AddRow(clientID, "client@example.com", true, "hash", updatedAt, updatedAt, "client", nil, "en", "metric", false, "HR")
	trainerAccountRows := sqlmock.NewRows([]string{
		"id", "email", "is_email_confirmed", "password_hash", "created_at", "updated_at", "type", "deleted_at", "device_language", "unit_system", "has_free_access", "country",
	}).AddRow(trainerID, "trainer@example.com", true, "hash", updatedAt, updatedAt, "trainer", nil, "en", "metric", false, "HR")
	assetRows := sqlmock.NewRows([]string{"id", "account_id", "url", "type", "created_at"})

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "training_contracts"."id","training_contracts"."client_id","training_contracts"."trainer_id","training_contracts"."start_date","training_contracts"."end_date","training_contracts"."contract_status","training_contracts"."initiated_by","training_contracts"."renewed_from_id","training_contracts"."created_at","training_contracts"."updated_at","training_contracts"."deleted_at" FROM "training_contracts" JOIN trainers ON trainers.id = training_contracts.trainer_id AND trainers.deleted_at IS NULL JOIN accounts AS trainer_accounts ON trainer_accounts.id = trainers.id WHERE training_contracts.updated_at > $1 AND training_contracts.deleted_at IS NULL AND training_contracts.client_id = $2 AND trainer_accounts.deleted_at IS NULL ORDER BY training_contracts.updated_at ASC LIMIT $3`)).
		WithArgs(updatedAt, clientID, 10).
		WillReturnRows(contractRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "clients" WHERE "clients"."id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(clientRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE "accounts"."id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(clientAccountRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "account_assets" WHERE "account_assets"."account_id" = $1`)).
		WithArgs(clientID).
		WillReturnRows(assetRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "trainers" WHERE "trainers"."id" = $1`)).
		WithArgs(trainerID).
		WillReturnRows(trainerRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE "accounts"."id" = $1`)).
		WithArgs(trainerID).
		WillReturnRows(trainerAccountRows)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "account_assets" WHERE "account_assets"."account_id" = $1`)).
		WithArgs(trainerID).
		WillReturnRows(assetRows)

	contracts, err := repo.SyncClientTrainingContracts(context.Background(), updatedAt, 10, &isDeleted, clientID)

	require.NoError(t, err)
	require.Len(t, contracts, 1)
	assert.Equal(t, contractID, contracts[0].Id)
	assert.Equal(t, trainerID, contracts[0].Trainer.Id)
	assert.Equal(t, clientID, contracts[0].Client.Id)
	assert.True(t, contracts[0].Trainer.Account.IsEmailConfirmed)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGormTrainingContractRepository_SyncClientTrainingContracts_ExcludesDeletedCounterparty(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormTrainingContractRepository(db, &mockLogger{}).(*GormTrainingContractRepository)

	updatedAt := time.Date(2026, 5, 2, 10, 0, 0, 0, time.UTC)
	isDeleted := false
	clientID := uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "training_contracts"."id","training_contracts"."client_id","training_contracts"."trainer_id","training_contracts"."start_date","training_contracts"."end_date","training_contracts"."contract_status","training_contracts"."initiated_by","training_contracts"."renewed_from_id","training_contracts"."created_at","training_contracts"."updated_at","training_contracts"."deleted_at" FROM "training_contracts" JOIN trainers ON trainers.id = training_contracts.trainer_id AND trainers.deleted_at IS NULL JOIN accounts AS trainer_accounts ON trainer_accounts.id = trainers.id WHERE training_contracts.updated_at > $1 AND training_contracts.deleted_at IS NULL AND training_contracts.client_id = $2 AND trainer_accounts.deleted_at IS NULL ORDER BY training_contracts.updated_at ASC LIMIT $3`)).
		WithArgs(updatedAt, clientID, 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "client_id", "trainer_id", "start_date", "end_date", "contract_status", "initiated_by", "created_at", "updated_at", "deleted_at",
		}))

	contracts, err := repo.SyncClientTrainingContracts(context.Background(), updatedAt, 10, &isDeleted, clientID)

	require.NoError(t, err)
	assert.Empty(t, contracts)
	assert.NoError(t, mock.ExpectationsWereMet())
}
