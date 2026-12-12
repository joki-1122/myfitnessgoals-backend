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

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

func newPersonalRecordRepoMock(t *testing.T) (*GormPersonalRecordRepository, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, DSN: "mock", PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)

	return NewPersonalRecordRepository(gdb, &mockLogger{}).(*GormPersonalRecordRepository), mock
}

func personalRecordRow(id, userId, templateId, workoutId uuid.UUID, recordType string, loadGrams int, achievedAt time.Time) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "user_id", "exercise_template_id", "record_type", "load_in_grams", "reps",
		"duration_seconds", "distance_millimeters", "workout_id", "set_id", "achieved_at",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(id, userId, templateId, recordType, loadGrams, nil, nil, nil, workoutId, nil, achievedAt, achievedAt, achievedAt, nil)
}

// GetCurrentBests must filter by the given exercise template ids (via the
// ANY(?) clause) — this is what limits detection to only the exercises in
// the workout just logged, instead of scanning the user's entire history.
func TestGormPersonalRecordRepository_GetCurrentBests_FiltersByExerciseTemplateIds(t *testing.T) {
	repo, mock := newPersonalRecordRepoMock(t)
	userId, templateId, workoutId, recordId := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()

	mock.ExpectQuery(`(?s)SELECT DISTINCT ON.*exercise_template_id = ANY\(\$\d+\)`).
		WithArgs(userId, sqlmock.AnyArg()).
		WillReturnRows(personalRecordRow(recordId, userId, templateId, workoutId, "heaviest_load", 100000, now))

	records, err := repo.GetCurrentBests(context.Background(), userId, []uuid.UUID{templateId})
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, recordId, records[0].Id)
	assert.Equal(t, valueobjects.RecordHeaviestLoad, records[0].RecordType)
	require.NotNil(t, records[0].LoadInGrams)
	assert.Equal(t, 100000, *records[0].LoadInGrams)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// An empty id list is a no-op — GetCurrentBests must not issue a query with
// an empty ANY(?) array (which would silently match nothing at the DB level
// anyway, but skipping the round-trip is the intended behavior).
func TestGormPersonalRecordRepository_GetCurrentBests_EmptyIdsSkipsQuery(t *testing.T) {
	repo, mock := newPersonalRecordRepoMock(t)

	records, err := repo.GetCurrentBests(context.Background(), uuid.New(), nil)
	require.NoError(t, err)
	assert.Empty(t, records)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// GetAllCurrentBests must NOT filter by exercise template id — it scans
// every exercise the user has ever trained.
func TestGormPersonalRecordRepository_GetAllCurrentBests_NoExerciseFilter(t *testing.T) {
	repo, mock := newPersonalRecordRepoMock(t)
	userId, templateId, workoutId, recordId := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()

	mock.ExpectQuery(`(?s)SELECT DISTINCT ON.*WHERE user_id = \$\d+ AND deleted_at IS NULL\s+ORDER BY`).
		WithArgs(userId).
		WillReturnRows(personalRecordRow(recordId, userId, templateId, workoutId, "most_reps", 12, now))

	records, err := repo.GetAllCurrentBests(context.Background(), userId)
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, valueobjects.RecordMostReps, records[0].RecordType)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// CreateMany with an empty slice must be a no-op — no INSERT should be issued.
func TestGormPersonalRecordRepository_CreateMany_EmptySkipsInsert(t *testing.T) {
	repo, mock := newPersonalRecordRepoMock(t)

	err := repo.CreateMany(context.Background(), nil)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGormPersonalRecordRepository_CreateMany_InsertsRecords(t *testing.T) {
	repo, mock := newPersonalRecordRepoMock(t)
	userId, templateId, workoutId := uuid.New(), uuid.New(), uuid.New()
	load := 100000

	rec, err := entities.NewPersonalRecord(userId, templateId, valueobjects.RecordHeaviestLoad, &load, nil, nil, nil, workoutId, nil, time.Now().UTC())
	require.NoError(t, err)

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "personal_records"`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.CreateMany(context.Background(), []*entities.PersonalRecord{rec})
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
