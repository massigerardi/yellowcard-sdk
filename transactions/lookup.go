package transactions

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// GetSend gets a custody send with GET /business/sends/{id}
// (reference/get-custody-send.md). The id is the custody send's transaction
// ID or sequence ID; both go in as one escaped segment on the same path
// (CD-37), which has no trailing slash (CD-17). This is the custody (crypto)
// send, not the fiat send that sends.Service.Get looks up at
// /business/send/{id}.
//
// An empty, "." or ".." id returns a *shared.ValidationError (match it with
// errors.As), and no request is sent then. An HTTP error returns
// *shared.APIError. An unknown ID returns an error for which
// shared.IsNotFound is true (sandbox: HTTP 404 TransactionNotFoundError,
// CD-37). On 2026-12-03 the sandbox answered a lookup by a send's sequence ID
// with the same 404 while the lookup by its transaction ID found it (CD-37).
//
// A lookup straight after CreateSend can miss, because a lookup can lag
// behind the create: look again after a short delay before you conclude the
// send was never created. The SDK never retries and never caches.
func (s *Service) GetSend(ctx context.Context, id string) (*shared.CustodyTransaction, error) {
	segment, err := request.PathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var transaction shared.CustodyTransaction
	if err := s.client.Get(ctx, pathSends+"/"+segment, &transaction); err != nil {
		return nil, err
	}
	return &transaction, nil
}
