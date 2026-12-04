package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestWebhooksService_List(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/webhooks/": {Status: http.StatusOK, Fixture: "spec/list-webhooks.json"},
	})

	registrations, err := NewService(client).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/webhooks/" {
		t.Errorf("request = %s %s, want GET /business/webhooks/", requests[0].Method, requests[0].RequestURI)
	}

	if len(registrations) != 1 {
		t.Fatalf("len(registrations) = %d, want 1", len(registrations))
	}
	registration := registrations[0]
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

// TestRegistration_JSONTagsMatchSpec compares the keys of the fixture's single
// registration with the Registration json tags exactly. encoding/json matches
// keys case-insensitively, so the decode test alone misses a tag whose case
// changed.
func TestRegistration_JSONTagsMatchSpec(t *testing.T) {
	var envelope struct {
		Webhooks []map[string]any `json:"webhooks"`
	}
	if err := json.Unmarshal(readWebhookFixture(t, "list-webhooks.json"), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Webhooks) != 1 {
		t.Fatalf("len(webhooks) = %d, want 1", len(envelope.Webhooks))
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[Registration](), envelope.Webhooks[0], "", nil)
}

func TestWebhooksService_List_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/webhooks/": {Status: http.StatusUnauthorized},
	})

	registrations, err := NewService(client).List(context.Background())
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if registrations != nil {
		t.Errorf("registrations = %v, want nil", registrations)
	}
}

// TestSandboxListWebhooks lists the partner's webhook registrations against
// the sandbox and checks that every registration has an ID and a URL. It
// accepts an empty list, since the sandbox account may have none, and never
// logs PartnerID or URL, since the URL may hold a token.
func TestSandboxListWebhooks(t *testing.T) {
	client := sandboxtest.Client(t)
	registrations, err := NewService(client).List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	t.Logf("List returned %d registrations", len(registrations))
	for i, registration := range registrations {
		if registration.ID == "" {
			t.Errorf("registrations[%d] has an empty ID", i)
		}
		if registration.URL == "" {
			t.Errorf("registrations[%d] (%s) has an empty URL", i, registration.ID)
		}
		t.Logf("registrations[%d]: %s state=%q active=%t", i, registration.ID, registration.State, registration.Active)
	}
}
