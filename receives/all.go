package receives

import (
	"context"
	"iter"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
)

// All ranges over every collection of GET /business/receives/, fetching each
// page with Service.List. Pages are fetched lazily as the caller ranges: the
// next page is requested only after every collection of the previous one has
// been yielded, and breaking out of the loop sends no further request.
//
// The walk starts at params.StartAt, a 0-based item offset (CD-13), and
// advances it by the number of collections each page returned. Every other
// filter, PerPage included, is sent unchanged on every page. The first empty
// page ends the walk (CD-57). Unless both StartDate and EndDate are set, the
// server's 24-hour default window applies (CD-29). Receives created or
// changed during a walk can shift the offsets, so a stable walk sets both
// dates to a fixed window in the past.
//
// The walk stops on the first error, which it yields once (an HTTP error as
// *shared.APIError); it never retries. In the sandbox a startAt near 10000
// returned HTTP 500 (CD-57).
func (s *Service) All(ctx context.Context, params ListParams) iter.Seq2[Collection, error] {
	return request.AllByOffset(ctx, request.ListQuery(params), func(ctx context.Context, page request.ListQuery) ([]Collection, error) {
		return s.List(ctx, ListParams(page))
	})
}
