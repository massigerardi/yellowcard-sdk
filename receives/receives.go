// Package receives covers the Receives section of the YellowCard Payments API
// docs: Africa collections that are submitted, looked up, accepted, denied,
// cancelled, refunded and listed. Integrators reach it through
// yellowcard.Client.Receives.
package receives

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
)

// Receive paths are exact constants: each trailing slash is kept or omitted
// as the reference page writes it (CD-17), and no path has a /v2 prefix
// (CD-20).
const (
	pathReceive           = "/business/receive"
	pathReceiveSequenceID = "/business/receive/sequence-id/"
	pathReceives          = "/business/receives/"
)

// Service covers the Receives docs section: Africa collections (submit,
// look up, accept, deny, cancel, refund and list). Every method except List
// returns a *Collection. The LATAM request shape is not modelled (CD-28).
type Service struct{ client *transport.Client }

// NewService returns the Receives service that sends every request through
// client. It is called by yellowcard.New; integrators use Client.Receives
// instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}

// postReceiveAction sends the bodyless POST /business/receive/{id}/{action}
// shared by Accept and Deny (RCV-04) and Cancel and Refund (RCV-05) (D-19),
// and decodes the returned collection. The body is the untyped nil, so no
// body, body hash or Content-Type is sent (CD-2).
func (s *Service) postReceiveAction(ctx context.Context, id, action string) (*Collection, error) {
	segment, err := request.PathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.Post(ctx, pathReceive+"/"+segment+"/"+action, nil, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
