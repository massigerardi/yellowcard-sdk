package vaults

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

const specAddressVaultID = "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45"

var generateAddressRoute = map[string]fakeserver.Route{
	"POST /business/addresses": {Status: http.StatusOK, Fixture: "spec/generate-address.json"},
}

func TestVaultsService_GenerateAddress(t *testing.T) {
	client, server := fakeserver.New(t, generateAddressRoute)

	address, err := NewService(client).GenerateAddress(context.Background(), AddressGenerateParams{
		VaultID: specAddressVaultID,
		Token:   "USDT_TRC20",
	})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/addresses" {
		t.Errorf("request = %s %s, want POST /business/addresses", requests[0].Method, requests[0].RequestURI)
	}

	body := decodeCreateBody(t, requests[0].Body)
	if len(body) != 2 {
		t.Errorf("body = %v, want exactly two keys", body)
	}
	if value, ok := body["vaultId"]; !ok || value != specAddressVaultID {
		t.Errorf("vaultId = %v (present %t), want %q", value, ok, specAddressVaultID)
	}
	if value, ok := body["token"]; !ok || value != "USDT_TRC20" {
		t.Errorf("token = %v (present %t), want %q", value, ok, "USDT_TRC20")
	}

	if address.Address != "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E" {
		t.Errorf("Address = %q, want %q", address.Address, "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E")
	}
	if address.Token != "USDT_TRC20" {
		t.Errorf("Token = %q, want %q", address.Token, "USDT_TRC20")
	}
	if address.VaultID != specAddressVaultID {
		t.Errorf("VaultID = %q, want %q", address.VaultID, specAddressVaultID)
	}
}

// TestVaultsService_GenerateAddress_JSONTagsMatchSpec compares the fixture's
// keys with the Address json tags exactly: encoding/json matches keys
// case-insensitively, so the decode test alone would miss a tag typo.
func TestVaultsService_GenerateAddress_JSONTagsMatchSpec(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "generate-address.json"))
	if err != nil {
		t.Fatal(err)
	}
	var address map[string]any
	if err := json.Unmarshal(data, &address); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[Address](), address, "", nil)
}

func TestVaultsService_GenerateAddress_RequiresVaultIDAndToken(t *testing.T) {
	tests := []struct {
		name       string
		params     AddressGenerateParams
		wantFields []string
	}{
		{name: "both empty", params: AddressGenerateParams{}, wantFields: []string{"token", "vaultId"}},
		{name: "vaultId empty", params: AddressGenerateParams{Token: "USDT_TRC20"}, wantFields: []string{"vaultId"}},
		{name: "token empty", params: AddressGenerateParams{VaultID: specAddressVaultID}, wantFields: []string{"token"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, generateAddressRoute)

			address, err := NewService(client).GenerateAddress(context.Background(), tt.params)
			if address != nil {
				t.Errorf("address = %+v, want nil", address)
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
			}
			if fields := addressValidationFields(err); !slices.Equal(fields, tt.wantFields) {
				t.Errorf("ValidationError fields = %q, want %q", fields, tt.wantFields)
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

func TestVaultsService_GenerateAddress_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST /business/addresses": {Status: http.StatusUnauthorized},
	})

	address, err := NewService(client).GenerateAddress(context.Background(), AddressGenerateParams{
		VaultID: specAddressVaultID,
		Token:   "USDT_TRC20",
	})
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if address != nil {
		t.Errorf("address = %+v, want nil", address)
	}
}

// TestSandboxGenerateAddress generates a USDT_TRC20 deposit address for the
// first listed vault, since vault creation fails in the sandbox (CD-53). The
// call may create an address in that vault, so it needs YC_SANDBOX_WRITE=1.
func TestSandboxGenerateAddress(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	listed, err := NewService(client).List(t.Context())
	if err != nil {
		t.Fatalf("List: %s", sandboxtest.ErrorSummary(err))
	}
	if len(listed) == 0 {
		t.Skip("sandbox test: the sandbox account lists no vaults to generate an address for")
	}

	address, err := NewService(client).GenerateAddress(t.Context(), AddressGenerateParams{
		VaultID: listed[0].ID,
		Token:   "USDT_TRC20",
	})
	if err != nil {
		t.Fatalf("GenerateAddress: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("GenerateAddress: Address=%s Token=%s VaultID=%s", address.Address, address.Token, address.VaultID)

	if address.Address == "" {
		t.Error("Address is empty")
	}
	if address.Token != "USDT_TRC20" {
		t.Errorf("Token = %q, want %q", address.Token, "USDT_TRC20")
	}
	if address.VaultID != listed[0].ID {
		t.Errorf("VaultID = %q, want %q", address.VaultID, listed[0].ID)
	}
}

// addressValidationFields returns the sorted Field values of every
// *ValidationError joined into err.
func addressValidationFields(err error) []string {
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
