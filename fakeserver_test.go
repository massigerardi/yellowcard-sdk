package yellowcard

import (
	"bytes"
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
	"time"
)

// fakeAPIKey is the API key the fake server expects in every Authorization header.
const fakeAPIKey = "fake-api-key"

// fakeSecretKey is the secret the fake server verifies every signature with.
const fakeSecretKey = "fake-secret-key"

// fakeRoute is the canned response for one route: a status and a fixture path
// relative to testdata/, served byte for byte. An empty fixture means an empty
// body.
type fakeRoute struct {
	status  int
	fixture string
}

// fakeRequest is one request as the fake server received it.
type fakeRequest struct {
	Method     string
	RequestURI string
	Header     http.Header
	Body       []byte
}

// fakeServer is an http.Handler that verifies every request's signature with
// refSign, serves verbatim fixtures for exact METHOD /escaped/path routes, and
// records every request it receives.
type fakeServer struct {
	report   func(format string, args ...any)
	routes   map[string]fakeRoute
	mu       sync.Mutex
	requests []fakeRequest
}

// newFakeHandler returns a fakeServer that serves routes and sends every
// failed check to report.
func newFakeHandler(report func(format string, args ...any), routes map[string]fakeRoute) *fakeServer {
	return &fakeServer{report: report, routes: routes}
}

// newFakeServer starts an httptest server around newFakeHandler, with t.Errorf
// as the report func, and returns a Client built by New that points at it.
func newFakeServer(t *testing.T, routes map[string]fakeRoute) (*Client, *fakeServer) {
	t.Helper()
	handler := newFakeHandler(t.Errorf, routes)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client, err := New(fakeAPIKey, fakeSecretKey, WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client, handler
}

// ServeHTTP records the request, verifies its timestamp, Authorization,
// User-Agent and Content-Type headers, and answers with the route's fixture.
func (s *fakeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.report("fake server: read body of %s %s: %v", r.Method, r.RequestURI, err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.requests = append(s.requests, fakeRequest{Method: r.Method, RequestURI: r.RequestURI, Header: r.Header.Clone(), Body: body})
	s.mu.Unlock()

	path, _, _ := strings.Cut(r.RequestURI, "?")
	timestamp := r.Header.Get("X-YC-Timestamp")
	signature, hasPrefix := strings.CutPrefix(r.Header.Get("Authorization"), "YcHmacV1 "+fakeAPIKey+":")
	switch {
	case timestamp == "":
		s.report("fake server: %s %s: missing X-YC-Timestamp", r.Method, path)
		w.WriteHeader(http.StatusUnauthorized)
		return
	case !hasPrefix:
		s.report("fake server: %s %s: Authorization lacks prefix %q", r.Method, path, "YcHmacV1 "+fakeAPIKey+":")
		w.WriteHeader(http.StatusUnauthorized)
		return
	case signature != refSign(fakeSecretKey, timestamp, r.Method, path, body):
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
	if route.fixture != "" {
		fixture, err = os.ReadFile(filepath.Join("testdata", route.fixture))
		if err != nil {
			s.report("fake server: read fixture for %s %s: %v", r.Method, path, err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(route.status)
	if _, err := w.Write(fixture); err != nil {
		s.report("fake server: write response for %s %s: %v", r.Method, path, err)
	}
}

// recorded returns a copy of the requests received so far, in arrival order.
func (s *fakeServer) recorded() []fakeRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]fakeRequest(nil), s.requests...)
}

// refSign is the reference YcHmacV1 signer, written from the docs rule and
// independent of the SDK signer: standard-base64 HMAC-SHA256, keyed by
// secretKey, over timestamp + path + method, with the standard-base64 SHA-256
// of body appended for POST or PUT with a non-empty body.
func refSign(secretKey, timestamp, method, path string, body []byte) string {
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

// signedFakeRequest builds a server-side request for target, signed by refSign
// with the fake credentials over the path part of target (never the query),
// with an SDK User-Agent and no Content-Type.
func signedFakeRequest(t *testing.T, method, target string, body []byte) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	path, _, _ := strings.Cut(target, "?")
	timestamp := time.Now().UTC().Format(timestampLayout)
	req.Header.Set("X-YC-Timestamp", timestamp)
	req.Header.Set("Authorization", "YcHmacV1 "+fakeAPIKey+":"+refSign(fakeSecretKey, timestamp, method, path, body))
	req.Header.Set("User-Agent", userAgent)
	return req
}
