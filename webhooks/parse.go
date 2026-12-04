package webhooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// WebhookEvent is a decoded webhook delivery. It models the fields common to
// fiat send and receive events; other payloads decode without error. Read the
// transaction of a custody event with CustodyTransaction, and other payloads,
// such as virtual-account events, through Raw.
type WebhookEvent struct {
	// ID is the ID of the resource the event is about.
	ID string `json:"id"`
	// SequenceID is the partner's sequence ID for the resource.
	SequenceID string `json:"sequenceId"`
	// Status is the resource status, kept exactly as received.
	Status shared.Status `json:"status"`
	// APIKey is the API key ID that signed the delivery, not the secret.
	APIKey string `json:"apiKey"`
	// Event is the event type, kept exactly as received. Route on it with the
	// shared.EventType constants or with IsSend, IsReceive and IsCustody.
	Event shared.EventType `json:"event"`
	// ErrorCode is the failure reason on failed events, empty otherwise.
	ErrorCode string `json:"errorCode"`
	// ExecutedAt is when the event happened (CD-8): an ISO-8601 string on fiat
	// events, Unix milliseconds on virtual-account events, and absent (zero) on
	// custody events.
	ExecutedAt shared.Timestamp `json:"executedAt"`
	// Raw holds the full payload as received, for fields the struct does not
	// model. CustodyTransaction decodes the custody transaction record from it.
	Raw json.RawMessage `json:"-"`
}

// ParseWebhookEvent decodes a webhook delivery body into a WebhookEvent. It
// does not verify the signature: call VerifyWebhookSignature on the same bytes
// first. rawBody should be the request body exactly as received.
//
// Unknown fields are ignored. It returns an error when rawBody is not a JSON
// object.
func ParseWebhookEvent(rawBody []byte) (*WebhookEvent, error) {
	var event WebhookEvent
	if err := json.Unmarshal(rawBody, &event); err != nil {
		return nil, fmt.Errorf("yellowcard: decode webhook event: %w", err)
	}
	if bytes.Equal(bytes.TrimSpace(rawBody), []byte("null")) {
		return nil, errors.New("yellowcard: decode webhook event: body is null, want a JSON object")
	}
	event.Raw = bytes.Clone(rawBody)
	return &event, nil
}
