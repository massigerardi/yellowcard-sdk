package referencedata

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestReferenceDataService_GetCountryConfig(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/country/config": {Status: http.StatusOK, Fixture: "spec/get-country-config.json"},
	})

	config, err := NewService(client).GetCountryConfig(context.Background(), CountryConfigGetParams{Country: "NG", Currency: "NGN"})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	const wantURI = "/business/country/config?country=NG&currency=NGN"
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}

	if config.Country != "NG" {
		t.Errorf("Country = %q, want %q", config.Country, "NG")
	}
	if config.Currency != "NGN" {
		t.Errorf("Currency = %q, want %q", config.Currency, "NGN")
	}
	if config.Receive != CountryConfigStatusActive {
		t.Errorf("Receive = %q, want %q", config.Receive, CountryConfigStatusActive)
	}
	if config.Send != CountryConfigStatusActive {
		t.Errorf("Send = %q, want %q", config.Send, CountryConfigStatusActive)
	}

	amounts := []struct {
		name     string
		actual   shared.Amount
		expected string
	}{
		{"ReceiveMin", config.ReceiveMin, "1000"},
		{"ReceiveMax", config.ReceiveMax, "500000"},
		{"SendMin", config.SendMin, "2000"},
		{"SendMax", config.SendMax, "1000000"},
	}
	for _, field := range amounts {
		if !field.actual.Equal(decimal.RequireFromString(field.expected)) {
			t.Errorf("%s = %s, want %s", field.name, field.actual, field.expected)
		}
	}

	expectedChannelTypes := []shared.ChannelType{shared.ChannelTypeBank, shared.ChannelTypeMomo}
	if !reflect.DeepEqual(config.ChannelTypes, expectedChannelTypes) {
		t.Errorf("ChannelTypes = %q, want %q", config.ChannelTypes, expectedChannelTypes)
	}
}

func TestReferenceDataService_GetCountryConfig_QueryEscaping(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/country/config": {Status: http.StatusOK, Fixture: "spec/get-country-config.json"},
	})

	params := CountryConfigGetParams{Country: "N&G=", Currency: "NGN"}
	if _, err := NewService(client).GetCountryConfig(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	const wantURI = "/business/country/config?country=N%26G%3D&currency=NGN"
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

func TestReferenceDataService_GetCountryConfig_RequiresCountryAndCurrency(t *testing.T) {
	tests := []struct {
		name       string
		params     CountryConfigGetParams
		wantFields []string
	}{
		{name: "both empty", params: CountryConfigGetParams{}, wantFields: []string{"country", "currency"}},
		{name: "country empty", params: CountryConfigGetParams{Currency: "NGN"}, wantFields: []string{"country"}},
		{name: "currency empty", params: CountryConfigGetParams{Country: "NG"}, wantFields: []string{"currency"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{
				"GET /business/country/config": {Status: http.StatusOK, Fixture: "spec/get-country-config.json"},
			})

			config, err := NewService(client).GetCountryConfig(context.Background(), tt.params)
			if config != nil {
				t.Errorf("config = %+v, want nil", config)
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
			}
			if fields := countryConfigValidationFields(err); !slices.Equal(fields, tt.wantFields) {
				t.Errorf("ValidationError fields = %q, want %q", fields, tt.wantFields)
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

// countryConfigValidationFields returns the sorted Field values of every
// *ValidationError joined into err.
func countryConfigValidationFields(err error) []string {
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

func TestCountryConfig_DecodesOpenSetValuesAndStringLimits(t *testing.T) {
	const body = `{"receive":"inactive","send":"paused","receiveMin":"1000.50","sendMax":0,"channelTypes":["eft"]}`
	var config CountryConfig
	if err := json.Unmarshal([]byte(body), &config); err != nil {
		t.Fatal(err)
	}
	if config.Receive != CountryConfigStatusInactive {
		t.Errorf("Receive = %q, want %q", config.Receive, CountryConfigStatusInactive)
	}
	if config.Send != CountryConfigStatus("paused") {
		t.Errorf("Send = %q, want %q", config.Send, "paused")
	}
	if !config.ReceiveMin.Equal(decimal.RequireFromString("1000.50")) {
		t.Errorf("ReceiveMin = %s, want 1000.50", config.ReceiveMin)
	}
	if !config.SendMax.IsZero() {
		t.Errorf("SendMax = %s, want 0", config.SendMax)
	}
	if !reflect.DeepEqual(config.ChannelTypes, []shared.ChannelType{shared.ChannelTypeEFT}) {
		t.Errorf("ChannelTypes = %q, want [eft]", config.ChannelTypes)
	}
}

func TestReferenceDataService_GetCountryConfig_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/country/config": {Status: http.StatusUnauthorized},
	})

	config, err := NewService(client).GetCountryConfig(context.Background(), CountryConfigGetParams{Country: "NG", Currency: "NGN"})
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if config != nil {
		t.Errorf("config = %+v, want nil", config)
	}
}

// TestSandboxGetCountryConfig gets the NG/NGN country config against the
// sandbox and checks that the flat object decoded with the queried country and
// currency (REF-05). It is read-only.
func TestSandboxGetCountryConfig(t *testing.T) {
	client := sandboxtest.Client(t)
	params := CountryConfigGetParams{Country: "NG", Currency: "NGN"}
	config, err := NewService(client).GetCountryConfig(t.Context(), params)
	if err != nil {
		t.Fatalf("GetCountryConfig(%+v): %v", params, err)
	}
	if config.Country != "NG" || config.Currency != "NGN" {
		t.Errorf("Country=%q Currency=%q, want NG and NGN", config.Country, config.Currency)
	}
	t.Logf("Receive=%q Send=%q", config.Receive, config.Send)
	t.Logf("ReceiveMin=%s ReceiveMax=%s SendMin=%s SendMax=%s", config.ReceiveMin, config.ReceiveMax, config.SendMin, config.SendMax)
	t.Logf("ChannelTypes=%q", config.ChannelTypes)
}
