package webhooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func readWebhookFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// assertWebhookEvent compares every field of got with want, and got.Raw with
// fixture.
func assertWebhookEvent(t *testing.T, got *WebhookEvent, want WebhookEvent, fixture []byte) {
	t.Helper()
	if got.ID != want.ID {
		t.Errorf("ID = %q, want %q", got.ID, want.ID)
	}
	if got.SequenceID != want.SequenceID {
		t.Errorf("SequenceID = %q, want %q", got.SequenceID, want.SequenceID)
	}
	if got.Status != want.Status {
		t.Errorf("Status = %q, want %q", got.Status, want.Status)
	}
	if got.APIKey != want.APIKey {
		t.Errorf("APIKey = %q, want %q", got.APIKey, want.APIKey)
	}
	if got.Event != want.Event {
		t.Errorf("Event = %q, want %q", got.Event, want.Event)
	}
	if got.ErrorCode != want.ErrorCode {
		t.Errorf("ErrorCode = %q, want %q", got.ErrorCode, want.ErrorCode)
	}
	if !got.ExecutedAt.Equal(want.ExecutedAt.Time) {
		t.Errorf("ExecutedAt = %v, want %v", got.ExecutedAt.Time, want.ExecutedAt.Time)
	}
	if !bytes.Equal(got.Raw, fixture) {
		t.Errorf("Raw = %s, want the fixture bytes", got.Raw)
	}
}

func TestParseWebhookEvent_FiatEvent(t *testing.T) {
	fixture := readWebhookFixture(t, "webhooks-api-receive-failed.json")
	event, err := ParseWebhookEvent(fixture)
	if err != nil {
		t.Fatalf("ParseWebhookEvent = %v, want nil", err)
	}
	assertWebhookEvent(t, event, WebhookEvent{
		ID:         "00e97bc4-1429-4ce7-acb5-841f9d9ed059",
		SequenceID: "1a051f68-5c55-44c8-b4a0-366800daaf19",
		Status:     shared.Status("failed"),
		APIKey:     "513fc4c3aaeb2a8f292a740ea178d830",
		Event:      shared.EventType("RECEIVE.FAILED"),
		ErrorCode:  "REFUSED",
		ExecutedAt: shared.Timestamp{Time: time.Date(2023, 2, 20, 14, 25, 30, 459000000, time.UTC)},
	}, fixture)
}

// TestParseWebhookEvent_TagsMatchFixtureKeys catches case-only tag changes,
// which decoding alone misses because encoding/json matches keys without
// regard to case.
func TestParseWebhookEvent_TagsMatchFixtureKeys(t *testing.T) {
	var object map[string]any
	if err := json.Unmarshal(readWebhookFixture(t, "webhooks-api-receive-failed.json"), &object); err != nil {
		t.Fatal(err)
	}
	eventType := reflect.TypeFor[WebhookEvent]()
	for i := range eventType.NumField() {
		field := eventType.Field(i)
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if key == "-" {
			continue
		}
		if _, ok := object[key]; !ok {
			t.Errorf("%s: fixture has no key %q", field.Name, key)
		}
	}
}

func TestParseWebhookEvent_CustodyEvent(t *testing.T) {
	fixture := readWebhookFixture(t, "webhooks-api-custody-complete.json")
	event, err := ParseWebhookEvent(fixture)
	if err != nil {
		t.Fatalf("ParseWebhookEvent = %v, want nil", err)
	}
	assertWebhookEvent(t, event, WebhookEvent{
		ID:         "b3f1c0e2-7d4a-4f1b-9a2e-5c8d1f0e7a44",
		SequenceID: "partner-ref-001",
		Status:     shared.Status("complete"),
		APIKey:     "513fc4c3aaeb2a8f292a740ea178d830",
		Event:      shared.EventType("CUSTODY.COMPLETE"),
	}, fixture)
	if !event.ExecutedAt.IsZero() {
		t.Errorf("ExecutedAt = %v, want zero", event.ExecutedAt.Time)
	}
}

func TestParseWebhookEvent_VirtualAccountEvent(t *testing.T) {
	fixture := readWebhookFixture(t, "webhooks-viban-pending.json")
	event, err := ParseWebhookEvent(fixture)
	if err != nil {
		t.Fatalf("ParseWebhookEvent = %v, want nil", err)
	}
	assertWebhookEvent(t, event, WebhookEvent{
		ID:         "fa19be59-571d-4e9d-ac35-ddee805a5b22",
		Status:     shared.Status("PENDING"),
		Event:      shared.EventType("VIBAN.PENDING"),
		ExecutedAt: shared.Timestamp{Time: time.UnixMilli(1770368203203)},
	}, fixture)
}

func TestParseWebhookEvent_InvalidBody(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		syntaxError bool
	}{
		{"empty", "", false},
		{"not json", "not json", true},
		{"null", "null", false},
		{"array", "[]", false},
		{"string", `"text"`, false},
		{"number", "42", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event, err := ParseWebhookEvent([]byte(test.body))
			if event != nil {
				t.Errorf("event = %+v, want nil", event)
			}
			if err == nil {
				t.Fatal("ParseWebhookEvent = nil error, want an error")
			}
			if !strings.HasPrefix(err.Error(), "yellowcard:") {
				t.Errorf("error %q does not start with yellowcard:", err.Error())
			}
			var syntaxError *json.SyntaxError
			if test.syntaxError && !errors.As(err, &syntaxError) {
				t.Errorf("err = %v, want a wrapped *json.SyntaxError", err)
			}
		})
	}
}

func TestParseWebhookEvent_RawIsCopy(t *testing.T) {
	fixture := readWebhookFixture(t, "webhooks-api-receive-failed.json")
	input := bytes.Clone(fixture)
	event, err := ParseWebhookEvent(input)
	if err != nil {
		t.Fatalf("ParseWebhookEvent = %v, want nil", err)
	}
	for index := range input {
		input[index] = 'x'
	}
	if !bytes.Equal(event.Raw, fixture) {
		t.Errorf("Raw = %s, want the original fixture bytes", event.Raw)
	}
}

func TestParseWebhookEvent_CapturedSandboxDelivery(t *testing.T) {
	vector := loadSandboxDeliveryVector(t)
	event, err := ParseWebhookEvent([]byte(vector.Body))
	if err != nil {
		t.Fatalf("ParseWebhookEvent = %v, want nil", err)
	}
	if event.Event == "" {
		t.Error("Event is empty")
	}
	if event.APIKey == "" {
		t.Error("APIKey is empty")
	}
}
