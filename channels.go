package yellowcard

import (
	"context"
	"net/url"
)

const pathChannels = "/business/channels"

// RampType is the direction of a payment channel: deposit is a collection
// (money in) and withdraw is a payment (money out). It is an open set: unknown
// values decode unchanged and are never normalized. Values come from
// reference/get-channels.md.
type RampType string

const (
	RampTypeDeposit  RampType = "deposit"
	RampTypeWithdraw RampType = "withdraw"
)

// ChannelStatus is whether a payment channel, or one of its integrations, is
// available. It is an open set: unknown values decode unchanged and are never
// normalized. Values come from reference/get-channels.md.
type ChannelStatus string

const (
	ChannelStatusActive   ChannelStatus = "active"
	ChannelStatusInactive ChannelStatus = "inactive"
)

// SettlementType is how a payment channel settles. It is an open set: unknown
// values decode unchanged and are never normalized. Values come from
// reference/get-channels.md.
type SettlementType string

const (
	SettlementTypeInstant SettlementType = "instant"
	SettlementTypeManual  SettlementType = "manual"
)

// Channel is a payment channel (bank, mobile money, etc.) as returned by
// GET /business/channels. The spec states no currency unit for the Min, Max,
// widget and API limits.
type Channel struct {
	ID                      string         `json:"id"`
	VendorID                string         `json:"vendorId"`
	RampType                RampType       `json:"rampType"` // deposit is a collection, withdraw is a payment
	ChannelType             ChannelType    `json:"channelType"`
	Country                 string         `json:"country"` // ISO-3166 alpha-2
	Currency                string         `json:"currency"`
	CountryCurrency         string         `json:"countryCurrency"` // e.g. "NG_NGN"
	Status                  ChannelStatus  `json:"status"`          // effective API status; filter out ChannelStatusInactive
	FeeUSD                  Amount         `json:"feeUSD"`          // fee in USD
	FeeLocal                Amount         `json:"feeLocal"`        // fee in the local currency
	Min                     Amount         `json:"min"`
	Max                     Amount         `json:"max"` // 0 means no upper limit
	SuccessThreshold        float64        `json:"successThreshold"`
	EstimatedSettlementTime float64        `json:"estimatedSettlementTime"` // in seconds
	SettlementType          SettlementType `json:"settlementType"`
	CreatedAt               Timestamp      `json:"createdAt"`
	UpdatedAt               Timestamp      `json:"updatedAt"`
	WidgetStatus            ChannelStatus  `json:"widgetStatus"` // status for widget integrations
	APIStatus               ChannelStatus  `json:"apiStatus"`    // status for API integrations
	WidgetMin               Amount         `json:"widgetMin"`
	WidgetMax               Amount         `json:"widgetMax"`
	APIMin                  Amount         `json:"apiMin"`
	APIMax                  Amount         `json:"apiMax"`
	CommercialStatus        ChannelStatus  `json:"commercialStatus"`
}

// Channels returns the payment channels from GET /business/channels. country
// is an optional ISO-3166 alpha-2 code; when it is empty no query is sent.
// Channel uptime varies, so filter out channels whose Status is
// ChannelStatusInactive before offering them.
func (s *NetworksService) Channels(ctx context.Context, country string) ([]Channel, error) {
	q := url.Values{}
	if country != "" {
		q.Set("country", country)
	}
	path := pathChannels
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var resp struct {
		Channels []Channel `json:"channels"`
	}
	if err := s.client.get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Channels, nil
}
