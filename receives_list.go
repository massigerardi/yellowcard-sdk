package yellowcard

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// DateField is the timestamp field a list filters or sorts by. It is an open
// set: the SDK sends unknown values unchanged. Values come from the rangeBy
// and sortBy enums on reference/list-receives.md.
type DateField string

const (
	DateFieldCreatedAt DateField = "createdAt"
	DateFieldUpdatedAt DateField = "updatedAt"
)

// SortOrder is the direction a list is sorted in. It is an open set: the SDK
// sends unknown values unchanged. Values come from the orderBy enum on
// reference/list-receives.md.
type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

// ReceiveListParams filters ReceivesService.List. A zero-value field is not
// sent, and the server applies its own default for it.
type ReceiveListParams struct {
	// StartDate and EndDate bound the date window, sent in UTC as
	// 2006-01-02T15:04:05.000Z. Unless both are set, the server uses the
	// last 24 hours (CD-29).
	StartDate time.Time
	EndDate   time.Time

	// StartAt is a pagination offset. Its base (0 or 1) and unit (items or
	// pages) are unverified until the RCV-06 sandbox probe confirms them
	// (CD-13).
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

// values returns the set filters as query parameters.
func (p ReceiveListParams) values() url.Values {
	query := url.Values{}
	if !p.StartDate.IsZero() {
		query.Set("startDate", p.StartDate.UTC().Format(timestampLayout))
	}
	if !p.EndDate.IsZero() {
		query.Set("endDate", p.EndDate.UTC().Format(timestampLayout))
	}
	if p.StartAt > 0 {
		query.Set("startAt", strconv.Itoa(p.StartAt))
	}
	if p.PerPage > 0 {
		query.Set("perPage", strconv.Itoa(p.PerPage))
	}
	if p.RangeBy != "" {
		query.Set("rangeBy", string(p.RangeBy))
	}
	if p.SortBy != "" {
		query.Set("sortBy", string(p.SortBy))
	}
	if p.OrderBy != "" {
		query.Set("orderBy", string(p.OrderBy))
	}
	return query
}

// List lists receives with GET /business/receives/, trailing slash included
// (CD-17), and returns the collections in the order of the response. The
// server defaults to the last 24 hours: unless both StartDate and EndDate are
// set, the default window applies (CD-29). The SDK sends only the filters the
// caller sets and never fills in a default.
// https://sandbox.api.yellowcard.io/business/receives/
func (s *ReceivesService) List(ctx context.Context, params ReceiveListParams) ([]Collection, error) {
	path := pathReceives
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Collections []Collection `json:"collections"`
	}
	if err := s.client.get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Collections, nil
}
