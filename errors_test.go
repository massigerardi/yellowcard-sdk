package yellowcard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	e := &APIError{
		StatusCode: 404,
		Code:       "NotFoundError",
		Message:    "missing",
		RawBody:    []byte(`{"secret":"pii-value"}`),
		Method:     "GET",
		Path:       "/business/account",
	}
	got := e.Error()
	for _, want := range []string{"GET", "/business/account", "404", "NotFoundError", "missing"} {
		if !strings.Contains(got, want) {
			t.Errorf("Error() = %q, want it to contain %q", got, want)
		}
	}
	if strings.Contains(got, "pii-value") {
		t.Errorf("Error() = %q, must not contain RawBody", got)
	}
}

func TestIsNotFound_true(t *testing.T) {
	if !IsNotFound(&APIError{StatusCode: 404}) {
		t.Error("IsNotFound(404) = false, want true")
	}
}

func TestIsNotFound_false(t *testing.T) {
	if IsNotFound(&APIError{StatusCode: 400}) {
		t.Error("IsNotFound(400) = true, want false")
	}
}

func TestIsNotFound_nil(t *testing.T) {
	if IsNotFound(nil) {
		t.Error("IsNotFound(nil) = true, want false")
	}
}

func TestIsNotFound_nonAPIError(t *testing.T) {
	if IsNotFound(errors.New("some error")) {
		t.Error("IsNotFound(non-APIError) = true, want false")
	}
}

func TestIsUnauthorized_true(t *testing.T) {
	if !IsUnauthorized(&APIError{StatusCode: 401}) {
		t.Error("IsUnauthorized(401) = false, want true")
	}
}

func TestIsUnauthorized_false(t *testing.T) {
	if IsUnauthorized(&APIError{StatusCode: 403}) {
		t.Error("IsUnauthorized(403) = true, want false")
	}
}

func TestIsUnauthorized_nil(t *testing.T) {
	if IsUnauthorized(nil) {
		t.Error("IsUnauthorized(nil) = true, want false")
	}
}

func TestIsUnauthorized_nonAPIError(t *testing.T) {
	if IsUnauthorized(errors.New("some error")) {
		t.Error("IsUnauthorized(non-APIError) = true, want false")
	}
}

// predicates lists every exported predicate by name.
var predicates = []struct {
	name string
	fn   func(error) bool
}{
	{"IsUnauthorized", IsUnauthorized},
	{"IsForbidden", IsForbidden},
	{"IsNotFound", IsNotFound},
	{"IsValidation", IsValidation},
	{"IsInvalidState", IsInvalidState},
	{"IsExpired", IsExpired},
}

func TestPredicates_StatusBased(t *testing.T) {
	tests := []struct {
		status       int
		unauthorized bool
		forbidden    bool
		notFound     bool
		validation   bool
	}{
		{400, false, false, false, true},
		{401, true, false, false, false},
		{403, false, true, false, false},
		{404, false, false, true, false},
		{409, false, false, false, false},
		{422, false, false, false, true},
		{500, false, false, false, false},
	}
	for _, tt := range tests {
		err := &APIError{StatusCode: tt.status}
		if got := IsUnauthorized(err); got != tt.unauthorized {
			t.Errorf("IsUnauthorized(%d) = %v, want %v", tt.status, got, tt.unauthorized)
		}
		if got := IsForbidden(err); got != tt.forbidden {
			t.Errorf("IsForbidden(%d) = %v, want %v", tt.status, got, tt.forbidden)
		}
		if got := IsNotFound(err); got != tt.notFound {
			t.Errorf("IsNotFound(%d) = %v, want %v", tt.status, got, tt.notFound)
		}
		if got := IsValidation(err); got != tt.validation {
			t.Errorf("IsValidation(%d) = %v, want %v", tt.status, got, tt.validation)
		}
	}
}

func TestPredicates_CodeBased(t *testing.T) {
	tests := []struct {
		code         string
		invalidState bool
		expired      bool
	}{
		{"PaymentInvalidState", true, false},
		{"PaymentExpired", false, true},
		{"paymentexpired", false, false},
		{"PAYMENT_EXPIRED", false, false},
		{"PaymentNotFound", false, false},
		{"", false, false},
	}
	for _, tt := range tests {
		err := &APIError{StatusCode: 400, Code: tt.code}
		if got := IsInvalidState(err); got != tt.invalidState {
			t.Errorf("IsInvalidState(%q) = %v, want %v", tt.code, got, tt.invalidState)
		}
		if got := IsExpired(err); got != tt.expired {
			t.Errorf("IsExpired(%q) = %v, want %v", tt.code, got, tt.expired)
		}
	}
	if !IsValidation(&APIError{StatusCode: 400, Code: "PaymentExpired"}) {
		t.Error("IsValidation(400 PaymentExpired) = false, want true")
	}
}

func TestPredicates_Wrapped(t *testing.T) {
	matching := map[string]*APIError{
		"IsUnauthorized": {StatusCode: 401},
		"IsForbidden":    {StatusCode: 403},
		"IsNotFound":     {StatusCode: 404},
		"IsValidation":   {StatusCode: 422},
		"IsInvalidState": {StatusCode: 400, Code: "PaymentInvalidState"},
		"IsExpired":      {StatusCode: 400, Code: "PaymentExpired"},
	}
	for _, p := range predicates {
		apiErr := matching[p.name]
		wrappedOnce := fmt.Errorf("op: %w", apiErr)
		wrapped := map[string]error{
			"wrapped once":  wrappedOnce,
			"wrapped twice": fmt.Errorf("outer: %w", wrappedOnce),
			"joined":        errors.Join(errors.New("other"), apiErr),
		}
		for label, err := range wrapped {
			if !p.fn(err) {
				t.Errorf("%s(%s) = false, want true", p.name, label)
			}
		}
		if p.fn(nil) {
			t.Errorf("%s(nil) = true, want false", p.name)
		}
		if p.fn(errors.New("plain")) {
			t.Errorf("%s(plain error) = true, want false", p.name)
		}
	}
}

func TestValidationError_Error(t *testing.T) {
	validationErr := &ValidationError{Field: "recipient.name", Message: "is required"}
	if got, want := validationErr.Error(), "yellowcard: recipient.name is required"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	var target *ValidationError
	if !errors.As(errors.Join(errors.New("other"), validationErr), &target) {
		t.Fatal("errors.As did not find *ValidationError in errors.Join")
	}
	if target.Field != "recipient.name" {
		t.Errorf("Field = %q, want recipient.name", target.Field)
	}
}

// doAPIError serves status and body once and returns the *APIError from do.
func doAPIError(t *testing.T, status int, body, path string) *APIError {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write body: %v", err)
		}
	}))
	defer srv.Close()

	err := newTestHTTPClient(srv).do(context.Background(), http.MethodGet, path, nil, nil)
	apiErr, ok := err.(*APIError)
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
	if !IsNotFound(apiErr) {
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
