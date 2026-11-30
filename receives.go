package yellowcard

import (
	"context"
	"net/url"
)

// Receive paths are exact constants: each trailing slash is kept or omitted
// as the reference page writes it (CD-17), and no path has a /v2 prefix
// (CD-20).
const (
	pathReceive           = "/business/receive"
	pathReceiveSequenceID = "/business/receive/sequence-id/"
	pathReceives          = "/business/receives/"
)

// ReceivesService covers the Receives docs section: Africa collections
// (submit, look up, accept, deny, cancel, refund and list). Every method
// except List returns a *Collection. The LATAM request shape is not modelled
// (CD-28).
type ReceivesService struct{ client *httpClient }

// pathSegment returns value escaped with url.PathEscape for use as one path
// segment. url.PathEscape leaves "", "." and ".." unchanged, and those would
// change the path the request is sent to, so pathSegment rejects them with a
// *ValidationError for field.
func pathSegment(field, value string) (string, error) {
	if value == "" || value == "." || value == ".." {
		return "", &ValidationError{Field: field, Message: "must be a non-empty ID other than . or .."}
	}
	return url.PathEscape(value), nil
}

// postReceiveAction sends the bodyless POST /business/receive/{id}/{action}
// shared by Accept and Deny (RCV-04) and Cancel and Refund (RCV-05) (D-19),
// and decodes the returned collection. The body is the untyped nil, so no
// body, body hash or Content-Type is sent (CD-2).
func (s *ReceivesService) postReceiveAction(ctx context.Context, id, action string) (*Collection, error) {
	segment, err := pathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.post(ctx, pathReceive+"/"+segment+"/"+action, nil, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
