package vaults

import "context"

// List returns the partner's custody vaults (GET /business/vaults,
// reference/get-vaults.md). The SDK never caches them.
func (s *Service) List(ctx context.Context) ([]Vault, error) {
	var resp struct {
		Vaults []Vault `json:"vaults"`
	}
	if err := s.client.Get(ctx, pathVaults, &resp); err != nil {
		return nil, err
	}
	return resp.Vaults, nil
}
