package referencedata

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestReferenceDataService_ListChannels(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/channels": {Status: http.StatusOK, Fixture: "spec/get-channels.json"},
	})

	channels, err := NewService(client).ListChannels(context.Background(), ChannelListParams{})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/channels" {
		t.Errorf("request = %s %s, want GET /business/channels", requests[0].Method, requests[0].RequestURI)
	}

	if len(channels) != 1 {
		t.Fatalf("len(channels) = %d, want 1", len(channels))
	}
	channel := channels[0]

	stringFields := []struct {
		name     string
		actual   string
		expected string
	}{
		{"ID", channel.ID, "05ec29bc-a6c0-4045-8ef1-8701fa991d12"},
		{"VendorID", channel.VendorID, "vend_9f3a2b7c"},
		{"Country", channel.Country, "NG"},
		{"Currency", channel.Currency, "NGN"},
		{"CountryCurrency", channel.CountryCurrency, "NG_NGN"},
	}
	for _, field := range stringFields {
		if field.actual != field.expected {
			t.Errorf("%s = %q, want %q", field.name, field.actual, field.expected)
		}
	}

	if channel.RampType != RampTypeWithdraw {
		t.Errorf("RampType = %q, want %q", channel.RampType, RampTypeWithdraw)
	}
	if channel.ChannelType != shared.ChannelTypeBank {
		t.Errorf("ChannelType = %q, want %q", channel.ChannelType, shared.ChannelTypeBank)
	}
	if channel.SettlementType != SettlementTypeInstant {
		t.Errorf("SettlementType = %q, want %q", channel.SettlementType, SettlementTypeInstant)
	}
	statuses := []struct {
		name   string
		actual ChannelStatus
	}{
		{"Status", channel.Status},
		{"WidgetStatus", channel.WidgetStatus},
		{"APIStatus", channel.APIStatus},
		{"CommercialStatus", channel.CommercialStatus},
	}
	for _, field := range statuses {
		if field.actual != ChannelStatusActive {
			t.Errorf("%s = %q, want %q", field.name, field.actual, ChannelStatusActive)
		}
	}

	amounts := []struct {
		name     string
		actual   shared.Amount
		expected string
	}{
		{"FeeUSD", channel.FeeUSD, "0.5"},
		{"FeeLocal", channel.FeeLocal, "800"},
		{"Min", channel.Min, "1000"},
		{"Max", channel.Max, "500000"},
		{"WidgetMin", channel.WidgetMin, "1000"},
		{"WidgetMax", channel.WidgetMax, "500000"},
		{"APIMin", channel.APIMin, "1000"},
		{"APIMax", channel.APIMax, "5000000"},
	}
	for _, field := range amounts {
		if !field.actual.Equal(decimal.RequireFromString(field.expected)) {
			t.Errorf("%s = %s, want %s", field.name, field.actual, field.expected)
		}
	}

	if channel.SuccessThreshold != 0.95 {
		t.Errorf("SuccessThreshold = %v, want 0.95", channel.SuccessThreshold)
	}
	if channel.EstimatedSettlementTime != 300 {
		t.Errorf("EstimatedSettlementTime = %v, want 300", channel.EstimatedSettlementTime)
	}

	expectedTime := time.UnixMilli(1707818937000)
	if !channel.CreatedAt.Equal(expectedTime) {
		t.Errorf("CreatedAt = %v, want %v", channel.CreatedAt, expectedTime)
	}
	if !channel.UpdatedAt.Equal(expectedTime) {
		t.Errorf("UpdatedAt = %v, want %v", channel.UpdatedAt, expectedTime)
	}
}

func TestReferenceDataService_ListChannels_OptionalFilters(t *testing.T) {
	tests := []struct {
		name    string
		params  ChannelListParams
		wantURI string
	}{
		{name: "no filters", params: ChannelListParams{}, wantURI: "/business/channels"},
		{name: "country", params: ChannelListParams{Country: "NG"}, wantURI: "/business/channels?country=NG"},
		{name: "country needing escape", params: ChannelListParams{Country: "N&G="}, wantURI: "/business/channels?country=N%26G%3D"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{
				"GET /business/channels": {Status: http.StatusOK, Fixture: "spec/get-channels.json"},
			})
			if _, err := NewService(client).ListChannels(context.Background(), tt.params); err != nil {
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

func TestReferenceDataService_ListChannels_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/channels": {Status: http.StatusUnauthorized},
	})

	channels, err := NewService(client).ListChannels(context.Background(), ChannelListParams{})
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if channels != nil {
		t.Errorf("channels = %v, want nil", channels)
	}
}

// TestSandboxListChannels lists channels against the sandbox without a filter
// and with a country query (CD-1), and checks that every NG channel has an ID,
// a channel type and country NG (REF-02). It is read-only.
func TestSandboxListChannels(t *testing.T) {
	client := sandboxtest.Client(t)
	t.Run("NoFilter", func(t *testing.T) {
		if _, err := NewService(client).ListChannels(t.Context(), ChannelListParams{}); err != nil {
			t.Fatalf("ListChannels(%+v): %v", ChannelListParams{}, err)
		}
	})
	t.Run("CountryNG", func(t *testing.T) {
		params := ChannelListParams{Country: "NG"}
		channels, err := NewService(client).ListChannels(t.Context(), params)
		if err != nil {
			t.Fatalf("ListChannels(%+v): %v", params, err)
		}
		if len(channels) == 0 {
			t.Fatalf("ListChannels(%+v) returned 0 channels, want at least 1", params)
		}
		for _, channel := range channels {
			if channel.ID == "" || channel.ChannelType == "" || channel.Country != "NG" {
				t.Errorf("channel ID=%q ChannelType=%q Country=%q, want non-empty ID and ChannelType and Country NG", channel.ID, channel.ChannelType, channel.Country)
			}
		}
	})
}
