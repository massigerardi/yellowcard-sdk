package request

import (
	"errors"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestPathSegment_RejectsEmptyAndDotSegments(t *testing.T) {
	for _, value := range []string{"", ".", ".."} {
		t.Run(value, func(t *testing.T) {
			segment, err := PathSegment("sequenceId", value)
			if segment != "" {
				t.Errorf("segment = %q, want empty", segment)
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("err = %v, want *ValidationError", err)
			}
			if validationErr.Field != "sequenceId" {
				t.Errorf("Field = %q, want %q", validationErr.Field, "sequenceId")
			}
		})
	}
}

func TestPathSegment_EscapesOtherValues(t *testing.T) {
	tests := []struct {
		value    string
		expected string
	}{
		{"...", "..."},
		{".a", ".a"},
		{"a/b c?d", "a%2Fb%20c%3Fd"},
		{"1239227d-f33a-4d7a-8520-0a0cf41988fb", "1239227d-f33a-4d7a-8520-0a0cf41988fb"},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			segment, err := PathSegment("id", tt.value)
			if err != nil {
				t.Fatal(err)
			}
			if segment != tt.expected {
				t.Errorf("PathSegment(%q) = %q, want %q", tt.value, segment, tt.expected)
			}
		})
	}
}
