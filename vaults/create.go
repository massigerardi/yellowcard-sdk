package vaults

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// pathVaults is the exact path of the vault collection, with no trailing
// slash (CD-17).
const pathVaults = "/business/vaults"

// CreateParams is the body of POST /business/vaults. Name is required; the API
// accepts 2 to 255 characters and enforces that bound itself.
type CreateParams struct {
	Name string `json:"name"`
}

// Vault is a custody vault as returned by POST /business/vaults, inside the
// vaults envelope by GET /business/vaults, and by
// GET /business/vaults/{vaultId}. Only Get fills Assets; the other responses
// leave it nil (the CD-31 union-type precedent).
type Vault struct {
	ID        string  `json:"id"`
	PartnerID string  `json:"partnerId"`
	Name      string  `json:"name"`
	Assets    []Asset `json:"assets"`
}

// validate reports a missing Name as a *shared.ValidationError. It checks
// presence only: the length bound is left to the server.
func (p CreateParams) validate() error {
	if p.Name == "" {
		return &shared.ValidationError{Field: "name", Message: "is required"}
	}
	return nil
}

// Create creates a custody vault with POST /business/vaults
// (reference/create-vault.md) and returns the created Vault. A missing Name
// returns a *shared.ValidationError (match it with errors.As), and no request
// is sent then. An HTTP error returns *shared.APIError. The SDK never retries
// the create. Dedicate each vault to one end user and keep the vault ID to
// user mapping on your side: every asset and deposit address in a vault
// shares one owner on account-based and memo-based chains.
func (s *Service) Create(ctx context.Context, params CreateParams) (*Vault, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var vault Vault
	if err := s.client.Post(ctx, pathVaults, params, &vault); err != nil {
		return nil, err
	}
	return &vault, nil
}
