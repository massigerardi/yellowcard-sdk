package vaults

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/internal/request"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// Asset is one crypto asset held in a vault, as returned by
// GET /business/vaults/{vaultId}.
type Asset struct {
	// ID is the asset identifier, such as USDT_TRC20.
	ID string `json:"id"`
	// Available is the available balance. The API sends it as a JSON string,
	// such as "15000.50", which decodes into an Amount (CD-9).
	Available shared.Amount `json:"available"`
	// Pending is the pending balance. The API sends it as a JSON string, such
	// as "0", which decodes into an Amount (CD-9).
	Pending shared.Amount `json:"pending"`
	// DepositAddress is the address that receives deposits of this asset.
	DepositAddress string `json:"depositAddress"`
}

// Get gets a custody vault by ID with its assets, their available and pending
// balances and deposit addresses (GET /business/vaults/{vaultId},
// reference/get-vault.md). An empty, "." or ".." ID returns a
// *shared.ValidationError (match it with errors.As), and no request is sent
// then. An HTTP error returns *shared.APIError. An unknown vault ID returns an
// error for which shared.IsNotFound is true (sandbox: HTTP 404
// VaultNotFoundError, CD-36). The ID is escaped with no special case, so the
// ID "config" routes to the Asset Config endpoint instead; use GetConfig for
// that (CD-35). The SDK never caches vaults.
func (s *Service) Get(ctx context.Context, vaultID string) (*Vault, error) {
	segment, err := request.PathSegment("vaultId", vaultID)
	if err != nil {
		return nil, err
	}
	var vault Vault
	if err := s.client.Get(ctx, pathVaults+"/"+segment, &vault); err != nil {
		return nil, err
	}
	return &vault, nil
}
