package sandboxtest

import (
	"slices"
	"testing"
)

func TestCollectIDs_StopsAtLimit(t *testing.T) {
	ranged := 0
	items := func(yield func(string, error) bool) {
		for _, item := range []string{"a", "b", "c"} {
			ranged++
			if !yield(item, nil) {
				return
			}
		}
	}
	identity := func(item string) string { return item }

	if got, want := CollectIDs(t, items, identity, 0), []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("CollectIDs limit 0 = %v, want %v", got, want)
	}
	ranged = 0
	if got, want := CollectIDs(t, items, identity, 2), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("CollectIDs limit 2 = %v, want %v", got, want)
	}
	if ranged != 2 {
		t.Errorf("ranged over %d items with limit 2, want 2", ranged)
	}
}

func TestDuplicateIDs(t *testing.T) {
	if got := DuplicateIDs([]string{"a", "b", "c"}); got != nil {
		t.Errorf("DuplicateIDs = %v, want nil", got)
	}
	if got, want := DuplicateIDs([]string{"a", "b", "a", "c", "a", "b"}), []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("DuplicateIDs = %v, want %v", got, want)
	}
}
