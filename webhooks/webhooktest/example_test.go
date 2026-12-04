package webhooktest_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/massigerardi/yellowcard-sdk/shared"
	"github.com/massigerardi/yellowcard-sdk/webhooks"
	"github.com/massigerardi/yellowcard-sdk/webhooks/webhooktest"
)

func ExampleSign() {
	body := []byte(`{"apiKey":"kat-key-id-1","event":"SEND.COMPLETE","executedAt":"2026-01-02T03:04:05.678Z","id":"pay-1","sequenceId":"seq-1","status":"complete"}`)
	fmt.Println(webhooktest.Sign(body, "kat-webhook-secret-0123456789"))
	// Output: KOg2wL12CwhkwIzWPz1Z9KAxxhTWC9cOZuTxnceQ3VY=
}

// In a test, webhooktest.NewRequest(t, event, secret) builds the same signed
// request in one call. An example has no testing.TB, so this one builds it
// from Body and Sign.
func ExampleNewRequest() {
	const apiKeyID, secret = "your-api-key-id", "your-secret-key"
	event := webhooktest.Event{
		ID:         "pay-1",
		SequenceID: "seq-1",
		Status:     shared.StatusComplete,
		APIKey:     apiKeyID,
		Event:      shared.EventTypeSendComplete,
		ExecutedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	body, err := event.Body()
	if err != nil {
		fmt.Println(err)
		return
	}
	request := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	request.Header.Set("X-YC-Signature", webhooktest.Sign(body, secret))

	handler := webhooks.WebhookHandler(webhooks.StaticSecret(apiKeyID, secret),
		func(ctx context.Context, received *webhooks.WebhookEvent) error {
			return nil
		})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	fmt.Println(recorder.Code)
	// Output: 200
}
