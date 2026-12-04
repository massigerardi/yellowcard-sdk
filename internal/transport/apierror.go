package transport

import (
	"encoding/json"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// newAPIError builds an *shared.APIError from a non-2xx response. Only code
// and message are read from the body, so it cannot change the status (CD-16).
func newAPIError(method, path string, status int, rawBody []byte) *shared.APIError {
	apiErr := &shared.APIError{StatusCode: status, RawBody: rawBody, Method: method, Path: path}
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
