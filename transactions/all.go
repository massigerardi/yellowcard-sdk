package transactions

import (
	"context"
	"iter"

	"github.com/ambulando/yellowcard-sdk/shared"
)

// All ranges over every custody transaction of GET /business/transactions,
// fetching each page with Service.List. Pages are fetched lazily as the
// caller ranges: the next page is requested only after every transaction of
// the previous one has been yielded, and breaking out of the loop sends no
// further request.
//
// The first request sends params.Cursor. Each next request sends the previous
// page's Pagination.NextCursor as Cursor, with every other filter unchanged.
// The first page with an empty NextCursor ends the walk (CD-38, CD-57).
//
// The walk stops on the first error, which it yields once (an HTTP error as
// *shared.APIError); it never retries.
func (s *Service) All(ctx context.Context, params CustodyTransactionListParams) iter.Seq2[shared.CustodyTransaction, error] {
	return func(yield func(shared.CustodyTransaction, error) bool) {
		page := params
		for {
			result, err := s.List(ctx, page)
			if err != nil {
				yield(shared.CustodyTransaction{}, err)
				return
			}
			for _, transaction := range result.Transactions {
				if !yield(transaction, nil) {
					return
				}
			}
			if result.Pagination.NextCursor == "" {
				return
			}
			page.Cursor = result.Pagination.NextCursor
		}
	}
}
