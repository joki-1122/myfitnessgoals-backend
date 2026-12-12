package interfaces

import (
	"context"

	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
)

type NotificationService interface {
	SilentSync(ctx context.Context, accountIds uuid.UUIDs, syncTargets ...string) error
	PushSync(ctx context.Context, accountIds uuid.UUIDs, title string, body string, syncTargets ...string) error
	PushAction(ctx context.Context, accountIds uuid.UUIDs, title string, body string, action string, syncTargets ...string) error
	PushSyncWithId(ctx context.Context, accountIds uuid.UUIDs, title string, body string, id uuid.UUID, syncTarget string) error
	PushSyncWithIdTemplate(ctx context.Context, accountIds uuid.UUIDs, titleKey string, bodyKey string, id uuid.UUID, syncTarget string, bodyArgs ...interface{}) error
	PushSyncWithIdFormatted(ctx context.Context, accountIds uuid.UUIDs, title string, body string, bodyKey string, id uuid.UUID, syncTarget string) error
	LogoutSync(ctx context.Context, accountIds uuid.UUIDs) error
	// PushMessage sends a visible, translated push that opens a specific screen
	// and returns how many devices it was delivered to (0 when every recipient
	// turned the type off or has no device).
	PushMessage(ctx context.Context, msg *PushMessage) (int, error)
}

// PushMessage describes a visible push. TitleKey/BodyKey are translation keys,
// formatted with TitleArgs/BodyArgs (fmt verbs) in each recipient's language.
//
// When Type is set, recipients who switched that notification type off are
// dropped before sending. Action tells the app which screen to open and Id
// (optional) which item; SyncTargets still trigger the background re-fetch.
type PushMessage struct {
	AccountIds  uuid.UUIDs
	Type        valueobjects.NotificationType
	TitleKey    string
	TitleArgs   []interface{}
	BodyKey     string
	BodyArgs    []interface{}
	Action      string
	Id          *uuid.UUID
	SyncTargets []string
}
