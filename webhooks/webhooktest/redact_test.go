package webhooktest_test

import (
	"testing"

	"github.com/ambulando/yellowcard-sdk/internal/testkit"
	"github.com/ambulando/yellowcard-sdk/shared"
	"github.com/ambulando/yellowcard-sdk/webhooks/webhooktest"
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
