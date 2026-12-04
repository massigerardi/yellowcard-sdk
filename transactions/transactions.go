// Package transactions covers the Wallets as a Service - Transactions section
// of the YellowCard API docs: custody (crypto) sends out of the partner's
// vaults, their network fee estimates and the list of custody transactions. Integrators reach it through yellowcard.Client.Transactions. It is
// distinct from the fiat payouts of the sends package.
package transactions

import "github.com/massigerardi/yellowcard-sdk/internal/transport"

// Service covers the custody transaction endpoints of the Wallets as a
// Service docs section.
type Service struct{ client *transport.Client }

// NewService returns the Transactions service that sends every request
// through client. It is called by yellowcard.New; integrators use
// Client.Transactions instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
