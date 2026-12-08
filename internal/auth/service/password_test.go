package service

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		valid    bool
	}{
		{name: "minimum length", password: "password", valid: true},
		{name: "maximum length", password: strings.Repeat("a", 128), valid: true},
		{name: "unicode characters", password: "Ää1!password", valid: true},
		{name: "empty", password: "", valid: false},
		{name: "too short", password: "short", valid: false},
		{name: "too long", password: strings.Repeat("a", 129), valid: false},
		{name: "uppercase only", password: "PASSWORD", valid: true},
		{name: "numbers only", password: "12345678", valid: true},
		{name: "no special characters", password: "Password1", valid: true},
		{name: "spaces allowed", password: "Password1 ", valid: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword(tt.password)
			if tt.valid && err != nil {
				t.Fatalf("validatePassword() returned error: %v", err)
			}
			if !tt.valid && !errors.Is(err, ErrInvalidPassword) {
				t.Errorf("validatePassword() error = %v, want ErrInvalidPassword", err)
			}
		})
	}
}
