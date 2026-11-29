package yellowcard

import (
	"net/http"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

// channelsSpecRoutes serves the get-channels spec fixture.
var channelsSpecRoutes = map[string]fakeRoute{
	"GET /business/channels": {status: http.StatusOK, fixture: "spec/get-channels.json"},
}

// requireSingleChannelsRequest fails unless the fake server recorded exactly
// one GET with the expected RequestURI.
func requireSingleChannelsRequest(t *testing.T, server *fakeServer, expectedURI string) {
	t.Helper()
	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != expectedURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, expectedURI)
	}
}

func TestNetworksService_Channels_DecodesSpecFixture(t *testing.T) {
	client, server := newFakeServer(t, channelsSpecRoutes)
	channels, err := client.Networks.Channels(t.Context(), "")
	if err != nil {
		t.Fatalf("Channels: %v", err)
	}
	requireSingleChannelsRequest(t, server, "/business/channels")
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
	if channel.ChannelType != ChannelTypeBank {
		t.Errorf("ChannelType = %q, want %q", channel.ChannelType, ChannelTypeBank)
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
		actual   Amount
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

func TestNetworksService_Channels_CountryQuery(t *testing.T) {
	client, server := newFakeServer(t, channelsSpecRoutes)
	if _, err := client.Networks.Channels(t.Context(), "NG"); err != nil {
		t.Fatalf("Channels: %v", err)
	}
	requireSingleChannelsRequest(t, server, "/business/channels?country=NG")
}

// TestSandboxNetworksService_Channels lists channels against the sandbox with
// and without the country query (REF-02). It is read-only.
func TestSandboxNetworksService_Channels(t *testing.T) {
	client := sandboxClient(t)
	t.Run("NoCountry", func(t *testing.T) {
		if _, err := client.Networks.Channels(t.Context(), ""); err != nil {
			t.Fatalf("Channels(\"\"): %v", err)
		}
	})
	t.Run("CountryNG", func(t *testing.T) {
		channels, err := client.Networks.Channels(t.Context(), "NG")
		if err != nil {
			t.Fatalf("Channels(\"NG\"): %v", err)
		}
		if len(channels) == 0 {
			t.Fatal("Channels(\"NG\") returned no channels")
		}
		for _, channel := range channels {
			if channel.ID == "" || channel.ChannelType == "" || channel.Country != "NG" {
				t.Errorf("channel ID=%q ChannelType=%q Country=%q, want non-empty ID and ChannelType and Country NG", channel.ID, channel.ChannelType, channel.Country)
			}
		}
	})
}
