package webhooks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ambulando/yellowcard-sdk/shared"
)

const (
	firstKeyID      = "kat-key-id-1"
	secondKeyID     = "kat-key-id-2"
	firstKeyVector  = "send-complete-compact"
	secondKeyVector = "receive-complete-second-key"
)

// recordedEvents is a handle callback that records every event it gets.
type recordedEvents struct {
	events []*WebhookEvent
}

func (recorded *recordedEvents) handle(_ context.Context, event *WebhookEvent) error {
	recorded.events = append(recorded.events, event)
	return nil
}

func newSignedRequest(body, signature string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/webhooks/yellowcard", strings.NewReader(body))
	request.Header.Set("X-YC-Signature", signature)
	return request
}

func serveWebhook(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func assertStatus(t *testing.T, recorder *httptest.ResponseRecorder, want int) {
	t.Helper()
	if recorder.Code != want {
		t.Fatalf("status = %d, want %d", recorder.Code, want)
	}
}

// assertNoLeak checks that the response body contains none of secrets.
func assertNoLeak(t *testing.T, recorder *httptest.ResponseRecorder, secrets ...string) {
	t.Helper()
	body := recorder.Body.String()
	for _, secret := range secrets {
		if secret != "" && strings.Contains(body, secret) {
			t.Errorf("response body %q contains %q", body, secret)
		}
	}
}

func TestWebhookHandler_ValidDelivery(t *testing.T) {
	vector := findWebhookVector(t, firstKeyVector)
	var recorded recordedEvents
	handler := WebhookHandler(StaticSecret(firstKeyID, vector.Secret), recorded.handle)
	recorder := serveWebhook(handler, newSignedRequest(vector.Body, vector.Signature))
	assertStatus(t, recorder, http.StatusOK)
	if recorder.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", recorder.Body.String())
	}
	if len(recorded.events) != 1 {
		t.Fatalf("handle called %d times, want 1", len(recorded.events))
	}
	event := recorded.events[0]
	if event.ID != "pay-1" {
		t.Errorf("ID = %q, want %q", event.ID, "pay-1")
	}
	if event.Event != shared.EventTypeSendComplete {
		t.Errorf("Event = %q, want %q", event.Event, shared.EventTypeSendComplete)
	}
	if !bytes.Equal(event.Raw, []byte(vector.Body)) {
		t.Errorf("Raw = %s, want the vector body", event.Raw)
	}
}

func TestWebhookHandler_MultipleKeys(t *testing.T) {
	first := findWebhookVector(t, firstKeyVector)
	second := findWebhookVector(t, secondKeyVector)
	secrets := map[string]string{firstKeyID: first.Secret, secondKeyID: second.Secret}
	lookup := func(apiKeyID string) (string, bool) {
		secret, ok := secrets[apiKeyID]
		return secret, ok
	}
	var recorded recordedEvents
	handler := WebhookHandler(lookup, recorded.handle)
	for _, vector := range []webhookVector{first, second} {
		recorder := serveWebhook(handler, newSignedRequest(vector.Body, vector.Signature))
		assertStatus(t, recorder, http.StatusOK)
	}
	if len(recorded.events) != 2 {
		t.Fatalf("handle called %d times, want 2", len(recorded.events))
	}
	if recorded.events[1].APIKey != secondKeyID {
		t.Errorf("second event APIKey = %q, want %q", recorded.events[1].APIKey, secondKeyID)
	}
}

func TestWebhookHandler_TamperedDelivery(t *testing.T) {
	vector := findWebhookVector(t, nonCanonicalVector)
	changedBody := []byte(vector.Body)
	changedBody[len(changedBody)/2] ^= 0x01
	var payload map[string]any
	if err := json.Unmarshal([]byte(vector.Body), &payload); err != nil {
		t.Fatal(err)
	}
	remarshalled, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	missingHeader := httptest.NewRequest(http.MethodPost, "/webhooks/yellowcard", strings.NewReader(vector.Body))
	tests := []struct {
		name    string
		request *http.Request
	}{
		{"body changed one byte", newSignedRequest(string(changedBody), vector.Signature)},
		{"signature changed one character", newSignedRequest(vector.Body, changeFirstCharacter(vector.Signature))},
		{"missing signature header", missingHeader},
		{"re-marshalled body", newSignedRequest(string(remarshalled), vector.Signature)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var recorded recordedEvents
			handler := WebhookHandler(StaticSecret(firstKeyID, vector.Secret), recorded.handle)
			recorder := serveWebhook(handler, test.request)
			assertStatus(t, recorder, http.StatusUnauthorized)
			if len(recorded.events) != 0 {
				t.Errorf("handle called %d times, want 0", len(recorded.events))
			}
			assertNoLeak(t, recorder, vector.Secret, firstKeyID, vector.Signature, ErrInvalidSignature.Error())
		})
	}
}

func TestWebhookHandler_UnauthenticatedKey(t *testing.T) {
	vector := findWebhookVector(t, firstKeyVector)
	tests := []struct {
		name   string
		lookup SecretLookup
		body   string
	}{
		{"unknown key", StaticSecret(secondKeyID, vector.Secret), vector.Body},
		{"empty secret", StaticSecret(firstKeyID, ""), vector.Body},
		{"not json", StaticSecret(firstKeyID, vector.Secret), "not json"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var recorded recordedEvents
			handler := WebhookHandler(test.lookup, recorded.handle)
			recorder := serveWebhook(handler, newSignedRequest(test.body, vector.Signature))
			assertStatus(t, recorder, http.StatusUnauthorized)
			if len(recorded.events) != 0 {
				t.Errorf("handle called %d times, want 0", len(recorded.events))
			}
			assertNoLeak(t, recorder, vector.Secret, firstKeyID, vector.Signature, "secret is empty", "invalid character")
		})
	}
}

func TestWebhookHandler_BodyTooLarge(t *testing.T) {
	vector := findWebhookVector(t, firstKeyVector)
	lookupCalled := false
	lookup := func(string) (string, bool) {
		lookupCalled = true
		return vector.Secret, true
	}
	var recorded recordedEvents
	handler := WebhookHandler(lookup, recorded.handle)
	body := strings.Repeat("a", 1<<20+1)
	recorder := serveWebhook(handler, newSignedRequest(body, vector.Signature))
	assertStatus(t, recorder, http.StatusRequestEntityTooLarge)
	if lookupCalled {
		t.Error("lookup called, want not called")
	}
	if len(recorded.events) != 0 {
		t.Errorf("handle called %d times, want 0", len(recorded.events))
	}
	assertNoLeak(t, recorder, vector.Secret, vector.Signature, "request body too large")
}

func TestWebhookHandler_ReadError(t *testing.T) {
	vector := findWebhookVector(t, firstKeyVector)
	var recorded recordedEvents
	handler := WebhookHandler(StaticSecret(firstKeyID, vector.Secret), recorded.handle)
	readError := errors.New("connection reset by peer")
	request := httptest.NewRequest(http.MethodPost, "/webhooks/yellowcard", iotest.ErrReader(readError))
	request.Header.Set("X-YC-Signature", vector.Signature)
	recorder := serveWebhook(handler, request)
	assertStatus(t, recorder, http.StatusBadRequest)
	if len(recorded.events) != 0 {
		t.Errorf("handle called %d times, want 0", len(recorded.events))
	}
	assertNoLeak(t, recorder, vector.Secret, vector.Signature, readError.Error())
}

func TestWebhookHandler_HandleError(t *testing.T) {
	vector := findWebhookVector(t, firstKeyVector)
	handleError := errors.New("database unavailable for pay-1")
	handle := func(context.Context, *WebhookEvent) error { return handleError }
	handler := WebhookHandler(StaticSecret(firstKeyID, vector.Secret), handle)
	recorder := serveWebhook(handler, newSignedRequest(vector.Body, vector.Signature))
	assertStatus(t, recorder, http.StatusInternalServerError)
	assertNoLeak(t, recorder, vector.Secret, firstKeyID, vector.Signature, handleError.Error())
}

func TestWebhookHandler_RequestContext(t *testing.T) {
	type contextKey struct{}
	vector := findWebhookVector(t, firstKeyVector)
	var got any
	handle := func(ctx context.Context, _ *WebhookEvent) error {
		got = ctx.Value(contextKey{})
		return nil
	}
	handler := WebhookHandler(StaticSecret(firstKeyID, vector.Secret), handle)
	request := newSignedRequest(vector.Body, vector.Signature)
	request = request.WithContext(context.WithValue(request.Context(), contextKey{}, "request-value"))
	recorder := serveWebhook(handler, request)
	assertStatus(t, recorder, http.StatusOK)
	if got != "request-value" {
		t.Errorf("ctx value = %v, want %q", got, "request-value")
	}
}

func TestStaticSecret_KnownKey(t *testing.T) {
	secret, ok := StaticSecret("id", "s")("id")
	if secret != "s" || !ok {
		t.Errorf(`StaticSecret("id", "s")("id") = (%q, %v), want ("s", true)`, secret, ok)
	}
}

func TestStaticSecret_UnknownKey(t *testing.T) {
	secret, ok := StaticSecret("id", "s")("other")
	if secret != "" || ok {
		t.Errorf(`StaticSecret("id", "s")("other") = (%q, %v), want ("", false)`, secret, ok)
	}
}
