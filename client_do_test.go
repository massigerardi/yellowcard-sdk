package yellowcard

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// newFakeServer starts a fake server for routes and returns a Client built by
// New that points at it.
func newFakeServer(t *testing.T, routes map[string]fakeserver.Route) (*Client, *fakeserver.Server) {
	t.Helper()
	_, server := fakeserver.New(t, routes)
	client, err := New(fakeserver.APIKey, fakeserver.SecretKey, WithBaseURL(server.URL))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client, server
}

func TestClientDo_GetAccountThroughFakeServer(t *testing.T) {
	client, server := newFakeServer(t, map[string]fakeserver.Route{
		"GET /business/account": {Status: http.StatusOK, Fixture: "spec/get-account.json"},
	})
	var out map[string]any
	if err := client.Do(t.Context(), http.MethodGet, "/business/account", nil, &out); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if _, ok := out["accounts"]; !ok {
		t.Errorf("response has no accounts key: %v", out)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/account" {
		t.Errorf("request = %s %s, want GET /business/account", requests[0].Method, requests[0].RequestURI)
	}
}

func TestClientDo_QueryIsSentButNotSigned(t *testing.T) {
	client, server := newFakeServer(t, map[string]fakeserver.Route{
		"GET /business/channels": {Status: http.StatusOK},
	})
	if err := client.Do(t.Context(), http.MethodGet, "/business/channels?country=NG", nil, nil); err != nil {
		t.Fatalf("Do: %v", err)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].RequestURI != "/business/channels?country=NG" {
		t.Errorf("RequestURI = %q, want /business/channels?country=NG", requests[0].RequestURI)
	}
}

func TestClientDo_PostsBodyOnce(t *testing.T) {
	client, server := newFakeServer(t, map[string]fakeserver.Route{
		"POST /business/webhooks/": {Status: http.StatusOK},
	})
	body := map[string]any{"url": "https://example.com/hook", "active": false}
	if err := client.Do(t.Context(), http.MethodPost, "/business/webhooks/", body, nil); err != nil {
		t.Fatalf("Do: %v", err)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	var sent map[string]any
	if err := json.Unmarshal(requests[0].Body, &sent); err != nil {
		t.Fatalf("decode recorded body: %v", err)
	}
	if !reflect.DeepEqual(sent, body) {
		t.Errorf("recorded body = %v, want %v", sent, body)
	}
}

func TestClientDo_RejectsPathWithoutLeadingSlash(t *testing.T) {
	for _, path := range []string{"business/account", ".evil.com/business/account", "@evil.com/business/account", ""} {
		t.Run(path, func(t *testing.T) {
			client, server := newFakeServer(t, map[string]fakeserver.Route{})
			err := client.Do(t.Context(), http.MethodGet, path, nil, nil)
			if err == nil || !strings.Contains(err.Error(), "must start with /") {
				t.Errorf("Do(%q) error = %v, want one containing %q", path, err, "must start with /")
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

func TestClientDo_DoubleSlashPathStaysOnHost(t *testing.T) {
	client, server := newFakeServer(t, map[string]fakeserver.Route{
		"GET //evil.com/business/account": {Status: http.StatusOK, Fixture: "spec/get-account.json"},
	})
	var out map[string]any
	if err := client.Do(t.Context(), http.MethodGet, "//evil.com/business/account", nil, &out); err != nil {
		t.Fatalf("Do: %v", err)
	}
	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].RequestURI != "//evil.com/business/account" {
		t.Errorf("RequestURI = %q, want //evil.com/business/account", requests[0].RequestURI)
	}
}

func TestClientDo_ReturnsAPIError(t *testing.T) {
	client, _ := newFakeServer(t, map[string]fakeserver.Route{
		"GET /business/account": {Status: http.StatusNotFound},
	})
	err := client.Do(t.Context(), http.MethodGet, "/business/account", nil, nil)
	if !shared.IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error %v is not an *APIError", err)
	}
	if apiErr.Path != "/business/account" || apiErr.Method != http.MethodGet {
		t.Errorf("APIError = %s %s, want GET /business/account", apiErr.Method, apiErr.Path)
	}
}
