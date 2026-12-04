package sends

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Get looks a send up by its payment ID at /business/send/{id}. These are the
// fiat sends of the Sends docs section, not custody sends, which live at
// /business/sends/{id} (CD-37). An empty, "." or ".." id returns a
// *shared.ValidationError and sends no request. An unknown ID returns an error
// for which shared.IsNotFound is true (CD-15).
// https://sandbox.api.yellowcard.io/business/send/{id}
func (s *Service) Get(ctx context.Context, id string) (*shared.Payment, error) {
	return s.core.Get(ctx, id)
}

// GetBySequenceID looks a send up by the sequenceId it was submitted with, at
// a path with singular send and no /v2 prefix (CD-20). It is the recovery step
// after a timeout or 5xx on submit: look the send up before resubmitting. One
// miss straight after a create does not prove the send does not exist,
// because a lookup can lag behind the create (D-16), so look again after a
// short delay before you conclude it was never created. An empty, "." or ".."
// sequenceID returns a *shared.ValidationError and sends no request. An unknown
// sequenceId returns an error for which shared.IsNotFound is true (CD-15).
// https://sandbox.api.yellowcard.io/business/send/sequence-id/{id}
func (s *Service) GetBySequenceID(ctx context.Context, sequenceID string) (*shared.Payment, error) {
	return s.core.GetBySequenceID(ctx, sequenceID)
}
