package shared

// CryptoChannel is a crypto asset YellowCard supports, as returned by both
// GET /business/channels/crypto (referencedata.Service.ListCryptoChannels) and
// GET /business/vaults/config (vaults.Service.GetConfig). Their item schemas
// are identical, so CryptoChannel is the single type for both. Networks is
// keyed by network name (for example TRC20). BuyMinLocal, BuyMaxLocal,
// SellMinLocal and SellMaxLocal are keyed by local currency code (for example
// NGN) and hold Amount values. IsUTXOBased is true for BTC-like chains.
type CryptoChannel struct {
	ID             string                          `json:"id"`
	Code           string                          `json:"code"`
	Networks       map[string]CryptoChannelNetwork `json:"networks"`
	Description    string                          `json:"description"`
	Zones          []string                        `json:"zones"`
	DefaultNetwork string                          `json:"defaultNetwork"`
	IsUTXOBased    bool                            `json:"isUTXOBased"`
	Enabled        bool                            `json:"enabled"`
	BuyMinLocal    map[string]Amount               `json:"buyMinLocal"`
	BuyMaxLocal    map[string]Amount               `json:"buyMaxLocal"`
	SellMinLocal   map[string]Amount               `json:"sellMinLocal"`
	SellMaxLocal   map[string]Amount               `json:"sellMaxLocal"`
}

// CryptoChannelNetwork is one network a CryptoChannel runs on. AddressRegex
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
