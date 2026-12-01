package yellowcard

import (
	"context"
	"net/url"
	"time"
)

// PaymentListParams filters PaymentsService.List. A zero-value field is not
// sent, and the server applies its own default for it.
type PaymentListParams struct {
	// StartDate and EndDate bound the date window, sent in UTC as
	// 2006-01-02T15:04:05.000Z. Unless both are set, the server uses the
	// last 24 hours (CD-29).
	StartDate time.Time
	EndDate   time.Time

	// StartAt is a pagination offset. It is a 0-based item offset: StartAt n
	// skips the first n items (CD-13).
	StartAt int

	// PerPage is the page size. The server defaults to 100.
	PerPage int

	// RangeBy is the field the date window applies to, and SortBy the field
	// the list is sorted by. The server defaults both to createdAt.
	RangeBy DateField
	SortBy  DateField

	// OrderBy is the sort direction. The server defaults to desc.
	OrderBy SortOrder
}

// values returns the set filters as query parameters, encoded by the
// ReceiveListParams encoder.
func (p PaymentListParams) values() url.Values { return ReceiveListParams(p).values() }

// list sends GET listPath with the set filters and decodes the payments
// envelope.
func (c payoutCore) list(ctx context.Context, params PaymentListParams) ([]Payment, error) {
	path := c.listPath
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Payments []Payment `json:"payments"`
	}
	if err := c.client.get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Payments, nil
}

// List lists payments with GET /business/payments/, trailing slash included
// (CD-17), and returns the payouts in the order of the response. The server
// defaults to the last 24 hours: unless both StartDate and EndDate are set,
// the default window applies (CD-29). The SDK sends only the filters the
// caller sets and never fills in a default. The SDK does not filter the list
// by the route a payout was submitted through, but in the sandbox it did not
// include a payout submitted through SendsService (CD-46).
// https://sandbox.api.yellowcard.io/business/payments/
func (s *PaymentsService) List(ctx context.Context, params PaymentListParams) ([]Payment, error) {
	return s.core.list(ctx, params)
}
