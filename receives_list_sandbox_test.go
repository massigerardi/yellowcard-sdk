package yellowcard

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// receiveStartAtVerdict reads the startAt probe of TestSandboxListReceives.
// reference holds the IDs of one ascending list, and pages[n] the IDs returned
// for startAt n with perPage 2, empty when that call failed or returned
// nothing. It returns the first startAt pattern the pages match, or
// "undetermined" (CD-13).
func receiveStartAtVerdict(reference []string, pages map[int][]string) string {
	if len(reference) < 4 {
		return "undetermined"
	}
	first, second, third := reference[0:2], reference[1:3], reference[2:4]
	pageZeroSkipped := len(pages[0]) == 0 || slices.Equal(pages[0], pages[1])
	switch {
	case slices.Equal(pages[0], first) && slices.Equal(pages[1], second) && slices.Equal(pages[2], third):
		return "0-based item offset"
	case slices.Equal(pages[0], first) && slices.Equal(pages[1], third):
		return "0-based page index"
	case pageZeroSkipped && slices.Equal(pages[1], first) && slices.Equal(pages[2], second):
		return "1-based item offset"
	case pageZeroSkipped && slices.Equal(pages[1], first) && slices.Equal(pages[2], third):
		return "1-based page index"
	}
	return "undetermined"
}

func TestReceiveStartAtVerdict(t *testing.T) {
	reference := []string{"r0", "r1", "r2", "r3", "r4"}
	tests := []struct {
		name      string
		reference []string
		pages     map[int][]string
		want      string
	}{
		{"0-based item offset", reference, map[int][]string{0: {"r0", "r1"}, 1: {"r1", "r2"}, 2: {"r2", "r3"}}, "0-based item offset"},
		{"0-based page index", reference, map[int][]string{0: {"r0", "r1"}, 1: {"r2", "r3"}, 2: {"r4"}}, "0-based page index"},
		{"1-based item offset, page 0 empty", reference, map[int][]string{0: nil, 1: {"r0", "r1"}, 2: {"r1", "r2"}}, "1-based item offset"},
		{"1-based item offset, page 0 equals page 1", reference, map[int][]string{0: {"r0", "r1"}, 1: {"r0", "r1"}, 2: {"r1", "r2"}}, "1-based item offset"},
		{"1-based page index, page 0 empty", reference, map[int][]string{1: {"r0", "r1"}, 2: {"r2", "r3"}}, "1-based page index"},
		{"1-based page index, page 0 equals page 1", reference, map[int][]string{0: {"r0", "r1"}, 1: {"r0", "r1"}, 2: {"r2", "r3"}}, "1-based page index"},
		{"short reference", reference[:3], map[int][]string{0: {"r0", "r1"}, 1: {"r1", "r2"}, 2: {"r2", "r3"}}, "undetermined"},
		{"every page empty", reference, map[int][]string{}, "undetermined"},
		{"unrelated pages", reference, map[int][]string{0: {"r3", "r4"}, 1: {"r2", "r3"}, 2: {"r0", "r1"}}, "undetermined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := receiveStartAtVerdict(tt.reference, tt.pages); got != tt.want {
				t.Errorf("receiveStartAtVerdict = %q, want %q", got, tt.want)
			}
		})
	}
}

// receiveListIDs returns the ID of each collection, in order.
func receiveListIDs(collections []Collection) []string {
	ids := make([]string, 0, len(collections))
	for _, collection := range collections {
		ids = append(ids, collection.ID)
	}
	return ids
}

// receiveListErrorSummary describes err for a sandbox log without its
// message: the status code and error code of an *APIError, or the text of
// any other error.
func receiveListErrorSummary(err error) string {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return fmt.Sprintf("HTTP %d %s", apiErr.StatusCode, apiErr.Code)
	}
	return err.Error()
}

// TestSandboxListReceives lists receives in the sandbox. WindowFilter checks
// that the date window filters on createdAt. StartAtProbe pages through a
// fixed window with perPage 2 and startAt 0, 1 and 2, and logs which startAt
// base and unit the pages match, for CD-13.
func TestSandboxListReceives(t *testing.T) {
	client := sandboxClient(t)

	t.Run("WindowFilter", func(t *testing.T) {
		end := time.Now().Truncate(time.Millisecond) // the precision the query sends
		params := ReceiveListParams{
			StartDate: end.Add(-7 * 24 * time.Hour),
			EndDate:   end,
			SortBy:    DateFieldCreatedAt,
			OrderBy:   SortOrderAsc,
		}
		collections, err := client.Receives.List(t.Context(), params)
		if err != nil {
			t.Fatalf("List: %s", receiveListErrorSummary(err))
		}
		t.Logf("count=%d", len(collections))
		for _, collection := range collections {
			createdAt := collection.CreatedAt.Time
			if createdAt.Before(params.StartDate) || createdAt.After(params.EndDate) {
				t.Errorf("ID=%s CreatedAt=%s is outside [%s, %s]", collection.ID, createdAt, params.StartDate, params.EndDate)
			}
		}
	})

	t.Run("StartAtProbe", func(t *testing.T) {
		if os.Getenv("YC_SANDBOX_WRITE") == "1" {
			for range 4 {
				var created Collection
				if err := client.Do(t.Context(), http.MethodPost, "/business/receive", sandboxReceiveBody(uniqueSequenceID(t), "Ada Okafor"), &created); err != nil {
					t.Fatalf("create receive: %s", receiveListErrorSummary(err))
				}
				t.Logf("created ID=%s", created.ID)
			}
		}
		end := time.Now()
		start := end.Add(-7 * 24 * time.Hour)
		params := ReceiveListParams{
			StartDate: start,
			EndDate:   end,
			PerPage:   10,
			RangeBy:   DateFieldCreatedAt,
			SortBy:    DateFieldCreatedAt,
			OrderBy:   SortOrderAsc,
		}
		collections, err := client.Receives.List(t.Context(), params)
		if err != nil {
			t.Fatalf("List: %s", receiveListErrorSummary(err))
		}
		if len(collections) < 4 {
			t.Skip("need at least 4 receives in the window; rerun with YC_SANDBOX_WRITE=1")
		}
		reference := receiveListIDs(collections)
		t.Logf("reference IDs: %s", strings.Join(reference, " "))

		pages := map[int][]string{}
		for startAt := range 3 {
			query := params.values()
			query.Set("perPage", "2")
			query.Set("startAt", strconv.Itoa(startAt))
			var envelope struct {
				Collections []Collection `json:"collections"`
			}
			if err := client.Do(t.Context(), http.MethodGet, pathReceives+"?"+query.Encode(), nil, &envelope); err != nil {
				t.Logf("startAt=%d: %s", startAt, receiveListErrorSummary(err))
				pages[startAt] = nil
				continue
			}
			pages[startAt] = receiveListIDs(envelope.Collections)
			t.Logf("startAt=%d IDs: %s", startAt, strings.Join(pages[startAt], " "))
		}
		t.Logf("startAt verdict: %s", receiveStartAtVerdict(reference, pages))
	})
}
