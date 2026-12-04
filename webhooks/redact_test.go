package webhooks

import (
	"encoding/json"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestRedact_WebhookEventFormatters(t *testing.T) {
	raw := `{"id":"event-visible","apiKey":"api-key-SENTINEL"}`
	event := WebhookEvent{
		ID:         "event-visible",
		SequenceID: "sequence-visible",
		Status:     shared.StatusComplete,
		APIKey:     "api-key-SENTINEL",
		Event:      shared.EventTypeSendComplete,
		Raw:        json.RawMessage(raw),
	}
	testkit.AssertMasked(t, event, "event-visible", "sequence-visible", string(shared.EventTypeSendComplete))
	if string(event.Raw) != raw {
		t.Error("formatting changed Raw")
	}
}
