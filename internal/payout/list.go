package payout

import (
	"context"
	"net/url"

	"github.com/ambulando/yellowcard-sdk/shared"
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
