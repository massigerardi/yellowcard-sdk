package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// newTestHTTPClient creates a Client pointed at the given test server.
func newTestHTTPClient(srv *httptest.Server) *Client {
	return New("test-api-key", "test-secret", srv.URL, &http.Client{Timeout: 30 * time.Second})
}

func TestClientAuthHeadersGET(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "YcHmacV1 test-api-key:") {
			t.Errorf("Authorization = %q, want prefix \"YcHmacV1 test-api-key:\"", auth)
		}
		ts := r.Header.Get("X-YC-Timestamp")
		if ts == "" {
			t.Error("X-YC-Timestamp header missing")
		}
		if _, err := time.Parse(time.RFC3339, ts); err != nil {
			t.Errorf("X-YC-Timestamp not RFC3339: %q", ts)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{}`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer srv.Close()

	var out struct{}
	if err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/test", nil, &out); err != nil {
		t.Fatal(err)
	}
}

func TestClientAuthHeadersPOST(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "YcHmacV1 test-api-key:") {
			t.Errorf("Authorization = %q", auth)
		}
		if r.Header.Get("X-YC-Timestamp") == "" {
			t.Error("X-YC-Timestamp header missing")
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{}`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer srv.Close()

	var out struct{}
	if err := newTestHTTPClient(srv).Do(context.Background(), http.MethodPost, "/test", map[string]string{"k": "v"}, &out); err != nil {
		t.Fatal(err)
	}
}

func TestClientDecodeResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewEncoder(w).Encode(map[string]string{"foo": "bar"}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	var out struct {
		Foo string `json:"foo"`
	}
	if err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/test", nil, &out); err != nil {
		t.Fatal(err)
	}
	if out.Foo != "bar" {
		t.Errorf("Foo = %q, want \"bar\"", out.Foo)
	}
}

func TestClientAPIError4xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(map[string]string{
			"code":    "INVALID_REQUEST",
			"message": "bad input",
		}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer srv.Close()

	err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	apiErr, ok := err.(*shared.APIError)
	if !ok {
		t.Fatalf("err type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want 400", apiErr.StatusCode)
	}
	if apiErr.Code != "INVALID_REQUEST" {
		t.Errorf("Code = %q, want \"INVALID_REQUEST\"", apiErr.Code)
	}
	if apiErr.Message != "bad input" {
		t.Errorf("Message = %q, want \"bad input\"", apiErr.Message)
	}
}

func TestClientAPIError5xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/test", nil, nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	apiErr, ok := err.(*shared.APIError)
	if !ok {
		t.Fatalf("err type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want 500", apiErr.StatusCode)
	}
}

func TestClientNoErrorOn2xx(t *testing.T) {
	for _, status := range []int{200, 201, 204} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
		}))
		err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/test", nil, nil)
		srv.Close()
		if err != nil {
			t.Errorf("status %d: unexpected error: %v", status, err)
		}
	}
}

func TestClient_DoesNotFollowRedirects(t *testing.T) {
	var elsewhereHits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(http.StatusMovedPermanently)
		if _, err := w.Write([]byte(`{"foo":"redirected"}`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	})
	mux.HandleFunc("/elsewhere", func(w http.ResponseWriter, r *http.Request) {
		elsewhereHits.Add(1)
		if _, err := w.Write([]byte(`{"foo":"elsewhere"}`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	out := struct {
		Foo string `json:"foo"`
	}{Foo: "original"}
	err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/start", nil, &out)
	if hits := elsewhereHits.Load(); hits != 0 {
		t.Errorf("/elsewhere hit %d times, want 0", hits)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v (%T), want *APIError", err, err)
	}
	if apiErr.StatusCode != http.StatusMovedPermanently {
		t.Errorf("StatusCode = %d, want 301", apiErr.StatusCode)
	}
	if out.Foo != "original" {
		t.Errorf("out.Foo = %q, want \"original\"", out.Foo)
	}
}

func TestClient_DoesNotRetryServerErrors(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	err := newTestHTTPClient(srv).Do(context.Background(), http.MethodPost, "/test", map[string]string{"k": "v"}, nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("server hit %d times, want 1", got)
	}
}

func TestClient_SendsUserAgent(t *testing.T) {
	var received atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Store(r.Header.Get("User-Agent"))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	if err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/test", nil, nil); err != nil {
		t.Fatal(err)
	}
	got, _ := received.Load().(string)
	if got != UserAgent {
		t.Errorf("User-Agent = %q, want %q", got, UserAgent)
	}
	if !strings.HasPrefix(got, "yellowcard-sdk-go/") {
		t.Errorf("User-Agent = %q, want prefix \"yellowcard-sdk-go/\"", got)
	}
}

// jsonStringOfLength returns a JSON string literal that is exactly length bytes long.
func jsonStringOfLength(length int) string {
	return `"` + strings.Repeat("a", length-2) + `"`
}

func TestClient_AcceptsResponseAtSizeCap(t *testing.T) {
	body := jsonStringOfLength(maxResponseBytes)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer srv.Close()

	var out string
	if err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/test", nil, &out); err != nil {
		t.Fatal(err)
	}
	if len(out) != maxResponseBytes-2 {
		t.Errorf("decoded length = %d, want %d", len(out), maxResponseBytes-2)
	}
}

func TestClient_RejectsOversizedResponse(t *testing.T) {
	body := jsonStringOfLength(maxResponseBytes + 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer srv.Close()

	var out string
	err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/test", nil, &out)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "exceeds") {
		t.Errorf("err = %q, want it to contain \"exceeds\"", err)
	}
	if out != "" {
		t.Errorf("out has %d bytes, want it left empty", len(out))
	}
}
