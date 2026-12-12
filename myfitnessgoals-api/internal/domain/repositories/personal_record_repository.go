package repositories

import (
	"context"
	"time"

	"myfitnessgoals-api/internal/domain/entities"

	"github.com/google/uuid"
)

// PersonalRecordRepository persists and reads back append-only personal
// record events. There is no Update — a record is written once and never
// changed; "current" is derived by GetCurrentBests/GetAllCurrentBests, not
// stored separately.
type PersonalRecordRepository interface {
	CreateMany(ctx context.Context, records []*entities.PersonalRecord) error
	// GetCurrentBests returns the highest-value record per (exercise, type)
	// for the given exercise template ids only — used by PR detection to know
	// what a newly-logged set needs to beat.
	GetCurrentBests(ctx context.Context, userId uuid.UUID, exerciseTemplateIds []uuid.UUID) ([]entities.PersonalRecord, error)
	// GetAllCurrentBests returns the highest-value record per (exercise, type)
	// across every exercise the user has ever trained.
	GetAllCurrentBests(ctx context.Context, userId uuid.UUID) ([]entities.PersonalRecord, error)
	Sync(ctx context.Context, updatedAt time.Time, lastId *uuid.UUID, chunk int, isDeleted *bool, userId uuid.UUID) ([]entities.PersonalRecord, error)
}
