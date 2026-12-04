package receives

import (
	"context"
	"net/url"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// ListParams filters Service.List. A zero-value field is not
// sent, and the server applies its own default for it.
type ListParams struct {
	// StartDate and EndDate bound the date window, sent in UTC as
	// 2006-01-02T15:04:05.000Z. Unless both are set, the server uses the
	// last 24 hours (CD-29).
	StartDate time.Time
	EndDate   time.Time

	// StartAt is a pagination offset. It is a 0-based item offset: StartAt n
	// skips the first n items (CD-13, sandbox probe 2026-11-30).
	StartAt int

	// PerPage is the page size. The server defaults to 100.
	PerPage int

	// RangeBy is the field the date window applies to, and SortBy the field
	// the list is sorted by. The server defaults both to createdAt.
	RangeBy shared.DateField
	SortBy  shared.DateField

	// OrderBy is the sort direction. The server defaults to desc.
	OrderBy shared.SortOrder
}

// values returns the set filters as query parameters, encoded by the shared
// list query encoder.
func (p ListParams) values() url.Values { return request.ListQuery(p).Values() }

// List lists receives with GET /business/receives/, trailing slash included
// (CD-17), and returns the collections in the order of the response. The
// server defaults to the last 24 hours: unless both StartDate and EndDate are
// set, the default window applies (CD-29). The SDK sends only the filters the
// caller sets and never fills in a default.
// https://sandbox.api.yellowcard.io/business/receives/
func (s *Service) List(ctx context.Context, params ListParams) ([]Collection, error) {
	path := pathReceives
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Collections []Collection `json:"collections"`
	}
	if err := s.client.Get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Collections, nil
}
