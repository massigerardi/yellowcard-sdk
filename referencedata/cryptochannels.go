package referencedata

import (
	"context"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathCryptoChannels = "/business/channels/crypto"

// ListCryptoChannels returns the supported crypto channels with their
// networks and local-currency limits.
// https://sandbox.api.yellowcard.io/business/channels/crypto
func (s *Service) ListCryptoChannels(ctx context.Context) ([]shared.CryptoChannel, error) {
	var resp struct {
		Channels []shared.CryptoChannel `json:"channels"`
	}
	if err := s.client.Get(ctx, pathCryptoChannels, &resp); err != nil {
		return nil, err
	}
	return resp.Channels, nil
}
