package payout

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Get sends GET {BasePath}/{id} and decodes the returned payment. It backs
// payments.Service.Get and sends.Service.Get.
func (c Core) Get(ctx context.Context, id string) (*shared.Payment, error) {
	segment, err := request.PathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var payment shared.Payment
	if err := c.Client.Get(ctx, c.BasePath+"/"+segment, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}

// GetBySequenceID sends GET {SequenceIDPath}{sequenceId} and decodes the
// returned payment. It backs payments.Service.GetBySequenceID and
// sends.Service.GetBySequenceID.
func (c Core) GetBySequenceID(ctx context.Context, sequenceID string) (*shared.Payment, error) {
	segment, err := request.PathSegment("sequenceId", sequenceID)
	if err != nil {
		return nil, err
	}
	var payment shared.Payment
	if err := c.Client.Get(ctx, c.SequenceIDPath+segment, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}
