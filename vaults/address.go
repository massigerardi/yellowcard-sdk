package vaults

import (
	"context"
	"errors"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// pathAddresses is the exact path of the deposit address endpoint, with no
// trailing slash (CD-17).
const pathAddresses = "/business/addresses"

// AddressGenerateParams is the body of POST /business/addresses. Both fields
// are required. VaultID is the vault the address belongs to, and Token is
// CURRENCY_NETWORK, such as USDT_TRC20.
type AddressGenerateParams struct {
	VaultID string `json:"vaultId"`
	Token   string `json:"token"`
}

// Address is a vault deposit address as returned by POST /business/addresses:
// the address to deposit Token to, and the vault it belongs to.
type Address struct {
	Address string `json:"address"`
	Token   string `json:"token"`
	VaultID string `json:"vaultId"`
}

// validate reports every missing required field as a *shared.ValidationError.
// It checks presence only: the token format is left to the server.
func (p AddressGenerateParams) validate() error {
	var violations []error
	if p.VaultID == "" {
		violations = append(violations, &shared.ValidationError{Field: "vaultId", Message: "is required"})
	}
	if p.Token == "" {
		violations = append(violations, &shared.ValidationError{Field: "token", Message: "is required"})
	}
	return errors.Join(violations...)
}

// GenerateAddress generates, or returns the existing, deposit address for a
// token in a vault with POST /business/addresses
// (reference/generate-address.md). Calling it again for the same vault and
// token returns the existing address, so a repeat call is safe. A missing
// VaultID or Token returns a *shared.ValidationError (match it with
// errors.As), and no request is sent then. An HTTP error returns
// *shared.APIError. On account-based and memo-based chains the address is
// shared by everything in the vault, so keep one vault per end user and record
// which addresses belong to which vault on your side.
func (s *Service) GenerateAddress(ctx context.Context, params AddressGenerateParams) (*Address, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var address Address
	if err := s.client.Post(ctx, pathAddresses, params, &address); err != nil {
		return nil, err
	}
	return &address, nil
}
