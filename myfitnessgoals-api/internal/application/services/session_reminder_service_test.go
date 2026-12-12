package services

import (
	"context"
	"errors"
	"testing"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/infrastructure/localization"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionReminderService_SendReminders(t *testing.T) {
	t.Run("pushes once per distinct client and marks every session reminded", func(t *testing.T) {
		clientA, clientB := uuid.New(), uuid.New()
		sessionA1, sessionA2, sessionB := uuid.New(), uuid.New(), uuid.New()
		repo := &programRepoStub{remindSessions: []entities.ScheduledSession{
			{Id: sessionA1, ClientId: clientA},
			{Id: sessionA2, ClientId: clientA}, // same client as A1 — one push, not two
			{Id: sessionB, ClientId: clientB},
		}}
		notif := &adminJobsNotificationStub{}
		svc := NewSessionReminderService(repo, notif, &testLogger{})

		result, err := svc.SendReminders(context.Background())
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, 3, result.ScannedSessions)
		assert.Equal(t, 3, result.NotifiedSessions)

		require.Len(t, notif.calls, 1)
		assert.ElementsMatch(t, uuid.UUIDs{clientA, clientB}, notif.calls[0].accountIDs)
		assert.Equal(t, localization.KeySessionReminderTitle, notif.calls[0].titleKey)
		assert.Equal(t, localization.KeySessionReminderBody, notif.calls[0].bodyKey)

		assert.ElementsMatch(t, []uuid.UUID{sessionA1, sessionA2, sessionB}, repo.remindedIds)
	})

	t.Run("no eligible sessions is a no-op", func(t *testing.T) {
		repo := &programRepoStub{}
		notif := &adminJobsNotificationStub{}
		svc := NewSessionReminderService(repo, notif, &testLogger{})

		result, err := svc.SendReminders(context.Background())
		require.NoError(t, err)
		assert.Equal(t, 0, result.ScannedSessions)
		assert.Equal(t, 0, result.NotifiedSessions)
		assert.Empty(t, notif.calls)
		assert.Nil(t, repo.remindedIds)
	})

	t.Run("a push failure does not fail the run and leaves sessions unmarked for retry", func(t *testing.T) {
		repo := &programRepoStub{remindSessions: []entities.ScheduledSession{{Id: uuid.New(), ClientId: uuid.New()}}}
		notif := &adminJobsNotificationStub{pushSyncErr: errors.New("fcm down")}
		svc := NewSessionReminderService(repo, notif, &testLogger{})

		result, err := svc.SendReminders(context.Background())
		require.NoError(t, err, "a push failure is logged, not propagated")
		assert.Equal(t, 1, result.ScannedSessions)
		assert.Equal(t, 0, result.NotifiedSessions)
		assert.Nil(t, repo.remindedIds, "unsent sessions must stay unmarked so the next run retries them")
	})

	t.Run("repo query error propagates", func(t *testing.T) {
		repo := &programRepoStub{remindErr: errors.New("db down")}
		notif := &adminJobsNotificationStub{}
		svc := NewSessionReminderService(repo, notif, &testLogger{})

		_, err := svc.SendReminders(context.Background())
		require.Error(t, err)
	})

	t.Run("a mark-reminded failure still reports the sessions as notified", func(t *testing.T) {
		repo := &programRepoStub{
			remindSessions: []entities.ScheduledSession{{Id: uuid.New(), ClientId: uuid.New()}},
			markRemindErr:  errors.New("db down"),
		}
		notif := &adminJobsNotificationStub{}
		svc := NewSessionReminderService(repo, notif, &testLogger{})

		result, err := svc.SendReminders(context.Background())
		require.NoError(t, err, "push already succeeded; a mark-sent failure only risks a harmless re-ping")
		assert.Equal(t, 1, result.NotifiedSessions)
	})
}
