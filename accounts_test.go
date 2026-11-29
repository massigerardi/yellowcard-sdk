package yellowcard

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"
)

func TestReferenceDataService_ListAccountBalances(t *testing.T) {
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET /business/account": {status: http.StatusOK, fixture: "spec/get-account.json"},
	})

	balances, err := client.ReferenceData.ListAccountBalances(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/account" {
		t.Errorf("request = %s %s, want GET /business/account", requests[0].Method, requests[0].RequestURI)
	}

	if len(balances) != 1 {
		t.Fatalf("len(balances) = %d, want 1", len(balances))
	}
	balance := balances[0]
	if !balance.Available.Equal(decimal.RequireFromString("5230.75")) {
		t.Errorf("Available = %s, want 5230.75", balance.Available)
	}
	if balance.Currency != "USD" {
		t.Errorf("Currency = %q, want %q", balance.Currency, "USD")
	}
	if balance.CurrencyType != CurrencyTypeFiat {
		t.Errorf("CurrencyType = %q, want %q", balance.CurrencyType, CurrencyTypeFiat)
	}
}

func TestAccountBalance_DecodesFractionalAmountsAndCurrencyTypes(t *testing.T) {
	const body = `[{"available":0.00012345,"currency":"USDT","currencyType":"crypto"},` +
		`{"available":12,"currency":"AAPL","currencyType":"stock"},` +
		`{"available":1,"currency":"XAU","currencyType":"commodity"}]`
	var balances []AccountBalance
	if err := json.Unmarshal([]byte(body), &balances); err != nil {
		t.Fatal(err)
	}
	if len(balances) != 3 {
		t.Fatalf("len(balances) = %d, want 3", len(balances))
	}
	if !balances[0].Available.Equal(decimal.RequireFromString("0.00012345")) {
		t.Errorf("balances[0].Available = %s, want 0.00012345", balances[0].Available)
	}
	if balances[0].Currency != "USDT" {
		t.Errorf("balances[0].Currency = %q, want %q", balances[0].Currency, "USDT")
	}
	if balances[0].CurrencyType != CurrencyTypeCrypto {
		t.Errorf("balances[0].CurrencyType = %q, want %q", balances[0].CurrencyType, CurrencyTypeCrypto)
	}
	if balances[1].CurrencyType != CurrencyTypeStock {
		t.Errorf("balances[1].CurrencyType = %q, want %q", balances[1].CurrencyType, CurrencyTypeStock)
	}
	if balances[2].CurrencyType != CurrencyType("commodity") {
		t.Errorf("balances[2].CurrencyType = %q, want %q", balances[2].CurrencyType, "commodity")
	}
}

func TestReferenceDataService_ListAccountBalances_APIError(t *testing.T) {
	client, _ := newFakeServer(t, map[string]fakeRoute{
		"GET /business/account": {status: http.StatusUnauthorized},
	})

	balances, err := client.ReferenceData.ListAccountBalances(context.Background())
	if !IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if balances != nil {
		t.Errorf("balances = %v, want nil", balances)
	}
}

// TestSandboxListAccountBalances lists the partner balances against the
// sandbox and checks that every balance has a currency and a currency type,
// so real available values decode as Amount (CD-9).
func TestSandboxListAccountBalances(t *testing.T) {
	client := sandboxClient(t)
	balances, err := client.ReferenceData.ListAccountBalances(t.Context())
	if err != nil {
		t.Fatalf("ListAccountBalances: %v", err)
	}
	if len(balances) == 0 {
		t.Fatal("ListAccountBalances returned 0 balances, want at least 1")
	}
	t.Logf("ListAccountBalances returned %d balances", len(balances))
	for i, balance := range balances {
		if balance.Currency == "" {
			t.Errorf("balances[%d] has an empty Currency", i)
		}
		if balance.CurrencyType == "" {
			t.Errorf("balances[%d] (%s) has an empty CurrencyType", i, balance.Currency)
		}
		t.Logf("balances[%d]: %s %s %s", i, balance.Currency, balance.CurrencyType, balance.Available)
	}
}
