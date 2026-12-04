package transactions

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// validInternalParams returns valid INTERNAL send params built from the spec
// examples, with a destination vault distinct from the source vault.
func validInternalParams() CustodySendCreateParams {
	return CustodySendCreateParams{
		Token:       "USDT_TRC20",
		Amount:      amount("250.5"),
		Destination: CustodyDestination{Type: shared.CustodyDestinationTypeInternal, VaultID: "0d4f2a1c-9b3e-4c8d-a1e6-7b3e5c9a2f14"},
		VaultID:     "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45",
		SequenceID:  "send-2026-000123",
	}
}

// validExternalParams returns valid EXTERNAL send params with every optional
// field set.
func validExternalParams() CustodySendCreateParams {
	params := validInternalParams()
	params.Destination = CustodyDestination{
		Type:           shared.CustodyDestinationTypeExternal,
		Address:        "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E",
		DestinationTag: "1290478",
	}
	params.EndUserID = "end-user-4471"
	params.CountryCode = "NG"
	params.TravelRuleData = map[string]any{"beneficiaryName": "Jane Doe"}
	params.SenderDetails = &CustodySenderDetails{
		FirstName: "Adaeze",
		LastName:  "Okafor",
		Country:   "NG",
		DOB:       "1990-01-01",
		IDNumber:  "A12345678",
		IDType:    "PASSPORT",
	}
	return params
}

// validUSDBalanceParams returns valid USD_BALANCE send params with the
// required sender fields only.
func validUSDBalanceParams() CustodySendCreateParams {
	params := validInternalParams()
	params.Destination = CustodyDestination{Type: shared.CustodyDestinationTypeUSDBalance}
	params.SenderDetails = &CustodySenderDetails{FirstName: "Adaeze", LastName: "Okafor", Country: "NG"}
	return params
}

// withChange returns params after change has been applied to it.
func withChange(params CustodySendCreateParams, change func(*CustodySendCreateParams)) CustodySendCreateParams {
	change(&params)
	return params
}

// amount returns the Amount for a decimal string.
func amount(value string) shared.Amount {
	return shared.Amount{Decimal: decimal.RequireFromString(value)}
}

// recordedCreateBody checks that server recorded exactly one
// POST /business/sends and returns its body decoded into a map.
func recordedCreateBody(t *testing.T, server *fakeserver.Server) map[string]any {
	t.Helper()
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/sends" {
		t.Errorf("request = %s %s, want POST /business/sends", requests[0].Method, requests[0].RequestURI)
	}
	var body map[string]any
	if err := json.Unmarshal(requests[0].Body, &body); err != nil {
		t.Fatalf("decode body %s: %v", requests[0].Body, err)
	}
	return body
}

// bodyObject returns the JSON object under key in body.
func bodyObject(t *testing.T, body map[string]any, key string) map[string]any {
	t.Helper()
	object, ok := body[key].(map[string]any)
	if !ok {
		t.Fatalf("%s = %v, want a JSON object", key, body[key])
	}
	return object
}

// assertBodyValue checks that key holds want in body. A JSON number decodes
// as float64, so want is a float64 for numbers.
func assertBodyValue(t *testing.T, body map[string]any, key string, want any) {
	t.Helper()
	if value, ok := body[key]; !ok || value != want {
		t.Errorf("%s = %v (present %t), want %v", key, value, ok, want)
	}
}

// sandboxVaultPair returns the IDs of the first two vaults the sandbox account
// lists, the source and the destination of an INTERNAL send. It skips the
// test when fewer than two are listed, since the sandbox cannot create vaults
// (CD-53).
func sandboxVaultPair(t *testing.T, client *transport.Client) (sourceVaultID, destinationVaultID string) {
	t.Helper()
	var listed struct {
		Vaults []struct {
			ID string `json:"id"`
		} `json:"vaults"`
	}
	if err := client.Get(t.Context(), "/business/vaults", &listed); err != nil {
		t.Fatalf("list vaults: %s", sandboxtest.ErrorSummary(err))
	}
	if len(listed.Vaults) < 2 {
		t.Skipf("sandbox test: the sandbox account lists %d vaults, and an INTERNAL send needs two; the sandbox cannot create vaults (CD-53)", len(listed.Vaults))
	}
	return listed.Vaults[0].ID, listed.Vaults[1].ID
}
