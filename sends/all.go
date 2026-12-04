package sends

import (
	"context"
	"iter"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/payments"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// All ranges over every payout of GET /business/sends/, the list of
// Service.List, fetching pages lazily as the caller ranges: the next page is
// requested only after every payout of the previous one has been yielded, and
// breaking out of the loop sends no further request. It takes the same
// payments.ListParams as payments.Service.All and walks the list the same way.
//
// The walk starts at params.StartAt, a 0-based item offset (CD-13), and
// advances it by the number of payouts each page returned. Every other
// filter, PerPage included, is sent unchanged on every page. The first empty
// page ends the walk (CD-57). Unless both StartDate and EndDate are set, the
// server's 24-hour default window applies (CD-29). Payouts created or changed
// during a walk can shift the offsets, so a stable walk sets both dates to a
// fixed window in the past.
//
// The walk stops on the first error, which it yields once (an HTTP error as
// *shared.APIError); it never retries. In the sandbox a startAt near 10000
// returned HTTP 500 (CD-57).
func (s *Service) All(ctx context.Context, params payments.ListParams) iter.Seq2[shared.Payment, error] {
	return s.core.All(ctx, request.ListQuery(params))
}
