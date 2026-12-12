package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/application/commands"
	apperrors "myfitnessgoals-api/internal/common/errors"
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

// --- Stubs ---

type activityRepoStub struct {
	created   *entities.ActivityLog
	createErr error
	page      []entities.ActivityLog
	listErr   error
	lastLimit int

	// Admin read path captures.
	adminRows   []repositories.AdminActivityRow
	adminTotal  int64
	adminErr    error
	lastFilter  repositories.AdminActivityFilter
	lastPage    int
	lastPageSiz int
}

func (a *activityRepoStub) Create(_ context.Context, log *entities.ActivityLog) error {
	a.created = log
	return a.createErr
}

func (a *activityRepoStub) ListByClient(_ context.Context, _ uuid.UUID, _ *time.Time, _ *uuid.UUID, limit int) ([]entities.ActivityLog, error) {
	a.lastLimit = limit
	if a.listErr != nil {
		return nil, a.listErr
	}
	return a.page, nil
}

func (a *activityRepoStub) ListForAdmin(_ context.Context, filter repositories.AdminActivityFilter, page, pageSize int) ([]repositories.AdminActivityRow, int64, error) {
	a.lastFilter = filter
	a.lastPage = page
	a.lastPageSiz = pageSize
	if a.adminErr != nil {
		return nil, 0, a.adminErr
	}
	return a.adminRows, a.adminTotal, nil
}

func validRecordCmd(subject, actor uuid.UUID) *commands.RecordActivityCommand {
	return &commands.RecordActivityCommand{
		SubjectUserId: subject,
		ActorId:       actor,
		ActorType:     entities.ClientAccount,
		Action:        valueobjects.ActivityActionCreated,
		ResourceType:  valueobjects.ActivityResourceWorkout,
		ResourceId:    uuid.New(),
		Summary:       "Leg day",
	}
}

// --- Record ---

func TestActivityService_Record(t *testing.T) {
	subject := uuid.New()
	actor := uuid.New()

	t.Run("persists a valid entry", func(t *testing.T) {
		repo := &activityRepoStub{}
		svc := NewActivity(repo, &testLogger{})

		err := svc.Record(context.Background(), validRecordCmd(subject, actor))

		require.NoError(t, err)
		require.NotNil(t, repo.created)
		assert.Equal(t, subject, repo.created.SubjectUserId)
		assert.Equal(t, actor, repo.created.ActorId)
		assert.Equal(t, valueobjects.ActivityActionCreated, repo.created.Action)
		assert.Equal(t, valueobjects.ActivityResourceWorkout, repo.created.ResourceType)
		assert.Equal(t, "Leg day", repo.created.Summary)
		assert.NotEqual(t, uuid.Nil, repo.created.Id)
	})

	t.Run("rejects invalid command without hitting the repo", func(t *testing.T) {
		repo := &activityRepoStub{}
		svc := NewActivity(repo, &testLogger{})

		cmd := validRecordCmd(uuid.Nil, actor) // missing subject

		err := svc.Record(context.Background(), cmd)

		require.Error(t, err)
		assert.Nil(t, repo.created)
	})

	t.Run("propagates repository errors", func(t *testing.T) {
		repo := &activityRepoStub{createErr: apperrors.NewInternalError("X", "boom", nil)}
		svc := NewActivity(repo, &testLogger{})

		err := svc.Record(context.Background(), validRecordCmd(subject, actor))

		require.Error(t, err)
	})
}

// --- ListForClient ---

// ListForClient is admin-only (the route is gated by RequireAdmin), so the
// service performs no caller authorization — these cover the read mechanics.
func TestActivityService_ListForClient(t *testing.T) {
	clientId := uuid.New()

	makeLogs := func(n int) []entities.ActivityLog {
		logs := make([]entities.ActivityLog, 0, n)
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		for i := 0; i < n; i++ {
			logs = append(logs, entities.ActivityLog{
				Id:            uuid.New(),
				SubjectUserId: clientId,
				ActorId:       clientId,
				ActorType:     entities.ClientAccount,
				Action:        valueobjects.ActivityActionCreated,
				ResourceType:  valueobjects.ActivityResourceWorkout,
				ResourceId:    uuid.New(),
				CreatedAt:     base.Add(time.Duration(i) * time.Minute),
			})
		}
		return logs
	}

	t.Run("lists a client's activity", func(t *testing.T) {
		repo := &activityRepoStub{page: makeLogs(2)}
		svc := NewActivity(repo, &testLogger{})

		page, err := svc.ListForClient(context.Background(), clientId.String(), "", 0)

		require.NoError(t, err)
		require.NotNil(t, page)
		assert.Len(t, page.Items, 2)
		assert.False(t, page.HasMore)
		assert.Nil(t, page.NextCursor)
		// Default page limit requests limit+1 rows.
		assert.Equal(t, defaultActivityPageLimit+1, repo.lastLimit)
	})

	t.Run("invalid client id is a bad request", func(t *testing.T) {
		svc := NewActivity(&activityRepoStub{}, &testLogger{})

		_, err := svc.ListForClient(context.Background(), "not-a-uuid", "", 10)

		require.Error(t, err)
		var appErr *apperrors.AppError
		require.True(t, errors.As(err, &appErr))
		assert.Equal(t, 400, appErr.HTTPStatus)
	})

	t.Run("invalid cursor is rejected", func(t *testing.T) {
		svc := NewActivity(&activityRepoStub{}, &testLogger{})

		_, err := svc.ListForClient(context.Background(), clientId.String(), "!!!not-base64!!!", 10)

		require.Error(t, err)
		var appErr *apperrors.AppError
		require.True(t, errors.As(err, &appErr))
		assert.Equal(t, 400, appErr.HTTPStatus)
	})

	t.Run("emits next cursor when a further page exists", func(t *testing.T) {
		// Request limit=2 → service fetches 3; extra row signals HasMore.
		repo := &activityRepoStub{page: makeLogs(3)}
		svc := NewActivity(repo, &testLogger{})

		page, err := svc.ListForClient(context.Background(), clientId.String(), "", 2)

		require.NoError(t, err)
		assert.Len(t, page.Items, 2)
		assert.True(t, page.HasMore)
		require.NotNil(t, page.NextCursor)
		assert.NotEmpty(t, *page.NextCursor)
	})
}
