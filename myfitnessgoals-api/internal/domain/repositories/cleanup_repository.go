package repositories

import (
	"context"

	"github.com/google/uuid"
)

// CleanupRepository handles bulk hard-delete operations for account cleanup.
// RunInTransaction executes all cleanup steps within a single DB transaction.
type CleanupRepository interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context, txRepo CleanupRepository) error) error
	GetChatPartnerIDs(ctx context.Context, accountID uuid.UUID, accountType string) (uuid.UUIDs, error)
	GetMessageAssetURLsByAccountChats(ctx context.Context, accountID uuid.UUID, accountType string) ([]string, error)
	GetAccountAssetURLs(ctx context.Context, accountID uuid.UUID) ([]string, error)
	HardDeleteMessagesByAccountChats(ctx context.Context, accountID uuid.UUID, accountType string) (int64, error)
	HardDeleteChatsByAccount(ctx context.Context, accountID uuid.UUID, accountType string) (int64, error)
	HardDeleteAccountAssets(ctx context.Context, accountID uuid.UUID) (int64, error)
	HardDeleteActivityByAccount(ctx context.Context, accountID uuid.UUID) (int64, error)
	CancelSubscriptionRecords(ctx context.Context, accountID uuid.UUID) error
	AnonymizeAccount(ctx context.Context, accountID uuid.UUID, accountType string) error
}
