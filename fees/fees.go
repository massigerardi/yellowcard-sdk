// Package fees covers the Fees section of the YellowCard Payments API docs:
// the transaction fee config, quotes and bank account resolution. Integrators
// reach it through yellowcard.Client.Fees.
package fees

import "github.com/massigerardi/yellowcard-sdk/internal/transport"

// Service covers the Fees endpoints of the Payments API docs section. The SDK
// never caches fee configs, quotes or bank account resolutions; every call
// sends a request.
type Service struct{ client *transport.Client }

// NewService returns the Fees service that sends every request through client.
// It is called by yellowcard.New; integrators use Client.Fees instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
