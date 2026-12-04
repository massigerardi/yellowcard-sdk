package fakeserver

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/transport"
)

// CapturedRequest records the request line of the last request a capture
// server received.
type CapturedRequest struct {
	Mu         sync.Mutex
	Method     string
	RequestURI string
}

// NewCaptureServer starts a server that records each request's method and
// RequestURI and answers 200 with the literal body null. It returns a
// transport client with test credentials that points at it.
func NewCaptureServer(t *testing.T) (*transport.Client, *CapturedRequest) {
	t.Helper()
	captured := &CapturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Mu.Lock()
		captured.Method = r.Method
		captured.RequestURI = r.RequestURI
		captured.Mu.Unlock()
		if _, err := w.Write([]byte("null")); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	return transport.New("test-api-key", "test-secret", srv.URL, &http.Client{}), captured
}
