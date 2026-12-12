package db

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGetPaginated_SortOrdering pins the ORDER BY clause per sort value for the
// shared trainer browse query: "last_active" = most dormant first,
// "last_active_desc" = most recently active first, anything else = newest
// first. Every variant tie-breaks on trainers.id so pagination is stable when
// timestamps collide. last_active_at lives on accounts and is fetched via a
// correlated subquery (no JOIN on this shared query).
func TestGetPaginated_SortOrdering(t *testing.T) {
	const lastActiveExpr = `\(SELECT a\.last_active_at FROM public\.accounts a WHERE a\.id = trainers\.id\)`

	cases := []struct {
		sort    string
		orderBy string
	}{
		{"", `ORDER BY created_at DESC, trainers\.id`},
		{"unknown", `ORDER BY created_at DESC, trainers\.id`},
		{"last_active", `ORDER BY ` + lastActiveExpr + ` ASC, trainers\.id`},
		{"last_active_desc", `ORDER BY ` + lastActiveExpr + ` DESC, trainers\.id`},
		// "featured" surfaces featured trainers first via a correlated subquery on
		// the published profile (no JOIN, to avoid ambiguous columns on this shared
		// query); COALESCE keeps profile-less trainers after featured ones (not
		// NULLs-first), then newest-first, then id for stable paging.
		{"featured", `ORDER BY COALESCE\(\(SELECT tp\.is_featured FROM trainer_profiles tp WHERE tp\.trainer_id = trainers\.id AND tp\.is_published = true AND tp\.deleted_at IS NULL\), false\) DESC, trainers\.created_at DESC, trainers\.id`},
	}

	for _, tc := range cases {
		t.Run("sort="+tc.sort, func(t *testing.T) {
			db, mock := setupTestDB(t)
			repo := NewGormTrainerRepository(db, &mockLogger{})

			mock.ExpectQuery(`(?i)SELECT count`).
				WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
			// The data query must carry the expected ORDER BY; an unmatched
			// clause fails here because sqlmock matches queries by regexp.
			// Zero rows returned means GORM skips the Account preloads.
			mock.ExpectQuery(tc.orderBy).
				WillReturnRows(sqlmock.NewRows([]string{"id"}))

			_, _, err := repo.GetPaginated(context.Background(), 1, 20, "", "", "", false, tc.sort)

			require.NoError(t, err)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
