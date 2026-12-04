package webhooks

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// CreateParams is the body of POST /business/webhooks/. URL is the HTTPS
// callback URL and is required. State is the payment lifecycle state the
// webhook fires on; it is sent exactly as given and its case is never changed
// (CD-11), and an empty State fires on all events. Active takes new(false) or
// new(true) and is sent even when false; nil omits it, so the API default
// (true) applies (CD-14).
type CreateParams struct {
	URL    string `json:"url"`
	State  string `json:"state"`
	Active *bool  `json:"active,omitempty"`
}

// validate reports a missing URL as a *shared.ValidationError. It checks
// presence only: neither the URL format nor the State value is checked.
func (p CreateParams) validate() error {
	if p.URL == "" {
		return &shared.ValidationError{Field: "url", Message: "is required"}
	}
	return nil
}

// Create registers a webhook endpoint with POST /business/webhooks/
// (reference/create-webhook.md) and returns the created Registration. A
// missing URL returns a *shared.ValidationError (match it with errors.As), and
// no request is sent then. Active is sent even when false (CD-14). An HTTP
// error returns *shared.APIError. The SDK never retries the create.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Registration, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var registration Registration
	if err := s.client.Post(ctx, pathWebhooks, params, &registration); err != nil {
		return nil, err
	}
	return &registration, nil
}
