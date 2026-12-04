package sends

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/payments"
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

// TestSendsService_All_AdvancesStartAt serves spec/list-sends.json, a page
// of one send, for every request, so the walk never ends on its own: the
// test breaks after 3 sends and checks that startAt advanced by one item
// per page and that no fourth request went out.
func TestSendsService_All_AdvancesStartAt(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/sends/": {Status: http.StatusOK, Fixture: "spec/list-sends.json"},
	})

	var ids []string
	for send, err := range NewService(client).All(context.Background(), payments.ListParams{PerPage: 1}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, send.ID)
		if len(ids) == 3 {
			break
		}
	}

	for i, id := range ids {
		if id != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
			t.Errorf("send %d ID = %q, want %q", i, id, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
		}
	}
	assertAllGets(t, server,
		"/business/sends/?perPage=1",
		"/business/sends/?perPage=1&startAt=1",
		"/business/sends/?perPage=1&startAt=2",
	)
}

// TestSendsService_All_EmptyPageEndsWalk serves the sandbox response to a
// startAt past the end of a window (CD-57).
func TestSendsService_All_EmptyPageEndsWalk(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/sends/": {Status: http.StatusOK, Fixture: "sandbox/list-sends-empty.json"},
	})

	count := 0
	for _, err := range NewService(client).All(context.Background(), payments.ListParams{}) {
		if err != nil {
			t.Fatal(err)
		}
		count++
	}

	if count != 0 {
		t.Errorf("yielded %d sends, want 0", count)
	}
	assertAllGets(t, server, "/business/sends/")
}

func TestSendsService_All_APIError(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/sends/": {Status: http.StatusBadRequest},
	})

	var errs []error
	for send, err := range NewService(client).All(context.Background(), payments.ListParams{}) {
		if err == nil {
			t.Fatalf("yielded send ID=%q, want only an error", send.ID)
		}
		if send.ID != "" {
			t.Errorf("send with the error has ID %q, want the zero value", send.ID)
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
	assertAllGets(t, server, "/business/sends/")
}

// TestSandboxAllSends walks a fixed 30-day window, ascending by createdAt,
// and checks that All yields the payouts of one List call over the same
// window exactly once each and in order (CD-13, CD-57).
func TestSandboxAllSends(t *testing.T) {
	service := NewService(sandboxtest.Client(t))
	end := time.Now().Truncate(time.Millisecond)
	params := payments.ListParams{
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

	sandboxtest.CheckOffsetWalk(t, reference, func(perPage int) iter.Seq2[shared.Payment, error] {
		params.PerPage = perPage
		return service.All(t.Context(), params)
	}, func(send shared.Payment) string { return send.ID })
}
