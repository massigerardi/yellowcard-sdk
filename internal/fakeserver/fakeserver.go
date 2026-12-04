// Package fakeserver is the offline test server every package's tests share.
// It verifies every request signature with RefSign, an independent reference
// signer, serves verbatim fixtures from the module-root testdata/ for exact
// METHOD /escaped/path routes, and records every request. An unknown route or
// a bad signature fails the test; there is no bypass.
package fakeserver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
)

// APIKey is the API key the fake server expects in every Authorization header.
const APIKey = "fake-api-key"

// SecretKey is the secret the fake server verifies every signature with.
const SecretKey = "fake-secret-key"

// Route is the canned response for one route: a status and a fixture path
// relative to testdata/, served byte for byte. An empty fixture means an empty
// body.
type Route struct {
	Status  int
	Fixture string
}

// Request is one request as the fake server received it.
type Request struct {
	Method     string
	RequestURI string
	Header     http.Header
	Body       []byte
}

// Server is an http.Handler that verifies every request's signature with
// RefSign, serves verbatim fixtures for exact METHOD /escaped/path routes, and
// records every request it receives. URL is the base URL of the httptest
// server New starts around it.
type Server struct {
	URL      string
	report   func(format string, args ...any)
	routes   map[string]Route
	mu       sync.Mutex
	requests []Request
}

// NewHandler returns a Server that serves routes and sends every failed check
// to report.
func NewHandler(report func(format string, args ...any), routes map[string]Route) *Server {
	return &Server{report: report, routes: routes}
}

// New starts an httptest server around NewHandler, with t.Errorf as the
// report func, and returns a transport client with the fake credentials that
// points at it. Tests that need a yellowcard.Client build one with APIKey,
// SecretKey and Server.URL.
func New(t *testing.T, routes map[string]Route) (*transport.Client, *Server) {
	t.Helper()
	handler := NewHandler(t.Errorf, routes)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	handler.URL = srv.URL
	return transport.New(APIKey, SecretKey, srv.URL, &http.Client{}), handler
}

// ServeHTTP records the request, verifies its timestamp, Authorization,
// User-Agent and Content-Type headers, and answers with the route's fixture.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.report("fake server: read body of %s %s: %v", r.Method, r.RequestURI, err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.requests = append(s.requests, Request{Method: r.Method, RequestURI: r.RequestURI, Header: r.Header.Clone(), Body: body})
	s.mu.Unlock()

	path, _, _ := strings.Cut(r.RequestURI, "?")
	timestamp := r.Header.Get("X-YC-Timestamp")
	signature, hasPrefix := strings.CutPrefix(r.Header.Get("Authorization"), "YcHmacV1 "+APIKey+":")
	switch {
	case timestamp == "":
		s.report("fake server: %s %s: missing X-YC-Timestamp", r.Method, path)
		w.WriteHeader(http.StatusUnauthorized)
		return
	case !hasPrefix:
		s.report("fake server: %s %s: Authorization lacks prefix %q", r.Method, path, "YcHmacV1 "+APIKey+":")
		w.WriteHeader(http.StatusUnauthorized)
		return
	case signature != RefSign(SecretKey, timestamp, r.Method, path, body):
		s.report("fake server: %s %s: signature does not match the reference signer", r.Method, path)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if !strings.HasPrefix(r.Header.Get("User-Agent"), "yellowcard-sdk-go/") {
		s.report("fake server: %s %s: User-Agent %q lacks prefix yellowcard-sdk-go/", r.Method, path, r.Header.Get("User-Agent"))
	}
	if len(body) == 0 && r.Header.Get("Content-Type") != "" {
		s.report("fake server: %s %s: Content-Type %q set on an empty body", r.Method, path, r.Header.Get("Content-Type"))
	}

	route, ok := s.routes[r.Method+" "+path]
	if !ok {
		s.report("fake server: no route for %s %s", r.Method, path)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var fixture []byte
	if route.Fixture != "" {
		fixture, err = readFixture(route.Fixture)
		if err != nil {
			s.report("fake server: read fixture for %s %s: %v", r.Method, path, err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(route.Status)
	if _, err := w.Write(fixture); err != nil {
		s.report("fake server: write response for %s %s: %v", r.Method, path, err)
	}
}

// readFixture reads fixture, a path relative to the module-root testdata/.
func readFixture(fixture string) ([]byte, error) {
	root, err := testkit.Root()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(root, "testdata", fixture))
}

// Recorded returns a copy of the requests received so far, in arrival order.
func (s *Server) Recorded() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

// RefSign is the reference YcHmacV1 signer, written from the docs rule and
// independent of the SDK signer: standard-base64 HMAC-SHA256, keyed by
// secretKey, over timestamp + path + method, with the standard-base64 SHA-256
// of body appended for POST or PUT with a non-empty body.
func RefSign(secretKey, timestamp, method, path string, body []byte) string {
	message := timestamp + path + method
	if (method == http.MethodPost || method == http.MethodPut) && len(body) > 0 {
		digest := sha256.Sum256(body)
		message += base64.StdEncoding.EncodeToString(digest[:])
	}
	mac := hmac.New(sha256.New, []byte(secretKey))
	// hash.Hash.Write never returns an error.
	mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
