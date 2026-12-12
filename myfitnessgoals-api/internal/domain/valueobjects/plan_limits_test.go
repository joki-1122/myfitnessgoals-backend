package valueobjects

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaxClients(t *testing.T) {
	tests := []struct {
		name      string
		plan      string
		wantLimit int
	}{
		{"free plan returns 3", "free", 3},
		{"starter plan returns 10", "starter", 10},
		{"pro plan returns 25", "pro", 25},
		{"business plan returns 50", "business", 50},
		{"elite plan returns 75", "elite", 75},
		{"unknown plan falls back to free-tier limit", "unknown", FreeTierMaxClients},
		{"empty plan falls back to free-tier limit", "", FreeTierMaxClients},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaxClients(tt.plan)
			assert.Equal(t, tt.wantLimit, got)
		})
	}
}

func TestPlanExists(t *testing.T) {
	tests := []struct {
		name string
		plan string
		want bool
	}{
		{"free plan exists", "free", true},
		{"starter plan exists", "starter", true},
		{"pro plan exists", "pro", true},
		{"business plan exists", "business", true},
		{"elite plan exists", "elite", true},
		{"unknown plan does not exist", "unknown", false},
		{"empty plan does not exist", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PlanExists(tt.plan)
			assert.Equal(t, tt.want, got)
		})
	}
}
