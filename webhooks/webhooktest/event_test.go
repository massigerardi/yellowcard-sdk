package webhooktest_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
	"github.com/massigerardi/yellowcard-sdk/webhooks"
	"github.com/massigerardi/yellowcard-sdk/webhooks/webhooktest"
)

const testSecret = "kat-webhook-secret-0123456789"

// failedReceive is an Event with every field set.
var failedReceive = webhooktest.Event{
	ID:         "rcv-1",
	SequenceID: "seq-2",
	Status:     shared.StatusFailed,
	APIKey:     "kat-key-id-1",
	Event:      shared.EventTypeReceiveFailed,
	ErrorCode:  "REFUSED",
	ExecutedAt: time.Date(2026, 1, 2, 3, 4, 5, 678000000, time.UTC),
}

func decodeBody(t *testing.T, event webhooktest.Event) map[string]any {
	t.Helper()
	body, err := event.Body()
	if err != nil {
		t.Fatalf("Body = %v, want nil", err)
	}
	var object map[string]any
	if err := json.Unmarshal(body, &object); err != nil {
		t.Fatal(err)
	}
	return object
}

func TestEvent_Body(t *testing.T) {
	want := map[string]any{
		"id":         "rcv-1",
		"sequenceId": "seq-2",
		"status":     "failed",
		"apiKey":     "kat-key-id-1",
		"event":      "RECEIVE.FAILED",
		"errorCode":  "REFUSED",
		"executedAt": "2026-01-02T03:04:05.678Z",
	}
	if got := decodeBody(t, failedReceive); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestEvent_Body_OmitsUnsetFields(t *testing.T) {
	event := failedReceive
	event.ErrorCode = ""
	event.ExecutedAt = time.Time{}
	want := map[string]any{
		"id":         "rcv-1",
		"sequenceId": "seq-2",
		"status":     "failed",
		"apiKey":     "kat-key-id-1",
		"event":      "RECEIVE.FAILED",
	}
	if got := decodeBody(t, event); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

// TestEvent_TagsMatchFixtureKeys catches case-only tag changes against a
// spec delivery payload.
func TestEvent_TagsMatchFixtureKeys(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "webhooks-api-receive-failed.json"))
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatal(err)
	}
	eventType := reflect.TypeFor[webhooktest.Event]()
	for i := range eventType.NumField() {
		field := eventType.Field(i)
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if _, ok := object[key]; !ok {
			t.Errorf("%s: fixture has no key %q", field.Name, key)
		}
	}
}

func TestEvent_Body_InvalidExecutedAt(t *testing.T) {
	event := failedReceive
	event.ExecutedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	body, err := event.Body()
	if err == nil {
		t.Fatalf("Body = %s, want an error", body)
	}
	if !strings.HasPrefix(err.Error(), "yellowcard:") {
		t.Errorf("error %q does not start with yellowcard:", err.Error())
	}
}

// recordedEvents is a handle callback that records every event it gets.
type recordedEvents struct {
	events []*webhooks.WebhookEvent
}

func (recorded *recordedEvents) handle(_ context.Context, event *webhooks.WebhookEvent) error {
	recorded.events = append(recorded.events, event)
	return nil
}

func serve(t *testing.T, request *http.Request, recorded *recordedEvents) int {
	t.Helper()
	handler := webhooks.WebhookHandler(webhooks.StaticSecret(failedReceive.APIKey, testSecret), recorded.handle)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Code
}

func TestNewRequest_AcceptedByWebhookHandler(t *testing.T) {
	var recorded recordedEvents
	if status := serve(t, webhooktest.NewRequest(t, failedReceive, testSecret), &recorded); status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if len(recorded.events) != 1 {
		t.Fatalf("handle called %d times, want 1", len(recorded.events))
	}
	got := recorded.events[0]
	if got.ID != failedReceive.ID || got.SequenceID != failedReceive.SequenceID ||
		got.Status != failedReceive.Status || got.APIKey != failedReceive.APIKey ||
		got.Event != failedReceive.Event || got.ErrorCode != failedReceive.ErrorCode ||
		!got.ExecutedAt.Equal(failedReceive.ExecutedAt) {
		t.Errorf("event = %+v, want the fields of %+v", got, failedReceive)
	}
}

func TestNewRequest_WrongSecretRejected(t *testing.T) {
	var recorded recordedEvents
	request := webhooktest.NewRequest(t, failedReceive, "a-different-secret")
	if status := serve(t, request, &recorded); status != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", status, http.StatusUnauthorized)
	}
	if len(recorded.events) != 0 {
		t.Errorf("handle called %d times, want 0", len(recorded.events))
	}
}

func TestNewRequest_RequestShape(t *testing.T) {
	request := webhooktest.NewRequest(t, failedReceive, testSecret)
	if request.Method != http.MethodPost || request.RequestURI != "/" {
		t.Errorf("request line = %s %s, want POST /", request.Method, request.RequestURI)
	}
	if got := request.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	body, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	want, err := failedReceive.Body()
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != string(want) {
		t.Errorf("body = %s, want %s", body, want)
	}
	if got := request.Header.Get("X-YC-Signature"); got != webhooktest.Sign(want, testSecret) {
		t.Errorf("X-YC-Signature = %q, want Sign(body, secret)", got)
	}
}

// fatalRecorder is a testing.TB whose Fatalf records the message and stops
// the goroutine, as testing.T.Fatalf does, without failing the test.
type fatalRecorder struct {
	testing.TB
	message string
}

func (recorder *fatalRecorder) Fatalf(format string, args ...any) {
	recorder.message = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func TestNewRequest_BodyErrorFailsTestWithoutSecret(t *testing.T) {
	const secret = "never-in-the-message"
	event := failedReceive
	event.ExecutedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	recorder := &fatalRecorder{TB: t}
	done := make(chan *http.Request)
	go func() {
		defer close(done)
		done <- webhooktest.NewRequest(recorder, event, secret)
	}()
	if request := <-done; request != nil {
		t.Fatal("NewRequest returned a request, want Fatalf")
	}
	if recorder.message == "" {
		t.Fatal("Fatalf not called")
	}
	if strings.Contains(recorder.message, secret) {
		t.Errorf("Fatalf message %q contains the secret", recorder.message)
	}
}
