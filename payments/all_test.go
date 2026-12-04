package payments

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

// TestPaymentsService_All_AdvancesStartAt serves spec/list-sends.json, a page
// of one payment, for every request, so the walk never ends on its own: the
// test breaks after 3 payments and checks that startAt advanced by one item
// per page and that no fourth request went out.
func TestPaymentsService_All_AdvancesStartAt(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/payments/": {Status: http.StatusOK, Fixture: "spec/list-sends.json"},
	})

	var ids []string
	for payment, err := range NewService(client).All(context.Background(), ListParams{PerPage: 1}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, payment.ID)
		if len(ids) == 3 {
			break
		}
	}

	for i, id := range ids {
		if id != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
			t.Errorf("payment %d ID = %q, want %q", i, id, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
		}
	}
	assertAllGets(t, server,
		"/business/payments/?perPage=1",
		"/business/payments/?perPage=1&startAt=1",
		"/business/payments/?perPage=1&startAt=2",
	)
}

// TestPaymentsService_All_EmptyPageEndsWalk serves the sandbox response to a
// startAt past the end of a window (CD-57).
func TestPaymentsService_All_EmptyPageEndsWalk(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/payments/": {Status: http.StatusOK, Fixture: "sandbox/list-payments-empty.json"},
	})

	count := 0
	for _, err := range NewService(client).All(context.Background(), ListParams{}) {
		if err != nil {
			t.Fatal(err)
		}
		count++
	}

	if count != 0 {
		t.Errorf("yielded %d payments, want 0", count)
	}
	assertAllGets(t, server, "/business/payments/")
}

func TestPaymentsService_All_APIError(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/payments/": {Status: http.StatusBadRequest},
	})

	var errs []error
	for payment, err := range NewService(client).All(context.Background(), ListParams{}) {
		if err == nil {
			t.Fatalf("yielded payment ID=%q, want only an error", payment.ID)
		}
		if payment.ID != "" {
			t.Errorf("payment with the error has ID %q, want the zero value", payment.ID)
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
	assertAllGets(t, server, "/business/payments/")
}

// TestSandboxAllPayments walks a fixed 30-day window, ascending by createdAt,
// and checks that All yields the payments of one List call over the same
// window exactly once each and in order (CD-13, CD-57).
func TestSandboxAllPayments(t *testing.T) {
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

	sandboxtest.CheckOffsetWalk(t, reference, func(perPage int) iter.Seq2[shared.Payment, error] {
		params.PerPage = perPage
		return service.All(t.Context(), params)
	}, func(payment shared.Payment) string { return payment.ID })
}
