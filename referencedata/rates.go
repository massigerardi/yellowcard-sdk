package referencedata

import (
	"context"
	"net/url"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathRates = "/business/rates"

// Rate is an exchange rate quote. Buy and Sell are local-currency units per
// 1 USD, inclusive of margin. UpdatedAt arrives as Unix milliseconds (CD-8).
type Rate struct {
	Buy       shared.Amount    `json:"buy"`
	Sell      shared.Amount    `json:"sell"`
	Locale    string           `json:"locale"`
	RateID    string           `json:"rateId"`
	Code      string           `json:"code"`
	UpdatedAt shared.Timestamp `json:"updatedAt"`
}

// RateListParams filters ListRates. Both fields are optional, and an empty
// field is not sent (CD-27). Currency is a currency code such as NGN, and
// Locale is a locale or country code such as NG.
type RateListParams struct {
	Currency string
	Locale   string
}

// values returns the non-empty filters as query parameters.
func (p RateListParams) values() url.Values {
	query := url.Values{}
	if p.Currency != "" {
		query.Set("currency", p.Currency)
	}
	if p.Locale != "" {
		query.Set("locale", p.Locale)
	}
	return query
}

// ListRates returns the current exchange rates, optionally filtered by
// currency and locale.
// https://sandbox.api.yellowcard.io/business/rates
func (s *Service) ListRates(ctx context.Context, params RateListParams) ([]Rate, error) {
	path := pathRates
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Rates []Rate `json:"rates"`
	}
	if err := s.client.Get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Rates, nil
}
