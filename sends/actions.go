package sends

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Accept approves a send awaiting approval (submitted without ForceAccept,
// status pending_approval) and releases it for processing. A new send is
// created for a moment before it reaches pending_approval, and the sandbox
// rejects Accept until then with PaymentInvalidState. It returns the updated
// send, whose status is whatever the server reports next and not necessarily
// complete (the sandbox returned process, CD-44). It sends a POST with no body
// (CD-2). An empty, "." or ".." id returns a *shared.ValidationError and sends
// no request. A send in the wrong state gives an error for which
// shared.IsInvalidState is true, and one past its ExpiresAt may give
// shared.IsExpired (CD-15). Retrying Accept after a lost response can return
// PaymentInvalidState even though the first call succeeded, so look the send
// up before treating that error as a failure.
// https://sandbox.api.yellowcard.io/business/send/{id}/accept
func (s *Service) Accept(ctx context.Context, id string) (*shared.Payment, error) {
	return s.core.PostAction(ctx, id, "accept")
}

// Deny rejects a send awaiting approval (submitted without ForceAccept, status
// pending_approval), which moves to denied, and returns the updated send. Like
// Accept, the sandbox rejects it with PaymentInvalidState while a new send is
// still created. It sends a POST with no body (CD-2). An empty, "." or ".." id
// returns a *shared.ValidationError and sends no request. A send in the wrong
// state gives an error for which shared.IsInvalidState is true, and one past
// its ExpiresAt may give shared.IsExpired (CD-15).
// https://sandbox.api.yellowcard.io/business/send/{id}/deny
func (s *Service) Deny(ctx context.Context, id string) (*shared.Payment, error) {
	return s.core.PostAction(ctx, id, "deny")
}

// FailPendingLiquidity fails a send stuck in pending_liquidity or
// pending_provider and returns it with status failed. It sends a POST with no
// body (CD-2). An empty, "." or ".." id returns a *shared.ValidationError and
// sends no request. A send in any other state returns a 400 error with code
// PaymentInvalidState, for which shared.IsInvalidState is true.
// shared.IsValidation is also true for that error, so check
// shared.IsInvalidState before shared.IsValidation (CD-15). The funded sandbox
// never parks a send, so only the error path is sandbox-verified (CD-45).
// https://sandbox.api.yellowcard.io/business/send/{id}/fail-pending-liquidity
func (s *Service) FailPendingLiquidity(ctx context.Context, id string) (*shared.Payment, error) {
	return s.core.PostAction(ctx, id, "fail-pending-liquidity")
}
