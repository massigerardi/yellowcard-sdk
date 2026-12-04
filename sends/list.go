package sends

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/payments"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// List lists sends with GET /business/sends/, trailing slash included
// (CD-17). This is the fiat payout list of the Sends docs section, never the
// custody GET /business/sends/{id} (CD-37). It returns the payouts in the
// order of the response. The server defaults to the last 24 hours: unless
// both StartDate and EndDate are set, the default window applies (CD-29). The
// SDK sends only the filters the caller sets and never fills in a default. It
// takes the same payments.ListParams as payments.Service.List. The SDK does
// not filter the list by the route a payout was submitted through, and in the
// sandbox the sends list also returned payouts submitted through
// payments.Service (CD-46).
// https://sandbox.api.yellowcard.io/business/sends/
func (s *Service) List(ctx context.Context, params payments.ListParams) ([]shared.Payment, error) {
	return s.core.List(ctx, request.ListQuery(params).Values())
}
