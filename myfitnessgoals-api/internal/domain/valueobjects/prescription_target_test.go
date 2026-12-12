package valueobjects

import "testing"

func TestNewPrescriptionTargetType(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    PrescriptionTargetType
		wantErr bool
	}{
		{name: "empty means none", input: "", want: PrescriptionTargetNone},
		{name: "accepts fixed_weight", input: "fixed_weight", want: PrescriptionTargetFixedWeight},
		{name: "accepts rep_range", input: "rep_range", want: PrescriptionTargetRepRange},
		{name: "accepts percent_1rm", input: "percent_1rm", want: PrescriptionTargetPercent1RM},
		{name: "normalizes case", input: "Fixed_Weight", want: PrescriptionTargetFixedWeight},
		{name: "normalizes case for percent_1rm", input: "Percent_1RM", want: PrescriptionTargetPercent1RM},
		{name: "rejects unknown value", input: "bogus", wantErr: true},
		{name: "rejects removed progression_rule value", input: "progression_rule", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPrescriptionTargetType(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for input %q, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func intPtrPT(i int) *int { return &i }

func TestPrescriptionTargetType_ValidatePrescriptionParams(t *testing.T) {
	tests := []struct {
		name        string
		targetType  PrescriptionTargetType
		weightGrams *int
		minReps     *int
		maxReps     *int
		percent1RM  *int
		wantErr     bool
	}{
		{name: "none with no params is valid", targetType: PrescriptionTargetNone, wantErr: false},
		{name: "none rejects stray weight", targetType: PrescriptionTargetNone, weightGrams: intPtrPT(1000), wantErr: true},
		{name: "none rejects stray rep range", targetType: PrescriptionTargetNone, minReps: intPtrPT(5), maxReps: intPtrPT(8), wantErr: true},
		{name: "none rejects stray percent_1rm", targetType: PrescriptionTargetNone, percent1RM: intPtrPT(80), wantErr: true},

		{name: "fixed_weight valid", targetType: PrescriptionTargetFixedWeight, weightGrams: intPtrPT(20000), wantErr: false},
		{name: "fixed_weight missing weight", targetType: PrescriptionTargetFixedWeight, wantErr: true},
		{name: "fixed_weight rejects rep range params", targetType: PrescriptionTargetFixedWeight, weightGrams: intPtrPT(20000), minReps: intPtrPT(5), wantErr: true},
		{name: "fixed_weight rejects out-of-range weight", targetType: PrescriptionTargetFixedWeight, weightGrams: intPtrPT(-1), wantErr: true},
		{name: "fixed_weight rejects stray percent_1rm", targetType: PrescriptionTargetFixedWeight, weightGrams: intPtrPT(20000), percent1RM: intPtrPT(80), wantErr: true},

		{name: "rep_range valid", targetType: PrescriptionTargetRepRange, minReps: intPtrPT(8), maxReps: intPtrPT(12), wantErr: false},
		{name: "rep_range valid equal bounds", targetType: PrescriptionTargetRepRange, minReps: intPtrPT(10), maxReps: intPtrPT(10), wantErr: false},
		{name: "rep_range missing min", targetType: PrescriptionTargetRepRange, maxReps: intPtrPT(12), wantErr: true},
		{name: "rep_range missing max", targetType: PrescriptionTargetRepRange, minReps: intPtrPT(8), wantErr: true},
		{name: "rep_range rejects negative min", targetType: PrescriptionTargetRepRange, minReps: intPtrPT(-1), maxReps: intPtrPT(5), wantErr: true},
		{name: "rep_range rejects max less than min", targetType: PrescriptionTargetRepRange, minReps: intPtrPT(12), maxReps: intPtrPT(8), wantErr: true},
		{name: "rep_range rejects stray weight", targetType: PrescriptionTargetRepRange, weightGrams: intPtrPT(1000), minReps: intPtrPT(8), maxReps: intPtrPT(12), wantErr: true},
		{name: "rep_range rejects stray percent_1rm", targetType: PrescriptionTargetRepRange, minReps: intPtrPT(8), maxReps: intPtrPT(12), percent1RM: intPtrPT(80), wantErr: true},

		{name: "percent_1rm valid", targetType: PrescriptionTargetPercent1RM, percent1RM: intPtrPT(80), wantErr: false},
		{name: "percent_1rm missing percentage", targetType: PrescriptionTargetPercent1RM, wantErr: true},
		{name: "percent_1rm rejects zero", targetType: PrescriptionTargetPercent1RM, percent1RM: intPtrPT(0), wantErr: true},
		{name: "percent_1rm rejects negative", targetType: PrescriptionTargetPercent1RM, percent1RM: intPtrPT(-10), wantErr: true},
		{name: "percent_1rm rejects unreasonably large value", targetType: PrescriptionTargetPercent1RM, percent1RM: intPtrPT(501), wantErr: true},
		{name: "percent_1rm accepts boundary value", targetType: PrescriptionTargetPercent1RM, percent1RM: intPtrPT(500), wantErr: false},
		{name: "percent_1rm rejects stray weight", targetType: PrescriptionTargetPercent1RM, percent1RM: intPtrPT(80), weightGrams: intPtrPT(1000), wantErr: true},
		{name: "percent_1rm rejects stray rep range", targetType: PrescriptionTargetPercent1RM, percent1RM: intPtrPT(80), minReps: intPtrPT(5), maxReps: intPtrPT(8), wantErr: true},

		{name: "unknown type is rejected", targetType: PrescriptionTargetType("bogus"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.targetType.ValidatePrescriptionParams(tt.weightGrams, tt.minReps, tt.maxReps, tt.percent1RM)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
