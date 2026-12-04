package fees

import (
	"context"
	"errors"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

const pathGetQuote = "/business/api/quote"

// QuoteTransactionType is the side of a quote, sent and returned as
// transactionType (reference/api-quote.md). It is an open set: unknown values
// are sent and decoded unchanged, and the constants use the spec casing
// (CD-26).
type QuoteTransactionType string

// The QuoteTransactionType values the spec documents.
const (
	QuoteTransactionTypeBuy  QuoteTransactionType = "Buy"
	QuoteTransactionTypeSell QuoteTransactionType = "Sell"
)

// QuoteGetParams is the body of a quote request. Currency, Coin, Network,
// ChannelID and TransactionType are required. Currency is a currency code
// such as NGN, Coin a coin such as USDT, Network a network such as TRC20, and
// ChannelID a channel ID from referencedata.Service.ListChannels. LocalAmount
// is in the local currency and CryptoAmount in the coin. The spec marks both
// optional: a nil amount is omitted, and a non-nil zero is sent as 0. The API
// needs CryptoAmount and a withdraw channel for a Sell, and LocalAmount and
// a deposit channel for a Buy, and answers HTTP 400 otherwise. The SDK does
// not check this locally (CD-50).
type QuoteGetParams struct {
	Currency        string               `json:"currency"`
	LocalAmount     *shared.Amount       `json:"localAmount,omitempty"`
	CryptoAmount    *shared.Amount       `json:"cryptoAmount,omitempty"`
	Coin            string               `json:"coin"`
	Network         string               `json:"network"`
	ChannelID       string               `json:"channelId"`
	TransactionType QuoteTransactionType `json:"transactionType"`
}

// validate reports every missing required field as a *shared.ValidationError.
// It checks presence only: transactionType gets no enum check (CD-26), and
// the amounts are not checked.
func (p QuoteGetParams) validate() error {
	var violations []error
	required := []struct {
		field   string
		missing bool
	}{
		{"currency", p.Currency == ""},
		{"coin", p.Coin == ""},
		{"network", p.Network == ""},
		{"channelId", p.ChannelID == ""},
		{"transactionType", p.TransactionType == ""},
	}
	for _, check := range required {
		if check.missing {
			violations = append(violations, &shared.ValidationError{Field: check.field, Message: "is required"})
		}
	}
	return errors.Join(violations...)
}

// Quote is the quote returned by POST /business/api/quote. It is indicative,
// and ExpireAt is when it expires. The *Local fields are in the local
// currency and the *USD fields in USD. RateLocal is the local currency per
// unit of the coin as quoted. The transaction limits are in the local
// currency, and CryptoMinLimit and CryptoMaxLimit apply to Sell only. Fields
// the API leaves out for the quote's side decode as zero values (CD-50).
type Quote struct {
	Currency            string               `json:"currency"`
	LocalAmount         shared.Amount        `json:"localAmount"`
	ConvertedAmount     shared.Amount        `json:"convertedAmount"`
	FiatReceived        shared.Amount        `json:"fiatReceived"`
	Coin                string               `json:"coin"`
	Network             string               `json:"network"`
	ChannelID           string               `json:"channelId"`
	TransactionType     QuoteTransactionType `json:"transactionType"`
	RateLocal           shared.Amount        `json:"rateLocal"`
	CryptoReceived      shared.Amount        `json:"cryptoReceived"`
	CryptoAmount        shared.Amount        `json:"cryptoAmount"`
	NetworkFeeLocal     shared.Amount        `json:"networkFeeLocal"`
	NetworkFeeUSD       shared.Amount        `json:"networkFeeUSD"`
	ServiceFeeLocal     shared.Amount        `json:"serviceFeeLocal"`
	ServiceFeeUSD       shared.Amount        `json:"serviceFeeUSD"`
	PartnerFeeLocal     shared.Amount        `json:"partnerFeeLocal"`
	PartnerFeeUSD       shared.Amount        `json:"partnerFeeUSD"`
	PaymentMethod       string               `json:"paymentMethod"`
	Settlement          string               `json:"settlement"`
	TransactionLimitMin shared.Amount        `json:"transactionLimitMin"`
	TransactionLimitMax shared.Amount        `json:"transactionLimitMax"`
	CryptoMaxLimit      shared.Amount        `json:"cryptoMaxLimit"`
	CryptoMinLimit      shared.Amount        `json:"cryptoMinLimit"`
	UpdatedAt           shared.Timestamp     `json:"updatedAt"`
	ExpireAt            shared.Timestamp     `json:"expireAt"`
}

// GetQuote returns a quote for buying or selling a coin through one channel
// from POST /business/api/quote (reference/api-quote.md). A missing required
// field returns a *shared.ValidationError (match it with errors.As), and no
// request is sent then. TransactionType is sent as given, with no enum check
// (CD-26). An HTTP error returns *shared.APIError. The SDK never caches
// quotes; every call sends a request.
func (s *Service) GetQuote(ctx context.Context, params QuoteGetParams) (*Quote, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	var quote Quote
	if err := s.client.Post(ctx, pathGetQuote, params, &quote); err != nil {
		return nil, err
	}
	return &quote, nil
}
