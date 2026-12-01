package shared

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"syscall"
	"testing"
)

// timeoutNetError is a net.Error whose Timeout is true.
type timeoutNetError struct{}

func (timeoutNetError) Error() string   { return "i/o timeout" }
func (timeoutNetError) Timeout() bool   { return true }
func (timeoutNetError) Temporary() bool { return false }

func TestShouldLookUpBeforeResubmit(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"deadline exceeded", fmt.Errorf("yellowcard: http: %w", context.DeadlineExceeded), true},
		{"canceled", fmt.Errorf("yellowcard: http: %w", context.Canceled), true},
		{"net.Error timeout", fmt.Errorf("yellowcard: http: %w", timeoutNetError{}), true},
		{"EOF", fmt.Errorf("yellowcard: http: %w", io.EOF), true},
		{"unexpected EOF", fmt.Errorf("yellowcard: read response: %w", io.ErrUnexpectedEOF), true},
		{"ECONNRESET", fmt.Errorf("yellowcard: http: %w", syscall.ECONNRESET), true},
		{"read OpError", &net.OpError{Op: "read"}, true},
		{"dial OpError", &net.OpError{Op: "dial"}, false},
		{"APIError 500", &APIError{StatusCode: 500}, true},
		{"APIError 502", &APIError{StatusCode: 502}, true},
		{"APIError 503", &APIError{StatusCode: 503}, true},
		{"APIError 400", &APIError{StatusCode: 400}, false},
		{"APIError 404", &APIError{StatusCode: 404}, false},
		{"APIError 429", &APIError{StatusCode: 429}, false},
		{"joined ValidationError", errors.Join(
			&ValidationError{Field: "sequenceId", Message: "is required"},
			&ValidationError{Field: "amount", Message: "is required"},
		), false},
		{"UnreadableResponseError 201", &UnreadableResponseError{StatusCode: 201, Err: errors.New("x")}, true},
		{"marshal error", fmt.Errorf("yellowcard: marshal request: %w", errors.New("unsupported type")), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first := ShouldLookUpBeforeResubmit(tt.err)
			second := ShouldLookUpBeforeResubmit(tt.err)
			if first != second {
				t.Fatalf("ShouldLookUpBeforeResubmit gave %v then %v, want the same answer", first, second)
			}
			if first != tt.want {
				t.Errorf("ShouldLookUpBeforeResubmit(%v) = %v, want %v", tt.err, first, tt.want)
			}
		})
	}
}

func TestUnreadableResponseError_ErrorAndUnwrap(t *testing.T) {
	wrapped := fmt.Errorf("yellowcard: read response: %w", io.ErrUnexpectedEOF)
	marker := &UnreadableResponseError{StatusCode: 201, Err: wrapped}
	if marker.Error() != wrapped.Error() {
		t.Errorf("Error() = %q, want %q", marker.Error(), wrapped.Error())
	}
	if marker.Unwrap() != wrapped {
		t.Error("Unwrap() did not return Err")
	}
	if !errors.Is(marker, io.ErrUnexpectedEOF) {
		t.Error("errors.Is(marker, io.ErrUnexpectedEOF) = false, want true")
	}
}
