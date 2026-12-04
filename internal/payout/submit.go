package payout

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Submit validates params and posts them to the core's BasePath, returning
// the created payout. Nothing is sent when Validate fails.
func (c Core) Submit(ctx context.Context, params interface{ Validate() error }) (*shared.Payment, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var payment shared.Payment
	if err := c.Client.Post(ctx, c.BasePath, params, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}
