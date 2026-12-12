package entities

import (
	"testing"

	"myfitnessgoals-api/internal/application/commands"
	"myfitnessgoals-api/internal/domain/valueobjects"

	"github.com/google/uuid"
)

// NewSet must always produce a set with a valid type, regardless of which path
// created it. This guards the invariant relied on by analytics, progress
// tracking and history (issue #304).
func TestNewSet_TypeValidation(t *testing.T) {
	exerciseId := uuid.New()

	tests := []struct {
		name     string
		setType  valueobjects.SetType
		wantErr  bool
		wantType valueobjects.SetType
	}{
		{name: "rejects empty type", setType: "", wantErr: true},
		{name: "rejects unknown type", setType: "Bogus", wantErr: true},
		{name: "accepts Normal", setType: valueobjects.Normal, wantErr: false, wantType: valueobjects.Normal},
		{name: "accepts Warm up", setType: valueobjects.WarmUp, wantErr: false, wantType: valueobjects.WarmUp},
		{name: "normalizes lowercase to canonical", setType: "normal", wantErr: false, wantType: valueobjects.Normal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set, err := NewSet(0, tt.setType, exerciseId, nil, nil, nil, nil, nil, "", nil, nil, nil, nil)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for type %q, got nil", tt.setType)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for type %q: %v", tt.setType, err)
			}
			if set.Type != tt.wantType {
				t.Fatalf("expected normalized type %q, got %q", tt.wantType, set.Type)
			}
		})
	}
}

// Set.Update treats an empty type as "leave unchanged" (partial patch) but must
// reject any provided-but-invalid type and normalize valid ones.
func TestSet_Update_TypeValidation(t *testing.T) {
	exerciseId := uuid.New()

	newType := func(s valueobjects.SetType) *valueobjects.SetType { return &s }

	tests := []struct {
		name     string
		setType  *valueobjects.SetType
		wantErr  bool
		wantType valueobjects.SetType
	}{
		{name: "nil keeps existing type", setType: nil, wantErr: false, wantType: valueobjects.Normal},
		{name: "empty keeps existing type", setType: newType(""), wantErr: false, wantType: valueobjects.Normal},
		{name: "rejects unknown type", setType: newType("Bogus"), wantErr: true},
		{name: "accepts and applies valid type", setType: newType(valueobjects.Failure), wantErr: false, wantType: valueobjects.Failure},
		{name: "normalizes lowercase to canonical", setType: newType("drop"), wantErr: false, wantType: valueobjects.Drop},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, "", nil, nil, nil, nil)
			if err != nil {
				t.Fatalf("setup: unexpected error creating set: %v", err)
			}

			err = set.Update(nil, tt.setType, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if set.Type != tt.wantType {
				t.Fatalf("expected type %q, got %q", tt.wantType, set.Type)
			}
		})
	}
}

// Sets created nested inside an exercise (the path used by routine/workout
// creation) must enforce the same type invariant as the dedicated endpoint.
func TestNewExercise_NestedSetTypeValidation(t *testing.T) {
	routineId := uuid.New()
	templateId := uuid.New()

	makeSets := func(setType string) []commands.CreateSetCommand {
		return []commands.CreateSetCommand{{Index: 0, Type: setType, Reps: intPtrSet(10)}}
	}

	t.Run("rejects nested set with missing type", func(t *testing.T) {
		_, err := NewExercise(0, "Bench Press", "", nil, &routineId, nil, templateId, makeSets(""))
		if err == nil {
			t.Fatal("expected error for nested set without a type, got nil")
		}
	})

	t.Run("rejects nested set with invalid type", func(t *testing.T) {
		_, err := NewExercise(0, "Bench Press", "", nil, &routineId, nil, templateId, makeSets("Bogus"))
		if err == nil {
			t.Fatal("expected error for nested set with invalid type, got nil")
		}
	})

	t.Run("accepts nested set with valid type", func(t *testing.T) {
		exercise, err := NewExercise(0, "Bench Press", "", nil, &routineId, nil, templateId, makeSets(string(valueobjects.Normal)))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(exercise.Sets) != 1 || exercise.Sets[0].Type != valueobjects.Normal {
			t.Fatalf("expected one set with Normal type, got %+v", exercise.Sets)
		}
	})
}

// NewSet must reject negative reps, matching the invariant already enforced by
// Set.Update (the create path previously skipped this check).
func TestNewSet_RepsValidation(t *testing.T) {
	exerciseId := uuid.New()

	tests := []struct {
		name    string
		reps    *int
		wantErr bool
	}{
		{name: "nil reps allowed", reps: nil, wantErr: false},
		{name: "zero reps allowed", reps: intPtrSet(0), wantErr: false},
		{name: "positive reps allowed", reps: intPtrSet(10), wantErr: false},
		{name: "negative reps rejected", reps: intPtrSet(-1), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSet(0, valueobjects.Normal, exerciseId, nil, tt.reps, nil, nil, nil, "", nil, nil, nil, nil)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error for reps %v, got nil", tt.reps)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error for reps %v: %v", tt.reps, err)
			}
		})
	}
}

// NewExercise must reject a negative rest period.
func TestNewExercise_RestSecondsValidation(t *testing.T) {
	routineId := uuid.New()
	templateId := uuid.New()

	t.Run("rejects negative rest seconds", func(t *testing.T) {
		_, err := NewExercise(0, "Bench Press", "", intPtrSet(-1), &routineId, nil, templateId, nil)
		if err == nil {
			t.Fatal("expected error for negative rest seconds, got nil")
		}
	})

	t.Run("allows nil and zero rest seconds", func(t *testing.T) {
		if _, err := NewExercise(0, "Bench Press", "", nil, &routineId, nil, templateId, nil); err != nil {
			t.Fatalf("unexpected error for nil rest: %v", err)
		}
		if _, err := NewExercise(0, "Bench Press", "", intPtrSet(0), &routineId, nil, templateId, nil); err != nil {
			t.Fatalf("unexpected error for zero rest: %v", err)
		}
	})
}

// NewSet and Set.Update must reject negative duration on both the create and
// update paths.
func TestSet_DurationValidation(t *testing.T) {
	exerciseId := uuid.New()

	t.Run("NewSet rejects negative duration", func(t *testing.T) {
		_, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, intPtrSet(-1), nil, "", nil, nil, nil, nil)
		if err == nil {
			t.Fatal("expected error for negative duration, got nil")
		}
	})

	t.Run("NewSet allows zero duration", func(t *testing.T) {
		if _, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, intPtrSet(0), nil, "", nil, nil, nil, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("Set.Update rejects negative duration", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, intPtrSet(60), nil, "", nil, nil, nil, nil)
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		if err := set.Update(nil, nil, nil, nil, nil, nil, intPtrSet(-5), nil, nil, nil, nil, nil, nil); err == nil {
			t.Fatal("expected error for negative duration on update, got nil")
		}
	})
}

// NewSet must validate the prescription target the same way it validates
// SetType — regardless of which path created it — and must default to "no
// prescription" when none is provided, matching pre-#329 behavior.
func TestNewSet_PrescriptionTarget(t *testing.T) {
	exerciseId := uuid.New()

	t.Run("defaults to no prescription when omitted", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, "", nil, nil, nil, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if set.PrescriptionTargetType != valueobjects.PrescriptionTargetNone {
			t.Fatalf("expected no prescription target, got %q", set.PrescriptionTargetType)
		}
		if set.PrescribedWeightInGrams != nil || set.PrescribedMinReps != nil || set.PrescribedMaxReps != nil {
			t.Fatalf("expected all prescription fields nil, got %+v", set)
		}
	})

	t.Run("accepts a valid fixed_weight target", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetFixedWeight, intPtrSet(20000), nil, nil, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if set.PrescriptionTargetType != valueobjects.PrescriptionTargetFixedWeight {
			t.Fatalf("expected fixed_weight target, got %q", set.PrescriptionTargetType)
		}
		if set.PrescribedWeightInGrams == nil || int(*set.PrescribedWeightInGrams) != 20000 {
			t.Fatalf("expected prescribed weight 20000, got %+v", set.PrescribedWeightInGrams)
		}
	})

	t.Run("accepts a valid rep_range target", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetRepRange, nil, intPtrSet(8), intPtrSet(12), nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if set.PrescriptionTargetType != valueobjects.PrescriptionTargetRepRange {
			t.Fatalf("expected rep_range target, got %q", set.PrescriptionTargetType)
		}
		if set.PrescribedMinReps == nil || *set.PrescribedMinReps != 8 || set.PrescribedMaxReps == nil || *set.PrescribedMaxReps != 12 {
			t.Fatalf("expected rep range [8,12], got min=%v max=%v", set.PrescribedMinReps, set.PrescribedMaxReps)
		}
	})

	t.Run("accepts a valid percent_1rm target", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetPercent1RM, nil, nil, nil, intPtrSet(80))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if set.PrescriptionTargetType != valueobjects.PrescriptionTargetPercent1RM {
			t.Fatalf("expected percent_1rm target, got %q", set.PrescriptionTargetType)
		}
		if set.PrescribedPercent1RM == nil || *set.PrescribedPercent1RM != 80 {
			t.Fatalf("expected prescribed percent 80, got %v", set.PrescribedPercent1RM)
		}
	})

	t.Run("rejects percent_1rm without a percentage", func(t *testing.T) {
		if _, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetPercent1RM, nil, nil, nil, nil); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("rejects fixed_weight without weight", func(t *testing.T) {
		if _, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetFixedWeight, nil, nil, nil, nil); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("rejects rep_range with max less than min", func(t *testing.T) {
		if _, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetRepRange, nil, intPtrSet(12), intPtrSet(8), nil); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("rejects unknown target type", func(t *testing.T) {
		if _, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetType("totally_bogus"), nil, nil, nil, nil); err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

// Set.Update treats a nil prescriptionTargetType as "leave unchanged" but a
// non-nil pointer (even to an empty string) as an explicit replace/clear.
func TestSet_Update_PrescriptionTarget(t *testing.T) {
	exerciseId := uuid.New()

	newTarget := func(t valueobjects.PrescriptionTargetType) *valueobjects.PrescriptionTargetType { return &t }

	t.Run("nil leaves an existing prescription untouched", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetFixedWeight, intPtrSet(20000), nil, nil, nil)
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		if err := set.Update(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if set.PrescriptionTargetType != valueobjects.PrescriptionTargetFixedWeight || set.PrescribedWeightInGrams == nil {
			t.Fatalf("expected prescription to remain fixed_weight, got %+v", set)
		}
	})

	t.Run("explicit empty type clears an existing prescription", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetFixedWeight, intPtrSet(20000), nil, nil, nil)
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		if err := set.Update(nil, nil, nil, nil, nil, nil, nil, nil, newTarget(valueobjects.PrescriptionTargetNone), nil, nil, nil, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if set.PrescriptionTargetType != valueobjects.PrescriptionTargetNone {
			t.Fatalf("expected prescription cleared, got %q", set.PrescriptionTargetType)
		}
		if set.PrescribedWeightInGrams != nil {
			t.Fatalf("expected prescribed weight cleared, got %+v", set.PrescribedWeightInGrams)
		}
	})

	t.Run("explicit type replaces an existing prescription", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, valueobjects.PrescriptionTargetFixedWeight, intPtrSet(20000), nil, nil, nil)
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		if err := set.Update(nil, nil, nil, nil, nil, nil, nil, nil, newTarget(valueobjects.PrescriptionTargetRepRange), nil, intPtrSet(8), intPtrSet(12), nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if set.PrescriptionTargetType != valueobjects.PrescriptionTargetRepRange {
			t.Fatalf("expected rep_range, got %q", set.PrescriptionTargetType)
		}
		if set.PrescribedWeightInGrams != nil {
			t.Fatalf("expected old fixed_weight cleared when replaced by rep_range, got %+v", set.PrescribedWeightInGrams)
		}
		if set.PrescribedMinReps == nil || *set.PrescribedMinReps != 8 {
			t.Fatalf("expected min reps 8, got %v", set.PrescribedMinReps)
		}
	})

	t.Run("rejects invalid combination on update", func(t *testing.T) {
		set, err := NewSet(0, valueobjects.Normal, exerciseId, nil, nil, nil, nil, nil, "", nil, nil, nil, nil)
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		if err := set.Update(nil, nil, nil, nil, nil, nil, nil, nil, newTarget(valueobjects.PrescriptionTargetFixedWeight), nil, nil, nil, nil); err == nil {
			t.Fatal("expected error for fixed_weight without a weight, got nil")
		}
	})
}

// Sets created or updated nested inside an exercise (the path used by
// routine/workout creation) must enforce the same prescription-target
// invariants as the dedicated /sets endpoints.
func TestNewExercise_NestedSetPrescriptionTarget(t *testing.T) {
	routineId := uuid.New()
	templateId := uuid.New()

	t.Run("rejects nested set with invalid prescription target", func(t *testing.T) {
		invalidType := "fixed_weight"
		sets := []commands.CreateSetCommand{{Index: 0, Type: string(valueobjects.Normal), Reps: intPtrSet(10), PrescriptionTargetType: &invalidType}}
		if _, err := NewExercise(0, "Bench Press", "", nil, &routineId, nil, templateId, sets); err == nil {
			t.Fatal("expected error for fixed_weight target without a weight, got nil")
		}
	})

	t.Run("accepts nested set with a valid prescription target", func(t *testing.T) {
		targetType := "rep_range"
		sets := []commands.CreateSetCommand{{
			Index:                  0,
			Type:                   string(valueobjects.Normal),
			Reps:                   intPtrSet(10),
			PrescriptionTargetType: &targetType,
			PrescribedMinReps:      intPtrSet(8),
			PrescribedMaxReps:      intPtrSet(12),
		}}
		exercise, err := NewExercise(0, "Bench Press", "", nil, &routineId, nil, templateId, sets)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(exercise.Sets) != 1 || exercise.Sets[0].PrescriptionTargetType != valueobjects.PrescriptionTargetRepRange {
			t.Fatalf("expected one set with rep_range target, got %+v", exercise.Sets)
		}
	})

	t.Run("accepts nested set with a valid percent_1rm target", func(t *testing.T) {
		targetType := "percent_1rm"
		sets := []commands.CreateSetCommand{{
			Index:                  0,
			Type:                   string(valueobjects.Normal),
			Reps:                   intPtrSet(5),
			PrescriptionTargetType: &targetType,
			PrescribedPercent1RM:   intPtrSet(80),
		}}
		exercise, err := NewExercise(0, "Bench Press", "", nil, &routineId, nil, templateId, sets)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(exercise.Sets) != 1 || exercise.Sets[0].PrescriptionTargetType != valueobjects.PrescriptionTargetPercent1RM {
			t.Fatalf("expected one set with percent_1rm target, got %+v", exercise.Sets)
		}
		if exercise.Sets[0].PrescribedPercent1RM == nil || *exercise.Sets[0].PrescribedPercent1RM != 80 {
			t.Fatalf("expected prescribed percent 80, got %v", exercise.Sets[0].PrescribedPercent1RM)
		}
	})
}

func intPtrSet(i int) *int { return &i }
