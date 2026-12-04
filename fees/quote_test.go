package fees

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/referencedata"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

var getQuoteRoute = map[string]fakeserver.Route{
	"POST /business/api/quote": {Status: http.StatusOK, Fixture: "spec/api-quote.json"},
}

// validQuoteGetParams returns the spec example params: a Buy of USDT on
// TRC20 for 160000 NGN.
func validQuoteGetParams() QuoteGetParams {
	return QuoteGetParams{
		Currency:        "NGN",
		LocalAmount:     &shared.Amount{Decimal: decimal.NewFromInt(160000)},
		Coin:            "USDT",
		Network:         "TRC20",
		ChannelID:       "05ec29bc-a6c0-4045-8ef1-8701fa991d12",
		TransactionType: QuoteTransactionTypeBuy,
	}
}

// getQuoteBody sends params to a fake server serving the spec fixture and
// returns the one recorded request body, numbers kept as json.Number.
func getQuoteBody(t *testing.T, params QuoteGetParams) map[string]any {
	t.Helper()
	client, server := fakeserver.New(t, getQuoteRoute)
	if _, err := NewService(client).GetQuote(context.Background(), params); err != nil {
		t.Fatal(err)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	return decodeConfigBody(t, requests[0].Body)
}

func TestFeesService_GetQuote(t *testing.T) {
	client, server := fakeserver.New(t, getQuoteRoute)

	quote, err := NewService(client).GetQuote(context.Background(), validQuoteGetParams())
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	const wantURI = "/business/api/quote"
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
	body := decodeConfigBody(t, requests[0].Body)
	wantBody := map[string]any{
		"currency":        "NGN",
		"localAmount":     json.Number("160000"),
		"coin":            "USDT",
		"network":         "TRC20",
		"channelId":       "05ec29bc-a6c0-4045-8ef1-8701fa991d12",
		"transactionType": "Buy",
	}
	if !maps.Equal(body, wantBody) {
		t.Errorf("body = %v, want %v", body, wantBody)
	}

	checkQuote(t, quote, expectedQuote{
		amounts: map[string]string{
			"LocalAmount": "160000", "ConvertedAmount": "100", "FiatReceived": "158000", "RateLocal": "1600",
			"CryptoReceived": "100", "CryptoAmount": "100", "NetworkFeeLocal": "400", "NetworkFeeUSD": "0.25",
			"ServiceFeeLocal": "2400", "ServiceFeeUSD": "1.5", "PartnerFeeLocal": "800", "PartnerFeeUSD": "0.5",
			"TransactionLimitMin": "1000", "TransactionLimitMax": "5000000", "CryptoMaxLimit": "5000", "CryptoMinLimit": "1",
		},
		strings: map[string]string{
			"Currency": "NGN", "Coin": "USDT", "Network": "TRC20", "ChannelID": "05ec29bc-a6c0-4045-8ef1-8701fa991d12",
			"PaymentMethod": "bank", "Settlement": "instant",
		},
		transactionType: QuoteTransactionTypeBuy,
		updatedAt:       time.Date(2026, 4, 12, 9, 15, 30, 0, time.UTC),
		expireAt:        time.Date(2026, 4, 12, 9, 20, 30, 0, time.UTC),
	})
}

func TestFeesService_GetQuote_SendsCryptoAmountAndSell(t *testing.T) {
	params := validQuoteGetParams()
	params.LocalAmount = nil
	params.CryptoAmount = &shared.Amount{Decimal: decimal.RequireFromString("100.5")}
	params.TransactionType = QuoteTransactionTypeSell

	body := getQuoteBody(t, params)
	if value, ok := body["cryptoAmount"]; !ok || value != json.Number("100.5") {
		t.Errorf("cryptoAmount = %v (present %t), want 100.5", value, ok)
	}
	if value, ok := body["localAmount"]; ok {
		t.Errorf("localAmount = %v, want absent", value)
	}
	if value := body["transactionType"]; value != "Sell" {
		t.Errorf("transactionType = %v, want Sell", value)
	}
}

func TestFeesService_GetQuote_SendsWithoutAmounts(t *testing.T) {
	params := validQuoteGetParams()
	params.LocalAmount = nil

	body := getQuoteBody(t, params)
	for _, key := range []string{"localAmount", "cryptoAmount"} {
		if value, ok := body[key]; ok {
			t.Errorf("%s = %v, want absent", key, value)
		}
	}
}

func TestFeesService_GetQuote_SendsUnknownTransactionType(t *testing.T) {
	params := validQuoteGetParams()
	params.TransactionType = "Swap"

	if value := getQuoteBody(t, params)["transactionType"]; value != "Swap" {
		t.Errorf("transactionType = %v, want Swap", value)
	}
}

func TestFeesService_GetQuote_RequiresEveryField(t *testing.T) {
	missing := func(clear func(*QuoteGetParams)) QuoteGetParams {
		params := validQuoteGetParams()
		clear(&params)
		return params
	}
	tests := []struct {
		name       string
		params     QuoteGetParams
		wantFields []string
	}{
		{name: "all empty", params: QuoteGetParams{}, wantFields: []string{"channelId", "coin", "currency", "network", "transactionType"}},
		{name: "currency empty", params: missing(func(p *QuoteGetParams) { p.Currency = "" }), wantFields: []string{"currency"}},
		{name: "coin empty", params: missing(func(p *QuoteGetParams) { p.Coin = "" }), wantFields: []string{"coin"}},
		{name: "network empty", params: missing(func(p *QuoteGetParams) { p.Network = "" }), wantFields: []string{"network"}},
		{name: "channelId empty", params: missing(func(p *QuoteGetParams) { p.ChannelID = "" }), wantFields: []string{"channelId"}},
		{name: "transactionType empty", params: missing(func(p *QuoteGetParams) { p.TransactionType = "" }), wantFields: []string{"transactionType"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, getQuoteRoute)

			quote, err := NewService(client).GetQuote(context.Background(), tt.params)
			if quote != nil {
				t.Errorf("quote = %+v, want nil", quote)
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
			}
			if fields := validationFields(err); !slices.Equal(fields, tt.wantFields) {
				t.Errorf("ValidationError fields = %q, want %q", fields, tt.wantFields)
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

func TestFeesService_GetQuote_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST /business/api/quote": {Status: http.StatusUnauthorized},
	})

	quote, err := NewService(client).GetQuote(context.Background(), validQuoteGetParams())
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) || !shared.IsUnauthorized(err) {
		t.Errorf("err = %v, want an unauthorized *shared.APIError", err)
	}
	if quote != nil {
		t.Errorf("quote = %+v, want nil", quote)
	}
}

func TestQuote_DecodesEveryFieldAndStringNumbers(t *testing.T) {
	const body = `{
		"currency": "KES", "localAmount": 11, "convertedAmount": "12.5", "fiatReceived": 13,
		"coin": "USDC", "network": "ERC20", "channelId": "channel-1", "transactionType": "Sell",
		"rateLocal": 14.25, "cryptoReceived": 15, "cryptoAmount": 16, "networkFeeLocal": 17,
		"networkFeeUSD": 0.18, "serviceFeeLocal": 19, "serviceFeeUSD": 0.2, "partnerFeeLocal": 21,
		"partnerFeeUSD": 0.22, "paymentMethod": "momo", "settlement": "deferred",
		"transactionLimitMin": 23, "transactionLimitMax": 24, "cryptoMaxLimit": 25, "cryptoMinLimit": 26,
		"updatedAt": "2026-05-01T10:00:00.000Z", "expireAt": "2026-05-01T10:05:00.000Z"
	}`
	var quote Quote
	if err := json.Unmarshal([]byte(body), &quote); err != nil {
		t.Fatal(err)
	}
	checkQuote(t, &quote, expectedQuote{
		amounts: map[string]string{
			"LocalAmount": "11", "ConvertedAmount": "12.5", "FiatReceived": "13", "RateLocal": "14.25",
			"CryptoReceived": "15", "CryptoAmount": "16", "NetworkFeeLocal": "17", "NetworkFeeUSD": "0.18",
			"ServiceFeeLocal": "19", "ServiceFeeUSD": "0.2", "PartnerFeeLocal": "21", "PartnerFeeUSD": "0.22",
			"TransactionLimitMin": "23", "TransactionLimitMax": "24", "CryptoMaxLimit": "25", "CryptoMinLimit": "26",
		},
		strings: map[string]string{
			"Currency": "KES", "Coin": "USDC", "Network": "ERC20", "ChannelID": "channel-1",
			"PaymentMethod": "momo", "Settlement": "deferred",
		},
		transactionType: QuoteTransactionTypeSell,
		updatedAt:       time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC),
		expireAt:        time.Date(2026, 5, 1, 10, 5, 0, 0, time.UTC),
	})
}

// expectedQuote holds the values a decoded Quote must equal: decimal strings
// for the amounts and exact strings, both keyed by Go field name.
type expectedQuote struct {
	amounts, strings    map[string]string
	transactionType     QuoteTransactionType
	updatedAt, expireAt time.Time
}

// checkQuote fails the test unless every field of quote equals expected.
func checkQuote(t *testing.T, quote *Quote, expected expectedQuote) {
	t.Helper()
	amounts := map[string]shared.Amount{
		"LocalAmount": quote.LocalAmount, "ConvertedAmount": quote.ConvertedAmount, "FiatReceived": quote.FiatReceived,
		"RateLocal": quote.RateLocal, "CryptoReceived": quote.CryptoReceived, "CryptoAmount": quote.CryptoAmount,
		"NetworkFeeLocal": quote.NetworkFeeLocal, "NetworkFeeUSD": quote.NetworkFeeUSD,
		"ServiceFeeLocal": quote.ServiceFeeLocal, "ServiceFeeUSD": quote.ServiceFeeUSD,
		"PartnerFeeLocal": quote.PartnerFeeLocal, "PartnerFeeUSD": quote.PartnerFeeUSD,
		"TransactionLimitMin": quote.TransactionLimitMin, "TransactionLimitMax": quote.TransactionLimitMax,
		"CryptoMaxLimit": quote.CryptoMaxLimit, "CryptoMinLimit": quote.CryptoMinLimit,
	}
	strings := map[string]string{
		"Currency": quote.Currency, "Coin": quote.Coin, "Network": quote.Network, "ChannelID": quote.ChannelID,
		"PaymentMethod": quote.PaymentMethod, "Settlement": quote.Settlement,
	}
	for name, amount := range amounts {
		checkAmount(t, name, amount, expected.amounts[name])
	}
	for name, value := range strings {
		if value != expected.strings[name] {
			t.Errorf("%s = %q, want %q", name, value, expected.strings[name])
		}
	}
	if quote.TransactionType != expected.transactionType {
		t.Errorf("TransactionType = %q, want %q", quote.TransactionType, expected.transactionType)
	}
	if !quote.UpdatedAt.Equal(expected.updatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", quote.UpdatedAt, expected.updatedAt)
	}
	if !quote.ExpireAt.Equal(expected.expireAt) {
		t.Errorf("ExpireAt = %v, want %v", quote.ExpireAt, expected.expireAt)
	}
}

// TestSandboxGetQuote quotes a Sell of 100 USDT on TRC20 for NGN through the
// first active NG withdraw channel against the sandbox and logs the quote
// (FEE-02, CD-26). The sandbox has no active NG bank channel and quotes a Sell
// only from cryptoAmount (CD-50). It is read-only.
func TestSandboxGetQuote(t *testing.T) {
	client := sandboxtest.Client(t)
	channels, err := referencedata.NewService(client).ListChannels(t.Context(), referencedata.ChannelListParams{Country: "NG"})
	if err != nil {
		t.Fatalf("ListChannels(NG): %s", sandboxtest.ErrorSummary(err))
	}
	channelIndex := slices.IndexFunc(channels, func(channel referencedata.Channel) bool {
		return channel.Status == referencedata.ChannelStatusActive && channel.RampType == referencedata.RampTypeWithdraw
	})
	if channelIndex < 0 {
		t.Skip("sandbox test: no active NG withdraw channel to quote through")
	}

	params := validQuoteGetParams()
	params.LocalAmount = nil
	params.CryptoAmount = &shared.Amount{Decimal: decimal.NewFromInt(100)}
	params.ChannelID = channels[channelIndex].ID
	params.TransactionType = QuoteTransactionTypeSell
	quote, err := NewService(client).GetQuote(t.Context(), params)
	if err != nil {
		t.Fatalf("GetQuote(Sell, NGN, USDT, TRC20, cryptoAmount 100): %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("amounts: local=%s converted=%s fiatReceived=%s crypto=%s cryptoReceived=%s rateLocal=%s",
		quote.LocalAmount, quote.ConvertedAmount, quote.FiatReceived, quote.CryptoAmount, quote.CryptoReceived, quote.RateLocal)
	t.Logf("fees: networkLocal=%s networkUSD=%s serviceLocal=%s serviceUSD=%s partnerLocal=%s partnerUSD=%s",
		quote.NetworkFeeLocal, quote.NetworkFeeUSD, quote.ServiceFeeLocal, quote.ServiceFeeUSD, quote.PartnerFeeLocal, quote.PartnerFeeUSD)
	t.Logf("transactionType=%s expireAt=%s", quote.TransactionType, quote.ExpireAt)
}
