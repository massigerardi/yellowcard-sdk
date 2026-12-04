package webhooks

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// UpdateParams is the body of PUT /business/webhooks/. ID is the webhook to
// update and is required; it is sent in the body, not the path (CD-21). Every
// other field is a pointer: nil omits it, so the API keeps the current value,
// and a non-nil value is sent even when it is the zero value. Callers write
// new("https://..."), new("") or new(false). State is sent exactly as given
// and its case is never changed (CD-11); new("") makes the webhook fire on all
// events. Active: new(false) pauses the webhook and new(true) resumes it
// (CD-14).
type UpdateParams struct {
	ID     string  `json:"id"`
	URL    *string `json:"url,omitempty"`
	State  *string `json:"state,omitempty"`
	Active *bool   `json:"active,omitempty"`
}

// validate reports a missing ID as a *shared.ValidationError. It checks
// presence only: neither the URL format nor the State value is checked.
func (p UpdateParams) validate() error {
	if p.ID == "" {
		return &shared.ValidationError{Field: "id", Message: "is required"}
	}
	return nil
}

// Update changes a webhook with PUT /business/webhooks/
// (reference/update-webhook.md) and returns the updated Registration. The ID
// goes in the body, not the path (CD-21). Only the non-nil fields are sent, so
// UpdateParams{ID: id, Active: new(false)} pauses a webhook and keeps its URL
// and State. A missing ID returns a *shared.ValidationError (match it with
// errors.As), and no request is sent then. An HTTP error returns
// *shared.APIError.
func (s *Service) Update(ctx context.Context, params UpdateParams) (*Registration, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var registration Registration
	if err := s.client.Put(ctx, pathWebhooks, params, &registration); err != nil {
		return nil, err
	}
	return &registration, nil
}
