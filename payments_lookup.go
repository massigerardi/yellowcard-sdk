package yellowcard

import "context"

// get sends GET {basePath}/{id} and decodes the returned payment. It backs
// PaymentsService.Get, and SND-02 reuses it for SendsService.Get.
func (c payoutCore) get(ctx context.Context, id string) (*Payment, error) {
	segment, err := pathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var payment Payment
	if err := c.client.get(ctx, c.basePath+"/"+segment, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}

// getBySequenceID sends GET {sequenceIDPath}{sequenceId} and decodes the
// returned payment. It backs PaymentsService.GetBySequenceID, and SND-02
// reuses it for SendsService.GetBySequenceID.
func (c payoutCore) getBySequenceID(ctx context.Context, sequenceID string) (*Payment, error) {
	segment, err := pathSegment("sequenceId", sequenceID)
	if err != nil {
		return nil, err
	}
	var payment Payment
	if err := c.client.get(ctx, c.sequenceIDPath+segment, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}

// Get looks a payout up by its payment ID. An empty, "." or ".." id returns a
// *ValidationError and sends no request. An unknown ID returns an error for
// which IsNotFound is true: the sandbox sends code PaymentNotFound and the
// spec documents NotFoundError, and both match (CD-15).
// https://sandbox.api.yellowcard.io/business/payments/{id}
func (s *PaymentsService) Get(ctx context.Context, id string) (*Payment, error) {
	return s.core.get(ctx, id)
}

// GetBySequenceID looks a payout up by the sequenceId it was submitted with,
// at a path with no /v2 prefix (CD-20). It is the recovery step after a
// timeout or 5xx on submit: look the payout up before resubmitting. One miss
// straight after a create does not prove the payout does not exist, because
// a lookup can lag behind the create (D-16), so look again after a short
// delay before you conclude it was never created. An empty, "." or ".."
// sequenceID returns a *ValidationError and sends no request. An unknown
// sequenceId returns an error for which IsNotFound is true (CD-15).
// https://sandbox.api.yellowcard.io/business/payments/sequence-id/{id}
func (s *PaymentsService) GetBySequenceID(ctx context.Context, sequenceID string) (*Payment, error) {
	return s.core.getBySequenceID(ctx, sequenceID)
}
