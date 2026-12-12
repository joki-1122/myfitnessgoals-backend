package entities

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewExerciseTemplate_NameLength(t *testing.T) {
	tests := []struct {
		name    string
		nameEn  string
		nameHr  string
		wantErr bool
	}{
		{
			name:    "allows 100 character English and Croatian names",
			nameEn:  strings.Repeat("a", 100),
			nameHr:  strings.Repeat("b", 100),
			wantErr: false,
		},
		{
			name:    "rejects English names over 100 characters",
			nameEn:  strings.Repeat("a", 101),
			nameHr:  "Benk pres",
			wantErr: true,
		},
		{
			name:    "rejects Croatian names over 100 characters",
			nameEn:  "Bench Press",
			nameHr:  strings.Repeat("b", 101),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template, err := NewExerciseTemplate(
				tt.nameEn,
				tt.nameHr,
				"A compound chest exercise",
				"Slozena vjezba za prsa",
				"https://example.com/bench-press",
				"weight_and_reps",
				[]string{"chest"},
				[]string{"triceps"},
				[]string{"barbell"},
				uuid.New(),
			)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected validation error")
				}
				return
			}

			if err != nil {
				t.Fatalf("expected valid exercise template, got error: %v", err)
			}
			if template.NameEn != tt.nameEn {
				t.Fatalf("NameEn = %q, want %q", template.NameEn, tt.nameEn)
			}
			if template.NameHr != tt.nameHr {
				t.Fatalf("NameHr = %q, want %q", template.NameHr, tt.nameHr)
			}
		})
	}
}
