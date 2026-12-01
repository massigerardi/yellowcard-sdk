package referencedata

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/ambulando/yellowcard-sdk/internal/fakeserver"
	"github.com/ambulando/yellowcard-sdk/internal/sandboxtest"
	"github.com/ambulando/yellowcard-sdk/shared"
)

func TestReferenceDataService_ListRates(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/rates": {Status: http.StatusOK, Fixture: "spec/get-rates.json"},
	})

	rates, err := NewService(client).ListRates(context.Background(), RateListParams{Currency: "NGN", Locale: "NG"})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/rates?currency=NGN&locale=NG" {
		t.Errorf("request = %s %s, want GET /business/rates?currency=NGN&locale=NG", requests[0].Method, requests[0].RequestURI)
	}

	if len(rates) != 1 {
		t.Fatalf("len(rates) = %d, want 1", len(rates))
	}
	rate := rates[0]
	if !rate.Buy.Equal(decimal.NewFromInt(1600)) {
		t.Errorf("Buy = %s, want 1600", rate.Buy)
	}
	if !rate.Sell.Equal(decimal.NewFromInt(1550)) {
		t.Errorf("Sell = %s, want 1550", rate.Sell)
	}
	if rate.Locale != "NG" {
		t.Errorf("Locale = %q, want %q", rate.Locale, "NG")
	}
	if rate.RateID != "NGN-USD" {
		t.Errorf("RateID = %q, want %q", rate.RateID, "NGN-USD")
	}
	if rate.Code != "NGN" {
		t.Errorf("Code = %q, want %q", rate.Code, "NGN")
	}
	wantUpdatedAt := time.Date(2024, time.February, 13, 10, 8, 57, 0, time.UTC)
	if !rate.UpdatedAt.Time.Equal(time.UnixMilli(1707818937000)) || !rate.UpdatedAt.Time.Equal(wantUpdatedAt) {
		t.Errorf("UpdatedAt = %s, want %s", rate.UpdatedAt.Time, wantUpdatedAt)
	}
	if rate.UpdatedAt.Location() != time.UTC {
		t.Errorf("UpdatedAt location = %s, want UTC", rate.UpdatedAt.Location())
	}
}

func TestReferenceDataService_ListRates_OptionalFilters(t *testing.T) {
	tests := []struct {
		name    string
		params  RateListParams
		wantURI string
	}{
		{name: "no filters", params: RateListParams{}, wantURI: "/business/rates"},
		{name: "currency only", params: RateListParams{Currency: "NGN"}, wantURI: "/business/rates?currency=NGN"},
		{name: "locale only", params: RateListParams{Locale: "NG"}, wantURI: "/business/rates?locale=NG"},
		{name: "currency needing escape", params: RateListParams{Currency: "N&G="}, wantURI: "/business/rates?currency=N%26G%3D"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{
				"GET /business/rates": {Status: http.StatusOK, Fixture: "spec/get-rates.json"},
			})
			if _, err := NewService(client).ListRates(context.Background(), tt.params); err != nil {
				t.Fatal(err)
			}
			requests := server.Recorded()
			if len(requests) != 1 {
				t.Fatalf("recorded %d requests, want 1", len(requests))
			}
			if requests[0].Method != http.MethodGet || requests[0].RequestURI != tt.wantURI {
				t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, tt.wantURI)
			}
		})
	}
}

func TestRate_DecodesFractionalRatesAndMilliseconds(t *testing.T) {
	const body = `{"buy":1612.345678,"sell":1598.1,"locale":"NG","rateId":"NGN-USD","code":"NGN","updatedAt":1707818937123}`
	var rate Rate
	if err := json.Unmarshal([]byte(body), &rate); err != nil {
		t.Fatal(err)
	}
	if !rate.Buy.Equal(decimal.RequireFromString("1612.345678")) {
		t.Errorf("Buy = %s, want 1612.345678", rate.Buy)
	}
	if !rate.Sell.Equal(decimal.RequireFromString("1598.1")) {
		t.Errorf("Sell = %s, want 1598.1", rate.Sell)
	}
	if !rate.UpdatedAt.Time.Equal(time.UnixMilli(1707818937123)) {
		t.Errorf("UpdatedAt = %s, want %s", rate.UpdatedAt.Time, time.UnixMilli(1707818937123).UTC())
	}
}

func TestReferenceDataService_ListRates_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/rates": {Status: http.StatusUnauthorized},
	})

	rates, err := NewService(client).ListRates(context.Background(), RateListParams{})
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if rates != nil {
		t.Errorf("rates = %v, want nil", rates)
	}
}

// TestSandboxListRates lists rates against the sandbox without a filter
// (CD-27) and with a currency query (CD-1), and checks that every rate has a
// decoded UpdatedAt (CD-8).
func TestSandboxListRates(t *testing.T) {
	client := sandboxtest.Client(t)
	cases := []struct {
		name   string
		params RateListParams
	}{
		{name: "NoFilter", params: RateListParams{}},
		{name: "CurrencyNGN", params: RateListParams{Currency: "NGN"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rates, err := NewService(client).ListRates(t.Context(), tc.params)
			if err != nil {
				t.Fatalf("ListRates(%+v): %v", tc.params, err)
			}
			if len(rates) == 0 {
				t.Fatalf("ListRates(%+v) returned 0 rates, want at least 1", tc.params)
			}
			zeroUpdatedAt := 0
			for _, rate := range rates {
				if rate.UpdatedAt.IsZero() {
					zeroUpdatedAt++
				}
			}
			if zeroUpdatedAt > 0 {
				t.Errorf("ListRates(%+v): %d of %d rates have a zero UpdatedAt", tc.params, zeroUpdatedAt, len(rates))
			}
		})
	}
}
