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
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/infrastructure/logging"
)

// mockLogger implements logging.UnifiedLogger for testing
type mockLogger struct{}

func (m *mockLogger) InfoContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (m *mockLogger) WarnContext(_ context.Context, _ string, _ ...zap.Field)  {}
func (m *mockLogger) ErrorContext(_ context.Context, _ string, _ ...zap.Field) {}
func (m *mockLogger) DebugContext(_ context.Context, _ string, _ ...zap.Field) {}
func (m *mockLogger) Info(_ string, _ ...zap.Field)                            {}
func (m *mockLogger) Warn(_ string, _ ...zap.Field)                            {}
func (m *mockLogger) Error(_ string, _ ...zap.Field)                           {}
func (m *mockLogger) Debug(_ string, _ ...zap.Field)                           {}
func (m *mockLogger) With(_ ...zap.Field) logging.UnifiedLogger                { return m }

func setupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	dialector := postgres.New(postgres.Config{
		Conn:                 sqlDB,
		DSN:                  "mock",
		PreferSimpleProtocol: true,
	})

	db, err := gorm.Open(dialector, &gorm.Config{})
	require.NoError(t, err)

	return db, mock
}

func TestTransactionMessageRepository_DeferredConstraints(t *testing.T) {
	db, mock := setupTestDB(t)
	logger := &mockLogger{}
	repo := NewMessageRepository(db, logger)

	ctx := context.Background()
	messageID := uuid.New()
	assetID := uuid.New()

	// Test that CreateMessageAsset defers constraints within a transaction
	t.Run("defers constraints on first asset creation", func(t *testing.T) {
		// Begin transaction
		mock.ExpectBegin()

		// SET CONSTRAINTS should be called before first asset insert
		mock.ExpectExec(regexp.QuoteMeta("SET CONSTRAINTS fk_message DEFERRED")).
			WillReturnResult(sqlmock.NewResult(0, 0))

		// First asset insert
		mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO "message_assets"`)).
			WithArgs(sqlmock.AnyArg(), messageID, sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		// Second asset insert (no additional SET CONSTRAINTS)
		mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO "message_assets"`)).
			WithArgs(sqlmock.AnyArg(), messageID, sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(2, 1))

		// Message insert
		mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO "messages"`)).
			WillReturnResult(sqlmock.NewResult(1, 1))

		// Commit
		mock.ExpectCommit()

		err := repo.Transaction(ctx, func(txCtx context.Context, txRepo repositories.MessageRepository) error {
			// Insert assets first (before message)
			asset1 := &entities.MessageAsset{Id: assetID, MessageId: messageID, Url: "https://example.com/1.jpg"}
			err := txRepo.CreateMessageAsset(txCtx, asset1)
			require.NoError(t, err)

			asset2 := &entities.MessageAsset{Id: uuid.New(), MessageId: messageID, Url: "https://example.com/2.jpg"}
			err = txRepo.CreateMessageAsset(txCtx, asset2)
			require.NoError(t, err)

			// Insert message after assets
			msg := &entities.Message{Id: messageID}
			return txRepo.SaveMessage(txCtx, msg)
		})

		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("does not defer constraints when no assets created", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO "messages"`)).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		err := repo.Transaction(ctx, func(txCtx context.Context, txRepo repositories.MessageRepository) error {
			msg := &entities.Message{Id: messageID}
			return txRepo.SaveMessage(txCtx, msg)
		})

		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGormDbMessageRepository_GetLastMessagesByChatIds(t *testing.T) {
	ctx := context.Background()

	t.Run("returns empty map without querying when no chat ids", func(t *testing.T) {
		db, mock := setupTestDB(t)
		repo := NewMessageRepository(db, &mockLogger{})

		result, err := repo.GetLastMessagesByChatIds(ctx, nil)

		require.NoError(t, err)
		assert.Empty(t, result)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("maps the latest non-deleted message per chat keyed by chat id", func(t *testing.T) {
		db, mock := setupTestDB(t)
		repo := NewMessageRepository(db, &mockLogger{})

		chatA, chatB := uuid.New(), uuid.New()
		msgA, msgB := uuid.New(), uuid.New()
		now := time.Now().UTC()

		msgRows := sqlmock.NewRows([]string{
			"id", "chat_id", "sender_id", "receiver_id", "text", "seen", "created_at", "updated_at", "deleted_at",
		}).
			AddRow(msgA, chatA, uuid.New(), uuid.New(), "hello A", true, now, now, nil).
			AddRow(msgB, chatB, uuid.New(), uuid.New(), "hello B", false, now, now, nil)

		// DISTINCT ON (chat_id) with chat_id leading the ORDER BY is what makes
		// "latest per chat" correct in Postgres.
		mock.ExpectQuery(`SELECT DISTINCT ON \(chat_id\) \* FROM "messages".*ORDER BY chat_id,created_at DESC`).
			WithArgs(chatA, chatB).
			WillReturnRows(msgRows)

		// Preload MessageAssets — no assets in this fixture.
		mock.ExpectQuery(`SELECT \* FROM "message_assets"`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "message_id", "url", "created_at"}))

		result, err := repo.GetLastMessagesByChatIds(ctx, []uuid.UUID{chatA, chatB})

		require.NoError(t, err)
		require.Len(t, result, 2)
		assert.Equal(t, msgA, result[chatA].Id)
		assert.Equal(t, "hello A", result[chatA].Text)
		assert.Equal(t, msgB, result[chatB].Id)
		assert.False(t, result[chatB].Seen)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGormDbMessageRepository_CountUnreadByChatIds(t *testing.T) {
	ctx := context.Background()

	t.Run("returns empty map without querying when no chat ids", func(t *testing.T) {
		db, mock := setupTestDB(t)
		repo := NewMessageRepository(db, &mockLogger{})

		result, err := repo.CountUnreadByChatIds(ctx, nil, uuid.New())

		require.NoError(t, err)
		assert.Empty(t, result)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("groups unread counts by chat for the receiver", func(t *testing.T) {
		db, mock := setupTestDB(t)
		repo := NewMessageRepository(db, &mockLogger{})

		chatA, chatB := uuid.New(), uuid.New()
		receiver := uuid.New()

		rows := sqlmock.NewRows([]string{"chat_id", "count"}).
			AddRow(chatA, 2).
			AddRow(chatB, 5)

		// Filters: unseen, addressed to the receiver, non-deleted; grouped per chat.
		mock.ExpectQuery(`SELECT chat_id, COUNT\(\*\) AS count FROM "messages".*GROUP BY`).
			WithArgs(chatA, chatB, receiver, false).
			WillReturnRows(rows)

		result, err := repo.CountUnreadByChatIds(ctx, []uuid.UUID{chatA, chatB}, receiver)

		require.NoError(t, err)
		assert.Equal(t, 2, result[chatA])
		assert.Equal(t, 5, result[chatB])
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
