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

// captureRepo builds a program repo whose emitted SQL is captured for assertion.
func captureSyncSQL(t *testing.T, run func(repo *GormProgramRepository)) string {
	t.Helper()
	var seen string
	matcher := sqlmock.QueryMatcherFunc(func(_, actual string) error {
		seen = actual
		return nil
	})
	sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(matcher))
	require.NoError(t, err)
	defer func() { _ = sqlDB.Close() }()

	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, DSN: "mock", PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)
	mock.ExpectQuery(".*").WillReturnRows(sqlmock.NewRows([]string{"id"}))

	run(NewProgramRepository(gdb, &mockLogger{}).(*GormProgramRepository))
	return strings.ToLower(seen)
}

// The keyset cursor must use a composite (updated_at, id) predicate when a lastId
// is supplied, so a batch of rows sharing updated_at is never skipped at a page
// boundary. This is the guard the outside-voice review required.
func TestProgramRepository_ScheduledSessionsSync_KeysetCursor(t *testing.T) {
	lastId := uuid.New()

	withCursor := captureSyncSQL(t, func(repo *GormProgramRepository) {
		_, _ = repo.SyncScheduledSessions(context.Background(), time.Now().UTC(), &lastId, 100, nil, uuid.New(), "client")
	})
	assert.Contains(t, withCursor, "id >", "keyset tiebreaker must be present with lastId")
	assert.Contains(t, withCursor, "order by", "must order for stable pagination")
	assert.Contains(t, withCursor, "client_id", "client ownership scoping")
	assert.Contains(t, withCursor, "deleted_at is null", "default non-deleted path")

	firstPage := captureSyncSQL(t, func(repo *GormProgramRepository) {
		_, _ = repo.SyncScheduledSessions(context.Background(), time.Now().UTC(), nil, 100, nil, uuid.New(), "client")
	})
	assert.Contains(t, firstPage, "updated_at >", "first page uses updated_at cursor")
	assert.NotContains(t, firstPage, "id >", "no tiebreaker on the first page")
}

func TestProgramRepository_AssignmentsSync_TrainerOwnership(t *testing.T) {
	sql := captureSyncSQL(t, func(repo *GormProgramRepository) {
		_, _ = repo.SyncAssignments(context.Background(), time.Now().UTC(), nil, 100, nil, uuid.New(), "trainer")
	})
	assert.Contains(t, sql, "trainer_id", "trainer syncs by trainer_id ownership")
}
