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

const specVaultURI = "/business/vaults/7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45"

func TestVaultsService_Get(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + specVaultURI: {Status: http.StatusOK, Fixture: "spec/get-vault.json"},
	})

	vault, err := NewService(client).Get(context.Background(), "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45")
	if err != nil {
		t.Fatal(err)
	}
	assertVaultGet(t, server, specVaultURI)

	if vault.ID != "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45" {
		t.Errorf("ID = %q, want %q", vault.ID, "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45")
	}
	if vault.PartnerID != "00e9b0ed-5391-4cbe-a372-ae30836519f3" {
		t.Errorf("PartnerID = %q, want %q", vault.PartnerID, "00e9b0ed-5391-4cbe-a372-ae30836519f3")
	}
	if vault.Name != "Treasury Vault" {
		t.Errorf("Name = %q, want %q", vault.Name, "Treasury Vault")
	}
	if len(vault.Assets) != 1 {
		t.Fatalf("len(Assets) = %d, want 1", len(vault.Assets))
	}
	asset := vault.Assets[0]
	if asset.ID != "USDT_TRC20" {
		t.Errorf("Assets[0].ID = %q, want %q", asset.ID, "USDT_TRC20")
	}
	if !asset.Available.Equal(decimal.RequireFromString("15000.50")) {
		t.Errorf("Assets[0].Available = %s, want 15000.50", asset.Available)
	}
	if !asset.Pending.Equal(decimal.Zero) {
		t.Errorf("Assets[0].Pending = %s, want 0", asset.Pending)
	}
	if asset.DepositAddress != "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E" {
		t.Errorf("Assets[0].DepositAddress = %q, want %q", asset.DepositAddress, "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E")
	}
}

// TestVaultsService_Get_JSONTagsMatchSpec compares the fixture's keys with the
// Vault and Asset json tags exactly. encoding/json matches keys
// case-insensitively, and CheckDocumentedKeys treats the assets slice as a
// leaf, so the asset object gets its own check.
func TestVaultsService_Get_JSONTagsMatchSpec(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-vault.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vault map[string]any
	if err := json.Unmarshal(data, &vault); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[Vault](), vault, "", nil)

	assets, _ := vault["assets"].([]any)
	if len(assets) != 1 {
		t.Fatalf("len(assets) = %d, want 1", len(assets))
	}
	asset, _ := assets[0].(map[string]any)
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[Asset](), asset, "", nil)
}

func TestVaultsService_Get_EscapesID(t *testing.T) {
	const wantURI = "/business/vaults/a%2Fb%20c%3Fd"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-vault.json"},
	})
	if _, err := NewService(client).Get(context.Background(), "a/b c?d"); err != nil {
		t.Fatal(err)
	}
	assertVaultGet(t, server, wantURI)
}

func TestVaultsService_Get_RejectsUnsafeID(t *testing.T) {
	for _, id := range []string{"", ".", ".."} {
		t.Run(id, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{})

			vault, err := NewService(client).Get(context.Background(), id)
			if vault != nil {
				t.Errorf("vault = %+v, want nil", vault)
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
			}
			if validationErr.Field != "vaultId" {
				t.Errorf("Field = %q, want %q", validationErr.Field, "vaultId")
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

// TestVaultsService_Get_NotFound uses a status-only route: the spec documents
// no 404 body for Get Vault (CD-36).
func TestVaultsService_Get_NotFound(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET " + specVaultURI: {Status: http.StatusNotFound},
	})

	vault, err := NewService(client).Get(context.Background(), "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45")
	if !shared.IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if vault != nil {
		t.Errorf("vault = %+v, want nil", vault)
	}
	assertVaultGet(t, server, specVaultURI)
}

// assertVaultGet checks that server recorded exactly one GET, at wantURI.
func assertVaultGet(t *testing.T, server *fakeserver.Server, wantURI string) {
	t.Helper()
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want GET %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
}

// TestSandboxGetVault gets vaults against the sandbox. NotFound probes an
// unknown, well-formed UUID (CD-36). Found gets the first listed vault, since
// vault creation fails in the sandbox (CD-53), and logs its asset balances.
// It never logs PartnerID.
func TestSandboxGetVault(t *testing.T) {
	client := sandboxtest.Client(t)

	t.Run("NotFound", func(t *testing.T) {
		_, err := NewService(client).Get(t.Context(), sandboxtest.RandomReceiveUUID(t))
		if err == nil {
			t.Fatal("Get unknown ID: err = nil, want a not-found error")
		}
		t.Logf("Get unknown ID: %s", sandboxtest.ErrorSummary(err))
		if !shared.IsNotFound(err) {
			t.Fatalf("Get unknown ID: IsNotFound = false, want true")
		}
	})

	t.Run("Found", func(t *testing.T) {
		listed, err := NewService(client).List(t.Context())
		if err != nil {
			t.Fatalf("List: %s", sandboxtest.ErrorSummary(err))
		}
		if len(listed) == 0 {
			t.Skip("sandbox test: the sandbox account lists no vaults to get")
		}

		vault, err := NewService(client).Get(t.Context(), listed[0].ID)
		if err != nil {
			t.Fatalf("Get: %s", sandboxtest.ErrorSummary(err))
		}
		t.Logf("Get: ID=%s Name=%s, %d assets", vault.ID, vault.Name, len(vault.Assets))
		if vault.ID != listed[0].ID {
			t.Errorf("ID = %q, want %q", vault.ID, listed[0].ID)
		}
		if vault.Name != listed[0].Name {
			t.Errorf("Name = %q, want %q", vault.Name, listed[0].Name)
		}
		for i, asset := range vault.Assets {
			t.Logf("Assets[%d]: ID=%s Available=%s Pending=%s", i, asset.ID, asset.Available, asset.Pending)
			if asset.ID == "" {
				t.Errorf("Assets[%d] has an empty ID", i)
			}
			if asset.DepositAddress == "" {
				t.Errorf("Assets[%d] (%s) has an empty DepositAddress", i, asset.ID)
			}
		}
	})
}
