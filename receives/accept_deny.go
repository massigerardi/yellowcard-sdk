package receives

import "context"

// Accept approves a receive awaiting approval (status pending_approval,
// submitted without ForceAccept) and releases it for processing. It returns
// the updated collection and sends a POST with no body (CD-2). An empty, "."
// or ".." id returns a *shared.ValidationError and sends no request. A receive
// in the wrong state gives an error for which shared.IsInvalidState is true,
// and one past its expiresAt may give shared.IsExpired (errors guide; not
// sandbox-verified for receives, CD-15).
// https://sandbox.api.yellowcard.io/business/receive/{id}/accept
func (s *Service) Accept(ctx context.Context, id string) (*Collection, error) {
	return s.postReceiveAction(ctx, id, "accept")
}

// Deny rejects a receive awaiting approval (status pending_approval, submitted
// without ForceAccept), which moves to denied. It returns the updated
// collection and sends a POST with no body (CD-2). An empty, "." or ".." id
// returns a *shared.ValidationError and sends no request. A receive in the
// wrong state gives an error for which shared.IsInvalidState is true, and one
// past its expiresAt may give shared.IsExpired (errors guide; not
// sandbox-verified for receives, CD-15).
// https://sandbox.api.yellowcard.io/business/receive/{id}/deny
func (s *Service) Deny(ctx context.Context, id string) (*Collection, error) {
	return s.postReceiveAction(ctx, id, "deny")
}
