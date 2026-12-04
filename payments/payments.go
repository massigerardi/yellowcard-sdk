// Package payments covers the payout endpoints under /business/payments of
// the YellowCard Payments API: submit, look up, accept, deny, fail pending
// liquidity and list. Integrators reach it through yellowcard.Client.Payments.
// SubmitParams is also the request body of sends.Service.Submit.
package payments

import (
	"github.com/massigerardi/yellowcard-sdk/internal/payout"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
)

// Payout paths are exact constants: each trailing slash is kept or omitted as
// the spec writes it (CD-17), and no path has a /v2 prefix (CD-20).
const (
	pathPayments           = "/business/payments"
	pathPaymentsSequenceID = "/business/payments/sequence-id/"
	pathPaymentsList       = "/business/payments/"
)

// Service covers the payout endpoints under /business/payments (submit, look
// up, accept, deny, fail pending liquidity and list), which the spec documents
// identically to the Sends section (CD-24). Every method returns a
// *shared.Payment or a []shared.Payment (D-02). Only the Africa request shape
// is modelled (CD-28).
type Service struct{ core payout.Core }

// NewService returns the Payments service that sends every request through
// client, with the /business/payments path roots. It is called by
// yellowcard.New; integrators use Client.Payments instead.
func NewService(client *transport.Client) *Service {
	return &Service{core: payout.Core{Client: client, BasePath: pathPayments, SequenceIDPath: pathPaymentsSequenceID, ListPath: pathPaymentsList}}
}
