package db

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGetPaginatedAdmin_NullDateOfBirth documents how the admin clients query
// handles a NULL date_of_birth (the column is nullable: timestamptz, no NOT
// NULL). Contrary to the "scan into bare time.Time => 500" theory, GORM's
// struct-slice scan path is NULL-tolerant: it builds scan targets from
// field.NewValuePool and applies field.Set, which leaves the Go zero value when
// the column is NULL. So the endpoint returns 200 with the zero time, not a 500.
func TestGetPaginatedAdmin_NullDateOfBirth(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormClientRepository(db, &mockLogger{})

	clientID := uuid.New()

	// Count query (no date_of_birth column involved) succeeds.
	mock.ExpectQuery(`(?i)SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	// Data fetch returns one row whose date_of_birth is NULL.
	mock.ExpectQuery(`date_of_birth`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "first_name", "last_name", "email", "sex",
			"date_of_birth", "created_at", "assigned_trainer_id",
			"assigned_trainer_name", "active_contracts_total", "last_active_at",
		}).AddRow(
			clientID, "Alex", "Lifter", "alex@example.com", "M",
			nil, time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC), nil,
			nil, 0, time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
		))

	rows, total, err := repo.GetPaginatedAdmin(context.Background(), 1, 20, "", nil, false, "")

	// The scan does NOT fail on a NULL date_of_birth — no 500.
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, rows, 1)
	// NULL is materialized as the Go zero time, which serializes as
	// "0001-01-01T00:00:00Z" rather than JSON null.
	assert.True(t, rows[0].DateOfBirth.IsZero(), "NULL date_of_birth maps to the zero time, not an error")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetPaginatedAdmin_ProfileImage covers both acceptance-criteria cases: a
// client with a profile image gets its URL, a client without one returns nil
// (the LEFT JOIN LATERAL yields a NULL url). It also pins that the query joins
// account_assets filtered to the profile_image type.
func TestGetPaginatedAdmin_ProfileImage(t *testing.T) {
	db, mock := setupTestDB(t)
	repo := NewGormClientRepository(db, &mockLogger{})

	withPic := uuid.New()
	withoutPic := uuid.New()
	const picURL = "https://cdn.example.com/accounts/profile.jpg"

	mock.ExpectQuery(`(?i)SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	// The data query must join account_assets for the profile image and select
	// profile.url; an unmatched clause fails here (sqlmock matches by regexp).
	mock.ExpectQuery(`profile_image_url[\s\S]*account_assets`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "first_name", "last_name", "email", "sex",
			"date_of_birth", "created_at", "assigned_trainer_id",
			"assigned_trainer_name", "active_contracts_total", "last_active_at",
			"profile_image_url",
		}).AddRow(
			withPic, "Alex", "Lifter", "alex@example.com", "M",
			time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC), nil,
			nil, 0, time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC), picURL,
		).AddRow(
			withoutPic, "Jordan", "Press", "jordan@example.com", "F",
			time.Date(1992, 2, 2, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC), nil,
			nil, 0, time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC), nil,
		))

	rows, total, err := repo.GetPaginatedAdmin(context.Background(), 1, 20, "", nil, false, "")

	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, rows, 2)

	require.NotNil(t, rows[0].ProfilePictureUrl, "client with an asset returns its URL")
	assert.Equal(t, picURL, *rows[0].ProfilePictureUrl)
	assert.Nil(t, rows[1].ProfilePictureUrl, "client without an asset returns nil, not an error")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetPaginatedAdmin_SortOrdering pins the ORDER BY clause per sort value:
// "last_active" = most dormant first, "last_active_desc" = most recently active
// first, anything else = newest signup first. Every variant tie-breaks on
// clients.id so pagination is stable when timestamps collide.
func TestGetPaginatedAdmin_SortOrdering(t *testing.T) {
	cases := []struct {
		sort    string
		orderBy string
	}{
		{"", `ORDER BY clients\.created_at DESC, clients\.id`},
		{"unknown", `ORDER BY clients\.created_at DESC, clients\.id`},
		{"last_active", `ORDER BY accounts\.last_active_at ASC, clients\.id`},
		{"last_active_desc", `ORDER BY accounts\.last_active_at DESC, clients\.id`},
	}

	for _, tc := range cases {
		t.Run("sort="+tc.sort, func(t *testing.T) {
			db, mock := setupTestDB(t)
			repo := NewGormClientRepository(db, &mockLogger{})

			mock.ExpectQuery(`(?i)SELECT COUNT`).
				WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			// The data query must carry the expected ORDER BY; an unmatched
			// clause fails here because sqlmock matches queries by regexp.
			mock.ExpectQuery(tc.orderBy).
				WillReturnRows(sqlmock.NewRows([]string{"id"}))

			_, _, err := repo.GetPaginatedAdmin(context.Background(), 1, 20, "", nil, false, tc.sort)

			require.NoError(t, err)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
