package referencedata

import (
	"context"

	"github.com/ambulando/yellowcard-sdk/shared"
)

const pathCryptoChannels = "/business/channels/crypto"

// CryptoChannel is a crypto asset YellowCard supports. Networks is keyed by
// network name (for example TRC20). BuyMinLocal, BuyMaxLocal, SellMinLocal and
// SellMaxLocal are keyed by local currency code (for example NGN) and hold
// shared.Amount values. IsUTXOBased is true for BTC-like chains.
type CryptoChannel struct {
	ID             string                          `json:"id"`
	Code           string                          `json:"code"`
	Networks       map[string]CryptoChannelNetwork `json:"networks"`
	Description    string                          `json:"description"`
	Zones          []string                        `json:"zones"`
	DefaultNetwork string                          `json:"defaultNetwork"`
	IsUTXOBased    bool                            `json:"isUTXOBased"`
	Enabled        bool                            `json:"enabled"`
	BuyMinLocal    map[string]shared.Amount        `json:"buyMinLocal"`
	BuyMaxLocal    map[string]shared.Amount        `json:"buyMaxLocal"`
	SellMinLocal   map[string]shared.Amount        `json:"sellMinLocal"`
	SellMaxLocal   map[string]shared.Amount        `json:"sellMaxLocal"`
}

// CryptoChannelNetwork is one network a crypto channel runs on. AddressRegex
// is the pattern a destination address must match, RequiresMemo is true for
// tag or memo networks (XRP, XLM, TON), and Activities lists the operations
// enabled on the network.
type CryptoChannelNetwork struct {
	Activities      []string `json:"activities"`
	AddressRegex    string   `json:"addressRegex"`
	ChainCurrencyID string   `json:"chainCurrencyId"`
	ExplorerURL     string   `json:"explorerUrl"`
	Name            string   `json:"name"`
	Enabled         bool     `json:"enabled"`
	NativeAsset     string   `json:"nativeAsset"`
	Network         string   `json:"network"`
	RequiresMemo    bool     `json:"requiresMemo"`
	WidgetEnabled   bool     `json:"widgetEnabled"`
	ContractAddress string   `json:"contractAddress"`
}

// ListCryptoChannels returns the supported crypto channels with their
// networks and local-currency limits.
// https://sandbox.api.yellowcard.io/business/channels/crypto
func (s *Service) ListCryptoChannels(ctx context.Context) ([]CryptoChannel, error) {
	var resp struct {
		Channels []CryptoChannel `json:"channels"`
	}
	if err := s.client.Get(ctx, pathCryptoChannels, &resp); err != nil {
		return nil, err
	}
	return resp.Channels, nil
}
