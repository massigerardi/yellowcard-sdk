package webhooks

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathWebhooks = "/business/webhooks/"

// Registration is one registered webhook endpoint as returned by
// GET /business/webhooks/. State is the payment lifecycle state the webhook
// fires on; an empty State fires on all events. The SDK returns State exactly
// as sent and never changes its case (CD-11). CreatedAt and UpdatedAt are ISO
// date-time strings (CD-8).
type Registration struct {
	ID        string           `json:"id"`
	PartnerID string           `json:"partnerId"`
	URL       string           `json:"url"`
	State     string           `json:"state"`
	Active    bool             `json:"active"`
	CreatedAt shared.Timestamp `json:"createdAt"`
	UpdatedAt shared.Timestamp `json:"updatedAt"`
}

// List returns the partner's registered webhooks (GET /business/webhooks/,
// reference/list-webhooks.md). The SDK never caches them.
func (s *Service) List(ctx context.Context) ([]Registration, error) {
	var resp struct {
		Webhooks []Registration `json:"webhooks"`
	}
	if err := s.client.Get(ctx, pathWebhooks, &resp); err != nil {
		return nil, err
	}
	return resp.Webhooks, nil
}
