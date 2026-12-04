package vaults

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// pathVaultsConfig is the exact path of the Asset Config endpoint. It is its
// own constant, never built from pathVaults and an ID (CD-17, CD-35).
const pathVaultsConfig = "/business/vaults/config"

// configList is the Asset Config response. It decodes the documented bare
// JSON array and the object keyed by array index ("0", "1", ...) that the
// sandbox returns instead (CD-35).
type configList []shared.CryptoChannel

// UnmarshalJSON decodes a JSON array as is. A JSON object must hold exactly
// the keys "0" to "n-1", and its values are returned in index order.
func (c *configList) UnmarshalJSON(data []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return json.Unmarshal(data, (*[]shared.CryptoChannel)(c))
	}
	var byIndex map[string]shared.CryptoChannel
	if err := json.Unmarshal(data, &byIndex); err != nil {
		return err
	}
	list := make([]shared.CryptoChannel, len(byIndex))
	for i := range list {
		item, found := byIndex[strconv.Itoa(i)]
		if !found {
			return fmt.Errorf("yellowcard: asset config object has no index key %q", strconv.Itoa(i))
		}
		list[i] = item
	}
	*c = list
	return nil
}

// GetConfig returns the cryptocurrencies custody supports, with each token's
// networks keyed by network name (GET /business/vaults/config,
// reference/get-crypto-config.md). Each network's AddressRegex is the pattern
// a destination address must match, and RequiresMemo is true for tag or memo
// networks. The docs specify a bare JSON array; the sandbox returns an object
// keyed by array index, and GetConfig decodes both into the same slice, in
// index order (CD-35). An HTTP error returns *shared.APIError. The SDK never
// caches the config; every call sends a request.
func (s *Service) GetConfig(ctx context.Context) ([]shared.CryptoChannel, error) {
	var config configList
	if err := s.client.Get(ctx, pathVaultsConfig, &config); err != nil {
		return nil, err
	}
	return config, nil
}
