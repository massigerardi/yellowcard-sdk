// Package vaults covers the Wallets as a Service - Vaults section of the
// YellowCard API docs: custody vaults that hold crypto assets under the
// partner. Integrators reach it through yellowcard.Client.Vaults.
package vaults

import "github.com/massigerardi/yellowcard-sdk/internal/transport"

// Service covers the Vaults endpoints of the Wallets as a Service docs
// section. The SDK never caches vaults; every call sends a request.
type Service struct{ client *transport.Client }

// NewService returns the Vaults service that sends every request through
// client. It is called by yellowcard.New; integrators use Client.Vaults
// instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
