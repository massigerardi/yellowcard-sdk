package vaults

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

var createVaultRoute = map[string]fakeserver.Route{
	"POST /business/vaults": {Status: http.StatusCreated, Fixture: "spec/create-vault.json"},
}

func TestVaultsService_Create(t *testing.T) {
	client, server := fakeserver.New(t, createVaultRoute)

	vault, err := NewService(client).Create(context.Background(), CreateParams{Name: "Treasury Vault"})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/vaults" {
		t.Errorf("request = %s %s, want POST /business/vaults", requests[0].Method, requests[0].RequestURI)
	}

	body := decodeCreateBody(t, requests[0].Body)
	if len(body) != 1 {
		t.Errorf("body = %v, want exactly one key", body)
	}
	if value, ok := body["name"]; !ok || value != "Treasury Vault" {
		t.Errorf("name = %v (present %t), want %q", value, ok, "Treasury Vault")
	}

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

func TestVaultsService_Create_RequiresName(t *testing.T) {
	client, server := fakeserver.New(t, createVaultRoute)

	vault, err := NewService(client).Create(context.Background(), CreateParams{})
	if vault != nil {
		t.Errorf("vault = %+v, want nil", vault)
	}
	var validationErr *shared.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
	}
	if validationErr.Field != "name" {
		t.Errorf("Field = %q, want %q", validationErr.Field, "name")
	}
	if requests := server.Recorded(); len(requests) != 0 {
		t.Errorf("recorded %d requests, want 0", len(requests))
	}
}

func TestVaultsService_Create_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST /business/vaults": {Status: http.StatusUnauthorized},
	})

	vault, err := NewService(client).Create(context.Background(), CreateParams{Name: "Treasury Vault"})
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if vault != nil {
		t.Errorf("vault = %+v, want nil", vault)
	}
}

// TestSandboxCreateVault creates a vault with a unique sdk-test- name and
// checks that the sandbox returns an ID, a partner ID and the sent name. The
// docs offer no way to delete a vault, so each run leaves one sdk-test- vault
// in the sandbox account. The sandbox answers every valid create with HTTP 500
// InternalServerError, so the test skips on that response (CD-53).
func TestSandboxCreateVault(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	name := sandboxtest.UniqueSequenceID(t)
	vault, err := NewService(client).Create(t.Context(), CreateParams{Name: name})
	var apiErr *shared.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusInternalServerError && apiErr.Code == "InternalServerError" {
		t.Skip("sandbox test: the sandbox answers every valid vault create with HTTP 500 InternalServerError (CD-53)")
	}
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("ID=%s Name=%s", vault.ID, vault.Name)

	if vault.ID == "" {
		t.Error("ID is empty")
	}
	if vault.PartnerID == "" {
		t.Error("PartnerID is empty")
	}
	if vault.Name != name {
		t.Errorf("Name = %q, want %q", vault.Name, name)
	}
}

// decodeCreateBody decodes a recorded create request body into a map.
func decodeCreateBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("decode body %s: %v", body, err)
	}
	return decoded
}
