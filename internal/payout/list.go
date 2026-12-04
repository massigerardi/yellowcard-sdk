package payout

import (
	"context"
	"iter"
	"net/url"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// List sends GET ListPath with query and decodes the payments envelope.
func (c Core) List(ctx context.Context, query url.Values) ([]shared.Payment, error) {
	path := c.ListPath
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var resp struct {
		Payments []shared.Payment `json:"payments"`
	}
	if err := c.Client.Get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Payments, nil
}

// All walks every page of GET ListPath from query with the shared offset
// iterator, fetching each page with List.
func (c Core) All(ctx context.Context, query request.ListQuery) iter.Seq2[shared.Payment, error] {
	return request.AllByOffset(ctx, query, func(ctx context.Context, page request.ListQuery) ([]shared.Payment, error) {
		return c.List(ctx, page.Values())
	})
}
