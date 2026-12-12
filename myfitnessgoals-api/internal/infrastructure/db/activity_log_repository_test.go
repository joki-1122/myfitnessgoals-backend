package db

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/domain/repositories"
)

// TestListForAdmin_ScansResolvedNamesAndPhotos verifies the admin activity join
// maps the resolved actor/affected name, email and profile photo, and that a
// NULL profile photo (LEFT JOIN miss) scans to nil rather than failing.
func TestListForAdmin_ScansResolvedNamesAndPhotos(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewActivityLogRepository(db, &mockLogger{})

	activityID := uuid.New()
	actorID := uuid.New()
	subjectID := uuid.New()
	resourceID := uuid.New()
	createdAt := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`(?i)SELECT count`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	// Actor has a profile photo; the affected party does not (NULL).
	mock.ExpectQuery(`actor_photo_url`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "subject_id", "subject_name", "subject_email", "subject_photo_url",
			"actor_id", "actor_type", "actor_name", "actor_email", "actor_photo_url",
			"action", "resource_type", "resource_id", "summary", "created_at",
		}).AddRow(
			activityID, subjectID, "Alex Lifter", "alex@example.com", nil,
			actorID, "trainer", "Jane Coach", "jane@example.com", "https://cdn.example.com/jane.jpg",
			"updated", "routine", resourceID, "Push Day", createdAt,
		))

	rows, total, err := repo.ListForAdmin(context.Background(), repositories.AdminActivityFilter{}, 1, 20)

	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, rows, 1)

	r := rows[0]
	assert.Equal(t, "Jane Coach", r.ActorName)
	assert.Equal(t, "trainer", r.ActorType)
	require.NotNil(t, r.ActorPhotoUrl)
	assert.Equal(t, "https://cdn.example.com/jane.jpg", *r.ActorPhotoUrl)
	assert.Equal(t, "Alex Lifter", r.SubjectName)
	assert.Nil(t, r.SubjectPhotoUrl, "a NULL profile photo should map to nil, not error")
	assert.NoError(t, mock.ExpectationsWereMet())
}
