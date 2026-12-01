package fees

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/ambulando/yellowcard-sdk/internal/fakeserver"
	"github.com/ambulando/yellowcard-sdk/internal/sandboxtest"
	"github.com/ambulando/yellowcard-sdk/shared"
)

var getConfigRoute = map[string]fakeserver.Route{
	"POST /business/fees/get-config": {Status: http.StatusOK, Fixture: "spec/get-transaction-fee-config.json"},
}

// validConfigGetParams returns params with every required field set and
// DirectSettlement false.
func validConfigGetParams() ConfigGetParams {
	return ConfigGetParams{
		TransactionType:  TransactionTypePayment,
		Country:          "NG",
		Currency:         "NGN",
		ChannelType:      shared.ChannelTypeBank,
		DirectSettlement: new(false),
	}
}

// expectedSchedule holds the decimal strings a decoded Schedule must equal,
// with one expectedTier per element of TieredFees.
type expectedSchedule struct {
	minFeeLocal, feePercentage, flatFeeLocal, maxFeeLocal string
	tiers                                                 []expectedTier
}

// expectedTier holds the decimal strings a decoded Tier must equal.
type expectedTier struct {
	minAmount, maxAmount, feeLocal, feePercentage string
}

func TestFeesService_GetConfig(t *testing.T) {
	client, server := fakeserver.New(t, getConfigRoute)

	config, err := NewService(client).GetConfig(context.Background(), validConfigGetParams())
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	const wantURI = "/business/fees/get-config"
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}

	body := decodeConfigBody(t, requests[0].Body)
	wantBody := map[string]any{
		"txType":           "payment",
		"country":          "NG",
		"currency":         "NGN",
		"channelType":      "bank",
		"directSettlement": false,
	}
	if len(body) != len(wantBody) {
		t.Errorf("body = %v, want %v", body, wantBody)
	}
	for key, expected := range wantBody {
		if value, ok := body[key]; !ok || value != expected {
			t.Errorf("%s = %v (present %t), want %v", key, value, ok, expected)
		}
	}

	fixtureSchedule := expectedSchedule{
		minFeeLocal: "100", feePercentage: "1.5", flatFeeLocal: "50", maxFeeLocal: "5000",
		tiers: []expectedTier{{minAmount: "0", maxAmount: "100000", feeLocal: "100", feePercentage: "1.5"}},
	}
	checkSchedule(t, "ServiceFee", config.ServiceFee, fixtureSchedule)
	checkSchedule(t, "PartnerFee", config.PartnerFee, fixtureSchedule)
}

func TestFeesService_GetConfig_SendsTrueDirectSettlement(t *testing.T) {
	client, server := fakeserver.New(t, getConfigRoute)
	params := validConfigGetParams()
	params.DirectSettlement = new(true)
	if _, err := NewService(client).GetConfig(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodeConfigBody(t, server.Recorded()[0].Body)
	if value, ok := body["directSettlement"]; !ok || value != true {
		t.Errorf("directSettlement = %v (present %t), want true", value, ok)
	}
}

func TestFeesService_GetConfig_RequiresEveryField(t *testing.T) {
	missing := func(clear func(*ConfigGetParams)) ConfigGetParams {
		params := validConfigGetParams()
		clear(&params)
		return params
	}
	tests := []struct {
		name       string
		params     ConfigGetParams
		wantFields []string
	}{
		{name: "all empty", params: ConfigGetParams{}, wantFields: []string{"channelType", "country", "currency", "directSettlement", "txType"}},
		{name: "txType empty", params: missing(func(p *ConfigGetParams) { p.TransactionType = "" }), wantFields: []string{"txType"}},
		{name: "country empty", params: missing(func(p *ConfigGetParams) { p.Country = "" }), wantFields: []string{"country"}},
		{name: "currency empty", params: missing(func(p *ConfigGetParams) { p.Currency = "" }), wantFields: []string{"currency"}},
		{name: "channelType empty", params: missing(func(p *ConfigGetParams) { p.ChannelType = "" }), wantFields: []string{"channelType"}},
		{name: "directSettlement nil", params: missing(func(p *ConfigGetParams) { p.DirectSettlement = nil }), wantFields: []string{"directSettlement"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, getConfigRoute)

			config, err := NewService(client).GetConfig(context.Background(), tt.params)
			if config != nil {
				t.Errorf("config = %+v, want nil", config)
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

func TestFeesService_GetConfig_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST /business/fees/get-config": {Status: http.StatusUnauthorized},
	})

	config, err := NewService(client).GetConfig(context.Background(), validConfigGetParams())
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) || !shared.IsUnauthorized(err) {
		t.Errorf("err = %v, want an unauthorized *shared.APIError", err)
	}
	if config != nil {
		t.Errorf("config = %+v, want nil", config)
	}
}

func TestConfig_DecodesEveryFieldAndStringNumbers(t *testing.T) {
	const body = `{
		"serviceFee": {"minFeeLocal": 11, "feePercentage": 1.25, "flatFeeLocal": 13, "maxFeeLocal": 14,
			"tieredFees": [{"minAmount": 15, "maxAmount": 16, "feeLocal": "17.5", "feePercentage": 1.75}]},
		"partnerFee": {"minFeeLocal": 21, "feePercentage": "2.25", "flatFeeLocal": 23, "maxFeeLocal": 24,
			"tieredFees": [{"minAmount": 25, "maxAmount": 26, "feeLocal": 27, "feePercentage": 2.75}]}
	}`
	var config Config
	if err := json.Unmarshal([]byte(body), &config); err != nil {
		t.Fatal(err)
	}
	checkSchedule(t, "ServiceFee", config.ServiceFee, expectedSchedule{
		minFeeLocal: "11", feePercentage: "1.25", flatFeeLocal: "13", maxFeeLocal: "14",
		tiers: []expectedTier{{minAmount: "15", maxAmount: "16", feeLocal: "17.5", feePercentage: "1.75"}},
	})
	checkSchedule(t, "PartnerFee", config.PartnerFee, expectedSchedule{
		minFeeLocal: "21", feePercentage: "2.25", flatFeeLocal: "23", maxFeeLocal: "24",
		tiers: []expectedTier{{minAmount: "25", maxAmount: "26", feeLocal: "27", feePercentage: "2.75"}},
	})
}

// checkSchedule fails the test unless every field of schedule, and of each of
// its tiers, equals expected.
func checkSchedule(t *testing.T, name string, schedule Schedule, expected expectedSchedule) {
	t.Helper()
	checkAmount(t, name+".MinFeeLocal", schedule.MinFeeLocal, expected.minFeeLocal)
	checkAmount(t, name+".FeePercentage", schedule.FeePercentage, expected.feePercentage)
	checkAmount(t, name+".FlatFeeLocal", schedule.FlatFeeLocal, expected.flatFeeLocal)
	checkAmount(t, name+".MaxFeeLocal", schedule.MaxFeeLocal, expected.maxFeeLocal)
	if len(schedule.TieredFees) != len(expected.tiers) {
		t.Fatalf("%s.TieredFees has %d tiers, want %d", name, len(schedule.TieredFees), len(expected.tiers))
	}
	for i, tier := range schedule.TieredFees {
		checkAmount(t, name+".TieredFees.MinAmount", tier.MinAmount, expected.tiers[i].minAmount)
		checkAmount(t, name+".TieredFees.MaxAmount", tier.MaxAmount, expected.tiers[i].maxAmount)
		checkAmount(t, name+".TieredFees.FeeLocal", tier.FeeLocal, expected.tiers[i].feeLocal)
		checkAmount(t, name+".TieredFees.FeePercentage", tier.FeePercentage, expected.tiers[i].feePercentage)
	}
}

// checkAmount fails the test unless actual equals the decimal in expected.
func checkAmount(t *testing.T, name string, actual shared.Amount, expected string) {
	t.Helper()
	if !actual.Equal(decimal.RequireFromString(expected)) {
		t.Errorf("%s = %s, want %s", name, actual, expected)
	}
}

// decodeConfigBody decodes a recorded request body into a map, keeping
// numbers as json.Number.
func decodeConfigBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var decoded map[string]any
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("decode body %s: %v", body, err)
	}
	return decoded
}

// validationFields returns the sorted Field values of every *ValidationError
// joined into err.
func validationFields(err error) []string {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return nil
	}
	var fields []string
	for _, violation := range joined.Unwrap() {
		var validationErr *shared.ValidationError
		if errors.As(violation, &validationErr) {
			fields = append(fields, validationErr.Field)
		}
	}
	slices.Sort(fields)
	return fields
}

// TestSandboxGetFeeConfig gets the send fee config for NG/NGN bank with
// directSettlement false against the sandbox and logs both schedules
// (FEE-01). The sandbox rejects the documented txType values and accepts send
// and receive (CD-49). It is read-only.
func TestSandboxGetFeeConfig(t *testing.T) {
	client := sandboxtest.Client(t)
	params := validConfigGetParams()
	params.TransactionType = "send"
	config, err := NewService(client).GetConfig(t.Context(), params)
	if err != nil {
		t.Fatalf("GetConfig(send, NG, NGN, bank, directSettlement false): %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("ServiceFee: min=%s percentage=%s flat=%s max=%s tiers=%d", config.ServiceFee.MinFeeLocal,
		config.ServiceFee.FeePercentage, config.ServiceFee.FlatFeeLocal, config.ServiceFee.MaxFeeLocal, len(config.ServiceFee.TieredFees))
	t.Logf("PartnerFee: min=%s percentage=%s flat=%s max=%s tiers=%d", config.PartnerFee.MinFeeLocal,
		config.PartnerFee.FeePercentage, config.PartnerFee.FlatFeeLocal, config.PartnerFee.MaxFeeLocal, len(config.PartnerFee.TieredFees))
}
