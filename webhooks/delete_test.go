package webhooks

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

const deleteWebhookURI = "/business/webhooks/9c1e4f2a-3b7d-4a6c-9e21-8f5b0c2d1a34"

func TestWebhooksService_Delete(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"DELETE " + deleteWebhookURI: {Status: http.StatusNoContent},
	})

	if err := NewService(client).Delete(context.Background(), updateWebhookID); err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodDelete || requests[0].RequestURI != deleteWebhookURI {
		t.Errorf("request = %s %s, want DELETE %s", requests[0].Method, requests[0].RequestURI, deleteWebhookURI)
	}
	if len(requests[0].Body) != 0 {
		t.Errorf("body = %q, want empty", requests[0].Body)
	}
}

// TestWebhooksService_Delete_IgnoresResponseBody serves a 2xx with a body the
// delete does not model, the update fixture, and expects success (CD-34).
func TestWebhooksService_Delete_IgnoresResponseBody(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"DELETE " + deleteWebhookURI: {Status: http.StatusOK, Fixture: "spec/update-webhook.json"},
	})

	if err := NewService(client).Delete(context.Background(), updateWebhookID); err != nil {
		t.Fatal(err)
	}
}

func TestWebhooksService_Delete_EscapesID(t *testing.T) {
	const wantURI = "/business/webhooks/a%2Fb%20c%3Fd"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"DELETE " + wantURI: {Status: http.StatusNoContent},
	})

	if err := NewService(client).Delete(context.Background(), "a/b c?d"); err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].RequestURI != wantURI {
		t.Errorf("RequestURI = %q, want %q", requests[0].RequestURI, wantURI)
	}
}

func TestWebhooksService_Delete_RejectsUnsafeID(t *testing.T) {
	for _, id := range []string{"", ".", ".."} {
		t.Run(id, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{})

			err := NewService(client).Delete(context.Background(), id)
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
		})
	}
}

func TestWebhooksService_Delete_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"DELETE " + deleteWebhookURI: {Status: http.StatusUnauthorized},
	})

	err := NewService(client).Delete(context.Background(), updateWebhookID)
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
}

// TestSandboxDeleteWebhook creates an inactive webhook on an example.com URL,
// deletes it and checks that List no longer returns it. It registers no
// cleanup, since the delete under test is the cleanup, and logs the ID only.
func TestSandboxDeleteWebhook(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	service := NewService(client)
	callbackURL := "https://example.com/yellowcard-sdk/" + sandboxtest.UniqueSequenceID(t)
	created, err := service.Create(t.Context(), CreateParams{URL: callbackURL, State: "complete", Active: new(false)})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("created ID is empty")
	}
	t.Logf("ID=%s", created.ID)

	if err := service.Delete(t.Context(), created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	registrations, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, registration := range registrations {
		if registration.ID == created.ID {
			t.Errorf("List still returns deleted webhook %s", created.ID)
		}
	}
}
