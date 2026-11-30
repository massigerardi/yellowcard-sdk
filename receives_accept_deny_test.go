package yellowcard

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestReceivesService_Accept(t *testing.T) {
	const wantURI = "/business/receive/1239227d-f33a-4d7a-8520-0a0cf41988fb/accept"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"POST " + wantURI: {status: http.StatusOK, fixture: "spec/accept-receive.json"},
	})

	collection, err := client.Receives.Accept(context.Background(), "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	if err != nil {
		t.Fatal(err)
	}

	if collection.ID != "1239227d-f33a-4d7a-8520-0a0cf41988fb" {
		t.Errorf("ID = %q, want %q", collection.ID, "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	}
	if collection.Status != StatusPending {
		t.Errorf("Status = %q, want %q", collection.Status, StatusPending)
	}
	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
	if len(requests[0].Body) != 0 {
		t.Errorf("body = %q, want empty", requests[0].Body)
	}
	if contentType := requests[0].Header.Get("Content-Type"); contentType != "" {
		t.Errorf("Content-Type = %q, want none", contentType)
	}
}

func TestReceivesService_Deny(t *testing.T) {
	const wantURI = "/business/receive/1239227d-f33a-4d7a-8520-0a0cf41988fb/deny"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"POST " + wantURI: {status: http.StatusOK, fixture: "spec/deny-receive.json"},
	})

	collection, err := client.Receives.Deny(context.Background(), "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	if err != nil {
		t.Fatal(err)
	}

	if collection.ID != "1239227d-f33a-4d7a-8520-0a0cf41988fb" {
		t.Errorf("ID = %q, want %q", collection.ID, "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	}
	if collection.Status != StatusPending {
		t.Errorf("Status = %q, want %q", collection.Status, StatusPending)
	}
	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
	if len(requests[0].Body) != 0 {
		t.Errorf("body = %q, want empty", requests[0].Body)
	}
	if contentType := requests[0].Header.Get("Content-Type"); contentType != "" {
		t.Errorf("Content-Type = %q, want none", contentType)
	}
}

func TestReceivesService_AcceptDenyRejectUnsafeID(t *testing.T) {
	methods := []struct {
		name string
		call func(*ReceivesService, string) (*Collection, error)
	}{
		{"Accept", func(s *ReceivesService, id string) (*Collection, error) {
			return s.Accept(context.Background(), id)
		}},
		{"Deny", func(s *ReceivesService, id string) (*Collection, error) {
			return s.Deny(context.Background(), id)
		}},
	}
	for _, method := range methods {
		for _, id := range []string{"", ".", ".."} {
			t.Run(method.name+"/"+id, func(t *testing.T) {
				client, server := newFakeServer(t, map[string]fakeRoute{})

				collection, err := method.call(client.Receives, id)
				if collection != nil {
					t.Errorf("collection is not nil, want nil")
				}
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("err = %v, want *ValidationError", err)
				}
				if validationErr.Field != "id" {
					t.Errorf("Field = %q, want %q", validationErr.Field, "id")
				}
				if requests := server.recorded(); len(requests) != 0 {
					t.Errorf("recorded %d requests, want 0", len(requests))
				}
			})
		}
	}
}

// TestSandboxAcceptDenyReceive submits a receive, which the sandbox leaves in
// pending_approval, and accepts or denies it. Both calls are bodyless POSTs,
// so a pass verifies bodyless POST signing against the sandbox (CD-2).
func TestSandboxAcceptDenyReceive(t *testing.T) {
	client := sandboxClient(t)
	requireSandboxWrite(t)

	t.Run("Accept", func(t *testing.T) {
		created, err := client.Receives.Submit(t.Context(), sandboxReceiveSubmitParams(t, "Ada Okafor"))
		if err != nil {
			t.Fatalf("Submit: %v", err)
		}
		accepted, err := client.Receives.Accept(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Accept: %v", err)
		}
		t.Logf("ID=%s SequenceID=%s Status=%s", accepted.ID, accepted.SequenceID, accepted.Status)
		if accepted.ID != created.ID {
			t.Errorf("ID = %q, want %q", accepted.ID, created.ID)
		}
	})

	t.Run("Deny", func(t *testing.T) {
		created, err := client.Receives.Submit(t.Context(), sandboxReceiveSubmitParams(t, "Ada Okafor"))
		if err != nil {
			t.Fatalf("Submit: %v", err)
		}
		denied, err := client.Receives.Deny(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Deny: %v", err)
		}
		t.Logf("ID=%s SequenceID=%s Status=%s", denied.ID, denied.SequenceID, denied.Status)
		if denied.Status != StatusDenied {
			t.Errorf("Status = %q, want %q", denied.Status, StatusDenied)
		}
	})
}
