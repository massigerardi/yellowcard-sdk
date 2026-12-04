package request

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// fakeOffsetList serves items in pages of at most perPage from an in-memory
// list, records the query of every call, and returns failure instead of a page
// on the call numbered failOnCall (1-based; 0 never fails).
type fakeOffsetList struct {
	items      []string
	perPage    int
	failOnCall int
	failure    error
	queries    []ListQuery
}

func (f *fakeOffsetList) listPage(_ context.Context, query ListQuery) ([]string, error) {
	f.queries = append(f.queries, query)
	if len(f.queries) == f.failOnCall {
		return nil, f.failure
	}
	start := min(query.StartAt, len(f.items))
	end := min(start+f.perPage, len(f.items))
	return f.items[start:end], nil
}

// startAts returns the StartAt of every recorded query, in order.
func (f *fakeOffsetList) startAts() []int {
	startAts := make([]int, 0, len(f.queries))
	for _, query := range f.queries {
		startAts = append(startAts, query.StartAt)
	}
	return startAts
}

func TestAllByOffset_WalksEveryPageUntilEmpty(t *testing.T) {
	list := &fakeOffsetList{items: []string{"a", "b", "c", "d", "e"}, perPage: 2}
	query := ListQuery{
		StartDate: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC),
		PerPage:   3,
		RangeBy:   shared.DateFieldCreatedAt,
		SortBy:    shared.DateFieldUpdatedAt,
		OrderBy:   shared.SortOrderAsc,
	}

	var got []string
	for item, err := range AllByOffset(context.Background(), query, list.listPage) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, item)
	}

	if want := list.items; !slices.Equal(got, want) {
		t.Errorf("items = %v, want %v", got, want)
	}
	if want := []int{0, 2, 4, 5}; !slices.Equal(list.startAts(), want) {
		t.Errorf("StartAt sequence = %v, want %v", list.startAts(), want)
	}
	for i, sent := range list.queries {
		sent.StartAt = 0
		if sent != query {
			t.Errorf("query %d = %+v, want %+v apart from StartAt", i, sent, query)
		}
	}
}

func TestAllByOffset_StartsAtCallerOffset(t *testing.T) {
	list := &fakeOffsetList{items: []string{"a", "b", "c", "d", "e"}, perPage: 2}

	var got []string
	for item, err := range AllByOffset(context.Background(), ListQuery{StartAt: 3}, list.listPage) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, item)
	}

	if want := []string{"d", "e"}; !slices.Equal(got, want) {
		t.Errorf("items = %v, want %v", got, want)
	}
	if want := []int{3, 5}; !slices.Equal(list.startAts(), want) {
		t.Errorf("StartAt sequence = %v, want %v", list.startAts(), want)
	}
}

func TestAllByOffset_NegativeStartAtStartsAtZero(t *testing.T) {
	list := &fakeOffsetList{items: []string{"a", "b", "c"}, perPage: 2}

	var got []string
	for item, err := range AllByOffset(context.Background(), ListQuery{StartAt: -5}, list.listPage) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, item)
	}

	if want := list.items; !slices.Equal(got, want) {
		t.Errorf("items = %v, want %v", got, want)
	}
	if want := []int{0, 2, 3}; !slices.Equal(list.startAts(), want) {
		t.Errorf("StartAt sequence = %v, want %v", list.startAts(), want)
	}
}

func TestAllByOffset_ErrorYieldedOnceAndStops(t *testing.T) {
	failure := &shared.APIError{StatusCode: 500}
	list := &fakeOffsetList{items: []string{"a", "b", "c", "d", "e"}, perPage: 2, failOnCall: 2, failure: failure}

	var items []string
	var errs []error
	for item, err := range AllByOffset(context.Background(), ListQuery{}, list.listPage) {
		if err != nil {
			errs = append(errs, err)
			if item != "" {
				t.Errorf("item with the error = %q, want the zero value", item)
			}
			continue
		}
		items = append(items, item)
	}

	if want := []string{"a", "b"}; !slices.Equal(items, want) {
		t.Errorf("items = %v, want %v", items, want)
	}
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want 1", len(errs))
	}
	if errs[0] != error(failure) {
		t.Errorf("err = %v, want the listPage error unwrapped", errs[0])
	}
	if len(list.queries) != 2 {
		t.Errorf("listPage called %d times, want 2", len(list.queries))
	}
}

func TestAllByOffset_BreakRequestsNoFurtherPage(t *testing.T) {
	list := &fakeOffsetList{items: []string{"a", "b", "c", "d", "e"}, perPage: 2}

	var got []string
	for item, err := range AllByOffset(context.Background(), ListQuery{}, list.listPage) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, item)
		if len(got) == 2 {
			break
		}
	}

	if want := []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("items = %v, want %v", got, want)
	}
	if want := []int{0}; !slices.Equal(list.startAts(), want) {
		t.Errorf("StartAt sequence = %v, want %v", list.startAts(), want)
	}
}

func TestAllByOffset_LazyUntilRanged(t *testing.T) {
	list := &fakeOffsetList{items: []string{"a"}, perPage: 2}

	items := AllByOffset(context.Background(), ListQuery{}, list.listPage)

	if len(list.queries) != 0 {
		t.Errorf("listPage called %d times before ranging, want 0", len(list.queries))
	}
	for _, err := range items {
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(list.queries) != 2 {
		t.Errorf("listPage called %d times, want 2", len(list.queries))
	}
}

func TestAllByOffset_ContextPassedToEveryPage(t *testing.T) {
	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "walk")
	var seen []any
	listPage := func(ctx context.Context, query ListQuery) ([]string, error) {
		seen = append(seen, ctx.Value(contextKey{}))
		if query.StartAt > 0 {
			return nil, nil
		}
		return []string{"a"}, nil
	}

	for _, err := range AllByOffset(ctx, ListQuery{}, listPage) {
		if err != nil {
			t.Fatal(err)
		}
	}

	if want := []any{"walk", "walk"}; !slices.Equal(seen, want) {
		t.Errorf("context values = %v, want %v", seen, want)
	}
}
