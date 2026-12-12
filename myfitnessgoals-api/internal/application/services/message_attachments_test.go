package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/application/shared"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/gateway"
	"myfitnessgoals-api/internal/infrastructure/localization"
	"myfitnessgoals-api/internal/infrastructure/objectstorage"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeDirectUploads is an in-memory stand-in for Spaces direct uploads (#325).
type fakeDirectUploads struct {
	objects   map[string]objectstorage.ObjectInfo
	presigned []string
	deleted   []string
}

func (f *fakeDirectUploads) PresignPut(_ context.Context, key, contentType string, expires time.Duration) (objectstorage.PresignedUpload, error) {
	f.presigned = append(f.presigned, key)
	return objectstorage.PresignedUpload{
		URL:       "https://bucket.example/" + key + "?signed",
		Headers:   map[string]string{"Content-Type": contentType, "X-Amz-Acl": "public-read"},
		ExpiresAt: time.Now().Add(expires),
	}, nil
}

func (f *fakeDirectUploads) Stat(_ context.Context, key string) (objectstorage.ObjectInfo, error) {
	info, ok := f.objects[key]
	if !ok {
		return objectstorage.ObjectInfo{}, objectstorage.ErrObjectNotFound
	}
	return info, nil
}

func (f *fakeDirectUploads) Delete(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return nil
}

func (f *fakeDirectUploads) PublicURL(key string) string {
	return "https://bucket.example/" + key
}

type uploadFixture struct {
	chat    *entities.Chat
	me      uuid.UUID
	other   uuid.UUID
	repo    *mockMessageRepo
	notif   *messagesMockNotificationService
	storage *fakeDirectUploads
	svc     *MessagesService
}

// newUploadFixture is a chat where the current user is the client.
func newUploadFixture(currentUser uuid.UUID) *uploadFixture {
	f := &uploadFixture{
		me:      uuid.New(),
		other:   uuid.New(),
		repo:    &mockMessageRepo{},
		notif:   &messagesMockNotificationService{},
		storage: &fakeDirectUploads{objects: map[string]objectstorage.ObjectInfo{}},
	}
	f.chat = createTestChat(uuid.New(), f.me, f.other)
	if currentUser == uuid.Nil {
		currentUser = f.me
	}
	f.svc = NewMessage(
		&mockMessageChatRepo{chat: f.chat},
		&mockMessagesCurrentUser{user: &shared.CurrentUser{Id: currentUser, Type: entities.ClientAccount}},
		f.repo,
		&mockMessagesClientRepo{client: createTestClient(f.me, "Ana", "Horvat")},
		&mockMessagesTrainerRepo{},
		&messagesMockCache{data: map[string]string{}},
		f.notif,
		&mockImageUploadService{},
		gateway.NoopNotificationPublisher{},
		&messagesTestLogger{},
		f.storage,
	).(*MessagesService)
	return f
}

func requireAppErrorCode(t *testing.T, err error, code string) {
	t.Helper()
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, code, appErr.Code)
}

func TestCreateAttachmentUploads_ReturnsOneURLPerFileInTheChatFolder(t *testing.T) {
	f := newUploadFixture(uuid.Nil)

	res, err := f.svc.CreateAttachmentUploads(context.Background(), &commands.CreateAttachmentUploadsCommand{
		ChatId: f.chat.Id,
		Files: []commands.AttachmentUploadFile{
			{FileName: "Squat.MOV", ContentType: "video/quicktime", Size: 140 * 1024 * 1024},
			{FileName: "notes", ContentType: "text/plain", Size: 10},
		},
	})

	require.NoError(t, err)
	require.Len(t, res.Uploads, 2)
	assert.Equal(t, MaxFilesPerMessage, res.MaxFiles)
	assert.Equal(t, int64(MaxTotalFileSizeBytes), res.MaxTotalSizeBytes)

	prefix := "messages/" + f.chat.Id.String() + "/"
	assert.True(t, strings.HasPrefix(res.Uploads[0].Key, prefix))
	assert.True(t, strings.HasSuffix(res.Uploads[0].Key, ".mov"), "extension is kept, lower-cased")
	assert.Equal(t, "PUT", res.Uploads[0].Method)
	assert.Equal(t, "video/quicktime", res.Uploads[0].Headers["Content-Type"])
	assert.NotEqual(t, res.Uploads[0].Key, res.Uploads[1].Key)
	assert.False(t, strings.Contains(strings.TrimPrefix(res.Uploads[1].Key, prefix), "."), "no extension when the name has none")
}

func TestCreateAttachmentUploads_Rejections(t *testing.T) {
	video := commands.AttachmentUploadFile{FileName: "v.mp4", ContentType: "video/mp4", Size: 1024}
	tests := []struct {
		name  string
		user  func(f *uploadFixture) uuid.UUID
		files []commands.AttachmentUploadFile
		code  string
	}{
		{
			name:  "over 150 MiB in total",
			files: []commands.AttachmentUploadFile{{FileName: "v.mp4", ContentType: "video/mp4", Size: MaxTotalFileSizeBytes}, video},
			code:  apperrors.ErrAttachmentTooLarge,
		},
		{
			name:  "more than five files",
			files: []commands.AttachmentUploadFile{video, video, video, video, video, video},
			code:  apperrors.ErrTooManyAttachments,
		},
		{
			name:  "no files",
			files: nil,
			code:  apperrors.ErrInvalidAttachment,
		},
		{
			name:  "missing content type",
			files: []commands.AttachmentUploadFile{{FileName: "v.mp4", Size: 10}},
			code:  apperrors.ErrInvalidAttachment,
		},
		{
			name:  "empty file",
			files: []commands.AttachmentUploadFile{{FileName: "v.mp4", ContentType: "video/mp4"}},
			code:  apperrors.ErrInvalidAttachment,
		},
		{
			name:  "someone outside the chat",
			user:  func(*uploadFixture) uuid.UUID { return uuid.New() },
			files: []commands.AttachmentUploadFile{video},
			code:  apperrors.ErrChatAccessForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := uuid.Nil
			if tt.user != nil {
				user = tt.user(nil)
			}
			f := newUploadFixture(user)

			_, err := f.svc.CreateAttachmentUploads(context.Background(), &commands.CreateAttachmentUploadsCommand{
				ChatId: f.chat.Id,
				Files:  tt.files,
			})

			requireAppErrorCode(t, err, tt.code)
			assert.Empty(t, f.storage.presigned, "no upload URL is handed out")
		})
	}
}

func TestCreateMessage_WithUploadedFiles_SavesAssetsAndPushesVideoPreview(t *testing.T) {
	f := newUploadFixture(uuid.Nil)
	key := chatAttachmentPrefix(f.chat.Id) + uuid.New().String() + ".mp4"
	f.storage.objects[key] = objectstorage.ObjectInfo{Size: 149 * 1024 * 1024, ContentType: "video/mp4"}

	id, err := f.svc.CreateMessage(context.Background(), &commands.CreateMessageCommand{
		ChatId:         f.chat.Id,
		ReceiverId:     f.other,
		AttachmentKeys: []string{key},
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)
	require.Len(t, f.repo.lastCreatedAssets, 1)
	assert.Equal(t, "https://bucket.example/"+key, f.repo.lastCreatedAssets[0].Url)
	assert.Equal(t, id, f.repo.lastCreatedAssets[0].MessageId)
	require.NotNil(t, f.repo.lastSavedMessage)
	assert.True(t, f.notif.pushSyncWithIdFormattedCalled)
	assert.Equal(t, localization.KeyMessageAttachmentVideo, f.notif.lastBodyKey)
}

func TestCreateMessage_WithUploadedFiles_Rejections(t *testing.T) {
	tests := []struct {
		name        string
		user        uuid.UUID
		keys        func(f *uploadFixture) []string
		code        string
		wantDeleted int
	}{
		{
			name: "key from another chat",
			keys: func(f *uploadFixture) []string {
				k := chatAttachmentPrefix(uuid.New()) + "x.mp4"
				f.storage.objects[k] = objectstorage.ObjectInfo{Size: 1}
				return []string{k}
			},
			code: apperrors.ErrInvalidAttachment,
		},
		{
			name: "key in a sub-folder",
			keys: func(f *uploadFixture) []string {
				k := chatAttachmentPrefix(f.chat.Id) + "a/x.mp4"
				f.storage.objects[k] = objectstorage.ObjectInfo{Size: 1}
				return []string{k}
			},
			code: apperrors.ErrInvalidAttachment,
		},
		{
			name: "file never uploaded",
			keys: func(f *uploadFixture) []string {
				return []string{chatAttachmentPrefix(f.chat.Id) + "missing.mp4"}
			},
			code: apperrors.ErrInvalidAttachment,
		},
		{
			name: "same key twice",
			keys: func(f *uploadFixture) []string {
				k := chatAttachmentPrefix(f.chat.Id) + "x.mp4"
				f.storage.objects[k] = objectstorage.ObjectInfo{Size: 1}
				return []string{k, k}
			},
			code: apperrors.ErrInvalidAttachment,
		},
		{
			name: "uploaded files over the limit are deleted",
			keys: func(f *uploadFixture) []string {
				a := chatAttachmentPrefix(f.chat.Id) + "a.mp4"
				b := chatAttachmentPrefix(f.chat.Id) + "b.mp4"
				f.storage.objects[a] = objectstorage.ObjectInfo{Size: MaxTotalFileSizeBytes}
				f.storage.objects[b] = objectstorage.ObjectInfo{Size: 1}
				return []string{a, b}
			},
			code:        apperrors.ErrAttachmentTooLarge,
			wantDeleted: 2,
		},
		{
			name: "someone outside the chat",
			user: uuid.New(),
			keys: func(f *uploadFixture) []string {
				k := chatAttachmentPrefix(f.chat.Id) + "x.mp4"
				f.storage.objects[k] = objectstorage.ObjectInfo{Size: 1}
				return []string{k}
			},
			code: apperrors.ErrChatAccessForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newUploadFixture(tt.user)

			_, err := f.svc.CreateMessage(context.Background(), &commands.CreateMessageCommand{
				ChatId:         f.chat.Id,
				ReceiverId:     f.other,
				AttachmentKeys: tt.keys(f),
			})

			requireAppErrorCode(t, err, tt.code)
			assert.Nil(t, f.repo.lastSavedMessage, "nothing is saved")
			assert.Len(t, f.storage.deleted, tt.wantDeleted)
		})
	}
}

func TestDirectUploads_NotConfigured(t *testing.T) {
	f := newUploadFixture(uuid.Nil)
	f.svc.directUploads = nil

	_, err := f.svc.CreateAttachmentUploads(context.Background(), &commands.CreateAttachmentUploadsCommand{
		ChatId: f.chat.Id,
		Files:  []commands.AttachmentUploadFile{{FileName: "v.mp4", ContentType: "video/mp4", Size: 1}},
	})
	assert.ErrorIs(t, err, errDirectUploadsOff)

	_, err = f.svc.CreateMessage(context.Background(), &commands.CreateMessageCommand{
		ChatId: f.chat.Id, ReceiverId: f.other, AttachmentKeys: []string{"k"},
	})
	assert.ErrorIs(t, err, errDirectUploadsOff)
}

func TestAttachmentKey_KeepsOnlySafeExtensions(t *testing.T) {
	chatId := uuid.New()
	for name, wantExt := range map[string]string{
		"clip.MP4":          ".mp4",
		"photo.heic":        ".heic",
		"noext":             "",
		"weird.ext/../x":    "",
		"long.abcdefghijkl": "",
		"a.b c":             "",
	} {
		key := attachmentKey(chatId, name)
		rest := strings.TrimPrefix(key, chatAttachmentPrefix(chatId))
		_, err := uuid.Parse(strings.TrimSuffix(rest, wantExt))
		assert.NoError(t, err, "key for %q is <uuid>%s, got %q", name, wantExt, key)
	}
}
