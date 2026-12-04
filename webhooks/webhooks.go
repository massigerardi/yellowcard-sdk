// Package webhooks covers the Webhooks section of the YellowCard Payments API
// docs. It covers both sides of webhooks: registration management, which
// integrators reach through yellowcard.Client.Webhooks, and incoming
// deliveries. For deliveries, WebhookHandler is an http.Handler that verifies,
// parses and passes on each delivery, and VerifyWebhookSignature and
// ParseWebhookEvent are the steps it is built from; they send no request and
// need no yellowcard.Client.
package webhooks

import "github.com/massigerardi/yellowcard-sdk/internal/transport"

// Service covers the Webhooks management endpoints of the Payments API docs
// section. The SDK never caches webhook registrations; every call sends a
// request.
type Service struct{ client *transport.Client }

// NewService returns the Webhooks service that sends every request through
// client. It is called by yellowcard.New; integrators use Client.Webhooks
// instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
