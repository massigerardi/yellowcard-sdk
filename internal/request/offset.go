package request

import (
	"context"
	"iter"
)

// AllByOffset returns an iterator over every item of an offset-paged list,
// fetching each page with listPage. The first page is requested on the first
// iteration, at query.StartAt (a negative StartAt is treated as 0), and the
// next page only after the caller has consumed every item of the previous
// one. Each next page advances StartAt by the number of items the previous
// page returned, never by PerPage, and every other field of query is sent
// unchanged. The walk ends after the first page with no items (CD-57). An
// error is yielded once, unwrapped, with the zero T, and ends the walk; it is
// never retried. When the caller stops ranging, no further page is requested.
func AllByOffset[T any](ctx context.Context, query ListQuery, listPage func(context.Context, ListQuery) ([]T, error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		page := query
		page.StartAt = max(page.StartAt, 0)
		for {
			items, err := listPage(ctx, page)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			if len(items) == 0 {
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			page.StartAt += len(items)
		}
	}
}
