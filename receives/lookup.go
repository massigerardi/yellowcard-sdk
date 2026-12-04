package receives

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
)

// Get gets a receive by its collection ID (a UUID). An empty, "." or ".." id
// returns a *shared.ValidationError and sends no request. An unknown ID
// returns an error for which shared.IsNotFound is true (CD-15).
// https://sandbox.api.yellowcard.io/business/receive/{id}
func (s *Service) Get(ctx context.Context, id string) (*Collection, error) {
	segment, err := request.PathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.Get(ctx, pathReceive+"/"+segment, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}

// GetBySequenceID looks a receive up by the sequenceId the caller submitted it
// with. It is the recovery step after a timeout or 5xx on submit: look the
// receive up before resubmitting. An empty, "." or ".." sequenceID returns a
// *shared.ValidationError and sends no request. An unknown sequenceId returns
// an error for which shared.IsNotFound is true (CD-15).
// https://sandbox.api.yellowcard.io/business/receive/sequence-id/{id}
func (s *Service) GetBySequenceID(ctx context.Context, sequenceID string) (*Collection, error) {
	segment, err := request.PathSegment("sequenceId", sequenceID)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.Get(ctx, pathReceiveSequenceID+segment, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
