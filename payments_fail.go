package yellowcard

import "context"

// FailPendingLiquidity fails a payout stuck in pending_liquidity or
// pending_provider and returns it with status failed. It sends a POST with no
// body (CD-2). An empty, "." or ".." id returns a *ValidationError and sends
// no request. A payout in any other state returns a 400 error with code
// PaymentInvalidState, for which IsInvalidState is true. IsValidation is also
// true for that error, so check IsInvalidState before IsValidation (CD-15).
// The funded sandbox never parks a payout, so only the error path is
// sandbox-verified (CD-45).
// https://sandbox.api.yellowcard.io/business/payments/{id}/fail-pending-liquidity
func (s *PaymentsService) FailPendingLiquidity(ctx context.Context, id string) (*Payment, error) {
	return s.core.postAction(ctx, id, "fail-pending-liquidity")
}
