package sends

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/payments"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// TestSendsService_List serves spec/list-sends.json, the payments envelope of
// the /business/sends/ list with its single spec example item. Only the exact
// list route is registered, so /business/sends and /business/sends/{id} fail
// at the fake server.
func TestSendsService_List(t *testing.T) {
	const wantURI = "/business/sends/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/sends/": {Status: http.StatusOK, Fixture: "spec/list-sends.json"},
	})

	sends, err := NewService(client).List(context.Background(), payments.ListParams{})
	if err != nil {
		t.Fatal(err)
	}

	if len(sends) != 1 {
		t.Fatalf("got %d sends, want 1", len(sends))
	}
	if sends[0].ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", sends[0].ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if sends[0].Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", sends[0].Status, shared.StatusComplete)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestSendsService_ListNeverHitsCustodyRoute(t *testing.T) {
	const wantURI = "/business/sends/?perPage=20&startAt=1"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/sends/": {Status: http.StatusOK, Fixture: "spec/list-sends.json"},
	})

	if _, err := NewService(client).List(context.Background(), payments.ListParams{StartAt: 1, PerPage: 20}); err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
	path, _, _ := strings.Cut(requests[0].RequestURI, "?")
	if path != "/business/sends/" {
		t.Errorf("path = %q, want exactly /business/sends/ with no segment after the slash", path)
	}
}

func TestSendsService_ListEncodesEveryFilter(t *testing.T) {
	const wantURI = "/business/sends/?endDate=2026-04-30T23%3A59%3A59.500Z&orderBy=asc&perPage=20&rangeBy=updatedAt&sortBy=createdAt&startAt=1&startDate=2026-04-01T00%3A00%3A00.000Z"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/sends/": {Status: http.StatusOK, Fixture: "spec/list-sends.json"},
	})

	_, err := NewService(client).List(context.Background(), payments.ListParams{
		StartDate: time.Date(2026, 4, 1, 1, 0, 0, 0, time.FixedZone("WAT", 3600)),
		EndDate:   time.Date(2026, 4, 30, 23, 59, 59, 500_000_000, time.UTC),
		StartAt:   1,
		PerPage:   20,
		RangeBy:   shared.DateFieldUpdatedAt,
		SortBy:    shared.DateFieldCreatedAt,
		OrderBy:   shared.SortOrderAsc,
	})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestSendsService_ListEmptyBody(t *testing.T) {
	const wantURI = "/business/sends/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/sends/": {Status: http.StatusOK},
	})

	sends, err := NewService(client).List(context.Background(), payments.ListParams{})
	if err != nil {
		t.Fatal(err)
	}

	if sends != nil {
		t.Errorf("got %d sends, want a nil slice", len(sends))
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestSendsService_ListAPIError(t *testing.T) {
	const wantURI = "/business/sends/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/sends/": {Status: http.StatusBadRequest},
	})

	sends, err := NewService(client).List(context.Background(), payments.ListParams{})
	if sends != nil {
		t.Errorf("got %d sends, want a nil slice", len(sends))
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Fatal("errors.As(err, *APIError) = false, want true")
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

// TestSandboxListSends creates a send with Submit, then lists sends in a
// window around now until the send appears, retrying for read-after-write lag.
// It logs only the created ID and the final count.
func TestSandboxListSends(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	created, err := NewService(client).Submit(t.Context(), sandboxSubmitParams(t, client))
	if err != nil {
		t.Fatalf("Submit: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("created send ID=%s", created.ID)

	now := time.Now()
	params := payments.ListParams{StartDate: now.Add(-time.Hour), EndDate: now.Add(time.Minute), PerPage: 100}
	isCreated := func(payment shared.Payment) bool { return payment.ID == created.ID }
	var sends []shared.Payment
	for attempt := range 5 {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}
		sends, err = NewService(client).List(t.Context(), params)
		if err != nil {
			t.Fatalf("List: %s", sandboxtest.ErrorSummary(err))
		}
		if slices.ContainsFunc(sends, isCreated) {
			break
		}
	}
	if !slices.ContainsFunc(sends, isCreated) {
		t.Fatalf("send ID=%s not listed after 5 attempts", created.ID)
	}
	t.Logf("count=%d", len(sends))
}
