package db

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListSubscriptionsForReminder_CastsDaysParam is a regression guard for issue
// #276: make_interval's named-notation argument (days => $n) leaves the placeholder's
// type unknown at Parse time, so pgx falls back to text encoding and the cron job
// fails every run with "unable to encode N into text format". The explicit ::int cast
// gives the parameter a concrete OID. If someone removes the cast, the expected query
// no longer matches and this test fails.
func TestListSubscriptionsForReminder_CastsDaysParam(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewSubscriptionRepository(db, &mockLogger{})

	// Match the cast on whatever positional parameter daysBefore lands on, and don't
	// pin the arg list — the param index shifts if the status filter grows, but that's
	// unrelated to the cast this test guards.
	mock.ExpectQuery(`make_interval\(days => \$\d+::int\)`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	subs, err := repo.ListSubscriptionsForReminder(context.Background(), 3)
	require.NoError(t, err)
	assert.Empty(t, subs)
	assert.NoError(t, mock.ExpectationsWereMet())
}
