package shared

import (
	"context"
	"errors"
	"io"
	"net"
	"syscall"
)

// UnreadableResponseError marks a response whose status means the request may
// have been processed (2xx, or 5xx) but whose body could not be read or
// decoded. Error and Unwrap return the wrapped error unchanged, so the text and
// the errors.Is chain are the same as without the marker. The SDK transport
// builds it; ShouldLookUpBeforeResubmit reports true for it (CD-47).
type UnreadableResponseError struct {
	// StatusCode is the HTTP status that was received.
	StatusCode int
	// Err is the read or decode error.
	Err error
}

// Error returns the text of the wrapped error.
func (e *UnreadableResponseError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the wrapped error.
func (e *UnreadableResponseError) Unwrap() error {
	return e.Err
}

// ShouldLookUpBeforeResubmit reports whether a create call
// (payments.Service.Submit, sends.Service.Submit or receives.Service.Submit)
// failed in a way that leaves it unknown whether the server created the
// resource. When it is true, look the resource up by its sequenceId before
// you resubmit; see the README section "Recovering after a failed create".
//
// It is true for:
//   - a timeout or cancellation (context.DeadlineExceeded, context.Canceled,
//     or a net.Error whose Timeout is true);
//   - a connection lost after it was established (io.EOF,
//     io.ErrUnexpectedEOF, ECONNRESET, or a *net.OpError other than "dial");
//   - an *APIError with status 500 or above;
//   - an *UnreadableResponseError (a 2xx or 5xx whose body could not be read
//     or decoded).
//
// It is false for nil, any 4xx *APIError (429 included), *ValidationError,
// dial and DNS failures, and request marshal or build errors: the request was
// rejected or never sent.
//
// The SDK never retries and sets no idempotency header. The function is pure:
// the same error always gives the same answer (CD-47).
func ShouldLookUpBeforeResubmit(err error) bool {
	if err == nil {
		return false
	}
	if apiErr, ok := errors.AsType[*APIError](err); ok {
		return apiErr.StatusCode >= 500
	}
	if _, ok := errors.AsType[*UnreadableResponseError](err); ok {
		return true
	}
	return isTimeoutOrCancel(err) || isConnectionLost(err)
}

// isTimeoutOrCancel reports a timeout or a cancelled context. Being a
// net.Error alone is not enough, because every *url.Error implements it.
func isTimeoutOrCancel(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	netErr, ok := errors.AsType[net.Error](err)
	return ok && netErr.Timeout()
}

// isConnectionLost reports a connection that failed after it was established,
// so the request may have been written. Dial and DNS failures are excluded.
func isConnectionLost(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) {
		return true
	}
	opErr, ok := errors.AsType[*net.OpError](err)
	return ok && opErr.Op != "dial"
}
