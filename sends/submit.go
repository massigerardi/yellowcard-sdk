package sends

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/payments"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Submit creates a send in the Africa shape (CD-28) with POST /business/send
// and returns the created payout (201, status created). These are the fiat
// sends of the Sends docs section, not custody sends (POST /business/sends,
// CD-37).
//
// Submit takes the same payments.SubmitParams as payments.Service.Submit and
// calls params.Validate first, so the same rules apply, and returns its error
// without sending a request. A non-2xx response returns *shared.APIError.
// SequenceID is the caller's idempotency key: the SDK never generates or
// changes it, never deduplicates and never retries. After a timeout or a 5xx,
// look the send up by its sequence ID before resubmitting, because the first
// request may have created it.
// https://sandbox.api.yellowcard.io/business/send
func (s *Service) Submit(ctx context.Context, params payments.SubmitParams) (*shared.Payment, error) {
	return s.core.Submit(ctx, params)
}
