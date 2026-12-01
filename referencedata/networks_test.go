package referencedata

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/ambulando/yellowcard-sdk/internal/fakeserver"
	"github.com/ambulando/yellowcard-sdk/internal/sandboxtest"
	"github.com/ambulando/yellowcard-sdk/internal/testkit"
	"github.com/ambulando/yellowcard-sdk/shared"
)

func TestReferenceDataService_ListNetworks(t *testing.T) {
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/networks": {Status: http.StatusOK, Fixture: "spec/get-networks.json"},
	})

	networks, err := NewService(client).ListNetworks(context.Background(), NetworkListParams{})
	if err != nil {
		t.Fatal(err)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/networks" {
		t.Errorf("request = %s %s, want GET /business/networks", requests[0].Method, requests[0].RequestURI)
	}

	if len(networks) != 1 {
		t.Fatalf("len(networks) = %d, want 1", len(networks))
	}
	network := networks[0]

	stringFields := []struct {
		name     string
		actual   string
		expected string
	}{
		{"ID", network.ID, "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55"},
		{"Name", network.Name, "First Bank of Nigeria"},
		{"Country", network.Country, "NG"},
		{"Code.Value", network.Code.Value, "FIRSTBANK"},
		{"BankID", network.BankID, "011"},
		{"SeerbitID", network.SeerbitID, "58"},
	}
	for _, field := range stringFields {
		if field.actual != field.expected {
			t.Errorf("%s = %q, want %q", field.name, field.actual, field.expected)
		}
	}

	if !reflect.DeepEqual(network.ChannelIDs, []string{"05ec29bc-a6c0-4045-8ef1-8701fa991d12"}) {
		t.Errorf("ChannelIDs = %q, want [05ec29bc-a6c0-4045-8ef1-8701fa991d12]", network.ChannelIDs)
	}
	if network.AccountNumberType != AccountNumberTypeBank {
		t.Errorf("AccountNumberType = %q, want %q", network.AccountNumberType, AccountNumberTypeBank)
	}
	if network.Status != NetworkStatusActive {
		t.Errorf("Status = %q, want %q", network.Status, NetworkStatusActive)
	}
	if network.ChannelType != shared.ChannelTypeBank {
		t.Errorf("ChannelType = %q, want %q", network.ChannelType, shared.ChannelTypeBank)
	}

	expectedTime := time.UnixMilli(1707818937000)
	if !network.CreatedAt.Equal(expectedTime) {
		t.Errorf("CreatedAt = %v, want %v", network.CreatedAt, expectedTime)
	}
	if !network.UpdatedAt.Equal(expectedTime) {
		t.Errorf("UpdatedAt = %v, want %v", network.UpdatedAt, expectedTime)
	}
}

func TestReferenceDataService_ListNetworks_OptionalFilters(t *testing.T) {
	const channelID = "05ec29bc-a6c0-4045-8ef1-8701fa991d12"
	tests := []struct {
		name    string
		params  NetworkListParams
		wantURI string
	}{
		{name: "no filters", params: NetworkListParams{}, wantURI: "/business/networks"},
		{name: "country", params: NetworkListParams{Country: "NG"}, wantURI: "/business/networks?country=NG"},
		{name: "channel ID", params: NetworkListParams{ChannelID: channelID}, wantURI: "/business/networks?channelId=" + channelID},
		{name: "both filters", params: NetworkListParams{Country: "NG", ChannelID: channelID}, wantURI: "/business/networks?channelId=" + channelID + "&country=NG"},
		{name: "country needing escape", params: NetworkListParams{Country: "N&G="}, wantURI: "/business/networks?country=N%26G%3D"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{
				"GET /business/networks": {Status: http.StatusOK, Fixture: "spec/get-networks.json"},
			})
			if _, err := NewService(client).ListNetworks(context.Background(), tt.params); err != nil {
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

func TestNetwork_DecodesFieldsMissingFromSpecExample(t *testing.T) {
	const body = `{"tempDisabledFor":["withdraw"],"featureFlagEnabled":["flagA","flagB"],` +
		`"countryAccountNumberType":"NG_bank","accountNumberType":"phone","status":"inactive","channelType":"momo"}`
	var network Network
	if err := json.Unmarshal([]byte(body), &network); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(network.TempDisabledFor, []string{"withdraw"}) {
		t.Errorf("TempDisabledFor = %q, want [withdraw]", network.TempDisabledFor)
	}
	if !reflect.DeepEqual(network.FeatureFlagEnabled, []string{"flagA", "flagB"}) {
		t.Errorf("FeatureFlagEnabled = %q, want [flagA flagB]", network.FeatureFlagEnabled)
	}
	if network.CountryAccountNumberType != "NG_bank" {
		t.Errorf("CountryAccountNumberType = %q, want %q", network.CountryAccountNumberType, "NG_bank")
	}
	if network.AccountNumberType != AccountNumberTypePhone {
		t.Errorf("AccountNumberType = %q, want %q", network.AccountNumberType, AccountNumberTypePhone)
	}
	if network.Status != NetworkStatusInactive {
		t.Errorf("Status = %q, want %q", network.Status, NetworkStatusInactive)
	}
	if network.ChannelType != shared.ChannelTypeMomo {
		t.Errorf("ChannelType = %q, want %q", network.ChannelType, shared.ChannelTypeMomo)
	}

	var unknownStatusNetwork Network
	if err := json.Unmarshal([]byte(`{"status":"paused"}`), &unknownStatusNetwork); err != nil {
		t.Fatalf("unknown status: %v", err)
	}
	if unknownStatusNetwork.Status != NetworkStatus("paused") {
		t.Errorf("Status = %q, want %q", unknownStatusNetwork.Status, "paused")
	}
}

func TestNetwork_DecodesCodeString(t *testing.T) {
	var network Network
	if err := json.Unmarshal([]byte(`{"code":"FIRSTBANK"}`), &network); err != nil {
		t.Fatal(err)
	}
	if network.Code.Value != "FIRSTBANK" {
		t.Errorf("Code.Value = %q, want %q", network.Code.Value, "FIRSTBANK")
	}
	if network.Code.Branches != nil {
		t.Errorf("Code.Branches = %v, want nil", network.Code.Branches)
	}
}

func TestNetwork_DecodesPerBranchCodes(t *testing.T) {
	var network Network
	if err := json.Unmarshal([]byte(`{"code":{"Changamwe":"52","Migori":"34"}}`), &network); err != nil {
		t.Fatal(err)
	}
	expectedBranches := map[string]string{"Changamwe": "52", "Migori": "34"}
	if !reflect.DeepEqual(network.Code.Branches, expectedBranches) {
		t.Errorf("Code.Branches = %v, want %v", network.Code.Branches, expectedBranches)
	}
	if network.Code.Value != "" {
		t.Errorf("Code.Value = %q, want empty", network.Code.Value)
	}
}

func TestReferenceDataService_ListNetworks_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /business/networks": {Status: http.StatusUnauthorized},
	})

	networks, err := NewService(client).ListNetworks(context.Background(), NetworkListParams{})
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if networks != nil {
		t.Errorf("networks = %v, want nil", networks)
	}
}

// TestSandboxListNetworks lists networks against the sandbox without a filter,
// with a country query and with a channelId query (CD-1), and checks that every
// NG network has an ID and country NG (REF-04). It is read-only.
func TestSandboxListNetworks(t *testing.T) {
	client := sandboxtest.Client(t)
	t.Run("NoFilter", func(t *testing.T) {
		if _, err := NewService(client).ListNetworks(t.Context(), NetworkListParams{}); err != nil {
			t.Fatalf("ListNetworks(%+v): %v", NetworkListParams{}, err)
		}
	})
	var nigeriaNetworks []Network
	t.Run("CountryNG", func(t *testing.T) {
		params := NetworkListParams{Country: "NG"}
		networks, err := NewService(client).ListNetworks(t.Context(), params)
		if err != nil {
			t.Fatalf("ListNetworks(%+v): %v", params, err)
		}
		if len(networks) == 0 {
			t.Fatalf("ListNetworks(%+v) returned 0 networks, want at least 1", params)
		}
		for _, network := range networks {
			if network.ID == "" || network.Country != "NG" {
				t.Errorf("network ID=%q Country=%q, want non-empty ID and Country NG", network.ID, network.Country)
			}
		}
		nigeriaNetworks = networks
	})
	t.Run("ChannelID", func(t *testing.T) {
		channelID := firstNetworkChannelID(nigeriaNetworks)
		if channelID == "" {
			t.Skip("no NG network lists a channel ID, so there is no channelId to filter by")
		}
		params := NetworkListParams{ChannelID: channelID}
		networks, err := NewService(client).ListNetworks(t.Context(), params)
		if err != nil {
			t.Fatalf("ListNetworks(%+v): %v", params, err)
		}
		t.Logf("ListNetworks(%+v) returned %d networks", params, len(networks))
	})
}

// firstNetworkChannelID returns the first channel ID listed by any of the
// networks, or "" when none lists one.
func firstNetworkChannelID(networks []Network) string {
	for _, network := range networks {
		if len(network.ChannelIDs) > 0 {
			return network.ChannelIDs[0]
		}
	}
	return ""
}

func TestNetworkModel(t *testing.T) {
	t.Run("Unmarshal network", func(t *testing.T) {
		filepath := testkit.Path(t, "testdata", "network.json")
		var network Network
		content, err := os.ReadFile(filepath)
		if err != nil {
			t.Error(err)
			return
		}
		err = json.Unmarshal(content, &network)
		if err != nil {
			t.Error(err)
			return
		}
		if network.ID == "" {
			t.Error("ID should not be empty")
		}
	})
	t.Run("Unmarshal networks", func(t *testing.T) {
		filepath := testkit.Path(t, "testdata", "networks.json")
		var networks struct {
			Networks []Network `json:"networks"`
		}
		content, err := os.ReadFile(filepath)
		if err != nil {
			t.Error(err)
			return
		}
		err = json.Unmarshal(content, &networks)
		if err != nil {
			t.Error(err)
			return
		}
		if networks.Networks == nil || len(networks.Networks) == 0 {
			t.Error("Networks should not be empty")
		}
	})
}
