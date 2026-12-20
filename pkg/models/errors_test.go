package models

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The library errors must be different from each other,
// otherwise callers cannot tell the cases apart with errors.Is.
func TestErrors_AreDistinct(t *testing.T) {
	all := map[string]error{
		"ErrInvalidCredentials": ErrInvalidCredentials,
		"ErrUserNotFound":       ErrUserNotFound,
		"ErrUserAlreadyExists":  ErrUserAlreadyExists,
	}

	for nameA, errA := range all {
		for nameB, errB := range all {
			if nameA == nameB {
				continue
			}
			assert.Falsef(t, errors.Is(errA, errB), "%s must not match %s", nameA, nameB)
		}
	}
}

// Storage implementations will often add context with fmt.Errorf("...: %w", err).
// errors.Is must still find the original error through that wrapping.
func TestErrors_DetectableWhenWrapped(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{"invalid credentials", ErrInvalidCredentials},
		{"user not found", ErrUserNotFound},
		{"user already exists", ErrUserAlreadyExists},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := fmt.Errorf("postgres: query users: %w", tt.err)

			assert.ErrorIs(t, wrapped, tt.err)
		})
	}
}
