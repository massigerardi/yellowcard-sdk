package webhooktest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Event is a webhook delivery payload for tests, built with a struct literal.
// Body encodes it and NewRequest signs it into a request.
type Event struct {
	// ID is the ID of the resource the event is about.
	ID string `json:"id"`
	// SequenceID is the partner's sequence ID for the resource.
	SequenceID string `json:"sequenceId"`
	// Status is the resource status.
	Status shared.Status `json:"status"`
	// APIKey is the API key ID that the handler's SecretLookup receives, not
	// the secret.
	APIKey string `json:"apiKey"`
	// Event is the event type, such as shared.EventTypeSendComplete.
	Event shared.EventType `json:"event"`
	// ErrorCode is the failure reason on failed events; it is omitted when
	// empty.
	ErrorCode string `json:"errorCode,omitempty"`
	// ExecutedAt is when the event happened, encoded as an RFC 3339 string
	// like fiat deliveries carry (CD-8); it is omitted when zero.
	ExecutedAt time.Time `json:"executedAt,omitzero"`
}

// Body returns the JSON payload of event. It returns an error when event
// cannot be encoded, for example when ExecutedAt is outside years 0 to 9999.
func (event Event) Body() ([]byte, error) {
	body, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("yellowcard: encode webhook test event: %w", err)
	}
	return body, nil
}

// NewRequest returns a POST request to target "/" whose body is event.Body(),
// signed with secret in the X-YC-Signature header and with Content-Type
// application/json, ready to serve to a webhook handler. It fails the test
// when the body cannot be encoded.
func NewRequest(t testing.TB, event Event, secret string) *http.Request {
	t.Helper()
	body, err := event.Body()
	if err != nil {
		t.Fatalf("webhooktest.NewRequest: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	request.Header.Set("X-YC-Signature", Sign(body, secret))
	request.Header.Set("Content-Type", "application/json")
	return request
}
