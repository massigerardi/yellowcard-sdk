package transactions

import (
	"context"
	"errors"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// pathSendFee is the exact path of the custody send fee estimate, with no
// trailing slash.
const pathSendFee = "/business/sends/fee"

// CustodySendFeeEstimateParams is the body of POST /business/sends/fee
// (reference/estimate-fee.md). Token is CURRENCY_NETWORK, for example
// USDT_TRC20, and is required. Amount is optional, in token units, and
// omitted when nil.
type CustodySendFeeEstimateParams struct {
	Token  string         `json:"token"`
	Amount *shared.Amount `json:"amount,omitempty"`
}

// validate returns every violation as a *shared.ValidationError joined with
// errors.Join, or nil. It checks that Token is set and that a set Amount is
// positive. The token format is left to the server.
func (p CustodySendFeeEstimateParams) validate() error {
	var violations []error
	if p.Token == "" {
		violations = append(violations, &shared.ValidationError{Field: "token", Message: "is required"})
	}
	if p.Amount != nil && !p.Amount.IsPositive() {
		violations = append(violations, &shared.ValidationError{Field: "amount", Message: "must be greater than 0"})
	}
	return errors.Join(violations...)
}

// CustodySendFee is the estimated network fee of a custody send returned by
// POST /business/sends/fee. GasFee is in the network's native asset, which
// GasToken names (for example TRX).
type CustodySendFee struct {
	GasFee   shared.Amount `json:"gasFee"`
	GasToken string        `json:"gasToken"`
}

// EstimateSendFee estimates the network fee of a custody send of a token with
// POST /business/sends/fee (reference/estimate-fee.md).
//
// GasFee is an estimate in the network's native asset named by GasToken. The
// fee charged at send time can differ, so keep a buffer of the gas token in
// the vault. The SDK never caches estimates; every call sends a request.
//
// It validates params first: every violation comes back as a
// *shared.ValidationError joined with errors.Join (match them with
// errors.As), and no request is sent then. An HTTP error returns
// *shared.APIError.
func (s *Service) EstimateSendFee(ctx context.Context, params CustodySendFeeEstimateParams) (*CustodySendFee, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var fee CustodySendFee
	if err := s.client.Post(ctx, pathSendFee, params, &fee); err != nil {
		return nil, err
	}
	return &fee, nil
}
