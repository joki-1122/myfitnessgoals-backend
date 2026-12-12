package db

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Program-member routine copies (program_id set) are SYNCED so the device has the
// blueprints its scheduled sessions reference, but are excluded from the standalone
// "My Routines" LIST. These tests guard that split.

// GetPaginated (the standalone list) must exclude program-member copies.
func TestRoutineRepository_GetPaginated_ExcludesProgramMembers(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewRoutineRepository(db, &mockLogger{})

	// Count query then the paginated SELECT — both carry the program_id IS NULL filter.
	mock.ExpectQuery("program_id IS NULL").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("program_id IS NULL").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	_, _, err := repo.GetPaginated(context.Background(), uuid.New(), "trainer", 1, 20, "", nil, nil, nil)
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

// Sync must NOT filter by program_id (copies must reach the device, or their
// already-synced exercises/sets dangle). A custom matcher captures the emitted SQL
// so we can assert the predicate is absent.
func TestRoutineRepository_Sync_IncludesProgramMembers(t *testing.T) {
	var seenSQL string
	matcher := sqlmock.QueryMatcherFunc(func(_, actual string) error {
		seenSQL = actual
		return nil
	})
	sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(matcher))
	require.NoError(t, err)
	defer func() { _ = sqlDB.Close() }()

	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, DSN: "mock", PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	repo := NewRoutineRepository(gdb, &mockLogger{})

	mock.ExpectQuery(".*").WillReturnRows(sqlmock.NewRows([]string{"id"}))

	_, err = repo.Sync(context.Background(), time.Now().UTC(), 100, nil, uuid.New(), "client")
	require.NoError(t, err)
	assert.NotContains(t, strings.ToLower(seenSQL), "program_id", "routine Sync must not filter program-member copies")
}
