package payments

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/payouttest"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// TestPaymentsService_List serves spec/list-sends.json: the payments envelope
// key comes from the 200 schema of reference/list-sends.md and
// payments-list.json, which have no envelope example, and its single item is
// that schema's payments.items.example copied verbatim (the same in both
// lists).
func TestPaymentsService_List(t *testing.T) {
	const wantURI = "/business/payments/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/payments/": {Status: http.StatusOK, Fixture: "spec/list-sends.json"},
	})

	payments, err := NewService(client).List(context.Background(), ListParams{})
	if err != nil {
		t.Fatal(err)
	}

	if len(payments) != 1 {
		t.Fatalf("got %d payments, want 1", len(payments))
	}
	if payments[0].ID != "ba7d68a4-9fab-51f7-b56c-985d335bd709" {
		t.Errorf("ID = %q, want %q", payments[0].ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709")
	}
	if payments[0].Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", payments[0].Status, shared.StatusComplete)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestPaymentsService_ListEncodesEveryFilter(t *testing.T) {
	const wantURI = "/business/payments/?endDate=2026-04-30T23%3A59%3A59.500Z&orderBy=asc&perPage=20&rangeBy=updatedAt&sortBy=createdAt&startAt=1&startDate=2026-04-01T00%3A00%3A00.000Z"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/payments/": {Status: http.StatusOK, Fixture: "spec/list-sends.json"},
	})

	_, err := NewService(client).List(context.Background(), ListParams{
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

func TestPaymentsService_ListOmitsZeroFilters(t *testing.T) {
	sameDate := time.Date(2026, 4, 12, 10, 2, 11, 0, time.UTC)
	tests := []struct {
		name    string
		params  ListParams
		wantURI string
	}{
		{"StartAt 0", ListParams{StartAt: 0}, "/business/payments/"},
		{"StartAt 1", ListParams{StartAt: 1}, "/business/payments/?startAt=1"},
		{"PerPage 0", ListParams{PerPage: 0}, "/business/payments/"},
		{
			"equal dates",
			ListParams{StartDate: sameDate, EndDate: sameDate},
			"/business/payments/?endDate=2026-04-12T10%3A02%3A11.000Z&startDate=2026-04-12T10%3A02%3A11.000Z",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{
				"GET /business/payments/": {Status: http.StatusOK, Fixture: "spec/list-sends.json"},
			})

			if _, err := NewService(client).List(context.Background(), tt.params); err != nil {
				t.Fatal(err)
			}

			requests := server.Recorded()
			if len(requests) != 1 {
				t.Fatalf("recorded %d requests, want 1", len(requests))
			}
			if requests[0].Method != http.MethodGet || requests[0].RequestURI != tt.wantURI {
				t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, tt.wantURI)
			}
		})
	}
}

func TestPaymentsService_ListEmptyBody(t *testing.T) {
	const wantURI = "/business/payments/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/payments/": {Status: http.StatusOK},
	})

	payments, err := NewService(client).List(context.Background(), ListParams{})
	if err != nil {
		t.Fatal(err)
	}

	if payments != nil {
		t.Errorf("got %d payments, want a nil slice", len(payments))
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestPaymentsService_ListAPIError(t *testing.T) {
	const wantURI = "/business/payments/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/payments/": {Status: http.StatusBadRequest},
	})

	payments, err := NewService(client).List(context.Background(), ListParams{})
	if payments != nil {
		t.Errorf("got %d payments, want a nil slice", len(payments))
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

// payoutListIDs returns the ID of each payment, in order.
func payoutListIDs(payments []shared.Payment) []string {
	ids := make([]string, 0, len(payments))
	for _, payment := range payments {
		ids = append(ids, payment.ID)
	}
	return ids
}

// TestSandboxListPayments creates a payment and a send with Client.Do, then
// lists payments in a window around now until the payment appears, retrying
// for read-after-write lag. It logs the count and whether the send is listed
// too, for CD-46.
func TestSandboxListPayments(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	network := payouttest.SandboxNetwork(t, client)

	var payment, send shared.Payment
	if err := client.Do(t.Context(), http.MethodPost, pathPayments, payouttest.SandboxBody(sandboxtest.UniqueSequenceID(t), network), &payment); err != nil {
		t.Fatalf("create payment: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("created payment ID=%s", payment.ID)
	if err := client.Do(t.Context(), http.MethodPost, "/business/send", payouttest.SandboxBody(sandboxtest.UniqueSequenceID(t), network), &send); err != nil {
		t.Fatalf("create send: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("created send ID=%s", send.ID)

	now := time.Now()
	params := ListParams{StartDate: now.Add(-time.Hour), EndDate: now.Add(time.Minute), PerPage: 100}
	var ids []string
	for attempt := range 5 {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}
		payments, err := NewService(client).List(t.Context(), params)
		if err != nil {
			t.Fatalf("List: %s", sandboxtest.ErrorSummary(err))
		}
		ids = payoutListIDs(payments)
		if slices.Contains(ids, payment.ID) {
			break
		}
	}
	if !slices.Contains(ids, payment.ID) {
		t.Fatalf("payment ID=%s not listed after 5 attempts", payment.ID)
	}
	t.Logf("count=%d includesSend=%t", len(ids), slices.Contains(ids, send.ID))
}
