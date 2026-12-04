package payments

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Submit creates a payout in the Africa shape (CD-28) with
// POST /business/payments and returns the created payout (201, status
// created).
//
// Submit calls params.Validate first and returns its error without sending a
// request. A non-2xx response returns *shared.APIError. SequenceID is the
// caller's idempotency key: the SDK never generates or changes it, never
// deduplicates and never retries. After a timeout or a 5xx, look the payout up
// by its sequence ID before resubmitting, because the first request may have
// created it.
// https://sandbox.api.yellowcard.io/business/payments
func (s *Service) Submit(ctx context.Context, params SubmitParams) (*shared.Payment, error) {
	return s.core.Submit(ctx, params)
}
