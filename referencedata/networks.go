package referencedata

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathNetworks = "/business/networks"

// AccountNumberType is the kind of account number a network takes: phone is a
// mobile-money MSISDN, bank is an account number and app is a wallet handle.
// It is an open set: unknown values decode unchanged and are never normalized.
// Values come from reference/get-networks.md.
type AccountNumberType string

// The AccountNumberType values the spec documents.
const (
	AccountNumberTypePhone AccountNumberType = "phone"
	AccountNumberTypeBank  AccountNumberType = "bank"
	AccountNumberTypeApp   AccountNumberType = "app"
)

// NetworkStatus is whether a network is available. It is an open set: unknown
// values decode unchanged and are never normalized. Values come from
// reference/get-networks.md.
type NetworkStatus string

// The NetworkStatus values the spec documents.
const (
	NetworkStatusActive   NetworkStatus = "active"
	NetworkStatusInactive NetworkStatus = "inactive"
)

// NetworkCode is a network or bank code. The API sends either a single code
// string, decoded into Value, or an object of per-branch codes keyed by branch
// name, decoded into Branches. Only one of the two is set.
type NetworkCode struct {
	Value    string
	Branches map[string]string
}

// UnmarshalJSON decodes a code string into Value or an object of per-branch
// codes into Branches.
func (c *NetworkCode) UnmarshalJSON(data []byte) error {
	target := any(&c.Value)
	if bytes.HasPrefix(data, []byte("{")) {
		target = &c.Branches
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("yellowcard: invalid network code %s: %w", data, err)
	}
	return nil
}

// Network is a bank, mobile-money or app network as returned by
// GET /business/networks. Use ID as the networkId when building a destination.
// Code holds either one code or per-branch codes, and ChannelType is empty for
// app networks.
type Network struct {
	ID                       string             `json:"id"`
	Name                     string             `json:"name"`
	Country                  string             `json:"country"` // ISO-3166 alpha-2
	ChannelIDs               []string           `json:"channelIds"`
	TempDisabledFor          []string           `json:"tempDisabledFor"`
	Code                     NetworkCode        `json:"code"`
	AccountNumberType        AccountNumberType  `json:"accountNumberType"`
	Status                   NetworkStatus      `json:"status"` // filter out NetworkStatusInactive
	BankID                   string             `json:"bankId"`
	SeerbitID                string             `json:"seerbitId"`
	CreatedAt                shared.Timestamp   `json:"createdAt"`
	UpdatedAt                shared.Timestamp   `json:"updatedAt"`
	CountryAccountNumberType string             `json:"countryAccountNumberType"`
	FeatureFlagEnabled       []string           `json:"featureFlagEnabled"`
	ChannelType              shared.ChannelType `json:"channelType"` // empty for app networks
}

// NetworkListParams filters ListNetworks. Both fields are optional. Country is
// an ISO-3166 alpha-2 code such as NG, and ChannelID is a channel ID from
// ListChannels. An empty field is not sent.
type NetworkListParams struct {
	Country   string
	ChannelID string
}

// values returns the non-empty filters as query parameters.
func (p NetworkListParams) values() url.Values {
	query := url.Values{}
	if p.Country != "" {
		query.Set("country", p.Country)
	}
	if p.ChannelID != "" {
		query.Set("channelId", p.ChannelID)
	}
	return query
}

// ListNetworks returns the networks from GET /business/networks, optionally
// filtered by country and channel ID. Network uptime varies, so filter out
// networks whose Status is NetworkStatusInactive before offering them.
// https://sandbox.api.yellowcard.io/business/networks
func (s *Service) ListNetworks(ctx context.Context, params NetworkListParams) ([]Network, error) {
	path := pathNetworks
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Networks []Network `json:"networks"`
	}
	if err := s.client.Get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Networks, nil
}
