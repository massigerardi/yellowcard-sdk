package webhooktest_test

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
	"github.com/massigerardi/yellowcard-sdk/webhooks/webhooktest"
)

func TestRedact_EventFormatters(t *testing.T) {
	event := webhooktest.Event{
		ID:         "event-visible",
		SequenceID: "sequence-visible",
		Status:     shared.StatusComplete,
		APIKey:     "api-key-SENTINEL",
		Event:      shared.EventTypeSendComplete,
	}
	testkit.AssertMasked(t, event, "event-visible", "sequence-visible", string(shared.EventTypeSendComplete))
}
