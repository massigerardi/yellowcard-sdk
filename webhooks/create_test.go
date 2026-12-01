package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/ambulando/yellowcard-sdk/internal/fakeserver"
	"github.com/ambulando/yellowcard-sdk/internal/request"
	"github.com/ambulando/yellowcard-sdk/internal/sandboxtest"
	"github.com/ambulando/yellowcard-sdk/internal/transport"
	"github.com/ambulando/yellowcard-sdk/shared"
)

var createWebhookRoute = map[string]fakeserver.Route{
	"POST /business/webhooks/": {Status: http.StatusOK, Fixture: "spec/create-webhook.json"},
}

func TestWebhooksService_Create(t *testing.T) {
	client, server := fakeserver.New(t, createWebhookRoute)

	registration, err := NewService(client).Create(context.Background(), CreateParams{
		URL:    "https://partner.example.com/hooks/yellowcard",
		State:  "complete",
		Active: new(false),
	})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/webhooks/" {
		t.Errorf("request = %s %s, want POST /business/webhooks/", requests[0].Method, requests[0].RequestURI)
	}

	body := decodeCreateBody(t, requests[0].Body)
	wantBody := map[string]any{
		"url":    "https://partner.example.com/hooks/yellowcard",
		"state":  "complete",
		"active": false,
	}
	if len(body) != len(wantBody) {
		t.Errorf("body = %v, want %v", body, wantBody)
	}
	for key, expected := range wantBody {
		if value, ok := body[key]; !ok || value != expected {
			t.Errorf("%s = %v (present %t), want %v", key, value, ok, expected)
		}
	}

	if registration.ID != "9c1e4f2a-3b7d-4a6c-9e21-8f5b0c2d1a34" {
		t.Errorf("ID = %q, want %q", registration.ID, "9c1e4f2a-3b7d-4a6c-9e21-8f5b0c2d1a34")
	}
	if registration.PartnerID != "00e9b0ed-5391-4cbe-a372-ae30836519f3" {
		t.Errorf("PartnerID = %q, want %q", registration.PartnerID, "00e9b0ed-5391-4cbe-a372-ae30836519f3")
	}
	if registration.URL != "https://partner.example.com/hooks/yellowcard" {
		t.Errorf("URL = %q, want %q", registration.URL, "https://partner.example.com/hooks/yellowcard")
	}
	if registration.State != "complete" {
		t.Errorf("State = %q, want %q", registration.State, "complete")
	}
	if !registration.Active {
		t.Error("Active = false, want true")
	}

	expectedTime := time.Date(2026, time.March, 1, 8, 0, 0, 0, time.UTC)
	if !registration.CreatedAt.Equal(expectedTime) {
		t.Errorf("CreatedAt = %v, want %v", registration.CreatedAt, expectedTime)
	}
	if !registration.UpdatedAt.Equal(expectedTime) {
		t.Errorf("UpdatedAt = %v, want %v", registration.UpdatedAt, expectedTime)
	}
}

func TestWebhooksService_Create_SendsTrueActive(t *testing.T) {
	client, server := fakeserver.New(t, createWebhookRoute)
	params := CreateParams{URL: "https://partner.example.com/hooks/yellowcard", Active: new(true)}
	if _, err := NewService(client).Create(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodeCreateBody(t, server.Recorded()[0].Body)
	if value, ok := body["active"]; !ok || value != true {
		t.Errorf("active = %v (present %t), want true", value, ok)
	}
}

func TestWebhooksService_Create_OmitsNilActive(t *testing.T) {
	client, server := fakeserver.New(t, createWebhookRoute)
	params := CreateParams{URL: "https://partner.example.com/hooks/yellowcard", State: "", Active: nil}
	if _, err := NewService(client).Create(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodeCreateBody(t, server.Recorded()[0].Body)
	if value, ok := body["active"]; ok {
		t.Errorf("active = %v, want no active key", value)
	}
	if value, ok := body["state"]; !ok || value != "" {
		t.Errorf("state = %v (present %t), want \"\"", value, ok)
	}
}

func TestWebhooksService_Create_RequiresURL(t *testing.T) {
	client, server := fakeserver.New(t, createWebhookRoute)

	registration, err := NewService(client).Create(context.Background(), CreateParams{State: "complete", Active: new(true)})
	if registration != nil {
		t.Errorf("registration = %+v, want nil", registration)
	}
	var validationErr *shared.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
	}
	if validationErr.Field != "url" {
		t.Errorf("Field = %q, want %q", validationErr.Field, "url")
	}
	if requests := server.Recorded(); len(requests) != 0 {
		t.Errorf("recorded %d requests, want 0", len(requests))
	}
}

func TestWebhooksService_Create_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST /business/webhooks/": {Status: http.StatusUnauthorized},
	})

	registration, err := NewService(client).Create(context.Background(), CreateParams{URL: "https://partner.example.com/hooks/yellowcard"})
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if registration != nil {
		t.Errorf("registration = %+v, want nil", registration)
	}
}

// TestSandboxCreateWebhook creates an inactive webhook on an example.com URL,
// so it never fires, and checks that the sandbox keeps the sent URL, State and
// an explicit false Active. The cleanup deletes it through the transport and
// only logs a failure, since the delete contract belongs to WHK-09.
func TestSandboxCreateWebhook(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	callbackURL := "https://example.com/yellowcard-sdk/" + sandboxtest.UniqueSequenceID(t)
	registration, err := NewService(client).Create(t.Context(), CreateParams{URL: callbackURL, State: "complete", Active: new(false)})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("ID=%s State=%q Active=%t", registration.ID, registration.State, registration.Active)
	if registration.ID != "" {
		deleteWebhookOnCleanup(t, client, registration.ID)
	}

	if registration.ID == "" {
		t.Error("ID is empty")
	}
	if registration.URL != callbackURL {
		t.Error("URL differs from the sent URL")
	}
	if registration.State != "complete" {
		t.Errorf("State = %q, want %q", registration.State, "complete")
	}
	if registration.Active {
		t.Error("Active = true, want false")
	}
}

// deleteWebhookOnCleanup deletes the webhook id through the transport when
// the test ends and only logs a failure, since the delete contract belongs to
// WHK-09.
func deleteWebhookOnCleanup(t *testing.T, client *transport.Client, id string) {
	t.Helper()
	t.Cleanup(func() {
		escapedID, err := request.PathSegment("id", id)
		if err != nil {
			t.Logf("cleanup: %v", err)
			return
		}
		if err := client.Delete(context.Background(), pathWebhooks+escapedID); err != nil {
			t.Logf("cleanup: delete webhook %s: %v", id, err)
		}
	})
}

// decodeCreateBody decodes a recorded create request body into a map.
func decodeCreateBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("decode body %s: %v", body, err)
	}
	return decoded
}
