package transport

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// postPayment sends one POST with a JSON body to /business/payments.
func postPayment(ctx context.Context, client *Client) error {
	var out map[string]any
	return client.Do(ctx, http.MethodPost, "/business/payments", map[string]string{"sequenceId": "recovery-test"}, &out)
}

// newRecoveryServer starts a server for one subtest and closes it when the
// subtest ends.
func newRecoveryServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

// newBlockingServer starts a server whose handler signals arrived and then
// waits until the subtest ends, so the client gives up first. The release
// cleanup runs before srv.Close, so the server closes without hanging.
func newBlockingServer(t *testing.T) (*httptest.Server, <-chan struct{}) {
	t.Helper()
	arrived := make(chan struct{}, 1)
	release := make(chan struct{})
	srv := newRecoveryServer(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case arrived <- struct{}{}:
		default:
		}
		<-release
	})
	t.Cleanup(func() { close(release) })
	return srv, arrived
}

// hijackAndClose reads the request body, then closes the connection without
// a response. With reset, SetLinger(0) makes the close send an RST.
func hijackAndClose(t *testing.T, w http.ResponseWriter, r *http.Request, reset bool) {
	if _, err := io.ReadAll(r.Body); err != nil {
		t.Errorf("read request body: %v", err)
		return
	}
	conn, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		t.Errorf("hijack: %v", err)
		return
	}
	if reset {
		if err := conn.(*net.TCPConn).SetLinger(0); err != nil {
			t.Errorf("SetLinger: %v", err)
		}
	}
	if err := conn.Close(); err != nil {
		t.Errorf("close: %v", err)
	}
}

// respond returns a handler that writes status and body.
func respond(t *testing.T, status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}
}

func assertLookUp(t *testing.T, err error, want bool) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if got := shared.ShouldLookUpBeforeResubmit(err); got != want {
		t.Errorf("ShouldLookUpBeforeResubmit(%q) = %v, want %v", err, got, want)
	}
}

func TestShouldLookUpBeforeResubmit_RealTransport(t *testing.T) {
	oversizedBody := strings.Repeat("a", maxResponseBytes+1)

	t.Run("client timeout", func(t *testing.T) {
		srv, _ := newBlockingServer(t)
		client := New("test-api-key", "test-secret", srv.URL, &http.Client{Timeout: 50 * time.Millisecond})
		assertLookUp(t, postPayment(context.Background(), client), true)
	})

	t.Run("context deadline", func(t *testing.T) {
		srv, _ := newBlockingServer(t)
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		assertLookUp(t, postPayment(ctx, newTestHTTPClient(srv)), true)
	})

	t.Run("context canceled", func(t *testing.T) {
		srv, arrived := newBlockingServer(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			<-arrived
			cancel()
		}()
		assertLookUp(t, postPayment(ctx, newTestHTTPClient(srv)), true)
	})

	t.Run("closed after request", func(t *testing.T) {
		srv := newRecoveryServer(t, func(w http.ResponseWriter, r *http.Request) {
			hijackAndClose(t, w, r, false)
		})
		assertLookUp(t, postPayment(context.Background(), newTestHTTPClient(srv)), true)
	})

	t.Run("reset after request", func(t *testing.T) {
		srv := newRecoveryServer(t, func(w http.ResponseWriter, r *http.Request) {
			hijackAndClose(t, w, r, true)
		})
		assertLookUp(t, postPayment(context.Background(), newTestHTTPClient(srv)), true)
	})

	t.Run("truncated 2xx", func(t *testing.T) {
		srv := newRecoveryServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusCreated)
			if _, err := w.Write([]byte("{")); err != nil {
				t.Errorf("write response: %v", err)
			}
		})
		err := postPayment(context.Background(), newTestHTTPClient(srv))
		assertLookUp(t, err, true)
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("err = %q, want errors.Is io.ErrUnexpectedEOF", err)
		}
	})

	t.Run("undecodable 2xx", func(t *testing.T) {
		srv := newRecoveryServer(t, respond(t, http.StatusCreated, "<html>"))
		err := postPayment(context.Background(), newTestHTTPClient(srv))
		assertLookUp(t, err, true)
		if !strings.HasPrefix(err.Error(), "yellowcard: decode response:") {
			t.Errorf("err = %q, want prefix \"yellowcard: decode response:\"", err)
		}
	})

	t.Run("oversized 2xx", func(t *testing.T) {
		srv := newRecoveryServer(t, respond(t, http.StatusCreated, oversizedBody))
		err := postPayment(context.Background(), newTestHTTPClient(srv))
		assertLookUp(t, err, true)
		if !strings.Contains(err.Error(), "response body exceeds") {
			t.Errorf("err = %q, want it to contain \"response body exceeds\"", err)
		}
	})

	t.Run("503", func(t *testing.T) {
		srv := newRecoveryServer(t, respond(t, http.StatusServiceUnavailable, `{"code":"InternalServerError","message":"x"}`))
		err := postPayment(context.Background(), newTestHTTPClient(srv))
		assertLookUp(t, err, true)
		if _, ok := errors.AsType[*shared.APIError](err); !ok {
			t.Errorf("err = %T, want *shared.APIError", err)
		}
	})

	t.Run("429", func(t *testing.T) {
		srv := newRecoveryServer(t, respond(t, http.StatusTooManyRequests, `{}`))
		assertLookUp(t, postPayment(context.Background(), newTestHTTPClient(srv)), false)
	})

	t.Run("400", func(t *testing.T) {
		srv := newRecoveryServer(t, respond(t, http.StatusBadRequest, `{}`))
		assertLookUp(t, postPayment(context.Background(), newTestHTTPClient(srv)), false)
	})

	t.Run("oversized 4xx", func(t *testing.T) {
		srv := newRecoveryServer(t, respond(t, http.StatusBadRequest, oversizedBody))
		err := postPayment(context.Background(), newTestHTTPClient(srv))
		assertLookUp(t, err, false)
		if _, ok := errors.AsType[*shared.UnreadableResponseError](err); ok {
			t.Errorf("err = %q, want it not wrapped in *shared.UnreadableResponseError", err)
		}
	})

	t.Run("connection refused", func(t *testing.T) {
		srv := httptest.NewServer(respond(t, http.StatusCreated, `{}`))
		srv.Close()
		assertLookUp(t, postPayment(context.Background(), newTestHTTPClient(srv)), false)
	})
}

func TestShouldLookUpBeforeResubmit_SendsOneRequestWithoutIdempotencyKey(t *testing.T) {
	var hits atomic.Int32
	var headers atomic.Value
	srv := newRecoveryServer(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		headers.Store(r.Header.Clone())
		hijackAndClose(t, w, r, false)
	})

	assertLookUp(t, postPayment(context.Background(), newTestHTTPClient(srv)), true)
	if got := hits.Load(); got != 1 {
		t.Errorf("server hit %d times, want 1", got)
	}
	recorded, ok := headers.Load().(http.Header)
	if !ok {
		t.Fatal("no request headers recorded")
	}
	for _, name := range []string{"Idempotency-Key", "X-Idempotency-Key"} {
		if _, present := recorded[name]; present {
			t.Errorf("request has %s header, want none", name)
		}
	}
}
