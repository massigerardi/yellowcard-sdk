package vaults

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestVaultsService_List(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/vaults": {Status: http.StatusOK, Fixture: "spec/get-vaults.json"},
	})

	vaults, err := NewService(client).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/vaults" {
		t.Errorf("request = %s %s, want GET /business/vaults", requests[0].Method, requests[0].RequestURI)
	}

	if len(vaults) != 1 {
		t.Fatalf("len(vaults) = %d, want 1", len(vaults))
	}
	vault := vaults[0]
	if vault.ID != "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45" {
		t.Errorf("ID = %q, want %q", vault.ID, "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45")
	}
	if vault.PartnerID != "00e9b0ed-5391-4cbe-a372-ae30836519f3" {
		t.Errorf("PartnerID = %q, want %q", vault.PartnerID, "00e9b0ed-5391-4cbe-a372-ae30836519f3")
	}
	if vault.Name != "Treasury Vault" {
		t.Errorf("Name = %q, want %q", vault.Name, "Treasury Vault")
	}
}

// TestVault_JSONTagsMatchSpec compares the keys of the fixture's single vault
// with the Vault json tags exactly. encoding/json matches keys
// case-insensitively, so the decode test alone misses a tag whose case
// changed. The get-vaults spec documents no assets, so Assets is skipped.
func TestVault_JSONTagsMatchSpec(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-vaults.json"))
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Vaults []map[string]any `json:"vaults"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Vaults) != 1 {
		t.Fatalf("len(vaults) = %d, want 1", len(envelope.Vaults))
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[Vault](), envelope.Vaults[0], "", map[string]bool{"Assets": true})
}

func TestVaultsService_List_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/vaults": {Status: http.StatusUnauthorized},
	})

	vaults, err := NewService(client).List(context.Background())
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if vaults != nil {
		t.Errorf("vaults = %v, want nil", vaults)
	}
}

// TestSandboxListVaults lists the partner's custody vaults against the sandbox
// and checks that every vault has an ID and a name. It accepts an empty list,
// since vault creation fails in the sandbox account and it may hold no vaults
// (CD-53). It never logs PartnerID.
func TestSandboxListVaults(t *testing.T) {
	client := sandboxtest.Client(t)
	vaults, err := NewService(client).List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	t.Logf("List returned %d vaults", len(vaults))
	for i, vault := range vaults {
		if vault.ID == "" {
			t.Errorf("vaults[%d] has an empty ID", i)
		}
		if vault.Name == "" {
			t.Errorf("vaults[%d] (%s) has an empty Name", i, vault.ID)
		}
		t.Logf("vaults[%d]: ID=%s Name=%s", i, vault.ID, vault.Name)
	}
}
