package receives

import "context"

// Cancel cancels a receive that is pending or processing. If the payment
// arrives after the cancel, the API triggers a refund. Cancel sends a POST
// with no body (CD-2) and returns the updated collection. A receive in any
// other state returns an error for which shared.IsInvalidState is true (code
// PaymentInvalidState, CD-15). That error is also a 400, so check
// shared.IsInvalidState before shared.IsValidation. An empty, "." or ".." id
// returns a *shared.ValidationError and sends no request.
// https://sandbox.api.yellowcard.io/business/receive/{id}/cancel
func (s *Service) Cancel(ctx context.Context, id string) (*Collection, error) {
	return s.postReceiveAction(ctx, id, "cancel")
}

// Refund refunds a complete receive to the payer. The receive then moves
// through pending_refund, refund_processing and refunded. In the sandbox, put
// sandbox.RefundSuccessMarker in the recipient name. Refund sends a POST with
// no body (CD-2) and returns the updated collection. A receive in any other
// state returns an error for which shared.IsInvalidState is true (code
// PaymentInvalidState, CD-15). That error is also a 400, so check
// shared.IsInvalidState before shared.IsValidation. An empty, "." or ".." id
// returns a *shared.ValidationError and sends no request.
// https://sandbox.api.yellowcard.io/business/receive/{id}/refund
func (s *Service) Refund(ctx context.Context, id string) (*Collection, error) {
	return s.postReceiveAction(ctx, id, "refund")
}
