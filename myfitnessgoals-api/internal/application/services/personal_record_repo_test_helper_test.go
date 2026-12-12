package services

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

// noopPersonalRecordRepo is a shared stub for tests that don't exercise
// personal-record detection — everything reads as "no records" and writes
// succeed silently.
type noopPersonalRecordRepo struct{}

func (n *noopPersonalRecordRepo) CreateMany(_ context.Context, _ []*entities.PersonalRecord) error {
	return nil
}

func (n *noopPersonalRecordRepo) GetCurrentBests(_ context.Context, _ uuid.UUID, _ []uuid.UUID) ([]entities.PersonalRecord, error) {
	return nil, nil
}

func (n *noopPersonalRecordRepo) GetAllCurrentBests(_ context.Context, _ uuid.UUID) ([]entities.PersonalRecord, error) {
	return nil, nil
}

func (n *noopPersonalRecordRepo) Sync(_ context.Context, _ time.Time, _ *uuid.UUID, _ int, _ *bool, _ uuid.UUID) ([]entities.PersonalRecord, error) {
	return nil, nil
}

// personalRecordRepoStub lets a test configure existing bests and observe
// what CreateMany persisted.
type personalRecordRepoStub struct {
	currentBests   []entities.PersonalRecord
	createManyErr  error
	lastCreated    []*entities.PersonalRecord
	createManyCall int
}

func (p *personalRecordRepoStub) CreateMany(_ context.Context, records []*entities.PersonalRecord) error {
	p.createManyCall++
	p.lastCreated = records
	return p.createManyErr
}

func (p *personalRecordRepoStub) GetCurrentBests(_ context.Context, _ uuid.UUID, _ []uuid.UUID) ([]entities.PersonalRecord, error) {
	return p.currentBests, nil
}

func (p *personalRecordRepoStub) GetAllCurrentBests(_ context.Context, _ uuid.UUID) ([]entities.PersonalRecord, error) {
	return p.currentBests, nil
}

func (p *personalRecordRepoStub) Sync(_ context.Context, _ time.Time, _ *uuid.UUID, _ int, _ *bool, _ uuid.UUID) ([]entities.PersonalRecord, error) {
	return nil, nil
}
