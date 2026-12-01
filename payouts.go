package yellowcard

import "context"

// Payout paths are exact constants: each trailing slash is kept or omitted as
// the spec writes it (CD-17), and no path has a /v2 prefix (CD-20). pathSends
// is the fiat payout list only: the custody GET /business/sends/{id} is a
// different resource one segment away (CD-37).
const (
	pathPayments           = "/business/payments"
	pathPaymentsSequenceID = "/business/payments/sequence-id/"
	pathPaymentsList       = "/business/payments/"
	pathSend               = "/business/send"
	pathSendSequenceID     = "/business/send/sequence-id/"
	pathSends              = "/business/sends/"
)

// payoutCore is the one payout implementation behind PaymentsService and
// SendsService. The spec documents both path families identically, so the
// core is parameterised only by its path roots (D-02, D-13). Each payout
// operation is a method in its own file.
type payoutCore struct {
	client         *httpClient
	basePath       string // POST basePath; GET or POST basePath/{id}[/{action}]
	sequenceIDPath string // GET sequenceIDPath{sequenceId}
	listPath       string // GET listPath[?query]
}

// PaymentsService covers the payout endpoints under /business/payments
// (submit, look up, accept, deny, fail pending liquidity and list), which the
// spec documents identically to the Sends section (CD-24). Every method
// returns a *Payment or a []Payment (D-02). Only the Africa request shape is
// modelled (CD-28).
type PaymentsService struct{ core payoutCore }

// SendsService covers the fiat payouts of the Sends docs section under
// /business/send, listed at /business/sends/ with the trailing slash. It is
// not the custody send of the Wallets-as-a-Service section (CD-37). Every
// method returns a *Payment or a []Payment (D-02). Only the Africa request
// shape is modelled (CD-28).
type SendsService struct{ core payoutCore }

// postAction sends the bodyless POST {basePath}/{id}/{action} shared by Accept
// and Deny (PAY-04, SND-03) and FailPendingLiquidity (PAY-05, SND-03), and
// decodes the returned payment. The body is the untyped nil, so no body, body
// hash or Content-Type is sent (CD-2).
func (c payoutCore) postAction(ctx context.Context, id, action string) (*Payment, error) {
	segment, err := pathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var payment Payment
	if err := c.client.post(ctx, c.basePath+"/"+segment+"/"+action, nil, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}
