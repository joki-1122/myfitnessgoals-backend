package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/repositories"
)

// --- Stub ---

type adminClientRepoStub struct {
	rows          []repositories.AdminClientRow
	total         int64
	listErr       error
	stats         repositories.AdminClientStats
	statsErr      error
	lastPage      int
	lastSize      int
	lastSearch    string
	lastTrainer   *uuid.UUID
	lastUnasgn    bool
	lastSort      string
	lastStatsDays int
}

func (r *adminClientRepoStub) Sync(_ context.Context, _ time.Time, _ int, _ *bool, _ uuid.UUID) ([]entities.Client, error) {
	return nil, nil
}
func (r *adminClientRepoStub) Create(_ context.Context, _ *entities.Client) error { return nil }
func (r *adminClientRepoStub) GetClientById(_ context.Context, _ uuid.UUID) (*entities.Client, error) {
	return nil, nil
}
func (r *adminClientRepoStub) GetClientByEmail(_ context.Context, _ string) (*entities.Client, error) {
	return nil, nil
}
func (r *adminClientRepoStub) Delete(_ context.Context, _ uuid.UUID) error         { return nil }
func (r *adminClientRepoStub) Update(_ context.Context, _ *entities.Client) error  { return nil }
func (r *adminClientRepoStub) Exists(_ context.Context, _ uuid.UUID) (bool, error) { return true, nil }

func (r *adminClientRepoStub) GetPaginatedAdmin(
	_ context.Context,
	page, pageSize int,
	search string,
	trainerId *uuid.UUID,
	unassignedOnly bool,
	sort string,
) ([]repositories.AdminClientRow, int64, error) {
	r.lastPage = page
	r.lastSize = pageSize
	r.lastSearch = search
	r.lastTrainer = trainerId
	r.lastUnasgn = unassignedOnly
	r.lastSort = sort
	if r.listErr != nil {
		return nil, 0, r.listErr
	}
	return r.rows, r.total, nil
}

func (r *adminClientRepoStub) GetClientStats(_ context.Context, days int) (repositories.AdminClientStats, error) {
	r.lastStatsDays = days
	if r.statsErr != nil {
		return repositories.AdminClientStats{}, r.statsErr
	}
	return r.stats, nil
}

var _ repositories.ClientRepository = (*adminClientRepoStub)(nil)

// --- Helpers ---

func sampleRow() repositories.AdminClientRow {
	trainerID := uuid.New()
	trainerName := "Jane Coach"
	profileURL := "https://cdn.example.com/accounts/alex.jpg"
	return repositories.AdminClientRow{
		Id:                   uuid.New(),
		FirstName:            "Alex",
		LastName:             "Lifter",
		Email:                "alex@example.com",
		Sex:                  "M",
		DateOfBirth:          time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt:            time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC),
		AssignedTrainerId:    &trainerID,
		AssignedTrainerName:  &trainerName,
		ActiveContractsTotal: 2, // expect AdditionalTrainersCount == 1
		LastActiveAt:         time.Date(2026, 5, 30, 8, 0, 0, 0, time.UTC),
		ProfilePictureUrl:    &profileURL,
	}
}

// --- Tests: GetPaginatedClients ---

func TestAdminClientService_GetPaginatedClients_HappyPath(t *testing.T) {
	row := sampleRow()
	repo := &adminClientRepoStub{rows: []repositories.AdminClientRow{row}, total: 1}
	svc := NewAdminClient(repo, &testLogger{})

	resp, err := svc.GetPaginatedClients(context.Background(), 1, 20, "", nil, false, "")

	require.NoError(t, err)
	assert.Equal(t, 1, resp.Page)
	assert.Equal(t, 20, resp.PageSize)
	assert.Equal(t, int64(1), resp.TotalItems)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, row.Id, resp.Items[0].ID)
	assert.Equal(t, "Alex", resp.Items[0].FirstName)
	assert.Equal(t, "alex@example.com", resp.Items[0].Email)
	assert.NotNil(t, resp.Items[0].AssignedTrainerID)
	assert.Equal(t, 1, resp.Items[0].AdditionalTrainersCount, "2 active contracts → 1 extra")
	assert.Equal(t, row.LastActiveAt, resp.Items[0].LastActiveAt, "last_active_at maps to the DTO")
	require.NotNil(t, resp.Items[0].ProfileImageURL, "profile image URL maps to the DTO")
	assert.Equal(t, *row.ProfilePictureUrl, *resp.Items[0].ProfileImageURL)
}

func TestAdminClientService_GetPaginatedClients_NoProfileImage(t *testing.T) {
	row := sampleRow()
	row.ProfilePictureUrl = nil
	repo := &adminClientRepoStub{rows: []repositories.AdminClientRow{row}, total: 1}
	svc := NewAdminClient(repo, &testLogger{})

	resp, err := svc.GetPaginatedClients(context.Background(), 1, 20, "", nil, false, "")

	require.NoError(t, err)
	require.Len(t, resp.Items, 1)
	assert.Nil(t, resp.Items[0].ProfileImageURL, "no profile image maps to a nil URL, not an error")
}

func TestAdminClientService_GetPaginatedClients_UnassignedRow(t *testing.T) {
	row := sampleRow()
	row.AssignedTrainerId = nil
	row.AssignedTrainerName = nil
	row.ActiveContractsTotal = 0
	repo := &adminClientRepoStub{rows: []repositories.AdminClientRow{row}, total: 1}
	svc := NewAdminClient(repo, &testLogger{})

	resp, err := svc.GetPaginatedClients(context.Background(), 1, 20, "", nil, true, "")

	require.NoError(t, err)
	require.Len(t, resp.Items, 1)
	assert.Nil(t, resp.Items[0].AssignedTrainerID)
	assert.Nil(t, resp.Items[0].AssignedTrainerName)
	assert.Equal(t, 0, resp.Items[0].AdditionalTrainersCount, "0 contracts → 0 extras (clamped)")
	assert.True(t, repo.lastUnasgn, "unassignedOnly should propagate to the repo")
}

func TestAdminClientService_GetPaginatedClients_FiltersPropagate(t *testing.T) {
	trainerID := uuid.New()
	repo := &adminClientRepoStub{total: 0}
	svc := NewAdminClient(repo, &testLogger{})

	_, err := svc.GetPaginatedClients(context.Background(), 2, 50, "alex", &trainerID, false, "last_active")

	require.NoError(t, err)
	assert.Equal(t, 2, repo.lastPage)
	assert.Equal(t, 50, repo.lastSize)
	assert.Equal(t, "alex", repo.lastSearch)
	require.NotNil(t, repo.lastTrainer)
	assert.Equal(t, trainerID, *repo.lastTrainer)
	assert.False(t, repo.lastUnasgn)
	assert.Equal(t, "last_active", repo.lastSort, "sort should propagate to the repo")
}

func TestAdminClientService_GetPaginatedClients_RepoError(t *testing.T) {
	repoErr := errors.New("db down")
	repo := &adminClientRepoStub{listErr: repoErr}
	svc := NewAdminClient(repo, &testLogger{})

	resp, err := svc.GetPaginatedClients(context.Background(), 1, 20, "", nil, false, "")

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
	assert.Empty(t, resp.Items)
}

// --- Tests: GetClientStats ---

func TestAdminClientService_GetClientStats_HappyPath(t *testing.T) {
	day1 := time.Date(2026, 5, 26, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 5, 27, 0, 0, 0, 0, time.UTC)
	repo := &adminClientRepoStub{
		stats: repositories.AdminClientStats{
			TotalClients:  42,
			NewLast7Days:  5,
			NewLast30Days: 18,
			DailySignups: []repositories.AdminDailySignup{
				{Day: day1, Count: 3},
				{Day: day2, Count: 2},
			},
		},
	}
	svc := NewAdminClient(repo, &testLogger{})

	stats, err := svc.GetClientStats(context.Background(), 30)

	require.NoError(t, err)
	assert.Equal(t, int64(42), stats.TotalClients)
	assert.Equal(t, 5, stats.NewLast7Days)
	assert.Equal(t, 18, stats.NewLast30Days)
	require.Len(t, stats.DailySignups, 2)
	assert.Equal(t, "2026-05-26", stats.DailySignups[0].Date)
	assert.Equal(t, 3, stats.DailySignups[0].Count)
	assert.Equal(t, 30, repo.lastStatsDays)
}

func TestAdminClientService_GetClientStats_RepoError(t *testing.T) {
	repoErr := errors.New("stats query failed")
	repo := &adminClientRepoStub{statsErr: repoErr}
	svc := NewAdminClient(repo, &testLogger{})

	stats, err := svc.GetClientStats(context.Background(), 7)

	require.Error(t, err)
	assert.Equal(t, repoErr, err)
	assert.Zero(t, stats.TotalClients)
	assert.Empty(t, stats.DailySignups)
}
