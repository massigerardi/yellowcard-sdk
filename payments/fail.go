package payments

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// FailPendingLiquidity fails a payout stuck in pending_liquidity or
// pending_provider and returns it with status failed. It sends a POST with no
// body (CD-2). An empty, "." or ".." id returns a *shared.ValidationError and
// sends no request. A payout in any other state returns a 400 error with code
// PaymentInvalidState, for which shared.IsInvalidState is true.
// shared.IsValidation is also true for that error, so check
// shared.IsInvalidState before shared.IsValidation (CD-15). The funded sandbox
// never parks a payout, so only the error path is sandbox-verified (CD-45).
// https://sandbox.api.yellowcard.io/business/payments/{id}/fail-pending-liquidity
func (s *Service) FailPendingLiquidity(ctx context.Context, id string) (*shared.Payment, error) {
	return s.core.PostAction(ctx, id, "fail-pending-liquidity")
}
