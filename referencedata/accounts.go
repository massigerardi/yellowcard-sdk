package referencedata

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathAccount = "/business/account"

// CurrencyType is the kind of wallet a balance is held in. It is an open set:
// unknown values decode unchanged and are never normalized. Values come from
// reference/get-account.md.
type CurrencyType string

// The CurrencyType values the spec documents.
const (
	CurrencyTypeFiat   CurrencyType = "fiat"
	CurrencyTypeCrypto CurrencyType = "crypto"
	CurrencyTypeStock  CurrencyType = "stock"
)

// AccountBalance is one balance (fiat, crypto or stock wallet) of the partner
// account. Available is the available balance in Currency, decoded as an exact
// decimal (CD-9).
type AccountBalance struct {
	Available    shared.Amount `json:"available"`
	Currency     string        `json:"currency"`
	CurrencyType CurrencyType  `json:"currencyType"`
}

// ListAccountBalances returns the partner's available balances across fiat and
// crypto wallets (GET /business/account). The SDK never caches them.
// https://sandbox.api.yellowcard.io/business/account
func (s *Service) ListAccountBalances(ctx context.Context) ([]AccountBalance, error) {
	var resp struct {
		Accounts []AccountBalance `json:"accounts"`
	}
	if err := s.client.Get(ctx, pathAccount, &resp); err != nil {
		return nil, err
	}
	return resp.Accounts, nil
}
