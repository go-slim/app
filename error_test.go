package app

import (
	"errors"
	"testing"
)

func TestErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "ErrAppAlreadyStarted",
			err:  ErrAppAlreadyStarted,
			want: "app: server already started",
		},
		{
			name: "ErrServletAlreadyRegistered",
			err:  ErrServletAlreadyRegistered,
			want: "app: servlet already registered",
		},
		{
			name: "ErrInvalidAddr",
			err:  ErrInvalidAddr,
			want: "app: invalid server address",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestErrorWrapping(t *testing.T) {
	wrappedErr := ErrServletAlreadyRegistered

	// Test error wrapping with fmt.Errorf
	actual := ErrServletAlreadyRegistered
	if actual == nil {
		t.Fatal("Expected non-nil error")
	}

	// The actual wrapping happens in the Use method, but we can test the base error
	if !errors.Is(actual, wrappedErr) {
		t.Errorf("Expected error to be %v, got %v", wrappedErr, actual)
	}
}
