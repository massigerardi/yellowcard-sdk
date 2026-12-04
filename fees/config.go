package fees

import (
	"context"
	"errors"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathGetConfig = "/business/fees/get-config"

// TransactionType is the kind of transaction a fee config applies to, sent as
// txType. It is an open set: unknown values are sent and decoded unchanged.
// reference/get-transaction-fee-config.md lists collection and payment, but
// the API rejects them and accepts only send and receive (CD-49).
type TransactionType string

// The TransactionType values the API accepts (CD-49).
const (
	TransactionTypeSend    TransactionType = "send"
	TransactionTypeReceive TransactionType = "receive"
)

// ConfigGetParams selects the fee config GetConfig returns. Every field is
// required. Country is a country code such as NG, and Currency is a currency
// code such as NGN. DirectSettlement takes new(false) or new(true) and is sent
// even when false; nil fails validation (CD-14).
type ConfigGetParams struct {
	TransactionType  TransactionType    `json:"txType"`
	Country          string             `json:"country"`
	Currency         string             `json:"currency"`
	ChannelType      shared.ChannelType `json:"channelType"`
	DirectSettlement *bool              `json:"directSettlement,omitempty"`
}

// validate reports every missing required field as a *shared.ValidationError.
// It checks presence only: txType and channelType get no enum check (CD-25).
func (p ConfigGetParams) validate() error {
	var violations []error
	required := []struct {
		field   string
		missing bool
	}{
		{"txType", p.TransactionType == ""},
		{"country", p.Country == ""},
		{"currency", p.Currency == ""},
		{"channelType", p.ChannelType == ""},
		{"directSettlement", p.DirectSettlement == nil},
	}
	for _, check := range required {
		if check.missing {
			violations = append(violations, &shared.ValidationError{Field: check.field, Message: "is required"})
		}
	}
	return errors.Join(violations...)
}

// Config is the transaction fee config returned by
// POST /business/fees/get-config: the YellowCard service fee and the partner
// fee schedules.
type Config struct {
	ServiceFee Schedule `json:"serviceFee"`
	PartnerFee Schedule `json:"partnerFee"`
}

// Schedule is one fee schedule. The *Local fields are in the local currency:
// MinFeeLocal is the floor fee and MaxFeeLocal the fee cap. FeePercentage is a
// percentage, so 1.5 means 1.5%. TieredFees holds the amount-banded fees.
type Schedule struct {
	MinFeeLocal   shared.Amount `json:"minFeeLocal"`
	FeePercentage shared.Amount `json:"feePercentage"`
	FlatFeeLocal  shared.Amount `json:"flatFeeLocal"`
	MaxFeeLocal   shared.Amount `json:"maxFeeLocal"`
	TieredFees    []Tier        `json:"tieredFees"`
}

// Tier is one amount band of a Schedule, from MinAmount to MaxAmount. FeeLocal
// is in the local currency, and FeePercentage is a percentage, so 1.5 means
// 1.5%.
type Tier struct {
	MinAmount     shared.Amount `json:"minAmount"`
	MaxAmount     shared.Amount `json:"maxAmount"`
	FeeLocal      shared.Amount `json:"feeLocal"`
	FeePercentage shared.Amount `json:"feePercentage"`
}

// GetConfig returns the service-fee and partner-fee schedules for one
// transaction type, country, currency, channel type and directSettlement from
// POST /business/fees/get-config (reference/get-transaction-fee-config.md). A
// missing field, a nil DirectSettlement included, returns a
// *shared.ValidationError (match it with errors.As), and no request is sent
// then (CD-14). TransactionType and ChannelType are sent as given, with no
// enum check (CD-25). An HTTP error returns *shared.APIError.
func (s *Service) GetConfig(ctx context.Context, params ConfigGetParams) (*Config, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var config Config
	if err := s.client.Post(ctx, pathGetConfig, params, &config); err != nil {
		return nil, err
	}
	return &config, nil
}
