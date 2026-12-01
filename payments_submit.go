package yellowcard

import "context"

// submit validates params and posts them to the core's basePath, returning
// the created payout. Nothing is sent when Validate fails.
func (c payoutCore) submit(ctx context.Context, params PaymentSubmitParams) (*Payment, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var payment Payment
	if err := c.client.post(ctx, c.basePath, params, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}

// Submit creates a payout in the Africa shape (CD-28) with
// POST /business/payments and returns the created payout (201, status
// created).
//
// Submit calls params.Validate first and returns its error without sending a
// request. A non-2xx response returns *APIError. SequenceID is the caller's
// idempotency key: the SDK never generates or changes it, never deduplicates
// and never retries. After a timeout or a 5xx, look the payout up by its
// sequence ID before resubmitting, because the first request may have created
// it.
// https://sandbox.api.yellowcard.io/business/payments
func (s *PaymentsService) Submit(ctx context.Context, params PaymentSubmitParams) (*Payment, error) {
	return s.core.submit(ctx, params)
}
