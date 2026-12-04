package request

import (
	"net/url"
	"strconv"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/transport"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// ListQuery is the list filter set that receives.ListParams and
// payments.ListParams share. Both convert to it to encode their query, so its
// fields must stay identical to theirs.
type ListQuery struct {
	StartDate time.Time
	EndDate   time.Time
	StartAt   int
	PerPage   int
	RangeBy   shared.DateField
	SortBy    shared.DateField
	OrderBy   shared.SortOrder
}

// Values returns the set filters as query parameters.
func (p ListQuery) Values() url.Values {
	query := url.Values{}
	if !p.StartDate.IsZero() {
		query.Set("startDate", p.StartDate.UTC().Format(transport.TimestampLayout))
	}
	if !p.EndDate.IsZero() {
		query.Set("endDate", p.EndDate.UTC().Format(transport.TimestampLayout))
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
