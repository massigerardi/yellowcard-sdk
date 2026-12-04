// Package payout is the one payout implementation behind payments.Service and
// sends.Service. The spec documents both path families identically, so the
// core is parameterised only by its path roots (D-02, D-13), which the
// payments and sends packages own. Each payout operation is a method in its
// own file.
package payout

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Core sends the payout requests of one path family.
type Core struct {
	Client         *transport.Client
	BasePath       string // POST BasePath; GET or POST BasePath/{id}[/{action}]
	SequenceIDPath string // GET SequenceIDPath{sequenceId}
	ListPath       string // GET ListPath[?query]
}

// PostAction sends the bodyless POST {BasePath}/{id}/{action} shared by Accept
// and Deny (PAY-04, SND-03) and FailPendingLiquidity (PAY-05, SND-03), and
// decodes the returned payment. The body is the untyped nil, so no body, body
// hash or Content-Type is sent (CD-2).
func (c Core) PostAction(ctx context.Context, id, action string) (*shared.Payment, error) {
	segment, err := request.PathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var payment shared.Payment
	if err := c.Client.Post(ctx, c.BasePath+"/"+segment+"/"+action, nil, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}
