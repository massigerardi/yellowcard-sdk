package yellowcard

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// TestReceivesService_List serves spec/list-receives.json: the collections
// envelope key comes from the 200 schema of reference/list-receives.md, which
// has no envelope example, and its single item is that schema's
// collections.items.example copied verbatim.
func TestReceivesService_List(t *testing.T) {
	const wantURI = "/business/receives/"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET /business/receives/": {status: http.StatusOK, fixture: "spec/list-receives.json"},
	})

	collections, err := client.Receives.List(context.Background(), ReceiveListParams{})
	if err != nil {
		t.Fatal(err)
	}

	if len(collections) != 1 {
		t.Fatalf("got %d collections, want 1", len(collections))
	}
	if collections[0].ID != "1239227d-f33a-4d7a-8520-0a0cf41988fb" {
		t.Errorf("ID = %q, want %q", collections[0].ID, "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	}
	if collections[0].Status != StatusPending {
		t.Errorf("Status = %q, want %q", collections[0].Status, StatusPending)
	}
	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestReceivesService_ListEncodesEveryFilter(t *testing.T) {
	const wantURI = "/business/receives/?endDate=2026-04-13T00%3A00%3A00.000Z&orderBy=asc&perPage=10&rangeBy=updatedAt&sortBy=createdAt&startAt=11&startDate=2026-04-12T10%3A02%3A11.500Z"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET /business/receives/": {status: http.StatusOK, fixture: "spec/list-receives.json"},
	})

	_, err := client.Receives.List(context.Background(), ReceiveListParams{
		StartDate: time.Date(2026, 4, 12, 11, 2, 11, 500_000_000, time.FixedZone("WAT", 3600)),
		EndDate:   time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC),
		StartAt:   11,
		PerPage:   10,
		RangeBy:   DateFieldUpdatedAt,
		SortBy:    DateFieldCreatedAt,
		OrderBy:   SortOrderAsc,
	})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestReceivesService_ListOmitsZeroFilters(t *testing.T) {
	sameDate := time.Date(2026, 4, 12, 10, 2, 11, 0, time.UTC)
	tests := []struct {
		name    string
		params  ReceiveListParams
		wantURI string
	}{
		{"StartAt 0", ReceiveListParams{StartAt: 0}, "/business/receives/"},
		{"StartAt 1", ReceiveListParams{StartAt: 1}, "/business/receives/?startAt=1"},
		{"PerPage 0", ReceiveListParams{PerPage: 0}, "/business/receives/"},
		{
			"equal dates",
			ReceiveListParams{StartDate: sameDate, EndDate: sameDate},
			"/business/receives/?endDate=2026-04-12T10%3A02%3A11.000Z&startDate=2026-04-12T10%3A02%3A11.000Z",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newFakeServer(t, map[string]fakeRoute{
				"GET /business/receives/": {status: http.StatusOK, fixture: "spec/list-receives.json"},
			})

			if _, err := client.Receives.List(context.Background(), tt.params); err != nil {
				t.Fatal(err)
			}

			requests := server.recorded()
			if len(requests) != 1 {
				t.Fatalf("recorded %d requests, want 1", len(requests))
			}
			if requests[0].Method != http.MethodGet || requests[0].RequestURI != tt.wantURI {
				t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, tt.wantURI)
			}
		})
	}
}

func TestReceivesService_ListEmptyBody(t *testing.T) {
	const wantURI = "/business/receives/"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET /business/receives/": {status: http.StatusOK},
	})

	collections, err := client.Receives.List(context.Background(), ReceiveListParams{})
	if err != nil {
		t.Fatal(err)
	}

	if collections != nil {
		t.Errorf("got %d collections, want a nil slice", len(collections))
	}
	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestReceivesService_ListAPIError(t *testing.T) {
	const wantURI = "/business/receives/"
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET /business/receives/": {status: http.StatusUnauthorized},
	})

	collections, err := client.Receives.List(context.Background(), ReceiveListParams{})
	if collections != nil {
		t.Errorf("got %d collections, want a nil slice", len(collections))
	}
	if !IsUnauthorized(err) {
		t.Error("IsUnauthorized(err) = false, want true")
	}
	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}
