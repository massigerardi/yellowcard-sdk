package yellowcard

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

func TestReceivesService_Get(t *testing.T) {
	const wantURI = "/business/receive/1239227d-f33a-4d7a-8520-0a0cf41988fb"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET " + wantURI: {status: http.StatusOK, fixture: "spec/get-receive.json"},
	})

	collection, err := client.Receives.Get(context.Background(), "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	if err != nil {
		t.Fatal(err)
	}

	if collection.ID != "1239227d-f33a-4d7a-8520-0a0cf41988fb" {
		t.Errorf("ID = %q, want %q", collection.ID, "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	}
	if collection.SequenceID != "PAYIN-2026-00088" {
		t.Errorf("SequenceID = %q, want %q", collection.SequenceID, "PAYIN-2026-00088")
	}
	if collection.Status != StatusPending {
		t.Errorf("Status = %q, want %q", collection.Status, StatusPending)
	}
	assertReceiveLookupGet(t, server, wantURI)
}

func TestReceivesService_GetBySequenceID(t *testing.T) {
	const wantURI = "/business/receive/sequence-id/PAYIN-2026-00088"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET " + wantURI: {status: http.StatusOK, fixture: "spec/get-receive-by-sequence-id.json"},
	})

	collection, err := client.Receives.GetBySequenceID(context.Background(), "PAYIN-2026-00088")
	if err != nil {
		t.Fatal(err)
	}

	if collection.ID != "1239227d-f33a-4d7a-8520-0a0cf41988fb" {
		t.Errorf("ID = %q, want %q", collection.ID, "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	}
	assertReceiveLookupGet(t, server, wantURI)
}

func TestReceivesService_GetEscapesSegments(t *testing.T) {
	t.Run("Get", func(t *testing.T) {
		const wantURI = "/business/receive/a%2Fb%20c%3Fd"
		client, server := newFakeServer(t, map[string]fakeRoute{
			"GET " + wantURI: {status: http.StatusOK, fixture: "spec/get-receive.json"},
		})
		if _, err := client.Receives.Get(context.Background(), "a/b c?d"); err != nil {
			t.Fatal(err)
		}
		assertReceiveLookupGet(t, server, wantURI)
	})
	t.Run("GetBySequenceID", func(t *testing.T) {
		const wantURI = "/business/receive/sequence-id/a%2Fb%20c%3Fd"
		client, server := newFakeServer(t, map[string]fakeRoute{
			"GET " + wantURI: {status: http.StatusOK, fixture: "spec/get-receive-by-sequence-id.json"},
		})
		if _, err := client.Receives.GetBySequenceID(context.Background(), "a/b c?d"); err != nil {
			t.Fatal(err)
		}
		assertReceiveLookupGet(t, server, wantURI)
	})
}

func TestReceivesService_GetRejectsUnsafeID(t *testing.T) {
	methods := []struct {
		name  string
		field string
		call  func(*ReceivesService, string) (*Collection, error)
	}{
		{"Get", "id", func(s *ReceivesService, id string) (*Collection, error) {
			return s.Get(context.Background(), id)
		}},
		{"GetBySequenceID", "sequenceId", func(s *ReceivesService, id string) (*Collection, error) {
			return s.GetBySequenceID(context.Background(), id)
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

// TestReceivesService_GetNotFound uses spec/receive-not-found.json, which is
// assembled from the per-property examples of the get-receive 404 schema
// (code NotFoundError, message "resource not found"), because the spec has no
// full 404 response example. The sandbox sends code CollectionNotFoundError
// instead (2026-11-30, recorded in the CD Error codes table). IsNotFound is
// status-based (CD-15), so both codes match it.
func TestReceivesService_GetNotFound(t *testing.T) {
	const wantURI = "/business/receive/1239227d-f33a-4d7a-8520-0a0cf41988fb"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET " + wantURI: {status: http.StatusNotFound, fixture: "spec/receive-not-found.json"},
	})

	collection, err := client.Receives.Get(context.Background(), "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	if collection != nil {
		t.Errorf("collection is not nil, want nil")
	}
	if !IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}
	if apiErr.Code != "NotFoundError" {
		t.Errorf("Code = %q, want %q", apiErr.Code, "NotFoundError")
	}
	assertReceiveLookupGet(t, server, wantURI)
}

// assertReceiveLookupGet checks that server recorded exactly one GET, at wantURI.
func assertReceiveLookupGet(t *testing.T, server *fakeServer, wantURI string) {
	t.Helper()
	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

// randomReceiveUUID returns a random version 4 UUID in lowercase 8-4-4-4-12
// form, for a not-found probe that the API accepts as a well-formed ID.
func randomReceiveUUID(t *testing.T) string {
	t.Helper()
	var uuid [16]byte
	if _, err := rand.Read(uuid[:]); err != nil {
		t.Fatal(err)
	}
	uuid[6] = uuid[6]&0x0f | 0x40
	uuid[8] = uuid[8]&0x3f | 0x80
	hexDigits := hex.EncodeToString(uuid[:])
	return hexDigits[0:8] + "-" + hexDigits[8:12] + "-" + hexDigits[12:16] + "-" + hexDigits[16:20] + "-" + hexDigits[20:32]
}

func TestRandomReceiveUUID_IsVersion4(t *testing.T) {
	uuidPattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first := randomReceiveUUID(t)
	second := randomReceiveUUID(t)
	for _, uuid := range []string{first, second} {
		if len(uuid) != 36 {
			t.Errorf("len(%q) = %d, want 36", uuid, len(uuid))
		}
		if !uuidPattern.MatchString(uuid) {
			t.Errorf("%q is not a lowercase version 4 UUID", uuid)
		}
	}
	if first == second {
		t.Errorf("two calls both returned %q, want different values", first)
	}
}

// TestSandboxGetReceive looks receives up against the sandbox. NotFound probes
// an unknown, well-formed UUID (a non-UUID ID gets a 400, not a 404).
// ByIDAndSequenceID creates a receive with Client.Do and looks it up both ways,
// checking the lowercase status (CD-10) and the paths without /v2 (CD-20).
func TestSandboxGetReceive(t *testing.T) {
	client := sandboxClient(t)

	t.Run("NotFound", func(t *testing.T) {
		_, err := client.Receives.Get(t.Context(), randomReceiveUUID(t))
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			t.Logf("Get unknown ID: StatusCode %d, Code %s", apiErr.StatusCode, apiErr.Code)
		}
		if !IsNotFound(err) {
			t.Fatalf("Get unknown ID: IsNotFound = false, err = %v", err)
		}
	})

	t.Run("ByIDAndSequenceID", func(t *testing.T) {
		requireSandboxWrite(t)
		var created Collection
		body := sandboxReceiveBody(uniqueSequenceID(t), "Ada Okafor")
		if err := client.Do(t.Context(), http.MethodPost, "/business/receive", body, &created); err != nil {
			t.Fatalf("create receive: %v", err)
		}

		byID, err := client.Receives.Get(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		bySequenceID, err := client.Receives.GetBySequenceID(t.Context(), created.SequenceID)
		if err != nil {
			t.Fatalf("GetBySequenceID: %v", err)
		}
		lookups := []struct {
			name       string
			collection *Collection
		}{{"Get", byID}, {"GetBySequenceID", bySequenceID}}
		for _, lookup := range lookups {
			collection := lookup.collection
			t.Logf("%s: ID %s, SequenceID %s, Status %s", lookup.name, collection.ID, collection.SequenceID, collection.Status)
			if collection.ID != created.ID {
				t.Errorf("%s: ID = %q, want %q", lookup.name, collection.ID, created.ID)
			}
			if string(collection.Status) != strings.ToLower(string(collection.Status)) {
				t.Errorf("%s: Status %q is not lowercase (CD-10)", lookup.name, collection.Status)
			}
		}
	})
}
