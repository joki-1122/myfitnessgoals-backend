package db

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func newMockGorm(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, DSN: "mock", PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	return gdb, mock
}

func TestNotificationRepository_Claim(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewNotificationRepository(gdb, &mockLogger{})
	accountId := uuid.New()
	sentAt := time.Date(2026, 11, 14, 8, 0, 0, 0, time.UTC)

	mock.ExpectExec(`(?s)INSERT INTO notification_deliveries.*ON CONFLICT DO NOTHING`).
		WithArgs(accountId, "client_missed_session", "session-1", sentAt).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`(?s)INSERT INTO notification_deliveries`).
		WithArgs(accountId, "client_missed_session", "session-1", sentAt).
		WillReturnResult(sqlmock.NewResult(0, 0))

	first, err := repo.Claim(context.Background(), accountId, valueobjects.NotificationClientMissedSession, "session-1", sentAt)
	require.NoError(t, err)
	assert.True(t, first)

	second, err := repo.Claim(context.Background(), accountId, valueobjects.NotificationClientMissedSession, "session-1", sentAt)
	require.NoError(t, err)
	assert.False(t, second, "an existing row means it was already sent")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNotificationRepository_GetOverridesForAccounts(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewNotificationRepository(gdb, &mockLogger{})
	a, b := uuid.New(), uuid.New()

	empty, err := repo.GetOverridesForAccounts(context.Background(), nil, valueobjects.NotificationPlanUpdated)
	require.NoError(t, err)
	assert.Empty(t, empty, "no query for an empty id list")

	mock.ExpectQuery(`(?s)SELECT account_id, enabled FROM "notification_preferences" WHERE notification_type = \$1 AND account_id IN \(\$2,\$3\)`).
		WithArgs("plan_updated", a, b).
		WillReturnRows(sqlmock.NewRows([]string{"account_id", "enabled"}).AddRow(a, false))

	got, err := repo.GetOverridesForAccounts(context.Background(), uuid.UUIDs{a, b}, valueobjects.NotificationPlanUpdated)
	require.NoError(t, err)
	assert.Equal(t, map[uuid.UUID]bool{a: false}, got)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNotificationRepository_GetOverridesAndUpsert(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewNotificationRepository(gdb, &mockLogger{})
	accountId := uuid.New()

	mock.ExpectQuery(`(?s)SELECT notification_type, enabled FROM "notification_preferences" WHERE account_id = \$1`).
		WithArgs(accountId).
		WillReturnRows(sqlmock.NewRows([]string{"notification_type", "enabled"}).AddRow("contract_ending", false))

	got, err := repo.GetOverrides(context.Background(), accountId)
	require.NoError(t, err)
	assert.Equal(t, map[valueobjects.NotificationType]bool{valueobjects.NotificationContractEnding: false}, got)

	mock.ExpectBegin()
	mock.ExpectExec(`(?s)INSERT INTO notification_preferences.*ON CONFLICT \(account_id, notification_type\)\s+DO UPDATE SET enabled = EXCLUDED.enabled`).
		WithArgs(accountId, "inactive_clients_summary", true, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	require.NoError(t, repo.Upsert(context.Background(), accountId, map[valueobjects.NotificationType]bool{
		valueobjects.NotificationInactiveClientsSummary: true,
	}))
	require.NoError(t, repo.Upsert(context.Background(), accountId, nil), "empty upsert is a no-op")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNotificationRepository_ListAccountsWithEnabled(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewNotificationRepository(gdb, &mockLogger{})
	a := uuid.New()

	mock.ExpectQuery(`(?s)SELECT "account_id" FROM "notification_preferences" WHERE notification_type = \$1 AND enabled`).
		WithArgs("inactive_clients_summary").
		WillReturnRows(sqlmock.NewRows([]string{"account_id"}).AddRow(a))

	ids, err := repo.ListAccountsWithEnabled(context.Background(), valueobjects.NotificationInactiveClientsSummary)
	require.NoError(t, err)
	assert.Equal(t, uuid.UUIDs{a}, ids)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNotificationRepository_EnqueueMergesAndCapsDueAt(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewNotificationRepository(gdb, &mockLogger{})
	change := repositories.PendingPlanNotification{
		ClientId: uuid.New(), TrainerId: uuid.New(),
		Variant: repositories.PlanChangeUpdated, SubjectType: repositories.PlanSubjectProgram, SubjectId: uuid.New(),
		FirstQueuedAt: time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC),
		DueAt:         time.Date(2026, 11, 14, 10, 2, 0, 0, time.UTC),
	}

	mock.ExpectExec(`(?s)INSERT INTO pending_plan_notifications.*ON CONFLICT \(client_id\) DO UPDATE SET.*`+
		`variant\s+= CASE WHEN pending_plan_notifications.variant = 'assigned'.*`+
		`due_at\s+= LEAST\(EXCLUDED.due_at, pending_plan_notifications.first_queued_at \+ make_interval\(secs => \$8\)\)`).
		WithArgs(change.ClientId, change.TrainerId, "updated", "program", change.SubjectId, change.FirstQueuedAt, change.DueAt, float64(600)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.Enqueue(context.Background(), &change, 10*time.Minute))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNotificationRepository_TakeDueDeletesAndReturns(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewNotificationRepository(gdb, &mockLogger{})
	now := time.Date(2026, 11, 14, 10, 5, 0, 0, time.UTC)
	clientId, trainerId, subjectId := uuid.New(), uuid.New(), uuid.New()

	mock.ExpectQuery(`(?s)DELETE FROM pending_plan_notifications\s+WHERE due_at <= \$1\s+RETURNING`).
		WithArgs(now).
		WillReturnRows(sqlmock.NewRows([]string{"client_id", "trainer_id", "variant", "subject_type", "subject_id", "first_queued_at", "due_at"}).
			AddRow(clientId, trainerId, "assigned", "routine", subjectId, now.Add(-5*time.Minute), now.Add(-time.Minute)))

	due, err := repo.TakeDue(context.Background(), now)
	require.NoError(t, err)
	require.Len(t, due, 1)
	assert.Equal(t, clientId, due[0].ClientId)
	assert.Equal(t, repositories.PlanChangeAssigned, due[0].Variant)
	assert.Equal(t, repositories.PlanSubjectRoutine, due[0].SubjectType)
	assert.Equal(t, subjectId, due[0].SubjectId)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestRetentionNotificationRepository_Queries(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewRetentionNotificationRepository(gdb, &mockLogger{})
	ctx := context.Background()
	now := time.Date(2026, 11, 14, 8, 0, 0, 0, time.UTC)
	clientId, trainerId := uuid.New(), uuid.New()

	mock.ExpectQuery(`(?s)SELECT DISTINCT tc.trainer_id.*FROM training_contracts tc.*WHERE tc.client_id = \$1\s+AND tc.contract_status = 'active'`).
		WithArgs(clientId).
		WillReturnRows(sqlmock.NewRows([]string{"trainer_id", "client_first_name", "client_last_name"}).AddRow(trainerId, "Ana", "Horvat"))
	trainers, err := repo.ListActiveTrainersForClient(ctx, clientId)
	require.NoError(t, err)
	require.Len(t, trainers, 1)
	assert.Equal(t, repositories.ClientTrainerRow{TrainerId: trainerId, ClientFirstName: "Ana", ClientLastName: "Horvat"}, trainers[0])

	mock.ExpectQuery(`(?s)FROM scheduled_sessions ss.*ss.status = 'planned'.*pa.status = 'active'.*`+
		`ss.scheduled_date <  \(\$1::timestamptz AT TIME ZONE COALESCE\(pa.client_timezone, 'UTC'\)\)::date.*`+
		`ss.scheduled_date >= \(\$2::timestamptz AT TIME ZONE COALESCE\(pa.client_timezone, 'UTC'\)\)::date - \$3::int.*`+
		`ss.scheduled_date BETWEEN \(\$4::timestamptz AT TIME ZONE 'UTC'\)::date - \(\$5::int \+ 1\).*`+
		`EXISTS \(.*tc.contract_status = 'active'`).
		WithArgs(now, now, 2, now, 2, now).
		WillReturnRows(sqlmock.NewRows([]string{"session_id", "client_id", "trainer_id", "client_first_name", "client_last_name", "scheduled_date"}).
			AddRow(uuid.New(), clientId, trainerId, "Ana", "Horvat", now.AddDate(0, 0, -1)))
	missed, err := repo.ListRecentlyMissedSessions(ctx, now, 2)
	require.NoError(t, err)
	require.Len(t, missed, 1)
	assert.Equal(t, trainerId, missed[0].TrainerId)

	from, to := now, now.AddDate(0, 0, 8)
	mock.ExpectQuery(`(?s)FROM training_contracts tc.*tc.contract_status = 'active'.*tc.end_date >= \$1\s+AND tc.end_date <  \$2.*`+
		`NOT EXISTS \(.*renewal.renewed_from_id = tc.id\s+AND renewal.contract_status IN \('pending', 'scheduled'\)`).
		WithArgs(from, to).
		WillReturnRows(sqlmock.NewRows([]string{"contract_id", "client_id", "trainer_id", "end_date", "client_first_name", "client_last_name", "trainer_first_name", "trainer_last_name"}).
			AddRow(uuid.New(), clientId, trainerId, to, "Ana", "Horvat", "Marta", "Kos"))
	ending, err := repo.ListContractsEndingBetween(ctx, from, to)
	require.NoError(t, err)
	require.Len(t, ending, 1)
	assert.Equal(t, "Kos", ending[0].TrainerLastName)

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestTrainingContractRepository_RenewalQueries(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewGormTrainingContractRepository(gdb, &mockLogger{})
	contractId := uuid.New()

	// No open renewal: nil, and no preload queries run.
	mock.ExpectQuery(`(?s)SELECT \* FROM "training_contracts" WHERE \(?renewed_from_id = \$1 AND contract_status IN \(\$2,\$3\) AND deleted_at IS NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	open, err := repo.GetOpenRenewal(context.Background(), contractId)
	require.NoError(t, err)
	assert.Nil(t, open)

	otherId, renewalId := uuid.New(), uuid.New()
	start := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`(?s)SELECT \* FROM "training_contracts" WHERE \(?renewed_from_id IN \(\$1,\$2\) AND contract_status IN \(\$3,\$4\) AND deleted_at IS NULL`).
		WithArgs(contractId, otherId, "pending", "scheduled").
		WillReturnRows(sqlmock.NewRows([]string{"id", "renewed_from_id", "contract_status", "start_date", "end_date"}).
			AddRow(renewalId, contractId, "scheduled", start, start.AddDate(1, 0, 0)))

	renewals, err := repo.GetOpenRenewals(context.Background(), []uuid.UUID{contractId, otherId})
	require.NoError(t, err)
	require.Len(t, renewals, 1)
	assert.Equal(t, renewalId, renewals[contractId].Id)
	assert.Equal(t, valueobjects.Scheduled, renewals[contractId].ContractStatus)

	empty, err := repo.GetOpenRenewals(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, empty, "no query for no contracts")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestNotificationRepository_ReleaseDeleteAndRequeue(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewNotificationRepository(gdb, &mockLogger{})
	ctx := context.Background()
	accountId := uuid.New()
	cutoff := time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)

	mock.ExpectExec(`(?s)DELETE FROM notification_deliveries\s+WHERE account_id = \$1 AND notification_type = \$2 AND dedupe_key = \$3`).
		WithArgs(accountId, "contract_ending", "c:7d").
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.Release(ctx, accountId, valueobjects.NotificationContractEnding, "c:7d"))

	mock.ExpectExec(`DELETE FROM notification_deliveries WHERE sent_at < \$1`).
		WithArgs(cutoff).
		WillReturnResult(sqlmock.NewResult(0, 42))
	deleted, err := repo.DeleteSentBefore(ctx, cutoff)
	require.NoError(t, err)
	assert.Equal(t, int64(42), deleted)

	pending := &repositories.PendingPlanNotification{
		ClientId: uuid.New(), TrainerId: uuid.New(), Variant: repositories.PlanChangeAssigned,
		SubjectType: repositories.PlanSubjectProgram, SubjectId: uuid.New(), FirstQueuedAt: cutoff,
	}
	due := cutoff.Add(5 * time.Minute)
	mock.ExpectExec(`(?s)INSERT INTO pending_plan_notifications.*ON CONFLICT \(client_id\) DO NOTHING`).
		WithArgs(pending.ClientId, pending.TrainerId, "assigned", "program", pending.SubjectId, cutoff, due).
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, repo.Requeue(ctx, pending, due))

	assert.NoError(t, mock.ExpectationsWereMet())
}
