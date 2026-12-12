package db

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUpdateLastActiveAt_DoesNotBumpUpdatedAt is a regression guard for the core
// invariant: last_active_at must be written with a single-column UPDATE that leaves
// updated_at untouched (UpdateColumn, not Update/Save). If someone swaps it for a
// full update, GORM would also set "updated_at" and pass a third bind arg — the SET
// clause below would no longer match and this test fails. That keeps per-request
// activity writes from triggering account-sync churn.
func TestUpdateLastActiveAt_DoesNotBumpUpdatedAt(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewAccountRepository(db, &mockLogger{}).(*GormAccountRepository)

	id := uuid.New()
	at := time.Date(2026, 6, 3, 10, 0, 0, 0, time.UTC)

	mock.ExpectBegin()
	// Exactly one assignment (last_active_at) and exactly two bind args: the timestamp
	// and the id. No "updated_at" anywhere.
	mock.ExpectExec(`UPDATE "accounts" SET "last_active_at"=\$1 WHERE id = \$2`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := repo.UpdateLastActiveAt(context.Background(), id, at)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestEmailConfirmationRepository_Queries(t *testing.T) {
	gdb, mock := newMockGorm(t)
	repo := NewEmailConfirmationRepository(gdb, &mockLogger{})
	ctx := context.Background()
	after := time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC)
	before := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
	sentBefore := time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
	id := uuid.New()

	mock.ExpectQuery(`(?s)SELECT \* FROM "accounts" WHERE \(is_email_confirmed = false AND deleted_at IS NULL\) AND \(created_at >= \$1 AND created_at < \$2 AND confirmation_reminders_sent = \$3\) AND \(confirmation_email_sent_at IS NULL OR confirmation_email_sent_at < \$4\) ORDER BY created_at ASC LIMIT \$5`).
		WithArgs(after, before, 0, sentBefore, 200).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "is_email_confirmed", "type", "confirmation_reminders_sent"}).AddRow(id, "a@b.co", false, "client", 0))
	accounts, err := repo.ListUnconfirmedForReminder(ctx, after, before, sentBefore, 0, 200)
	require.NoError(t, err)
	require.Len(t, accounts, 1)
	assert.Equal(t, id, accounts[0].Id)

	mock.ExpectBegin()
	mock.ExpectExec(`(?s)UPDATE "accounts" SET "confirmation_email_sent_at"=\$1,"confirmation_reminders_sent"=\$2 WHERE id = \$3`).
		WithArgs(sentBefore, 1, id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	require.NoError(t, repo.MarkConfirmationReminderSent(ctx, &accounts[0], 1, sentBefore))

	mock.ExpectQuery(`(?s)SELECT \* FROM "accounts" WHERE \(is_email_confirmed = false AND deleted_at IS NULL\) AND \(created_at < \$1 AND last_active_at < \$2\) ORDER BY created_at ASC LIMIT \$3`).
		WithArgs(before, sentBefore, 100).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "type"}).AddRow(id, "a@b.co", "client"))
	abandoned, err := repo.ListAbandonedUnconfirmed(ctx, before, sentBefore, 100)
	require.NoError(t, err)
	require.Len(t, abandoned, 1)

	assert.NoError(t, mock.ExpectationsWereMet())
}
