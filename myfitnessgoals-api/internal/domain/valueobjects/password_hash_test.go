package valueobjects

import (
	"testing"
)

func TestHasSpecialCharacter(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"period", "Pass.1122", true},
		{"exclamation", "Pass!1122", true},
		{"at sign", "Pass@1122", true},
		{"hash", "Pass#1122", true},
		{"dollar", "Pass$1122", true},
		{"percent", "Pass%1122", true},
		{"ampersand", "Pass&1122", true},
		{"asterisk", "Pass*1122", true},
		{"hyphen", "Pass-1122", true},
		{"underscore", "Pass_1122", true},
		{"tilde", "Pass~1122", true},
		{"backtick", "Pass`1122", true},
		{"slash", "Pass/1122", true},
		{"backslash", "Pass\\1122", true},
		{"pipe", "Pass|1122", true},
		{"no special", "Pass1122a", false},
		{"only letters and digits", "Abcdef12", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasSpecialCharacter(tt.input)
			if got != tt.expected {
				t.Errorf("hasSpecialCharacter(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid with period", "Pass.1122", false},
		{"valid with exclamation", "Pass!1122", false},
		{"too short", "Pa.1", true},
		{"no uppercase", "pass.1122", true},
		{"no lowercase", "PASS.1122", true},
		{"no digit", "Pass.word", true},
		{"no special char", "Password1", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePassword(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}
