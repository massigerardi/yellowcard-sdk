package receives

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// TestReceivesService_List serves spec/list-receives.json: the collections
// envelope key comes from the 200 schema of reference/list-receives.md, which
// has no envelope example, and its single item is that schema's
// collections.items.example copied verbatim.
func TestReceivesService_List(t *testing.T) {
	const wantURI = "/business/receives/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/receives/": {Status: http.StatusOK, Fixture: "spec/list-receives.json"},
	})

	collections, err := NewService(client).List(context.Background(), ListParams{})
	if err != nil {
		t.Fatal(err)
	}

	if len(collections) != 1 {
		t.Fatalf("got %d collections, want 1", len(collections))
	}
	if collections[0].ID != "1239227d-f33a-4d7a-8520-0a0cf41988fb" {
		t.Errorf("ID = %q, want %q", collections[0].ID, "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	}
	if collections[0].Status != shared.StatusPending {
		t.Errorf("Status = %q, want %q", collections[0].Status, shared.StatusPending)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestReceivesService_ListEncodesEveryFilter(t *testing.T) {
	const wantURI = "/business/receives/?endDate=2026-04-13T00%3A00%3A00.000Z&orderBy=asc&perPage=10&rangeBy=updatedAt&sortBy=createdAt&startAt=11&startDate=2026-04-12T10%3A02%3A11.500Z"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/receives/": {Status: http.StatusOK, Fixture: "spec/list-receives.json"},
	})

	_, err := NewService(client).List(context.Background(), ListParams{
		StartDate: time.Date(2026, 4, 12, 11, 2, 11, 500_000_000, time.FixedZone("WAT", 3600)),
		EndDate:   time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC),
		StartAt:   11,
		PerPage:   10,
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

func TestReceivesService_ListOmitsZeroFilters(t *testing.T) {
	sameDate := time.Date(2026, 4, 12, 10, 2, 11, 0, time.UTC)
	tests := []struct {
		name    string
		params  ListParams
		wantURI string
	}{
		{"StartAt 0", ListParams{StartAt: 0}, "/business/receives/"},
		{"StartAt 1", ListParams{StartAt: 1}, "/business/receives/?startAt=1"},
		{"PerPage 0", ListParams{PerPage: 0}, "/business/receives/"},
		{
			"equal dates",
			ListParams{StartDate: sameDate, EndDate: sameDate},
			"/business/receives/?endDate=2026-04-12T10%3A02%3A11.000Z&startDate=2026-04-12T10%3A02%3A11.000Z",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{
				"GET /business/receives/": {Status: http.StatusOK, Fixture: "spec/list-receives.json"},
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

func TestReceivesService_ListEmptyBody(t *testing.T) {
	const wantURI = "/business/receives/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/receives/": {Status: http.StatusOK},
	})

	collections, err := NewService(client).List(context.Background(), ListParams{})
	if err != nil {
		t.Fatal(err)
	}

	if collections != nil {
		t.Errorf("got %d collections, want a nil slice", len(collections))
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestReceivesService_ListAPIError(t *testing.T) {
	const wantURI = "/business/receives/"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/receives/": {Status: http.StatusUnauthorized},
	})

	collections, err := NewService(client).List(context.Background(), ListParams{})
	if collections != nil {
		t.Errorf("got %d collections, want a nil slice", len(collections))
	}
	if !shared.IsUnauthorized(err) {
		t.Error("IsUnauthorized(err) = false, want true")
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}
