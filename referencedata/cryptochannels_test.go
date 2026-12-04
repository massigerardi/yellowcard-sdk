package referencedata

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// assertCryptoChannelLimits checks that a limit map holds exactly the wanted
// currency codes and whole-number amounts.
func assertCryptoChannelLimits(t *testing.T, field string, got map[string]shared.Amount, want map[string]int64) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("len(%s) = %d, want %d (%v)", field, len(got), len(want), got)
	}
	for currency, wantAmount := range want {
		gotAmount, found := got[currency]
		if !found {
			t.Errorf("%s[%q] missing", field, currency)
			continue
		}
		if !gotAmount.Equal(decimal.NewFromInt(wantAmount)) {
			t.Errorf("%s[%q] = %s, want %d", field, currency, gotAmount, wantAmount)
		}
	}
}

func TestReferenceDataService_ListCryptoChannels(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/channels/crypto": {Status: http.StatusOK, Fixture: "spec/get-channels-crypto.json"},
	})

	channels, err := NewService(client).ListCryptoChannels(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/channels/crypto" {
		t.Errorf("request = %s %s, want GET /business/channels/crypto", requests[0].Method, requests[0].RequestURI)
	}

	if len(channels) != 1 {
		t.Fatalf("len(channels) = %d, want 1", len(channels))
	}
	channel := channels[0]
	if channel.ID != "usdt" {
		t.Errorf("ID = %q, want %q", channel.ID, "usdt")
	}
	if channel.Code != "USDT" {
		t.Errorf("Code = %q, want %q", channel.Code, "USDT")
	}
	if channel.Description != "Tether USD" {
		t.Errorf("Description = %q, want %q", channel.Description, "Tether USD")
	}
	if !reflect.DeepEqual(channel.Zones, []string{"africa"}) {
		t.Errorf("Zones = %q, want [africa]", channel.Zones)
	}
	if channel.DefaultNetwork != "TRC20" {
		t.Errorf("DefaultNetwork = %q, want %q", channel.DefaultNetwork, "TRC20")
	}
	if channel.IsUTXOBased {
		t.Error("IsUTXOBased = true, want false")
	}
	if !channel.Enabled {
		t.Error("Enabled = false, want true")
	}

	if len(channel.Networks) != 1 {
		t.Errorf("len(Networks) = %d, want 1 (%v)", len(channel.Networks), channel.Networks)
	}
	network, found := channel.Networks["TRC20"]
	if !found {
		t.Fatalf("Networks[%q] missing; keys: %v", "TRC20", channel.Networks)
	}
	wantNetwork := shared.CryptoChannelNetwork{
		Activities:      []string{"send"},
		AddressRegex:    "^T[1-9A-HJ-NP-Za-km-z]{33}$",
		ChainCurrencyID: "tron-trx",
		ExplorerURL:     "https://tronscan.org/#/transaction/",
		Name:            "Tron (TRC20)",
		Enabled:         true,
		NativeAsset:     "TRX",
		Network:         "TRC20",
		RequiresMemo:    false,
		WidgetEnabled:   true,
		ContractAddress: "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t",
	}
	if !reflect.DeepEqual(network, wantNetwork) {
		t.Errorf("Networks[TRC20] = %+v, want %+v", network, wantNetwork)
	}

	assertCryptoChannelLimits(t, "BuyMinLocal", channel.BuyMinLocal, map[string]int64{"NGN": 1000, "KES": 500})
	assertCryptoChannelLimits(t, "BuyMaxLocal", channel.BuyMaxLocal, map[string]int64{"NGN": 500000, "KES": 250000})
	assertCryptoChannelLimits(t, "SellMinLocal", channel.SellMinLocal, map[string]int64{"NGN": 2000})
	assertCryptoChannelLimits(t, "SellMaxLocal", channel.SellMaxLocal, map[string]int64{"NGN": 1000000})
}

func TestCryptoChannel_DecodesTrueFlagsAndFractionalLimits(t *testing.T) {
	const body = `{"code":"XRP","isUTXOBased":true,"enabled":true,` +
		`"networks":{"XRPL":{"network":"XRPL","enabled":true,"requiresMemo":true,"widgetEnabled":false},` +
		`"XLM":{"network":"XLM","enabled":true,"requiresMemo":true,"widgetEnabled":false}},` +
		`"buyMinLocal":{"NGN":1000.25},"sellMaxLocal":{"NGN":"1000000.5"}}`
	var channel shared.CryptoChannel
	if err := json.Unmarshal([]byte(body), &channel); err != nil {
		t.Fatal(err)
	}
	if !channel.IsUTXOBased {
		t.Error("IsUTXOBased = false, want true")
	}
	if !channel.Enabled {
		t.Error("Enabled = false, want true")
	}
	if len(channel.Networks) != 2 {
		t.Errorf("len(Networks) = %d, want 2 (%v)", len(channel.Networks), channel.Networks)
	}
	for _, key := range []string{"XRPL", "XLM"} {
		network, found := channel.Networks[key]
		if !found {
			t.Errorf("Networks[%q] missing", key)
			continue
		}
		if network.Network != key {
			t.Errorf("Networks[%q].Network = %q, want %q", key, network.Network, key)
		}
		if !network.Enabled {
			t.Errorf("Networks[%q].Enabled = false, want true", key)
		}
		if !network.RequiresMemo {
			t.Errorf("Networks[%q].RequiresMemo = false, want true", key)
		}
		if network.WidgetEnabled {
			t.Errorf("Networks[%q].WidgetEnabled = true, want false", key)
		}
	}
	if got := channel.BuyMinLocal["NGN"]; !got.Equal(decimal.RequireFromString("1000.25")) {
		t.Errorf("BuyMinLocal[NGN] = %s, want 1000.25", got)
	}
	if got := channel.SellMaxLocal["NGN"]; !got.Equal(decimal.RequireFromString("1000000.5")) {
		t.Errorf("SellMaxLocal[NGN] = %s, want 1000000.5", got)
	}
}

func TestReferenceDataService_ListCryptoChannels_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/channels/crypto": {Status: http.StatusUnauthorized},
	})

	channels, err := NewService(client).ListCryptoChannels(context.Background())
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

// TestSandboxListCryptoChannels lists crypto channels against the sandbox and
// checks that every channel has a code and that the networks maps are keyed by
// a non-empty network name.
func TestSandboxListCryptoChannels(t *testing.T) {
	client := sandboxtest.Client(t)
	channels, err := NewService(client).ListCryptoChannels(t.Context())
	if err != nil {
		t.Fatalf("ListCryptoChannels: %v", err)
	}
	if len(channels) == 0 {
		t.Fatal("ListCryptoChannels returned 0 channels, want at least 1")
	}
	withNetworks := 0
	for i, channel := range channels {
		if channel.Code == "" {
			t.Errorf("channels[%d] (id %q) has an empty Code", i, channel.ID)
		}
		if len(channel.Networks) > 0 {
			withNetworks++
		}
		for key := range channel.Networks {
			if key == "" {
				t.Errorf("channels[%d] (%s) has an empty Networks key", i, channel.Code)
			}
		}
	}
	if withNetworks == 0 {
		t.Errorf("none of the %d channels has a Networks entry, want at least 1", len(channels))
	}
	t.Logf("ListCryptoChannels returned %d channels, %d with networks", len(channels), withNetworks)
}
