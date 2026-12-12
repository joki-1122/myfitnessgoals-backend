package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"myfitnessgoals-api/internal/domain/repositories"
)

func sampleAdminActivityRow() repositories.AdminActivityRow {
	actorPhoto := "https://cdn.example.com/jane.jpg"
	return repositories.AdminActivityRow{
		Id:              uuid.New(),
		SubjectId:       uuid.New(),
		SubjectName:     "Alex Lifter",
		SubjectEmail:    "alex@example.com",
		SubjectPhotoUrl: nil, // affected party has no profile image
		ActorId:         uuid.New(),
		ActorType:       "trainer",
		ActorName:       "Jane Coach",
		ActorEmail:      "jane@example.com",
		ActorPhotoUrl:   &actorPhoto,
		Action:          "updated",
		ResourceType:    "routine",
		ResourceId:      uuid.New(),
		Summary:         "Push Day",
		CreatedAt:       time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
	}
}

func TestAdminActivityService_ListActivity_MapsRowsAndPagination(t *testing.T) {
	row := sampleAdminActivityRow()
	repo := &activityRepoStub{adminRows: []repositories.AdminActivityRow{row}, adminTotal: 25}
	svc := NewAdminActivity(repo, &testLogger{})

	result, err := svc.ListActivity(context.Background(), repositories.AdminActivityFilter{}, 2, 10)

	require.NoError(t, err)
	require.Len(t, result.Items, 1)

	item := result.Items[0]
	assert.Equal(t, row.Id, item.Id)
	assert.Equal(t, "updated", item.Action)
	assert.Equal(t, "routine", item.ResourceType)
	assert.Equal(t, "Push Day", item.Summary)
	// Initiator and affected party are resolved for display.
	assert.Equal(t, row.ActorId, item.Actor.Id)
	assert.Equal(t, "trainer", item.Actor.Type)
	assert.Equal(t, "Jane Coach", item.Actor.Name)
	assert.Equal(t, "jane@example.com", item.Actor.Email)
	require.NotNil(t, item.Actor.PhotoUrl)
	assert.Equal(t, "https://cdn.example.com/jane.jpg", *item.Actor.PhotoUrl)
	assert.Equal(t, row.SubjectId, item.Affected.Id)
	assert.Equal(t, "Alex Lifter", item.Affected.Name)
	assert.Nil(t, item.Affected.PhotoUrl, "affected party with no profile image serializes as null")

	// Offset pagination metadata is derived from the total.
	assert.Equal(t, 2, result.Page)
	assert.Equal(t, 10, result.PageSize)
	assert.Equal(t, int64(25), result.TotalItems)
	assert.Equal(t, 3, result.TotalPages)
}

func TestAdminActivityService_ListActivity_ForwardsFilter(t *testing.T) {
	actorID := uuid.New()
	subjectID := uuid.New()
	from := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	filter := repositories.AdminActivityFilter{
		ActorId:      &actorID,
		SubjectId:    &subjectID,
		Action:       "created",
		ResourceType: "workout",
		From:         &from,
		To:           &to,
	}
	repo := &activityRepoStub{}
	svc := NewAdminActivity(repo, &testLogger{})

	result, err := svc.ListActivity(context.Background(), filter, 1, 20)

	require.NoError(t, err)
	assert.Empty(t, result.Items)
	assert.Equal(t, int64(0), result.TotalItems)
	// The service passes the filter and paging through untouched.
	assert.Equal(t, filter, repo.lastFilter)
	assert.Equal(t, 1, repo.lastPage)
	assert.Equal(t, 20, repo.lastPageSiz)
}

func TestAdminActivityService_ListActivity_PropagatesRepoError(t *testing.T) {
	repo := &activityRepoStub{adminErr: errors.New("db down")}
	svc := NewAdminActivity(repo, &testLogger{})

	_, err := svc.ListActivity(context.Background(), repositories.AdminActivityFilter{}, 1, 20)

	require.Error(t, err)
}
