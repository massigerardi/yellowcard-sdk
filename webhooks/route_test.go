package webhooks

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestParseWebhookEvent_Routing(t *testing.T) {
	tests := []struct {
		fixture   string
		event     shared.EventType
		isSend    bool
		isReceive bool
		isCustody bool
	}{
		{"webhooks-api-receive-failed.json", shared.EventTypeReceiveFailed, false, true, false},
		{"webhooks-api-custody-complete.json", shared.EventTypeCustodyComplete, false, false, true},
		{"webhooks-viban-pending.json", shared.EventType("VIBAN.PENDING"), false, false, false},
	}
	for _, test := range tests {
		t.Run(test.fixture, func(t *testing.T) {
			event, err := ParseWebhookEvent(readWebhookFixture(t, test.fixture))
			if err != nil {
				t.Fatalf("ParseWebhookEvent = %v, want nil", err)
			}
			if event.Event != test.event {
				t.Errorf("Event = %q, want %q", event.Event, test.event)
			}
			if got := event.Event.IsSend(); got != test.isSend {
				t.Errorf("IsSend() = %v, want %v", got, test.isSend)
			}
			if got := event.Event.IsReceive(); got != test.isReceive {
				t.Errorf("IsReceive() = %v, want %v", got, test.isReceive)
			}
			if got := event.Event.IsCustody(); got != test.isCustody {
				t.Errorf("IsCustody() = %v, want %v", got, test.isCustody)
			}
		})
	}
}
