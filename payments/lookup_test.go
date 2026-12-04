package payments

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/payouttest"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestPaymentsService_Get(t *testing.T) {
	const wantURI = "/business/payments/ba7d68a4-9fab-51f7-b56c-985d335bd709"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-send.json"},
	})

	payment, err := NewService(client).Get(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payment.SequenceID != "INV-2026-00042" {
		t.Errorf("SequenceID = %q, want %q", payment.SequenceID, "INV-2026-00042")
	}
	if payment.Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", payment.Status, shared.StatusComplete)
	}
	payouttest.AssertLookupGet(t, server, wantURI)
}

func TestPaymentsService_GetBySequenceID(t *testing.T) {
	const wantURI = "/business/payments/sequence-id/INV-2026-00042"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-send-by-sequence-id.json"},
	})

	payment, err := NewService(client).GetBySequenceID(context.Background(), "INV-2026-00042")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payment.SequenceID != "INV-2026-00042" {
		t.Errorf("SequenceID = %q, want %q", payment.SequenceID, "INV-2026-00042")
	}
	payouttest.AssertLookupGet(t, server, wantURI)
}

func TestPaymentsService_GetEscapesSegments(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		const wantURI = "/business/payments/a%2Fb%20c%3Fd"
		client, server := fakeserver.New(t, map[string]fakeserver.Route{
			"GET " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-send.json"},
		})
		if _, err := NewService(client).Get(context.Background(), "a/b c?d"); err != nil {
			t.Fatal(err)
		}
		payouttest.AssertLookupGet(t, server, wantURI)
	})
	t.Run("GetBySequenceID", func(t *testing.T) {
		const wantURI = "/business/payments/sequence-id/a%2Fb%20c%3Fd"
		client, server := fakeserver.New(t, map[string]fakeserver.Route{
			"GET " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-send-by-sequence-id.json"},
		})
		if _, err := NewService(client).GetBySequenceID(context.Background(), "a/b c?d"); err != nil {
			t.Fatal(err)
		}
		payouttest.AssertLookupGet(t, server, wantURI)
	})
}

// paymentLookupMethods lists both payment lookups with the ValidationError
// field each one reports for an unsafe ID.
var paymentLookupMethods = []struct {
	name  string
	field string
	call  func(*Service, string) (*shared.Payment, error)
}{
	{"Get", "id", func(s *Service, id string) (*shared.Payment, error) {
		return s.Get(context.Background(), id)
	}},
	{"GetBySequenceID", "sequenceId", func(s *Service, id string) (*shared.Payment, error) {
		return s.GetBySequenceID(context.Background(), id)
	}},
}

func TestPaymentsService_GetRejectsUnsafeID(t *testing.T) {
	for _, method := range paymentLookupMethods {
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
				if validationErr.Field != method.field {
					t.Errorf("Field = %q, want %q", validationErr.Field, method.field)
				}
				if requests := server.Recorded(); len(requests) != 0 {
					t.Errorf("recorded %d requests, want 0", len(requests))
				}
			})
		}
	}
}

// TestPaymentsService_GetNotFound uses spec/send-not-found.json, which is
// assembled from the per-property examples of the payment lookup 404 schema
// (code NotFoundError, message "resource not found"), because the spec has no
// full 404 response example. The sandbox sends code PaymentNotFound instead
// (2026-11-30, recorded in the CD Error codes table). IsNotFound is
// status-based (CD-15), so both codes match it.
func TestPaymentsService_GetNotFound(t *testing.T) {
	wantURIs := map[string]string{
		"Get":             "/business/payments/ba7d68a4-9fab-51f7-b56c-985d335bd709",
		"GetBySequenceID": "/business/payments/sequence-id/ba7d68a4-9fab-51f7-b56c-985d335bd709",
	}
	for _, method := range paymentLookupMethods {
		t.Run(method.name, func(t *testing.T) {
			wantURI := wantURIs[method.name]
			client, server := fakeserver.New(t, map[string]fakeserver.Route{
				"GET " + wantURI: {Status: http.StatusNotFound, Fixture: "spec/send-not-found.json"},
			})

			payment, err := method.call(NewService(client), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
			if payment != nil {
				t.Errorf("payment is not nil, want nil")
			}
			if !shared.IsNotFound(err) {
				t.Errorf("IsNotFound(%v) = false, want true", err)
			}
			var apiErr *shared.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if apiErr.StatusCode != http.StatusNotFound {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusNotFound)
			}
			if apiErr.Code != "NotFoundError" {
				t.Errorf("Code = %q, want %q", apiErr.Code, "NotFoundError")
			}
			payouttest.AssertLookupGet(t, server, wantURI)
		})
	}
}

// TestSandboxGetPayment looks payments up against the sandbox. NotFound probes
// an unknown, well-formed UUID and UnknownSequenceID a sequence ID that was
// never submitted. ByIDAndSequenceID creates a payout with Client.Do (not
// Submit, which PAY-02 adds) and looks it up both ways at the paths without
// /v2 (CD-20). Each lookup is retried while it misses, because a lookup can
// lag behind the create (D-16). The retry lives only in this test (D-06).
func TestSandboxGetPayment(t *testing.T) {
	client := sandboxtest.Client(t)

	t.Run("NotFound", func(t *testing.T) {
		_, err := NewService(client).Get(t.Context(), sandboxtest.RandomReceiveUUID(t))
		var apiErr *shared.APIError
		if errors.As(err, &apiErr) {
			t.Logf("Get unknown ID: StatusCode %d, Code %s", apiErr.StatusCode, apiErr.Code)
		}
		if !shared.IsNotFound(err) {
			t.Fatalf("Get unknown ID: IsNotFound = false, err = %v", err)
		}
	})

	t.Run("UnknownSequenceID", func(t *testing.T) {
		_, err := NewService(client).GetBySequenceID(t.Context(), sandboxtest.UniqueSequenceID(t))
		var apiErr *shared.APIError
		if errors.As(err, &apiErr) {
			t.Logf("GetBySequenceID unknown sequence ID: StatusCode %d, Code %s", apiErr.StatusCode, apiErr.Code)
		}
		if !shared.IsNotFound(err) {
			t.Fatalf("GetBySequenceID unknown sequence ID: IsNotFound = false, err = %v", err)
		}
	})

	t.Run("ByIDAndSequenceID", func(t *testing.T) {
		sandboxtest.RequireWrite(t)
		var created shared.Payment
		body := payouttest.SandboxBody(sandboxtest.UniqueSequenceID(t), payouttest.SandboxNetwork(t, client))
		if err := client.Do(t.Context(), http.MethodPost, pathPayments, body, &created); err != nil {
			t.Fatalf("create payout: %v", err)
		}
		t.Logf("created: ID %s, SequenceID %s, Status %s", created.ID, created.SequenceID, created.Status)

		lookups := []struct {
			name   string
			lookup func() (*shared.Payment, error)
		}{
			{"Get", func() (*shared.Payment, error) { return NewService(client).Get(t.Context(), created.ID) }},
			{"GetBySequenceID", func() (*shared.Payment, error) {
				return NewService(client).GetBySequenceID(t.Context(), created.SequenceID)
			}},
		}
		for _, lookup := range lookups {
			payment, err := lookup.lookup()
			for retry := 1; retry <= 5 && shared.IsNotFound(err); retry++ {
				t.Logf("%s: not found, retry %d of 5 in 1s", lookup.name, retry)
				time.Sleep(time.Second)
				payment, err = lookup.lookup()
			}
			if err != nil {
				t.Fatalf("%s: %v", lookup.name, err)
			}
			t.Logf("%s: ID %s, SequenceID %s, Status %s", lookup.name, payment.ID, payment.SequenceID, payment.Status)
			if payment.ID != created.ID {
				t.Errorf("%s: ID = %q, want %q", lookup.name, payment.ID, created.ID)
			}
		}
	})
}
