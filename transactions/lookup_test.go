package transactions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

const specSendURI = "/business/sends/c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34"

func TestTransactionsService_GetSend(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + specSendURI: {Status: http.StatusOK, Fixture: "spec/get-custody-send.json"},
	})

	transaction, err := NewService(client).GetSend(context.Background(), "c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34")
	if err != nil {
		t.Fatal(err)
	}
	assertSendGet(t, server, specSendURI)
	assertSpecTransaction(t, transaction)
}

func TestTransactionsService_GetSend_BySequenceID(t *testing.T) {
	const wantURI = "/business/sends/send-2026-000123"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-custody-send.json"},
	})

	transaction, err := NewService(client).GetSend(context.Background(), "send-2026-000123")
	if err != nil {
		t.Fatal(err)
	}
	assertSendGet(t, server, wantURI)
	assertSpecTransaction(t, transaction)
}

// TestTransactionsService_GetSend_JSONTagsMatchSpec compares the fixture's
// keys with the CustodyTransaction json tags exactly, since encoding/json
// matches keys case-insensitively. The spec gives error and travelRuleData no
// example.
func TestTransactionsService_GetSend_JSONTagsMatchSpec(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-custody-send.json"))
	if err != nil {
		t.Fatal(err)
	}
	var transaction map[string]any
	if err := json.Unmarshal(data, &transaction); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[shared.CustodyTransaction](), transaction, "",
		map[string]bool{"Error": true, "TravelRuleData": true})
}

func TestTransactionsService_GetSend_EscapesID(t *testing.T) {
	const wantURI = "/business/sends/a%2Fb%20c%3Fd"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-custody-send.json"},
	})
	if _, err := NewService(client).GetSend(context.Background(), "a/b c?d"); err != nil {
		t.Fatal(err)
	}
	assertSendGet(t, server, wantURI)
}

func TestTransactionsService_GetSend_RejectsUnsafeID(t *testing.T) {
	for _, id := range []string{"", ".", ".."} {
		t.Run(id, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{})

			transaction, err := NewService(client).GetSend(context.Background(), id)
			if transaction != nil {
				t.Errorf("transaction = %+v, want nil", transaction)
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
		})
	}
}

// TestTransactionsService_GetSend_NotFound uses a status-only route: the spec
// documents no 404 for Get Transaction by ID (CD-37, as CD-36 for vaults).
func TestTransactionsService_GetSend_NotFound(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + specSendURI: {Status: http.StatusNotFound},
	})

	transaction, err := NewService(client).GetSend(context.Background(), "c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34")
	if !shared.IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if transaction != nil {
		t.Errorf("transaction = %+v, want nil", transaction)
	}
	assertSendGet(t, server, specSendURI)
}

// assertSendGet checks that server recorded exactly one GET, at wantURI.
func assertSendGet(t *testing.T, server *fakeserver.Server, wantURI string) {
	t.Helper()
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

// TestSandboxGetCustodySend gets custody sends against the sandbox. NotFound
// probes an unknown, well-formed UUID (CD-37). ByIDAndSequenceID creates a
// small INTERNAL send between the first two listed vaults (CD-39, CD-53) and
// looks it up by ID and by sequence ID on the same path. Each lookup is
// retried while it misses, because a lookup can lag behind the create
// (D-16). The retry lives only in this test. The sandbox does not resolve a
// sequence ID on this path, so a sequence-ID lookup that still misses skips
// with CD-37 as the recorded reason, and is still asserted on any success.
// It never logs PartnerID or TravelRuleData.
func TestSandboxGetCustodySend(t *testing.T) {
	client := sandboxtest.Client(t)

	t.Run("NotFound", func(t *testing.T) {
		_, err := NewService(client).GetSend(t.Context(), sandboxtest.RandomReceiveUUID(t))
		var apiErr *shared.APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("GetSend unknown ID: err = %v, want a *shared.APIError", err)
		}
		t.Logf("GetSend unknown ID: %s", sandboxtest.ErrorSummary(err))
		if !shared.IsNotFound(err) {
			t.Fatalf("GetSend unknown ID: IsNotFound = false, want true")
		}
	})

	t.Run("ByIDAndSequenceID", func(t *testing.T) {
		sandboxtest.RequireWrite(t)
		sourceVaultID, destinationVaultID := sandboxVaultPair(t, client)
		created, err := NewService(client).CreateSend(t.Context(), CustodySendCreateParams{
			Token:       "USDT_TRC20",
			Amount:      amount("1"),
			Destination: CustodyDestination{Type: shared.CustodyDestinationTypeInternal, VaultID: destinationVaultID},
			VaultID:     sourceVaultID,
			SequenceID:  sandboxtest.UniqueSequenceID(t),
			EndUserID:   sandboxtest.RandomReceiveUUID(t),
		})
		if err != nil {
			t.Fatalf("CreateSend: %s", sandboxtest.ErrorSummary(err))
		}
		t.Logf("created: ID %s, SequenceID %s, Status %s", created.ID, created.SequenceID, created.Status)

		for _, lookup := range []struct {
			name, id   string
			bySequence bool
		}{
			{"GetSend by ID", created.ID, false},
			{"GetSend by sequence ID", created.SequenceID, true},
		} {
			transaction, err := NewService(client).GetSend(t.Context(), lookup.id)
			for retry := 1; retry <= 5 && shared.IsNotFound(err); retry++ {
				t.Logf("%s: not found, retry %d of 5 in 1s", lookup.name, retry)
				time.Sleep(time.Second)
				transaction, err = NewService(client).GetSend(t.Context(), lookup.id)
			}
			if lookup.bySequence && shared.IsNotFound(err) {
				t.Skipf("sandbox test: %s: %s after 5 retries; the sandbox does not resolve a custody send by its sequence ID (CD-37)",
					lookup.name, sandboxtest.ErrorSummary(err))
			}
			if err != nil {
				t.Fatalf("%s: %s", lookup.name, sandboxtest.ErrorSummary(err))
			}
			t.Logf("%s: ID %s, SequenceID %s, Status %s", lookup.name, transaction.ID, transaction.SequenceID, transaction.Status)
			if transaction.ID != created.ID {
				t.Errorf("%s: ID = %q, want %q", lookup.name, transaction.ID, created.ID)
			}
			if transaction.SequenceID != created.SequenceID {
				t.Errorf("%s: SequenceID = %q, want %q", lookup.name, transaction.SequenceID, created.SequenceID)
			}
			if transaction.DestinationType != shared.CustodyDestinationTypeInternal {
				t.Errorf("%s: DestinationType = %q, want %q", lookup.name, transaction.DestinationType, shared.CustodyDestinationTypeInternal)
			}
		}
	})
}
