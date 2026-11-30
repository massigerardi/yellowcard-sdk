package yellowcard

import "context"

// Get gets a receive by its collection ID (a UUID). An empty, "." or ".." id
// returns a *ValidationError and sends no request. An unknown ID returns an
// error for which IsNotFound is true (CD-15).
// https://sandbox.api.yellowcard.io/business/receive/{id}
func (s *ReceivesService) Get(ctx context.Context, id string) (*Collection, error) {
	segment, err := pathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.get(ctx, pathReceive+"/"+segment, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}

// GetBySequenceID looks a receive up by the sequenceId the caller submitted
// it with. It is the recovery step after a timeout or 5xx on submit: look the
// receive up before resubmitting. An empty, "." or ".." sequenceID returns a
// *ValidationError and sends no request. An unknown sequenceId returns an
// error for which IsNotFound is true (CD-15).
// https://sandbox.api.yellowcard.io/business/receive/sequence-id/{id}
func (s *ReceivesService) GetBySequenceID(ctx context.Context, sequenceID string) (*Collection, error) {
	segment, err := pathSegment("sequenceId", sequenceID)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.get(ctx, pathReceiveSequenceID+segment, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
