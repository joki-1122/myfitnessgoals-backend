package services

import (
	"context"
	"errors"
	"sort"
	"time"

	"myfitnessgoals-api/internal/application/interfaces"
	"myfitnessgoals-api/internal/domain/repositories"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
)

// pushRecorder is a NotificationService fake that records visible pushes and
// silent syncs.
type pushRecorder struct {
	pushes  []*interfaces.PushMessage
	silent  []recordedSilentSync
	pushErr error
	// noDevice makes PushMessage report 0 devices reached (recipient opted
	// out or has no token).
	noDevice bool
}

type recordedSilentSync struct {
	accountIds uuid.UUIDs
	targets    []string
}

func (p *pushRecorder) SilentSync(_ context.Context, ids uuid.UUIDs, targets ...string) error {
	p.silent = append(p.silent, recordedSilentSync{accountIds: ids, targets: targets})
	return nil
}
func (p *pushRecorder) PushSync(_ context.Context, _ uuid.UUIDs, _, _ string, _ ...string) error {
	return nil
}
func (p *pushRecorder) PushAction(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ ...string) error {
	return nil
}
func (p *pushRecorder) PushSyncWithId(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (p *pushRecorder) PushSyncWithIdTemplate(_ context.Context, _ uuid.UUIDs, _, _ string, _ uuid.UUID, _ string, _ ...interface{}) error {
	return nil
}
func (p *pushRecorder) PushSyncWithIdFormatted(_ context.Context, _ uuid.UUIDs, _, _, _ string, _ uuid.UUID, _ string) error {
	return nil
}
func (p *pushRecorder) LogoutSync(_ context.Context, _ uuid.UUIDs) error { return nil }
func (p *pushRecorder) PushMessage(_ context.Context, msg *interfaces.PushMessage) (int, error) {
	if p.pushErr != nil {
		return 0, p.pushErr
	}
	p.pushes = append(p.pushes, msg)
	if p.noDevice {
		return 0, nil
	}
	return 1, nil
}

// memoryNotificationStore is an in-memory preference + delivery + plan queue
// repository.
type memoryNotificationStore struct {
	prefs      map[uuid.UUID]map[valueobjects.NotificationType]bool
	deliveries map[string]bool
	pending    map[uuid.UUID]repositories.PendingPlanNotification
	err        error
}

func newMemoryNotificationStore() *memoryNotificationStore {
	return &memoryNotificationStore{
		prefs:      map[uuid.UUID]map[valueobjects.NotificationType]bool{},
		deliveries: map[string]bool{},
		pending:    map[uuid.UUID]repositories.PendingPlanNotification{},
	}
}

func (m *memoryNotificationStore) GetOverrides(_ context.Context, accountId uuid.UUID) (map[valueobjects.NotificationType]bool, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := map[valueobjects.NotificationType]bool{}
	for k, v := range m.prefs[accountId] {
		out[k] = v
	}
	return out, nil
}

func (m *memoryNotificationStore) GetOverridesForAccounts(_ context.Context, ids uuid.UUIDs, t valueobjects.NotificationType) (map[uuid.UUID]bool, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := map[uuid.UUID]bool{}
	for _, id := range ids {
		if v, ok := m.prefs[id][t]; ok {
			out[id] = v
		}
	}
	return out, nil
}

func (m *memoryNotificationStore) Upsert(_ context.Context, accountId uuid.UUID, values map[valueobjects.NotificationType]bool) error {
	if m.err != nil {
		return m.err
	}
	if m.prefs[accountId] == nil {
		m.prefs[accountId] = map[valueobjects.NotificationType]bool{}
	}
	for k, v := range values {
		m.prefs[accountId][k] = v
	}
	return nil
}

func (m *memoryNotificationStore) ListAccountsWithEnabled(_ context.Context, t valueobjects.NotificationType) (uuid.UUIDs, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := uuid.UUIDs{}
	for id, prefs := range m.prefs {
		if prefs[t] {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out, nil
}

func (m *memoryNotificationStore) Claim(_ context.Context, accountId uuid.UUID, t valueobjects.NotificationType, key string, _ time.Time) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	k := accountId.String() + "|" + string(t) + "|" + key
	if m.deliveries[k] {
		return false, nil
	}
	m.deliveries[k] = true
	return true, nil
}

func (m *memoryNotificationStore) Release(_ context.Context, accountId uuid.UUID, t valueobjects.NotificationType, key string) error {
	if m.err != nil {
		return m.err
	}
	delete(m.deliveries, accountId.String()+"|"+string(t)+"|"+key)
	return nil
}

func (m *memoryNotificationStore) DeleteSentBefore(_ context.Context, _ time.Time) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	n := int64(len(m.deliveries))
	m.deliveries = map[string]bool{}
	return n, nil
}

func (m *memoryNotificationStore) Requeue(_ context.Context, pending *repositories.PendingPlanNotification, dueAt time.Time) error {
	if m.err != nil {
		return m.err
	}
	if _, exists := m.pending[pending.ClientId]; exists {
		return nil
	}
	requeued := *pending
	requeued.DueAt = dueAt
	m.pending[pending.ClientId] = requeued
	return nil
}

// Enqueue mirrors the SQL merge rules in GormNotificationRepository.Enqueue.
func (m *memoryNotificationStore) Enqueue(_ context.Context, change *repositories.PendingPlanNotification, maxWait time.Duration) error {
	if m.err != nil {
		return m.err
	}
	existing, ok := m.pending[change.ClientId]
	if !ok {
		m.pending[change.ClientId] = *change
		return nil
	}
	merged := existing
	merged.TrainerId = change.TrainerId
	if existing.Variant != repositories.PlanChangeAssigned {
		merged.Variant = change.Variant
		merged.SubjectType = change.SubjectType
		merged.SubjectId = change.SubjectId
	}
	merged.DueAt = change.DueAt
	if limit := existing.FirstQueuedAt.Add(maxWait); limit.Before(merged.DueAt) {
		merged.DueAt = limit
	}
	m.pending[change.ClientId] = merged
	return nil
}

func (m *memoryNotificationStore) TakeDue(_ context.Context, now time.Time) ([]repositories.PendingPlanNotification, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := []repositories.PendingPlanNotification{}
	for id := range m.pending {
		if p := m.pending[id]; !p.DueAt.After(now) {
			out = append(out, p)
			delete(m.pending, id)
		}
	}
	return out, nil
}

// fakeRetentionRepo returns canned rows.
type fakeRetentionRepo struct {
	trainers  []repositories.ClientTrainerRow
	missed    []repositories.MissedSessionRow
	ending    []repositories.EndingContractRow
	err       error
	endingArg [2]time.Time
}

func (f *fakeRetentionRepo) ListActiveTrainersForClient(_ context.Context, _ uuid.UUID) ([]repositories.ClientTrainerRow, error) {
	return f.trainers, f.err
}

func (f *fakeRetentionRepo) ListRecentlyMissedSessions(_ context.Context, _ time.Time, _ int) ([]repositories.MissedSessionRow, error) {
	return f.missed, f.err
}

func (f *fakeRetentionRepo) ListContractsEndingBetween(_ context.Context, from, to time.Time) ([]repositories.EndingContractRow, error) {
	f.endingArg = [2]time.Time{from, to}
	return f.ending, f.err
}

type fakeInactiveClients struct {
	byTrainer map[uuid.UUID][]repositories.InactiveClientRow
	err       error
}

func (f *fakeInactiveClients) GetInactiveClients(_ context.Context, trainerID uuid.UUID, _ int) ([]repositories.InactiveClientRow, error) {
	return f.byTrainer[trainerID], f.err
}

var errFake = errors.New("fake failure")

func fixedNow(t time.Time) func() time.Time { return func() time.Time { return t } }
