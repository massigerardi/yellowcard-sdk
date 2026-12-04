package payments

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Get looks a payout up by its payment ID. An empty, "." or ".." id returns a
// *shared.ValidationError and sends no request. An unknown ID returns an error
// for which shared.IsNotFound is true: the sandbox sends code PaymentNotFound
// and the spec documents NotFoundError, and both match (CD-15).
// https://sandbox.api.yellowcard.io/business/payments/{id}
func (s *Service) Get(ctx context.Context, id string) (*shared.Payment, error) {
	return s.core.Get(ctx, id)
}

// GetBySequenceID looks a payout up by the sequenceId it was submitted with,
// at a path with no /v2 prefix (CD-20). It is the recovery step after a
// timeout or 5xx on submit: look the payout up before resubmitting. One miss
// straight after a create does not prove the payout does not exist, because
// a lookup can lag behind the create (D-16), so look again after a short
// delay before you conclude it was never created. An empty, "." or ".."
// sequenceID returns a *shared.ValidationError and sends no request. An unknown
// sequenceId returns an error for which shared.IsNotFound is true (CD-15).
// https://sandbox.api.yellowcard.io/business/payments/sequence-id/{id}
func (s *Service) GetBySequenceID(ctx context.Context, sequenceID string) (*shared.Payment, error) {
	return s.core.GetBySequenceID(ctx, sequenceID)
}
