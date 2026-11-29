package yellowcard

import (
	"context"
	"net/url"
	"time"
)

// NetworksService handles supported blockchain networks and payment channels.
type NetworksService struct{ client *httpClient }

const pathNetworks = "/business/networks"

// Network represents a supported blockchain network or payment channel.
type Network struct {
	Id                       string    `json:"id"`
	Code                     string    `json:"code"`
	UpdatedAt                time.Time `json:"updatedAt"`
	Status                   string    `json:"status"`
	CreatedAt                time.Time `json:"createdAt"`
	AccountNumberType        string    `json:"accountNumberType"`
	Country                  string    `json:"country"`
	Name                     string    `json:"name"`
	ChannelIds               []string  `json:"channelIds"`
	CountryAccountNumberType string    `json:"countryAccountNumberType"`
}

// List returns all supported networks.
// https://sandbox.api.yellowcard.io/business/networks
func (s *NetworksService) List(ctx context.Context, country string) ([]Network, error) {
	var resp []Network
	q := url.Values{}
	if country != "" {
		q.Set("country", country)
	}
	path := pathNetworks
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	if err := s.client.get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
