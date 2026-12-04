package receives

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// assertAllGets checks that the fake server recorded exactly one GET per
// wantURIs entry, in order, with those exact request URIs.
func assertAllGets(t *testing.T, server *fakeserver.Server, wantURIs ...string) {
	t.Helper()
	requests := server.Recorded()
	if len(requests) != len(wantURIs) {
		t.Fatalf("recorded %d requests, want %d", len(requests), len(wantURIs))
	}
	for i, wantURI := range wantURIs {
		if requests[i].Method != http.MethodGet || requests[i].RequestURI != wantURI {
			t.Errorf("request %d = %s %s, want GET %s", i, requests[i].Method, requests[i].RequestURI, wantURI)
		}
	}
}

// TestReceivesService_All_AdvancesStartAt serves spec/list-receives.json, a
// page of one collection, for every request, so the walk never ends on its
// own: the test breaks after 3 collections and checks that startAt advanced by
// one item per page and that no fourth request went out.
func TestReceivesService_All_AdvancesStartAt(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/receives/": {Status: http.StatusOK, Fixture: "spec/list-receives.json"},
	})

	var ids []string
	for collection, err := range NewService(client).All(context.Background(), ListParams{PerPage: 1}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, collection.ID)
		if len(ids) == 3 {
			break
		}
	}

	for i, id := range ids {
		if id != "1239227d-f33a-4d7a-8520-0a0cf41988fb" {
			t.Errorf("collection %d ID = %q, want %q", i, id, "1239227d-f33a-4d7a-8520-0a0cf41988fb")
		}
	}
	assertAllGets(t, server,
		"/business/receives/?perPage=1",
		"/business/receives/?perPage=1&startAt=1",
		"/business/receives/?perPage=1&startAt=2",
	)
}

// TestReceivesService_All_EmptyPageEndsWalk serves the sandbox response to a
// startAt past the end of a window (CD-57).
func TestReceivesService_All_EmptyPageEndsWalk(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/receives/": {Status: http.StatusOK, Fixture: "sandbox/list-receives-empty.json"},
	})

	count := 0
	for _, err := range NewService(client).All(context.Background(), ListParams{}) {
		if err != nil {
			t.Fatal(err)
		}
		count++
	}

	if count != 0 {
		t.Errorf("yielded %d collections, want 0", count)
	}
	assertAllGets(t, server, "/business/receives/")
}

func TestReceivesService_All_APIError(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/receives/": {Status: http.StatusBadRequest},
	})

	var errs []error
	for collection, err := range NewService(client).All(context.Background(), ListParams{}) {
		if err == nil {
			t.Fatalf("yielded collection ID=%q, want only an error", collection.ID)
		}
		if collection.ID != "" {
			t.Errorf("collection with the error has ID %q, want the zero value", collection.ID)
		}
		errs = append(errs, err)
	}

	if len(errs) != 1 {
		t.Fatalf("yielded %d errors, want 1", len(errs))
	}
	var apiErr *shared.APIError
	if !errors.As(errs[0], &apiErr) {
		t.Fatal("errors.As(err, *APIError) = false, want true")
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	assertAllGets(t, server, "/business/receives/")
}

// TestSandboxAllReceives walks a fixed 30-day window, ascending by createdAt,
// and checks that All yields the collections of one List call over the same
// window exactly once each and in order (CD-13, CD-57).
func TestSandboxAllReceives(t *testing.T) {
	service := NewService(sandboxtest.Client(t))
	end := time.Now().Truncate(time.Millisecond)
	params := ListParams{
		StartDate: end.AddDate(0, 0, -30),
		EndDate:   end,
		PerPage:   sandboxtest.ReferencePageSize,
		RangeBy:   shared.DateFieldCreatedAt,
		SortBy:    shared.DateFieldCreatedAt,
		OrderBy:   shared.SortOrderAsc,
	}
	reference, err := service.List(t.Context(), params)
	if err != nil {
		t.Fatalf("List: %s", sandboxtest.ErrorSummary(err))
	}

	sandboxtest.CheckOffsetWalk(t, reference, func(perPage int) iter.Seq2[Collection, error] {
		params.PerPage = perPage
		return service.All(t.Context(), params)
	}, func(collection Collection) string { return collection.ID })
}
