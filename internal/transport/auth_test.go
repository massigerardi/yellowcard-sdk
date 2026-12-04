package transport

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
)

func TestSign_KnownAnswerVectors(t *testing.T) {
	file, err := os.Open(testkit.Path(t, "testdata", "signing", "vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var vectors []struct {
		Name      string `json:"name"`
		Secret    string `json:"secret"`
		Timestamp string `json:"timestamp"`
		Method    string `json:"method"`
		Path      string `json:"path"`
		Body      string `json:"body"`
		Signature string `json:"signature"`
	}
	if err := json.NewDecoder(file).Decode(&vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 6 {
		t.Fatalf("got %d vectors, want 6", len(vectors))
	}

	for _, vector := range vectors {
		t.Run(vector.Name, func(t *testing.T) {
			got := sign(vector.Secret, vector.Timestamp, vector.Method, vector.Path, []byte(vector.Body))
			if got != vector.Signature {
				t.Errorf("sign = %q, want %q", got, vector.Signature)
			}
		})
	}
}

func TestSign_TransportGETSignsWirePath(t *testing.T) {
	timestampPattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/business/channels" {
			t.Errorf("request = %s %s, want GET /business/channels", r.Method, r.URL.Path)
		}
		if r.URL.RawQuery != "country=NG" {
			t.Errorf("RawQuery = %q, want %q", r.URL.RawQuery, "country=NG")
		}
		timestamp := r.Header.Get("X-YC-Timestamp")
		if !timestampPattern.MatchString(timestamp) {
			t.Errorf("X-YC-Timestamp = %q, want layout %s", timestamp, TimestampLayout)
		}
		want := "YcHmacV1 test-api-key:" + sign("test-secret", timestamp, http.MethodGet, "/business/channels", nil)
		if got := r.Header.Get("Authorization"); got != want {
			t.Errorf("Authorization = %q, want %q", got, want)
		}
		if _, err := w.Write([]byte(`{}`)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer srv.Close()

	var out struct{}
	if err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, "/business/channels?country=NG", nil, &out); err != nil {
		t.Fatal(err)
	}
}

func TestSign_TransportBodyRequests(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		body   map[string]any
	}{
		{"post payments", http.MethodPost, "/business/payments", map[string]any{"amount": 100.5, "sequenceId": "seq-1"}},
		{"put webhooks", http.MethodPut, "/business/webhooks/", map[string]any{"active": false, "id": "wh-1"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				wirePath, _, _ := strings.Cut(r.RequestURI, "?")
				if r.Method != tc.method || wirePath != tc.path {
					t.Errorf("request = %s %s, want %s %s", r.Method, wirePath, tc.method, tc.path)
				}
				if got := r.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", got)
				}
				wireBody, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("read body: %v", err)
				}
				want := "YcHmacV1 test-api-key:" + sign("test-secret", r.Header.Get("X-YC-Timestamp"), r.Method, wirePath, wireBody)
				if got := r.Header.Get("Authorization"); got != want {
					t.Errorf("Authorization = %q, want %q", got, want)
				}
				if _, err := w.Write([]byte(`{}`)); err != nil {
					t.Errorf("write response: %v", err)
				}
			}))
			defer srv.Close()

			var out struct{}
			if err := newTestHTTPClient(srv).Do(context.Background(), tc.method, tc.path, tc.body, &out); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSign_TransportBodylessRequests(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"post bodyless accept", http.MethodPost, "/business/receive/r-1/accept"},
		{"get escaped segment", http.MethodGet, "/business/receive/a%2Fb"},
		{"delete webhook", http.MethodDelete, "/business/webhooks/wh-1"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method || r.RequestURI != tc.path {
					t.Errorf("request = %s %s, want %s %s", r.Method, r.RequestURI, tc.method, tc.path)
				}
				if got := r.Header.Get("Content-Type"); got != "" {
					t.Errorf("Content-Type = %q, want empty", got)
				}
				if r.ContentLength != 0 {
					t.Errorf("ContentLength = %d, want 0", r.ContentLength)
				}
				want := "YcHmacV1 test-api-key:" + sign("test-secret", r.Header.Get("X-YC-Timestamp"), tc.method, tc.path, nil)
				if got := r.Header.Get("Authorization"); got != want {
					t.Errorf("Authorization = %q, want %q", got, want)
				}
				if _, err := w.Write([]byte(`{}`)); err != nil {
					t.Errorf("write response: %v", err)
				}
			}))
			defer srv.Close()

			var out struct{}
			if err := newTestHTTPClient(srv).Do(context.Background(), tc.method, tc.path, nil, &out); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSign_EmptyBodyEqualsNilBody(t *testing.T) {
	// The post-bodyless-accept vector from testdata/signing/vectors.json.
	const want = "UYNYO161pVwkZoHY38qDhgbA59wv11ym5aIHv8fD40M="
	for name, body := range map[string][]byte{"nil": nil, "empty": {}} {
		got := sign("kat-secret-0123456789", "2026-01-02T03:04:05.678Z", http.MethodPost, "/business/receive/r-1/accept", body)
		if got != want {
			t.Errorf("%s body: sign = %q, want %q", name, got, want)
		}
	}
}
