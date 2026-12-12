package entities

import (
	"testing"
	"time"

	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPersonalRecord_RequiredIds(t *testing.T) {
	userId, templateId, workoutId := uuid.New(), uuid.New(), uuid.New()
	load := 10000
	now := time.Now().UTC()

	_, err := NewPersonalRecord(uuid.Nil, templateId, valueobjects.RecordHeaviestLoad, &load, nil, nil, nil, workoutId, nil, now)
	assert.Error(t, err, "missing user id")

	_, err = NewPersonalRecord(userId, uuid.Nil, valueobjects.RecordHeaviestLoad, &load, nil, nil, nil, workoutId, nil, now)
	assert.Error(t, err, "missing exercise template id")

	_, err = NewPersonalRecord(userId, templateId, valueobjects.RecordHeaviestLoad, &load, nil, nil, nil, uuid.Nil, nil, now)
	assert.Error(t, err, "missing workout id")
}

func TestNewPersonalRecord_InvalidRecordType(t *testing.T) {
	userId, templateId, workoutId := uuid.New(), uuid.New(), uuid.New()
	load := 10000

	_, err := NewPersonalRecord(userId, templateId, valueobjects.PersonalRecordType("not_a_real_type"), &load, nil, nil, nil, workoutId, nil, time.Now().UTC())
	assert.Error(t, err)
}

func TestNewPersonalRecord_RequiredValueFieldPerType(t *testing.T) {
	userId, templateId, workoutId := uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()
	load, reps, duration, distance := 10000, 10, 60, 5000

	cases := []struct {
		name       string
		recordType valueobjects.PersonalRecordType
		loadGrams  *int
		reps       *int
		duration   *int
		distance   *int
		wantErr    bool
	}{
		{"heaviest_load requires load", valueobjects.RecordHeaviestLoad, nil, nil, nil, nil, true},
		{"heaviest_load with load succeeds", valueobjects.RecordHeaviestLoad, &load, nil, nil, nil, false},
		{"best_set_volume requires load", valueobjects.RecordBestSetVolume, nil, nil, nil, nil, true},
		{"best_session_volume requires load", valueobjects.RecordBestSessionVolume, nil, nil, nil, nil, true},
		{"estimated_1rm requires load", valueobjects.RecordEstimatedOneRepMax, nil, nil, nil, nil, true},
		{"most_reps requires reps", valueobjects.RecordMostReps, nil, nil, nil, nil, true},
		{"most_reps with reps succeeds", valueobjects.RecordMostReps, nil, &reps, nil, nil, false},
		{"longest_duration requires duration", valueobjects.RecordLongestDuration, nil, nil, nil, nil, true},
		{"longest_duration with duration succeeds", valueobjects.RecordLongestDuration, nil, nil, &duration, nil, false},
		{"longest_distance requires distance", valueobjects.RecordLongestDistance, nil, nil, nil, nil, true},
		{"longest_distance with distance succeeds", valueobjects.RecordLongestDistance, nil, nil, nil, &distance, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, err := NewPersonalRecord(userId, templateId, tc.recordType, tc.loadGrams, tc.reps, tc.duration, tc.distance, workoutId, nil, now)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, rec)
			assert.Equal(t, tc.recordType, rec.RecordType)
		})
	}
}

func TestNewPersonalRecord_SessionVolumeCannotHaveASingleSet(t *testing.T) {
	userId, templateId, workoutId, setId := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	load := 10000

	_, err := NewPersonalRecord(userId, templateId, valueobjects.RecordBestSessionVolume, &load, nil, nil, nil, workoutId, &setId, time.Now().UTC())
	assert.Error(t, err)

	rec, err := NewPersonalRecord(userId, templateId, valueobjects.RecordBestSessionVolume, &load, nil, nil, nil, workoutId, nil, time.Now().UTC())
	require.NoError(t, err)
	assert.Nil(t, rec.SetId)
}
