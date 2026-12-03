package sandboxtest

import (
	"iter"
	"slices"
	"testing"
)

// ReferencePageSize is the PerPage of the one List call an offset walk test
// takes as its reference.
const ReferencePageSize = 100

// CollectIDs ranges over items and returns the ID of each, in order. It breaks
// after limit IDs when limit is above 0, and fails the test on the first
// error, logging only its ErrorSummary.
func CollectIDs[T any](t *testing.T, items iter.Seq2[T, error], id func(T) string, limit int) []string {
	t.Helper()
	var ids []string
	for item, err := range items {
		if err != nil {
			t.Fatalf("All: %s", ErrorSummary(err))
		}
		ids = append(ids, id(item))
		if len(ids) == limit {
			break
		}
	}
	return ids
}

// DuplicateIDs returns every ID that appears more than once in ids, once each,
// in the order of its second appearance.
func DuplicateIDs(ids []string) []string {
	seen := map[string]int{}
	var duplicates []string
	for _, id := range ids {
		seen[id]++
		if seen[id] == 2 {
			duplicates = append(duplicates, id)
		}
	}
	return duplicates
}

// CheckOffsetWalk compares an offset walk with reference, the result of one
// List call over a fixed window with PerPage ReferencePageSize. It skips when
// reference holds fewer than 3 items, then ranges over all(perPage) with a
// perPage that splits reference into at least 3 pages. When reference is
// shorter than ReferencePageSize, the walk must yield exactly the reference
// IDs in order; otherwise its first ReferencePageSize IDs must match and the
// walk is broken off there. It logs only counts and the duplicate IDs.
func CheckOffsetWalk[T any](t *testing.T, reference []T, all func(perPage int) iter.Seq2[T, error], id func(T) string) {
	t.Helper()
	if len(reference) < 3 {
		t.Skipf("need at least 3 items in the window, got %d; rerun the write sandbox tests to create some", len(reference))
	}
	referenceIDs := make([]string, 0, len(reference))
	for _, item := range reference {
		referenceIDs = append(referenceIDs, id(item))
	}
	perPage := len(referenceIDs) / 3
	limit := 0
	if len(referenceIDs) >= ReferencePageSize {
		limit = ReferencePageSize
	}

	ids := CollectIDs(t, all(perPage), id, limit)

	t.Logf("reference=%d perPage=%d walked=%d", len(referenceIDs), perPage, len(ids))
	if duplicates := DuplicateIDs(ids); len(duplicates) > 0 {
		t.Errorf("walk yielded duplicate IDs %v", duplicates)
	}
	if !slices.Equal(ids, referenceIDs) {
		t.Errorf("walk IDs differ from the reference: got %d IDs, want %d in reference order", len(ids), len(referenceIDs))
	}
}
