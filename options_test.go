package yellowcard

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestNew_RejectsInvalidBaseURL(t *testing.T) {
	for _, baseURL := range []string{
		"http://api.yellowcard.io",
		"ftp://api.yellowcard.io",
		"api.yellowcard.io",
		"https://api.yellowcard.io/business",
		"https://api.yellowcard.io//",
		"https://api.yellowcard.io?x=1",
		"https://api.yellowcard.io#frag",
		"https://user:s3cret@api.yellowcard.io",
	} {
		t.Run(baseURL, func(t *testing.T) {
			client, err := New("test-api-key", "test-secret-key", WithBaseURL(baseURL))
			if client != nil {
				t.Error("client is non-nil, want nil")
			}
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.HasPrefix(err.Error(), "yellowcard:") {
				t.Errorf("err = %q, want prefix \"yellowcard:\"", err)
			}
		})
	}
}

func TestNew_AcceptsBaseURL(t *testing.T) {
	for _, test := range []struct {
		baseURL string
		want    string
	}{
		{"http://localhost:8080", "http://localhost:8080"},
		{"http://127.0.0.1:9", "http://127.0.0.1:9"},
		{"http://[::1]:9", "http://[::1]:9"},
		{"https://api.yellowcard.io/", "https://api.yellowcard.io"},
	} {
		t.Run(test.baseURL, func(t *testing.T) {
			client, err := New("test-api-key", "test-secret-key", WithBaseURL(test.baseURL))
			if err != nil {
				t.Fatal(err)
			}
			if client.http.BaseURL() != test.want {
				t.Errorf("baseURL = %q, want %q", client.http.BaseURL(), test.want)
			}
		})
	}
}

func TestNew_SandboxBaseURL(t *testing.T) {
	sandboxClient, err := New("test-api-key", "test-secret-key", WithSandbox())
	if err != nil {
		t.Fatal(err)
	}
	if sandboxClient.http.BaseURL() != "https://sandbox.api.yellowcard.io" {
		t.Errorf("sandbox baseURL = %q, want \"https://sandbox.api.yellowcard.io\"", sandboxClient.http.BaseURL())
	}

	defaultClient, err := New("test-api-key", "test-secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if defaultClient.http.BaseURL() != "https://api.yellowcard.io" {
		t.Errorf("default baseURL = %q, want \"https://api.yellowcard.io\"", defaultClient.http.BaseURL())
	}
}

func TestNew_DefaultTimeout(t *testing.T) {
	client, err := New("test-api-key", "test-secret-key")
	if err != nil {
		t.Fatal(err)
	}
	if client.http.HTTPClient().Timeout != 30*time.Second {
		t.Errorf("Timeout = %v, want 30s", client.http.HTTPClient().Timeout)
	}
}

func TestNew_RejectsNilHTTPClient(t *testing.T) {
	client, err := New("test-api-key", "test-secret-key", WithHTTPClient(nil))
	if client != nil {
		t.Error("client is non-nil, want nil")
	}
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.HasPrefix(err.Error(), "yellowcard:") {
		t.Errorf("err = %q, want prefix \"yellowcard:\"", err)
	}
}

func TestNew_DoesNotMutateCallerClient(t *testing.T) {
	callerClient := &http.Client{Timeout: 5 * time.Second}
	client, err := New("test-api-key", "test-secret-key", WithHTTPClient(callerClient))
	if err != nil {
		t.Fatal(err)
	}

	if callerClient.CheckRedirect != nil {
		t.Error("caller CheckRedirect was set, want nil")
	}
	if callerClient.Timeout != 5*time.Second {
		t.Errorf("caller Timeout = %v, want 5s", callerClient.Timeout)
	}

	storedClient := client.http.HTTPClient()
	if storedClient == callerClient {
		t.Error("stored client is the caller's pointer, want a copy")
	}
	if storedClient.Timeout != 5*time.Second {
		t.Errorf("stored Timeout = %v, want 5s", storedClient.Timeout)
	}
	if storedClient.CheckRedirect == nil {
		t.Error("stored CheckRedirect is nil, want refuseRedirect")
	}
}

func TestNew_ErrorOmitsCredentials(t *testing.T) {
	for _, baseURL := range []string{
		"https://user:s3cret@api.yellowcard.io",
		"https://user:s3cret@api.yellowcard.io:bad",
	} {
		t.Run(baseURL, func(t *testing.T) {
			_, err := New("test-api-key", "test-secret-key", WithBaseURL(baseURL))
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			for _, secret := range []string{"s3cret", "test-api-key", "test-secret-key"} {
				if strings.Contains(err.Error(), secret) {
					t.Errorf("err = %q, contains %q", err, secret)
				}
			}
		})
	}
}
