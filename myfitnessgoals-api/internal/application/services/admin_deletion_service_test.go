package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"myfitnessgoals-api/internal/application/dtos"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// --- Test Stubs ---

type adminDeletionStubRepository struct {
	records   []entities.AccountDeletionRecord
	total     int64
	err       error
	emailHash string // captures the emailHash passed to GetPaginated
}

func (s *adminDeletionStubRepository) Create(_ context.Context, _ *entities.AccountDeletionRecord) error {
	return s.err
}

func (s *adminDeletionStubRepository) UpdateStatus(_ context.Context, _ uuid.UUID, _, _, _ string, _ *time.Time) error {
	return s.err
}

func (s *adminDeletionStubRepository) GetPaginated(_ context.Context, _, _ int, _, _, emailHash string, _, _ *time.Time) ([]entities.AccountDeletionRecord, int64, error) {
	s.emailHash = emailHash
	if s.err != nil {
		return nil, 0, s.err
	}
	return s.records, s.total, nil
}

func (s *adminDeletionStubRepository) CountByStatus(_ context.Context, _ string) (int64, error) {
	return 0, s.err
}

func (s *adminDeletionStubRepository) CountStaleInProgress(_ context.Context, _ time.Duration) (int64, error) {
	return 0, s.err
}

func (s *adminDeletionStubRepository) DeleteExpired(_ context.Context) (int64, error) {
	return 0, s.err
}

// --- Test Logger ---

type adminDeletionTestLogger struct{}

func (l *adminDeletionTestLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *adminDeletionTestLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (l *adminDeletionTestLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminDeletionTestLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (l *adminDeletionTestLogger) Info(_ string, _ ...zap.Field)                            {}
func (l *adminDeletionTestLogger) Warn(_ string, _ ...zap.Field)                            {}
func (l *adminDeletionTestLogger) Error(_ string, _ ...zap.Field)                           {}
func (l *adminDeletionTestLogger) Debug(_ string, _ ...zap.Field)                           {}
func (l *adminDeletionTestLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return l }

// --- Helpers ---

func newTestDeletionRecord(id, accountID uuid.UUID, accountType, status string) entities.AccountDeletionRecord {
	return entities.AccountDeletionRecord{
		ID:          id,
		AccountID:   accountID,
		AccountType: accountType,
		EmailHash:   entities.HashEmail("user@example.com"),
		Status:      status,
		RequestedAt: time.Now().UTC().Add(-24 * time.Hour),
		PurgeAfter:  time.Now().UTC().Add(30 * 24 * time.Hour),
	}
}

func adminDeletionTimePtr(t time.Time) *time.Time {
	return &t
}

// --- Tests ---

func TestAdminDeletionService_GetDeletionRecordsPaginated_SuccessWithRecords(t *testing.T) {
	t.Run("returns paginated deletion records with correct metadata", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{
				newTestDeletionRecord(uuid.New(), uuid.New(), "client", "completed"),
				newTestDeletionRecord(uuid.New(), uuid.New(), "trainer", "in_progress"),
				newTestDeletionRecord(uuid.New(), uuid.New(), "client", "pending"),
			},
			total: 3,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", "", nil, nil)

		require.NoError(t, err)
		assert.Equal(t, 1, result.Page)
		assert.Equal(t, 10, result.PageSize)
		assert.Equal(t, int64(3), result.TotalItems)
		assert.Len(t, result.Items, 3)
		assert.Equal(t, 1, result.TotalPages)

		// Verify DTO conversion preserves entity fields
		first := result.Items[0]
		assert.Equal(t, "client", first.AccountType)
		assert.Equal(t, "completed", first.Status)
		assert.NotEmpty(t, first.ID)
		assert.NotEmpty(t, first.AccountID)
		assert.NotEmpty(t, first.EmailHash)
		assert.False(t, first.RequestedAt.IsZero())
		assert.False(t, first.PurgeAfter.IsZero())
	})

	t.Run("pagination math with multiple pages", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: make([]entities.AccountDeletionRecord, 5),
			total:   12, // 12 total / 5 per page = 3 pages
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 2, 5, "", "", "", nil, nil)

		require.NoError(t, err)
		assert.Equal(t, 2, result.Page)
		assert.Equal(t, 5, result.PageSize)
		assert.Equal(t, int64(12), result.TotalItems)
		assert.Equal(t, 3, result.TotalPages)
		assert.Len(t, result.Items, 5)
	})
}

func TestAdminDeletionService_GetDeletionRecordsPaginated_EmptyResults(t *testing.T) {
	t.Run("returns empty items when no records match", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{},
			total:   0,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "completed", "client", "", nil, nil)

		require.NoError(t, err)
		assert.Empty(t, result.Items)
		assert.Equal(t, int64(0), result.TotalItems)
		assert.Equal(t, 0, result.TotalPages)
	})
}

func TestAdminDeletionService_GetDeletionRecordsPaginated_WithEmailSearch(t *testing.T) {
	t.Run("non-empty search term is hashed before passing to repository", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{
				newTestDeletionRecord(uuid.New(), uuid.New(), "client", "pending"),
			},
			total: 1,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		searchEmail := "user@example.com"
		_, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", searchEmail, nil, nil)

		require.NoError(t, err)
		// Verify the email was hashed (not passed as plaintext)
		expectedHash := entities.HashEmail(searchEmail)
		assert.Equal(t, expectedHash, stub.emailHash)
		assert.NotEqual(t, searchEmail, stub.emailHash)
	})

	t.Run("search with leading/trailing whitespace is trimmed before hashing", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{},
			total:   0,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		_, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", "  user@example.com  ", nil, nil)

		require.NoError(t, err)
		// HashEmail trims internally, so the hash should match the trimmed email
		expectedHash := entities.HashEmail("user@example.com")
		assert.Equal(t, expectedHash, stub.emailHash)
	})
}

func TestAdminDeletionService_GetDeletionRecordsPaginated_WhitespaceOnlySearch(t *testing.T) {
	t.Run("whitespace-only search does not hash, passes empty string to repository", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{
				newTestDeletionRecord(uuid.New(), uuid.New(), "trainer", "completed"),
			},
			total: 1,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		_, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", "   ", nil, nil)

		require.NoError(t, err)
		// Whitespace-only should result in empty emailHash (no hashing)
		assert.Empty(t, stub.emailHash)
	})

	t.Run("empty string search passes empty string to repository", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{},
			total:   0,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		_, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", "", nil, nil)

		require.NoError(t, err)
		assert.Empty(t, stub.emailHash)
	})
}

func TestAdminDeletionService_GetDeletionRecordsPaginated_WithDateRange(t *testing.T) {
	t.Run("date range filters are passed through to repository", func(t *testing.T) {
		ctx := context.Background()
		from := time.Now().UTC().Add(-7 * 24 * time.Hour)
		to := time.Now().UTC()

		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{
				newTestDeletionRecord(uuid.New(), uuid.New(), "client", "completed"),
			},
			total: 1,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "completed", "client", "", adminDeletionTimePtr(from), adminDeletionTimePtr(to))

		require.NoError(t, err)
		assert.Len(t, result.Items, 1)
		assert.Equal(t, int64(1), result.TotalItems)
	})

	t.Run("nil date filters are passed through to repository", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{
				newTestDeletionRecord(uuid.New(), uuid.New(), "client", "pending"),
			},
			total: 1,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", "", nil, nil)

		require.NoError(t, err)
		assert.Len(t, result.Items, 1)
	})

	t.Run("combined status, account type, search, and date range filters", func(t *testing.T) {
		ctx := context.Background()
		from := time.Now().UTC().Add(-30 * 24 * time.Hour)
		to := time.Now().UTC()

		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{
				newTestDeletionRecord(uuid.New(), uuid.New(), "client", "completed"),
			},
			total: 1,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "completed", "client", "user@example.com", adminDeletionTimePtr(from), adminDeletionTimePtr(to))

		require.NoError(t, err)
		assert.Len(t, result.Items, 1)
		// Verify email was hashed with all other filters applied
		expectedHash := entities.HashEmail("user@example.com")
		assert.Equal(t, expectedHash, stub.emailHash)
	})
}

func TestAdminDeletionService_GetDeletionRecordsPaginated_RepositoryError(t *testing.T) {
	t.Run("repository error returns empty response and propagates error", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			err: errors.New("database connection failed"),
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", "", nil, nil)

		require.Error(t, err)
		assert.Equal(t, "database connection failed", err.Error())
		assert.NotNil(t, result)
		assert.Empty(t, result.Items)
	})

	t.Run("repository error with filters still returns empty response", func(t *testing.T) {
		ctx := context.Background()
		from := time.Now().UTC().Add(-7 * 24 * time.Hour)
		to := time.Now().UTC()

		stub := &adminDeletionStubRepository{
			err: errors.New("query timeout"),
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 20, "pending", "trainer", "search@test.com", adminDeletionTimePtr(from), adminDeletionTimePtr(to))

		require.Error(t, err)
		assert.Equal(t, "query timeout", err.Error())
		// Even on error, the DTO should be returned as empty (not nil)
		assert.NotNil(t, result)
	})
}

// TestAdminDeletionService_DtoConversion verifies that entity-to-DTO mapping preserves all fields
func TestAdminDeletionService_DtoConversion(t *testing.T) {
	t.Run("all entity fields are correctly mapped to DTO", func(t *testing.T) {
		ctx := context.Background()
		id := uuid.New()
		accountID := uuid.New()
		completedAt := time.Now().UTC()

		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{
				{
					ID:           id,
					AccountID:    accountID,
					AccountType:  "client",
					EmailHash:    entities.HashEmail("test@example.com"),
					Status:       "completed",
					FailedStep:   "",
					ErrorMessage: "",
					RequestedAt:  time.Now().UTC().Add(-48 * time.Hour),
					CompletedAt:  &completedAt,
					PurgeAfter:   time.Now().UTC().Add(30 * 24 * time.Hour),
				},
			},
			total: 1,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", "", nil, nil)

		require.NoError(t, err)
		require.Len(t, result.Items, 1)

		dto := result.Items[0]
		assert.Equal(t, id.String(), dto.ID)
		assert.Equal(t, accountID.String(), dto.AccountID)
		assert.Equal(t, "client", dto.AccountType)
		assert.Equal(t, entities.HashEmail("test@example.com"), dto.EmailHash)
		assert.Equal(t, "completed", dto.Status)
		assert.Empty(t, dto.FailedStep)
		assert.Empty(t, dto.ErrorMessage)
		require.NotNil(t, dto.CompletedAt)
		assert.Equal(t, completedAt, *dto.CompletedAt)
	})

	t.Run("failed record with error details maps correctly", func(t *testing.T) {
		ctx := context.Background()
		stub := &adminDeletionStubRepository{
			records: []entities.AccountDeletionRecord{
				{
					ID:           uuid.New(),
					AccountID:    uuid.New(),
					AccountType:  "trainer",
					EmailHash:    entities.HashEmail("fail@example.com"),
					Status:       "failed",
					FailedStep:   "anonymize_account",
					ErrorMessage: "foreign key constraint violation",
					RequestedAt:  time.Now().UTC().Add(-72 * time.Hour),
					CompletedAt:  nil,
					PurgeAfter:   time.Now().UTC().Add(30 * 24 * time.Hour),
				},
			},
			total: 1,
		}

		svc := NewAdminDeletion(stub, &adminDeletionTestLogger{})
		result, err := svc.GetDeletionRecordsPaginated(ctx, 1, 10, "", "", "", nil, nil)

		require.NoError(t, err)
		require.Len(t, result.Items, 1)

		dto := result.Items[0]
		assert.Equal(t, "failed", dto.Status)
		assert.Equal(t, "anonymize_account", dto.FailedStep)
		assert.Equal(t, "foreign key constraint violation", dto.ErrorMessage)
		assert.Nil(t, dto.CompletedAt)
	})
}

// TestAdminDeletionService_ImplementsInterface verifies compile-time interface compliance
func TestAdminDeletionService_ImplementsInterface(t *testing.T) {
	t.Run("service satisfies AdminDeletionService interface", func(t *testing.T) {
		var _ interface {
			GetDeletionRecordsPaginated(ctx context.Context, page, pageSize int, status, accountType, search string, from, to *time.Time) (dtos.PaginatedResponse[dtos.AccountDeletionRecordDto], error)
		} = NewAdminDeletion(&adminDeletionStubRepository{}, &adminDeletionTestLogger{})
	})
}
