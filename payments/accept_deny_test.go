package payments

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/payouttest"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestPaymentsService_Accept(t *testing.T) {
	const wantURI = "/business/payments/ba7d68a4-9fab-51f7-b56c-985d335bd709/accept"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/accept-send.json"},
	})

	payment, err := NewService(client).Accept(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payment.Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", payment.Status, shared.StatusComplete)
	}
	requests := server.Recorded()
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

func TestPaymentsService_Deny(t *testing.T) {
	const wantURI = "/business/payments/ba7d68a4-9fab-51f7-b56c-985d335bd709/deny"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/deny-send.json"},
	})

	payment, err := NewService(client).Deny(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payment.Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", payment.Status, shared.StatusComplete)
	}
	requests := server.Recorded()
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

func TestPaymentsService_AcceptDenyRejectUnsafeID(t *testing.T) {
	methods := []struct {
		name string
		call func(*Service, string) (*shared.Payment, error)
	}{
		{"Accept", func(s *Service, id string) (*shared.Payment, error) {
			return s.Accept(context.Background(), id)
		}},
		{"Deny", func(s *Service, id string) (*shared.Payment, error) {
			return s.Deny(context.Background(), id)
		}},
	}
	for _, method := range methods {
		for _, id := range []string{"", ".", ".."} {
			t.Run(method.name+"/"+id, func(t *testing.T) {
				client, server := fakeserver.New(t, map[string]fakeserver.Route{})

				payment, err := method.call(NewService(client), id)
				if payment != nil {
					t.Errorf("payment is not nil, want nil")
				}
				var validationErr *shared.ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("err = %v, want *ValidationError", err)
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
}

// TestSandboxAcceptDenyPayment accepts or denies sandbox payouts. The sandbox
// rejects Accept and Deny on a payout that is still created with
// PaymentInvalidState, so each subtest gets a payout that has reached
// pending_approval through the shared payouttest.CreatePendingApproval helper.
// Accept then passes on any status past approval (D-09), and Deny on denied.
// Both calls are bodyless POSTs (CD-2).
func TestSandboxAcceptDenyPayment(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	network := payouttest.SandboxNetwork(t, client)

	t.Run("Accept", func(t *testing.T) {
		created := payouttest.CreatePendingApproval(t, NewService(client).core, network)
		accepted, err := NewService(client).Accept(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Accept: %v", err)
		}
		t.Logf("ID=%s SequenceID=%s Status=%s", accepted.ID, accepted.SequenceID, accepted.Status)
		if accepted.ID != created.ID {
			t.Errorf("ID = %q, want %q", accepted.ID, created.ID)
		}
		if !payouttest.PastApproval(accepted.Status) {
			t.Errorf("Status = %q, want a status past approval", accepted.Status)
		}
	})

	t.Run("Deny", func(t *testing.T) {
		created := payouttest.CreatePendingApproval(t, NewService(client).core, network)
		denied, err := NewService(client).Deny(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Deny: %v", err)
		}
		t.Logf("ID=%s SequenceID=%s Status=%s", denied.ID, denied.SequenceID, denied.Status)
		if denied.ID != created.ID {
			t.Errorf("ID = %q, want %q", denied.ID, created.ID)
		}
		if denied.Status != shared.StatusDenied {
			t.Errorf("Status = %q, want %q", denied.Status, shared.StatusDenied)
		}
	})
}
