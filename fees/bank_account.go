package fees

import (
	"context"
	"errors"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathResolveBankAccount = "/business/details/bank"

// BankAccountResolveParams is the body of a bank account resolution request.
// AccountNumber and NetworkID are required. NetworkID is a network ID from
// referencedata.Service.ListNetworks. AccountName and AccountBank are
// optional and omitted when empty.
type BankAccountResolveParams struct {
	AccountNumber string `json:"accountNumber"`
	NetworkID     string `json:"networkId"`
	AccountName   string `json:"accountName,omitempty"`
	AccountBank   string `json:"accountBank,omitempty"`
}

// validate reports every missing required field as a *shared.ValidationError.
// It checks presence only.
func (p BankAccountResolveParams) validate() error {
	var violations []error
	required := []struct {
		field   string
		missing bool
	}{
		{"accountNumber", p.AccountNumber == ""},
		{"networkId", p.NetworkID == ""},
	}
	for _, check := range required {
		if check.missing {
			violations = append(violations, &shared.ValidationError{Field: check.field, Message: "is required"})
		}
	}
	return errors.Join(violations...)
}

// BankAccount is the resolved bank account returned by POST
// /business/details/bank. AccountName is the account holder name and
// AccountBank the bank name.
type BankAccount struct {
	AccountNumber string `json:"accountNumber"`
	AccountName   string `json:"accountName"`
	AccountBank   string `json:"accountBank"`
}

// ResolveBankAccount resolves a bank account to its account holder from POST
// /business/details/bank (reference/resolve-bank-account.md). The endpoint is
// available only in select countries and is currently required only for
// Nigeria. Callers compare AccountName with the expected account holder
// before submitting a payout or send. A missing required field returns a
// *shared.ValidationError (match it with errors.As), and no request is sent
// then. An HTTP error returns *shared.APIError. An account that cannot be
// resolved returns *shared.APIError with code ResolveAccountError (HTTP 400),
// which shared.IsValidation matches, as documented in errors-api.md; the
// sandbox resolves every account, so this path is not sandbox-verified
// (CD-51). The SDK never caches resolutions; every call sends a request.
func (s *Service) ResolveBankAccount(ctx context.Context, params BankAccountResolveParams) (*BankAccount, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var account BankAccount
	if err := s.client.Post(ctx, pathResolveBankAccount, params, &account); err != nil {
		return nil, err
	}
	return &account, nil
}
