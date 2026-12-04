package payments

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Accept approves a payout awaiting approval (submitted without ForceAccept,
// status pending_approval) and releases it for processing. A new payout is
// created for a moment before it reaches pending_approval, and the sandbox
// rejects Accept until then with PaymentInvalidState. It returns the updated
// payment, whose status is whatever the server reports next and not
// necessarily complete (the sandbox returned process, CD-44). It sends a POST
// with no body (CD-2). An empty, "." or ".." id returns a
// *shared.ValidationError and sends no request. A payout in the wrong state
// gives an error for which shared.IsInvalidState is true, and one past its
// ExpiresAt may give shared.IsExpired (CD-15). Retrying Accept after a lost
// response can return PaymentInvalidState even though the first call
// succeeded, so look the payout up before treating that error as a failure.
// https://sandbox.api.yellowcard.io/business/payments/{id}/accept
func (s *Service) Accept(ctx context.Context, id string) (*shared.Payment, error) {
	return s.core.PostAction(ctx, id, "accept")
}

// Deny rejects a payout awaiting approval (submitted without ForceAccept,
// status pending_approval), which moves to denied, and returns the updated
// payment. Like Accept, the sandbox rejects it with PaymentInvalidState while
// a new payout is still created. It sends a POST with no body (CD-2). An
// empty, "." or ".." id returns a *shared.ValidationError and sends no
// request. A payout in the wrong state gives an error for which
// shared.IsInvalidState is true, and one past its ExpiresAt may give
// shared.IsExpired (CD-15).
// https://sandbox.api.yellowcard.io/business/payments/{id}/deny
func (s *Service) Deny(ctx context.Context, id string) (*shared.Payment, error) {
	return s.core.PostAction(ctx, id, "deny")
}
