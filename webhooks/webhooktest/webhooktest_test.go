package webhooktest_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
	"github.com/massigerardi/yellowcard-sdk/webhooks"
	"github.com/massigerardi/yellowcard-sdk/webhooks/webhooktest"
)

type webhookVector struct {
	Name      string `json:"name"`
	Secret    string `json:"secret"`
	Body      string `json:"body"`
	Signature string `json:"signature"`
}

func loadWebhookVectors(t *testing.T) []webhookVector {
	t.Helper()
	data, err := os.ReadFile(testkit.Path(t, "testdata", "signing", "webhook-vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors []webhookVector
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) < 2 {
		t.Fatalf("got %d webhook vectors, want at least 2", len(vectors))
	}
	return vectors
}

func TestSign_KnownAnswerVectors(t *testing.T) {
	for _, vector := range loadWebhookVectors(t) {
		t.Run(vector.Name, func(t *testing.T) {
			if got := webhooktest.Sign([]byte(vector.Body), vector.Secret); got != vector.Signature {
				t.Errorf("Sign = %q, want %q", got, vector.Signature)
			}
		})
	}
}

func TestSign_DoesNotModifyBody(t *testing.T) {
	body := []byte(`{"id": "rcv-1", "apiKey": "kat-key-id-1"}`)
	original := bytes.Clone(body)
	webhooktest.Sign(body, "kat-webhook-secret-0123456789")
	if !bytes.Equal(body, original) {
		t.Errorf("body = %s, want %s", body, original)
	}
}

func TestSign_VerifiesEventBody(t *testing.T) {
	const secret = "kat-webhook-secret-0123456789"
	body, err := webhooktest.Event{
		ID:         "pay-1",
		SequenceID: "seq-1",
		Status:     shared.StatusComplete,
		APIKey:     "kat-key-id-1",
		Event:      shared.EventTypeSendComplete,
		ExecutedAt: time.Date(2026, 1, 2, 3, 4, 5, 678000000, time.UTC),
	}.Body()
	if err != nil {
		t.Fatalf("Body = %v, want nil", err)
	}
	if err := webhooks.VerifyWebhookSignature(body, webhooktest.Sign(body, secret), secret); err != nil {
		t.Errorf("VerifyWebhookSignature = %v, want nil", err)
	}
}
