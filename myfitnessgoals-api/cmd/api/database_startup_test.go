package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestOpenDatabaseWithRetryFunc_RetriesUntilSuccess(t *testing.T) {
	t.Parallel()

	cfg := &databaseConfig{
		QueryDSN:            "postgres://example",
		StartupMaxWait:      200 * time.Millisecond,
		RetryInitialBackoff: 10 * time.Millisecond,
		RetryMaxBackoff:     20 * time.Millisecond,
	}

	attempts := 0
	gormDB, sqlDB, mock := newTestGormDB(t)
	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
	})

	gotGorm, gotSQL, err := openDatabaseWithRetryFunc(context.Background(), cfg, &gorm.Config{}, &testLogger{}, func(_ string, _ *gorm.Config) (*gorm.DB, error) {
		attempts++
		if attempts < 3 {
			return nil, errors.New("remaining connection slots are reserved")
		}
		return gormDB, nil
	})

	require.NoError(t, err)
	assert.Equal(t, 3, attempts)
	assert.Same(t, gormDB, gotGorm)
	assert.Same(t, sqlDB, gotSQL)
}

func TestOpenDatabaseWithRetryFunc_FailsAfterTimeout(t *testing.T) {
	t.Parallel()

	cfg := &databaseConfig{
		QueryDSN:            "postgres://example",
		StartupMaxWait:      35 * time.Millisecond,
		RetryInitialBackoff: 10 * time.Millisecond,
		RetryMaxBackoff:     10 * time.Millisecond,
	}

	attempts := 0
	_, _, err := openDatabaseWithRetryFunc(context.Background(), cfg, &gorm.Config{}, &testLogger{}, func(_ string, _ *gorm.Config) (*gorm.DB, error) {
		attempts++
		return nil, errors.New("remaining connection slots are reserved")
	})

	require.Error(t, err)
	assert.GreaterOrEqual(t, attempts, 2)
	assert.Contains(t, err.Error(), "database did not become available within")
}

func TestOpenAndPingDatabase_ClosesSQLDBOnPingFailure(t *testing.T) {
	t.Parallel()

	var (
		sqlDB  *sql.DB
		mock   sqlmock.Sqlmock
		gormDB *gorm.DB
		err    error
	)

	sqlDB, mock, err = sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	mock.ExpectPing()
	mock.ExpectPing().WillReturnError(errors.New("ping failed"))
	mock.ExpectClose()

	gormDB, err = gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	require.NoError(t, err)

	_, _, err = openAndPingDatabase(context.Background(), "ignored", &gorm.Config{}, func(_ string, _ *gorm.Config) (*gorm.DB, error) {
		return gormDB, nil
	})

	require.Error(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func newTestGormDB(t *testing.T) (gormDB *gorm.DB, sqlDB *sql.DB, mock sqlmock.Sqlmock) {
	t.Helper()

	var err error
	sqlDB, mock, err = sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	mock.ExpectPing()
	mock.ExpectPing()

	gormDB, err = gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, sqlDB, mock
}
