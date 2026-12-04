package webhooks

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

const updateWebhookID = "9c1e4f2a-3b7d-4a6c-9e21-8f5b0c2d1a34"

var updateWebhookRoute = map[string]fakeserver.Route{
	"PUT /business/webhooks/": {Status: http.StatusOK, Fixture: "spec/update-webhook.json"},
}

func TestWebhooksService_Update(t *testing.T) {
	client, server := fakeserver.New(t, updateWebhookRoute)

	registration, err := NewService(client).Update(context.Background(), UpdateParams{
		ID:     updateWebhookID,
		URL:    new("https://partner.example.com/hooks/yellowcard"),
		State:  new("failed"),
		Active: new(true),
	})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPut || requests[0].RequestURI != "/business/webhooks/" {
		t.Errorf("request = %s %s, want PUT /business/webhooks/", requests[0].Method, requests[0].RequestURI)
	}

	body := decodeCreateBody(t, requests[0].Body)
	wantBody := map[string]any{
		"id":     updateWebhookID,
		"url":    "https://partner.example.com/hooks/yellowcard",
		"state":  "failed",
		"active": true,
	}
	assertUpdateBody(t, body, wantBody)

	if registration.ID != updateWebhookID {
		t.Errorf("ID = %q, want %q", registration.ID, updateWebhookID)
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

func TestWebhooksService_Update_PauseSendsOnlyIDAndActive(t *testing.T) {
	client, server := fakeserver.New(t, updateWebhookRoute)
	params := UpdateParams{ID: updateWebhookID, Active: new(false)}
	if _, err := NewService(client).Update(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodeCreateBody(t, server.Recorded()[0].Body)
	assertUpdateBody(t, body, map[string]any{"id": updateWebhookID, "active": false})
}

func TestWebhooksService_Update_SendsEmptyState(t *testing.T) {
	client, server := fakeserver.New(t, updateWebhookRoute)
	params := UpdateParams{ID: updateWebhookID, State: new("")}
	if _, err := NewService(client).Update(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodeCreateBody(t, server.Recorded()[0].Body)
	assertUpdateBody(t, body, map[string]any{"id": updateWebhookID, "state": ""})
}

func TestWebhooksService_Update_RequiresID(t *testing.T) {
	client, server := fakeserver.New(t, updateWebhookRoute)

	registration, err := NewService(client).Update(context.Background(), UpdateParams{Active: new(false)})
	if registration != nil {
		t.Errorf("registration = %+v, want nil", registration)
	}
	var validationErr *shared.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
	}
	if validationErr.Field != "id" {
		t.Errorf("Field = %q, want %q", validationErr.Field, "id")
	}
	if requests := server.Recorded(); len(requests) != 0 {
		t.Errorf("recorded %d requests, want 0", len(requests))
	}
}

func TestWebhooksService_Update_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"PUT /business/webhooks/": {Status: http.StatusUnauthorized},
	})

	registration, err := NewService(client).Update(context.Background(), UpdateParams{ID: updateWebhookID, Active: new(false)})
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

// TestSandboxUpdateWebhook creates an active webhook on an example.com URL,
// pauses it with a partial update and checks that the sandbox kept the
// omitted URL and State. The cleanup deletes it with Service.Delete.
func TestSandboxUpdateWebhook(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	service := NewService(client)
	callbackURL := "https://example.com/yellowcard-sdk/" + sandboxtest.UniqueSequenceID(t)
	created, err := service.Create(t.Context(), CreateParams{URL: callbackURL, State: "complete", Active: new(true)})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("created ID is empty")
	}
	deleteWebhookOnCleanup(t, client, created.ID)

	updated, err := service.Update(t.Context(), UpdateParams{ID: created.ID, Active: new(false)})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	t.Logf("ID=%s State=%q Active=%t", updated.ID, updated.State, updated.Active)

	if updated.ID != created.ID {
		t.Errorf("ID = %q, want %q", updated.ID, created.ID)
	}
	if updated.Active {
		t.Error("Active = true, want false")
	}
	if updated.URL != created.URL {
		t.Error("URL changed by a partial update that omitted it")
	}
	if updated.State != created.State {
		t.Errorf("State = %q, want %q", updated.State, created.State)
	}
}

// assertUpdateBody checks that a decoded update request body holds exactly
// the wanted keys and values.
func assertUpdateBody(t *testing.T, body, wantBody map[string]any) {
	t.Helper()
	if len(body) != len(wantBody) {
		t.Errorf("body = %v, want %v", body, wantBody)
	}
	for key, expected := range wantBody {
		if value, ok := body[key]; !ok || value != expected {
			t.Errorf("%s = %v (present %t), want %v", key, value, ok, expected)
		}
	}
}
