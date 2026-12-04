// Package sends covers the fiat payouts of the Sends section of the YellowCard
// Payments API under /business/send: submit, look up, accept, deny, fail
// pending liquidity and list. It is not the custody send of the
// Wallets-as-a-Service section (CD-37). Integrators reach it through
// yellowcard.Client.Sends.
package sends

import (
	"github.com/massigerardi/yellowcard-sdk/internal/payout"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
)

// Send paths are exact constants: each trailing slash is kept or omitted as
// the spec writes it (CD-17), and no path has a /v2 prefix (CD-20). pathSends
// is the fiat payout list only: the custody GET /business/sends/{id} is a
// different resource one segment away (CD-37).
const (
	pathSend           = "/business/send"
	pathSendSequenceID = "/business/send/sequence-id/"
	pathSends          = "/business/sends/"
)

// Service covers the fiat payouts of the Sends docs section under
// /business/send, listed at /business/sends/ with the trailing slash. It is
// not the custody send of the Wallets-as-a-Service section (CD-37). Every
// method returns a *shared.Payment or a []shared.Payment (D-02). Only the
// Africa request shape is modelled (CD-28).
type Service struct{ core payout.Core }

// NewService returns the Sends service that sends every request through
// client, with the /business/send path roots. It is called by yellowcard.New;
// integrators use Client.Sends instead.
func NewService(client *transport.Client) *Service {
	return &Service{core: payout.Core{Client: client, BasePath: pathSend, SequenceIDPath: pathSendSequenceID, ListPath: pathSends}}
}
