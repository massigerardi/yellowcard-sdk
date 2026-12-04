package referencedata

import (
	"context"
	"net/url"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathChannels = "/business/channels"

// RampType is the direction of a payment channel: deposit is a collection
// (money in) and withdraw is a payment (money out). It is an open set: unknown
// values decode unchanged and are never normalized. Values come from
// reference/get-channels.md.
type RampType string

// The RampType values the spec documents.
const (
	RampTypeDeposit  RampType = "deposit"
	RampTypeWithdraw RampType = "withdraw"
)

// ChannelStatus is whether a payment channel, or one of its integrations, is
// available. It is an open set: unknown values decode unchanged and are never
// normalized. Values come from reference/get-channels.md.
type ChannelStatus string

// The ChannelStatus values the spec documents.
const (
	ChannelStatusActive   ChannelStatus = "active"
	ChannelStatusInactive ChannelStatus = "inactive"
)

// SettlementType is how a payment channel settles. It is an open set: unknown
// values decode unchanged and are never normalized. Values come from
// reference/get-channels.md.
type SettlementType string

// The SettlementType values the spec documents.
const (
	SettlementTypeInstant SettlementType = "instant"
	SettlementTypeManual  SettlementType = "manual"
)

// Channel is a payment channel (bank, mobile money, etc.) as returned by
// GET /business/channels. The spec states no currency unit for the Min, Max,
// widget and API limits.
type Channel struct {
	ID                      string             `json:"id"`
	VendorID                string             `json:"vendorId"`
	RampType                RampType           `json:"rampType"` // deposit is a collection, withdraw is a payment
	ChannelType             shared.ChannelType `json:"channelType"`
	Country                 string             `json:"country"` // ISO-3166 alpha-2
	Currency                string             `json:"currency"`
	CountryCurrency         string             `json:"countryCurrency"` // e.g. "NG_NGN"
	Status                  ChannelStatus      `json:"status"`          // effective API status; filter out ChannelStatusInactive
	FeeUSD                  shared.Amount      `json:"feeUSD"`          // fee in USD
	FeeLocal                shared.Amount      `json:"feeLocal"`        // fee in the local currency
	Min                     shared.Amount      `json:"min"`
	Max                     shared.Amount      `json:"max"` // 0 means no upper limit
	SuccessThreshold        float64            `json:"successThreshold"`
	EstimatedSettlementTime float64            `json:"estimatedSettlementTime"` // in seconds
	SettlementType          SettlementType     `json:"settlementType"`
	CreatedAt               shared.Timestamp   `json:"createdAt"`
	UpdatedAt               shared.Timestamp   `json:"updatedAt"`
	WidgetStatus            ChannelStatus      `json:"widgetStatus"` // status for widget integrations
	APIStatus               ChannelStatus      `json:"apiStatus"`    // status for API integrations
	WidgetMin               shared.Amount      `json:"widgetMin"`
	WidgetMax               shared.Amount      `json:"widgetMax"`
	APIMin                  shared.Amount      `json:"apiMin"`
	APIMax                  shared.Amount      `json:"apiMax"`
	CommercialStatus        ChannelStatus      `json:"commercialStatus"`
}

// ChannelListParams filters ListChannels. Country is an optional ISO-3166
// alpha-2 code such as NG; when it is empty no query is sent.
type ChannelListParams struct {
	Country string
}

// values returns the non-empty filters as query parameters.
func (p ChannelListParams) values() url.Values {
	query := url.Values{}
	if p.Country != "" {
		query.Set("country", p.Country)
	}
	return query
}

// ListChannels returns the payment channels from GET /business/channels,
// optionally filtered by country. Channel uptime varies, so filter out
// channels whose Status is ChannelStatusInactive before offering them.
// https://sandbox.api.yellowcard.io/business/channels
func (s *Service) ListChannels(ctx context.Context, params ChannelListParams) ([]Channel, error) {
	path := pathChannels
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Channels []Channel `json:"channels"`
	}
	if err := s.client.Get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Channels, nil
}
