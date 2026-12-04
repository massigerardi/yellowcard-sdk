package webhooks

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
)

// Delete removes a webhook with DELETE /business/webhooks/{id}
// (reference/remove-webhook.md). The ID is escaped into the path. Any 2xx is
// success and the response body is ignored (CD-34). An empty, "." or ".." ID
// returns a *shared.ValidationError (match it with errors.As), and no request
// is sent then. An HTTP error returns *shared.APIError. The SDK never retries
// the delete.
func (s *Service) Delete(ctx context.Context, id string) error {
	escapedID, err := request.PathSegment("id", id)
	if err != nil {
		return err
	}
	return s.client.Delete(ctx, pathWebhooks+escapedID)
}
