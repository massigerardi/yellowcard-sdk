package yellowcard

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
)

// API error codes matched by IsInvalidState and IsExpired (CD-15).
const (
	codePaymentInvalidState = "PaymentInvalidState"
	codePaymentExpired      = "PaymentExpired"
)

// APIError is returned for every non-2xx response: HTTP >= 400, and a refused
// 3xx redirect. Inspect it with the Is* predicates or errors.As.
type APIError struct {
	// StatusCode is always taken from the HTTP response, never the body (CD-16).
	StatusCode int
	// Code is the API error code from the response body, if any.
	Code string
	// Message is the API error message from the response body, if any.
	Message string
	// RawBody is the response body as received, size-capped by the transport.
	RawBody []byte
	// Method is the HTTP method of the request.
	Method string
	// Path is the escaped request path without the query string.
	Path string
}

// Error describes the request and the API error. It never includes RawBody.
func (e *APIError) Error() string {
	return fmt.Sprintf("yellowcard: %s %s: HTTP %d %s: %s", e.Method, e.Path, e.StatusCode, e.Code, e.Message)
}

// newAPIError builds an *APIError from a non-2xx response. Only code and
// message are read from the body, so it cannot change the status (CD-16).
func newAPIError(method, path string, status int, rawBody []byte) *APIError {
	apiErr := &APIError{StatusCode: status, RawBody: rawBody, Method: method, Path: path}
	var envelope struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rawBody, &envelope); err != nil {
		return apiErr
	}
	apiErr.Code = envelope.Code
	apiErr.Message = envelope.Message
	return apiErr
}

// ValidationError is returned for client-side validation before any request is
// sent. Field is the JSON dotted path (e.g. recipient.name). Inspect it with
// errors.As.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("yellowcard: %s %s", e.Field, e.Message)
}

// IsUnauthorized reports whether err contains an *APIError with status 401
// (CD-15).
func IsUnauthorized(err error) bool {
	return hasStatus(err, http.StatusUnauthorized)
}

// IsForbidden reports whether err contains an *APIError with status 403
// (CD-15).
func IsForbidden(err error) bool {
	return hasStatus(err, http.StatusForbidden)
}

// IsNotFound reports whether err contains an *APIError with status 404
// (CD-15).
func IsNotFound(err error) bool {
	return hasStatus(err, http.StatusNotFound)
}

// IsValidation reports whether err contains an *APIError with status 400 or
// 422 (CD-15). It is also true for the 400 codes PaymentExpired and
// PaymentInvalidState, so check IsExpired and IsInvalidState first. Local
// validation errors are matched with errors.As and *ValidationError, not
// IsValidation.
func IsValidation(err error) bool {
	return hasStatus(err, http.StatusBadRequest, http.StatusUnprocessableEntity)
}

// IsInvalidState reports whether err contains an *APIError with code
// PaymentInvalidState (CD-15).
func IsInvalidState(err error) bool {
	return hasCode(err, codePaymentInvalidState)
}

// IsExpired reports whether err contains an *APIError with code
// PaymentExpired (CD-15).
func IsExpired(err error) bool {
	return hasCode(err, codePaymentExpired)
}

// hasStatus reports whether err contains an *APIError with one of statuses.
func hasStatus(err error, statuses ...int) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && slices.Contains(statuses, apiErr.StatusCode)
}

// hasCode reports whether err contains an *APIError whose Code equals code.
func hasCode(err error, code string) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && apiErr.Code == code
}
