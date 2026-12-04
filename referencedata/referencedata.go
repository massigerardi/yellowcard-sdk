// Package referencedata covers the Reference Data section of the YellowCard
// Payments API docs: rates, channels, crypto channels, networks, country
// config and account balances. Integrators reach it through
// yellowcard.Client.ReferenceData.
package referencedata

import "github.com/massigerardi/yellowcard-sdk/internal/transport"

// Service covers the Reference Data lookups of the Payments API
// docs section: rates, channels, networks, country config and balances. The
// SDK never caches them; every call sends a request.
type Service struct{ client *transport.Client }

// NewService returns the Reference Data service that sends every request
// through client. It is called by yellowcard.New; integrators use
// Client.ReferenceData instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
