package db

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// setUpdateFields is used by UpdateRoutine to persist existing sets via GORM's
// explicit Updates(map) rather than Save(), so that cleared pointer fields
// actually reach NULL. Every column on the Set model must appear in this map,
// or edits to that column validate fine but silently stop persisting.
func TestSetUpdateFields_IncludesAllPrescriptionColumns(t *testing.T) {
	percent := 80
	targetType := "percent_1rm"
	set := &Set{
		Id:                     uuid.New(),
		Index:                  0,
		Type:                   "Normal",
		ExerciseId:             uuid.New(),
		PrescriptionTargetType: &targetType,
		PrescribedPercent1RM:   &percent,
	}

	fields := setUpdateFields(set)

	for _, column := range []string{
		"prescription_target_type",
		"prescribed_weight_in_grams",
		"prescribed_min_reps",
		"prescribed_max_reps",
		"prescribed_percent_1rm",
	} {
		assert.Contains(t, fields, column, "setUpdateFields must persist %s or edits to it silently drop on update", column)
	}

	assert.Equal(t, &targetType, fields["prescription_target_type"])
	assert.Equal(t, &percent, fields["prescribed_percent_1rm"])
}
