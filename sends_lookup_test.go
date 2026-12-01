package yellowcard

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestSendsService_Get(t *testing.T) {
	const wantURI = "/business/send/ba7d68a4-9fab-51f7-b56c-985d335bd709"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET " + wantURI: {status: http.StatusOK, fixture: "spec/get-send.json"},
	})

	payment, err := client.Sends.Get(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payment.SequenceID != "INV-2026-00042" {
		t.Errorf("SequenceID = %q, want %q", payment.SequenceID, "INV-2026-00042")
	}
	if payment.Status != StatusComplete {
		t.Errorf("Status = %q, want %q", payment.Status, StatusComplete)
	}
	assertPayoutLookupGet(t, server, wantURI)
}

func TestSendsService_GetBySequenceID(t *testing.T) {
	const wantURI = "/business/send/sequence-id/INV-2026-00042"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET " + wantURI: {status: http.StatusOK, fixture: "spec/get-send-by-sequence-id.json"},
	})

	payment, err := client.Sends.GetBySequenceID(context.Background(), "INV-2026-00042")
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payment.SequenceID != "INV-2026-00042" {
		t.Errorf("SequenceID = %q, want %q", payment.SequenceID, "INV-2026-00042")
	}
	assertPayoutLookupGet(t, server, wantURI)
}

func TestSendsService_GetEscapesSegments(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		const wantURI = "/business/send/a%2Fb%20c%3Fd"
		client, server := newFakeServer(t, map[string]fakeRoute{
			"GET " + wantURI: {status: http.StatusOK, fixture: "spec/get-send.json"},
		})
		if _, err := client.Sends.Get(context.Background(), "a/b c?d"); err != nil {
			t.Fatal(err)
		}
		assertPayoutLookupGet(t, server, wantURI)
	})
	t.Run("GetBySequenceID", func(t *testing.T) {
		const wantURI = "/business/send/sequence-id/a%2Fb%20c%3Fd"
		client, server := newFakeServer(t, map[string]fakeRoute{
			"GET " + wantURI: {status: http.StatusOK, fixture: "spec/get-send-by-sequence-id.json"},
		})
		if _, err := client.Sends.GetBySequenceID(context.Background(), "a/b c?d"); err != nil {
			t.Fatal(err)
		}
		assertPayoutLookupGet(t, server, wantURI)
	})
}

// sendLookupMethods lists both send lookups with the ValidationError field
// each one reports for an unsafe ID.
var sendLookupMethods = []struct {
	name  string
	field string
	call  func(*SendsService, string) (*Payment, error)
}{
	{"Get", "id", func(s *SendsService, id string) (*Payment, error) {
		return s.Get(context.Background(), id)
	}},
	{"GetBySequenceID", "sequenceId", func(s *SendsService, id string) (*Payment, error) {
		return s.GetBySequenceID(context.Background(), id)
	}},
}

func TestSendsService_GetRejectsUnsafeID(t *testing.T) {
	for _, method := range sendLookupMethods {
		for _, id := range []string{"", ".", ".."} {
			t.Run(method.name+"/"+id, func(t *testing.T) {
				client, server := newFakeServer(t, map[string]fakeRoute{})

				payment, err := method.call(client.Sends, id)
				if payment != nil {
					t.Errorf("payment is not nil, want nil")
				}
				var validationErr *ValidationError
				if !errors.As(err, &validationErr) {
					t.Fatalf("err = %v, want *ValidationError", err)
				}
				if validationErr.Field != method.field {
					t.Errorf("Field = %q, want %q", validationErr.Field, method.field)
				}
				if requests := server.recorded(); len(requests) != 0 {
					t.Errorf("recorded %d requests, want 0", len(requests))
				}
			})
		}
	}
}

// TestSendsService_GetNotFound uses spec/send-not-found.json, which is
// assembled from the per-property examples of the send lookup 404 schema
// (code NotFoundError, message "resource not found"), because the spec has no
// full 404 response example. The sandbox sends code PaymentNotFound on the
// /business/send paths too (recorded in the CD Error codes table).
// IsNotFound is status-based (CD-15), so both codes match it.
func TestSendsService_GetNotFound(t *testing.T) {
	wantURIs := map[string]string{
		"Get":             "/business/send/ba7d68a4-9fab-51f7-b56c-985d335bd709",
		"GetBySequenceID": "/business/send/sequence-id/ba7d68a4-9fab-51f7-b56c-985d335bd709",
	}
	for _, method := range sendLookupMethods {
		t.Run(method.name, func(t *testing.T) {
			wantURI := wantURIs[method.name]
			client, server := newFakeServer(t, map[string]fakeRoute{
				"GET " + wantURI: {status: http.StatusNotFound, fixture: "spec/send-not-found.json"},
			})

			payment, err := method.call(client.Sends, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
			if payment != nil {
				t.Errorf("payment is not nil, want nil")
			}
			if !IsNotFound(err) {
				t.Errorf("IsNotFound(%v) = false, want true", err)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if apiErr.StatusCode != http.StatusNotFound {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusNotFound)
			}
			if apiErr.Code != "NotFoundError" {
				t.Errorf("Code = %q, want %q", apiErr.Code, "NotFoundError")
			}
			assertPayoutLookupGet(t, server, wantURI)
		})
	}
}

// TestSandboxGetSend looks sends up against the sandbox. NotFound probes an
// unknown, well-formed UUID and UnknownSequenceID a sequence ID that was never
// submitted. ByIDAndSequenceID creates a send with Client.Do (not Submit,
// which SND-01 adds) and looks it up both ways at the singular send paths
// without /v2 (CD-20). Each lookup is retried while it misses, because a
// lookup can lag behind the create (D-16). The retry lives only in this test
// (D-06).
func TestSandboxGetSend(t *testing.T) {
	client := sandboxClient(t)

	t.Run("NotFound", func(t *testing.T) {
		_, err := client.Sends.Get(t.Context(), randomReceiveUUID(t))
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			t.Logf("Get unknown ID: StatusCode %d, Code %s", apiErr.StatusCode, apiErr.Code)
		}
		if !IsNotFound(err) {
			t.Fatalf("Get unknown ID: IsNotFound = false, err = %v", err)
		}
	})

	t.Run("UnknownSequenceID", func(t *testing.T) {
		_, err := client.Sends.GetBySequenceID(t.Context(), uniqueSequenceID(t))
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			t.Logf("GetBySequenceID unknown sequence ID: StatusCode %d, Code %s", apiErr.StatusCode, apiErr.Code)
		}
		if !IsNotFound(err) {
			t.Fatalf("GetBySequenceID unknown sequence ID: IsNotFound = false, err = %v", err)
		}
	})

	t.Run("ByIDAndSequenceID", func(t *testing.T) {
		requireSandboxWrite(t)
		var created Payment
		body := sandboxPayoutBody(uniqueSequenceID(t), sandboxPayoutNetwork(t, client))
		if err := client.Do(t.Context(), http.MethodPost, pathSend, body, &created); err != nil {
			t.Fatalf("create send: %v", err)
		}
		t.Logf("created: ID %s, SequenceID %s, Status %s", created.ID, created.SequenceID, created.Status)

		lookups := []struct {
			name   string
			lookup func() (*Payment, error)
		}{
			{"Get", func() (*Payment, error) { return client.Sends.Get(t.Context(), created.ID) }},
			{"GetBySequenceID", func() (*Payment, error) {
				return client.Sends.GetBySequenceID(t.Context(), created.SequenceID)
			}},
		}
		for _, lookup := range lookups {
			payment, err := lookup.lookup()
			for retry := 1; retry <= 5 && IsNotFound(err); retry++ {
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
