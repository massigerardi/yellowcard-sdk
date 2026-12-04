package yellowcard

import (
	"net/http"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
)

// TestSandboxGate is the Phase 1 foundations gate (FND-10): signed GETs
// through Client.Do succeed against the sandbox, with and without a query
// string (D-17).
func TestSandboxGate(t *testing.T) {
	apiKey, secretKey := sandboxtest.Credentials(t)
	client, err := New(apiKey, secretKey, WithSandbox())
	if err != nil {
		t.Fatalf("sandbox test: %v", err)
	}
	cases := []struct {
		name        string
		path        string
		expectedKey string
	}{
		{name: "GetAccount", path: "/business/account", expectedKey: "accounts"},
		{name: "GetChannelsWithQuery", path: "/business/channels?country=NG", expectedKey: "channels"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out map[string]any
			if err := client.Do(t.Context(), http.MethodGet, tc.path, nil, &out); err != nil {
				t.Fatalf("GET %s: %v", tc.path, err)
			}
			if _, ok := out[tc.expectedKey]; !ok {
				t.Errorf("GET %s: response has no %s key", tc.path, tc.expectedKey)
			}
		})
	}
}
