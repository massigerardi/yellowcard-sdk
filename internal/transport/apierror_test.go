package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// doAPIError serves status and body once and returns the *shared.APIError
// from Do.
func doAPIError(t *testing.T, status int, body, path string) *shared.APIError {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write body: %v", err)
		}
	}))
	defer srv.Close()

	err := newTestHTTPClient(srv).Do(context.Background(), http.MethodGet, path, nil, nil)
	apiErr, ok := err.(*shared.APIError)
	if !ok {
		t.Fatalf("err = %v (%T), want *APIError", err, err)
	}
	return apiErr
}

func TestAPIError_StatusFromHTTPNotBody(t *testing.T) {
	apiErr := doAPIError(t, 404, `{"StatusCode":200,"statusCode":200,"code":"NotFoundError","message":"missing"}`, "/business/account")
	if apiErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
	if apiErr.Code != "NotFoundError" || apiErr.Message != "missing" {
		t.Errorf("Code, Message = %q, %q, want NotFoundError, missing", apiErr.Code, apiErr.Message)
	}
	if !shared.IsNotFound(apiErr) {
		t.Error("IsNotFound = false, want true")
	}
}

func TestAPIError_NonJSONBody(t *testing.T) {
	apiErr := doAPIError(t, 502, "<html>bad gateway</html>", "/business/account?x=1")
	if apiErr.StatusCode != 502 {
		t.Errorf("StatusCode = %d, want 502", apiErr.StatusCode)
	}
	if apiErr.Code != "" || apiErr.Message != "" {
		t.Errorf("Code, Message = %q, %q, want empty", apiErr.Code, apiErr.Message)
	}
	if string(apiErr.RawBody) != "<html>bad gateway</html>" {
		t.Errorf("RawBody = %q, want the HTML body", apiErr.RawBody)
	}
	if apiErr.Method != "GET" || apiErr.Path != "/business/account" {
		t.Errorf("Method, Path = %q, %q, want GET, /business/account", apiErr.Method, apiErr.Path)
	}
}

func TestAPIError_EmptyBody(t *testing.T) {
	apiErr := doAPIError(t, 500, "", "/business/account")
	if apiErr.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", apiErr.StatusCode)
	}
	if len(apiErr.RawBody) != 0 {
		t.Errorf("RawBody = %q, want empty", apiErr.RawBody)
	}
	if apiErr.Code != "" || apiErr.Message != "" {
		t.Errorf("Code, Message = %q, %q, want empty", apiErr.Code, apiErr.Message)
	}
}
