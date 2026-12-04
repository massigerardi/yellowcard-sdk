package referencedata

import (
	"context"
	"errors"
	"net/url"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathCountryConfig = "/business/country/config"

// CountryConfigStatus is whether receives or sends are available for a country
// and currency. It is an open set: unknown values decode unchanged and are
// never normalized. Values come from reference/get-country-config.md.
type CountryConfigStatus string

// The CountryConfigStatus values the spec documents.
const (
	CountryConfigStatusActive   CountryConfigStatus = "active"
	CountryConfigStatusInactive CountryConfigStatus = "inactive"
)

// CountryConfig is the payment config for one country and currency, aggregated
// from the active API channels, as returned by GET /business/country/config.
// A zero ReceiveMax or SendMax means no upper limit. The spec states no
// currency unit for the limits.
type CountryConfig struct {
	Country      string               `json:"country"`
	Currency     string               `json:"currency"`
	Receive      CountryConfigStatus  `json:"receive"`
	Send         CountryConfigStatus  `json:"send"`
	ReceiveMin   shared.Amount        `json:"receiveMin"`
	ReceiveMax   shared.Amount        `json:"receiveMax"` // zero means unlimited
	SendMin      shared.Amount        `json:"sendMin"`
	SendMax      shared.Amount        `json:"sendMax"` // zero means unlimited
	ChannelTypes []shared.ChannelType `json:"channelTypes"`
}

// CountryConfigGetParams selects the config GetCountryConfig returns. Both
// fields are required. Country is a country code such as NG, and Currency is a
// currency code such as NGN.
type CountryConfigGetParams struct {
	Country  string
	Currency string
}

// validate reports every missing required field as a *shared.ValidationError.
func (p CountryConfigGetParams) validate() error {
	var violations []error
	if p.Country == "" {
		violations = append(violations, &shared.ValidationError{Field: "country", Message: "is required"})
	}
	if p.Currency == "" {
		violations = append(violations, &shared.ValidationError{Field: "currency", Message: "is required"})
	}
	return errors.Join(violations...)
}

// values returns the country and currency as query parameters.
func (p CountryConfigGetParams) values() url.Values {
	query := url.Values{}
	query.Set("country", p.Country)
	query.Set("currency", p.Currency)
	return query
}

// GetCountryConfig returns the receive and send availability, limits and
// channel types for one country and currency from
// GET /business/country/config. An empty Country or Currency returns a
// *shared.ValidationError (match it with errors.As), and no request is sent
// then.
// https://sandbox.api.yellowcard.io/business/country/config
func (s *Service) GetCountryConfig(ctx context.Context, params CountryConfigGetParams) (*CountryConfig, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	path := pathCountryConfig + "?" + params.values().Encode()
	var config CountryConfig
	if err := s.client.Get(ctx, path, &config); err != nil {
		return nil, err
	}
	return &config, nil
}
