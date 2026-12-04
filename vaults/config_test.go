package vaults

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestVaultsService_GetConfig(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/vaults/config": {Status: http.StatusOK, Fixture: "spec/get-crypto-config.json"},
	})

	config, err := NewService(client).GetConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	assertVaultGet(t, server, "/business/vaults/config")

	if len(config) != 1 {
		t.Fatalf("len(config) = %d, want 1", len(config))
	}
	token := config[0]
	if token.ID != "usdt" {
		t.Errorf("ID = %q, want %q", token.ID, "usdt")
	}
	if token.Code != "USDT" {
		t.Errorf("Code = %q, want %q", token.Code, "USDT")
	}
	if token.Description != "Tether USD" {
		t.Errorf("Description = %q, want %q", token.Description, "Tether USD")
	}
	if !reflect.DeepEqual(token.Zones, []string{"africa"}) {
		t.Errorf("Zones = %q, want [africa]", token.Zones)
	}
	if token.DefaultNetwork != "TRC20" {
		t.Errorf("DefaultNetwork = %q, want %q", token.DefaultNetwork, "TRC20")
	}
	if token.IsUTXOBased {
		t.Error("IsUTXOBased = true, want false")
	}
	if !token.Enabled {
		t.Error("Enabled = false, want true")
	}

	if len(token.Networks) != 1 {
		t.Errorf("len(Networks) = %d, want 1 (%v)", len(token.Networks), token.Networks)
	}
	network, found := token.Networks["TRC20"]
	if !found {
		t.Fatalf("Networks[%q] missing; keys: %v", "TRC20", token.Networks)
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

	assertConfigLimits(t, "BuyMinLocal", token.BuyMinLocal, map[string]int64{"NGN": 1000, "KES": 500})
	assertConfigLimits(t, "BuyMaxLocal", token.BuyMaxLocal, map[string]int64{"NGN": 500000, "KES": 250000})
	assertConfigLimits(t, "SellMinLocal", token.SellMinLocal, map[string]int64{"NGN": 2000})
	assertConfigLimits(t, "SellMaxLocal", token.SellMaxLocal, map[string]int64{"NGN": 1000000})
}

// assertConfigLimits checks that a limit map holds exactly the wanted
// currency codes and whole-number amounts.
func assertConfigLimits(t *testing.T, field string, got map[string]shared.Amount, want map[string]int64) {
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

// TestVaultsService_GetConfig_JSONTagsMatchSpec compares the fixture's keys
// with the CryptoChannel and CryptoChannelNetwork json tags exactly.
// encoding/json matches keys case-insensitively, and CheckDocumentedKeys
// treats the networks map as a leaf, so the TRC20 network gets its own check.
// The spec gives resources no type or example, so the fixture omits it.
func TestVaultsService_GetConfig_JSONTagsMatchSpec(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-crypto-config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config []map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if len(config) != 1 {
		t.Fatalf("len(config) = %d, want 1", len(config))
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[shared.CryptoChannel](), config[0], "", nil)

	networks, _ := config[0]["networks"].(map[string]any)
	network, _ := networks["TRC20"].(map[string]any)
	if network == nil {
		t.Fatalf("networks[%q] missing or not an object", "TRC20")
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[shared.CryptoChannelNetwork](), network, "", nil)
}

// TestVaultsService_GetConfig_SandboxIndexKeyedObject serves the response the
// sandbox returned on 2026-12-02: an object keyed "0" to "3" instead of the
// documented bare array (CD-35). GetConfig returns its values in index order.
func TestVaultsService_GetConfig_SandboxIndexKeyedObject(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/vaults/config": {Status: http.StatusOK, Fixture: "sandbox/get-crypto-config.json"},
	})

	config, err := NewService(client).GetConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	assertVaultGet(t, server, "/business/vaults/config")

	var codes []string
	for _, token := range config {
		codes = append(codes, token.Code)
	}
	if want := []string{"USDC", "USDT", "CUSD", "PYUSD"}; !reflect.DeepEqual(codes, want) {
		t.Fatalf("codes = %q, want %q", codes, want)
	}
	stellar, found := config[0].Networks["XLM"]
	if !found {
		t.Fatalf("config[0].Networks[%q] missing; keys: %v", "XLM", config[0].Networks)
	}
	if stellar.AddressRegex != "^G[A-Z2-7]{55}$" {
		t.Errorf("XLM AddressRegex = %q, want %q", stellar.AddressRegex, "^G[A-Z2-7]{55}$")
	}
	if !stellar.RequiresMemo {
		t.Error("XLM RequiresMemo = false, want true")
	}
	if tron := config[1].Networks["TRC20"]; tron.AddressRegex != "^T[1-9A-HJ-NP-Za-km-z]{33}$" || tron.RequiresMemo {
		t.Errorf("USDT TRC20 = %+v, want AddressRegex %q and RequiresMemo false", tron, "^T[1-9A-HJ-NP-Za-km-z]{33}$")
	}
}

func TestConfigList_UnmarshalJSON_RejectsIndexGap(t *testing.T) {
	var config configList
	err := json.Unmarshal([]byte(`{"0":{"code":"USDC"},"2":{"code":"USDT"}}`), &config)
	if err == nil {
		t.Fatalf("Unmarshal = nil error, want an error for the missing index key; config = %v", config)
	}
}

func TestVaultsService_GetConfig_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/vaults/config": {Status: http.StatusUnauthorized},
	})

	config, err := NewService(client).GetConfig(context.Background())
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if config != nil {
		t.Errorf("config = %v, want nil", config)
	}
}

// TestSandboxGetVaultConfig gets the custody crypto config against the
// sandbox. It needs no vault, so it is read-only and runs without
// YC_SANDBOX_WRITE.
func TestSandboxGetVaultConfig(t *testing.T) {
	client := sandboxtest.Client(t)
	config, err := NewService(client).GetConfig(t.Context())
	if err != nil {
		t.Fatalf("GetConfig: %s", sandboxtest.ErrorSummary(err))
	}
	if len(config) == 0 {
		t.Fatal("GetConfig returned 0 entries, want at least 1")
	}
	withAddressRegex := 0
	for i, token := range config {
		if token.Code == "" {
			t.Errorf("config[%d] (id %q) has an empty Code", i, token.ID)
		}
		t.Logf("config[%d]: Code=%s, %d networks", i, token.Code, len(token.Networks))
		for key, network := range token.Networks {
			if key == "" {
				t.Errorf("config[%d] (%s) has an empty Networks key", i, token.Code)
			}
			if network.AddressRegex != "" {
				withAddressRegex++
			}
			t.Logf("  %s: AddressRegex=%s RequiresMemo=%t", key, network.AddressRegex, network.RequiresMemo)
		}
	}
	if withAddressRegex == 0 {
		t.Errorf("no network of the %d entries has an AddressRegex, want at least 1", len(config))
	}
}
