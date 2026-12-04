// Package sandboxtest is the opt-in gate of every sandbox test. It skips the
// test unless YC_SANDBOX=1, loads the module-root .env.test when present
// (variables already set in the environment win), and hands back the sandbox
// credentials or a transport client for them.
package sandboxtest

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/massigerardi/yellowcard-sdk/internal/dotenv"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
)

// baseURL is the sandbox API origin, the same as yellowcard.SandboxBaseURL
// (CD-19), which this package cannot import.
const baseURL = "https://sandbox.api.yellowcard.io"

// timeout matches the timeout of the default HTTP client yellowcard.New uses.
const timeout = 30 * time.Second

// EnvTestPath returns the path of .env.test in the module root.
func EnvTestPath(t testing.TB) string {
	t.Helper()
	return testkit.Path(t, ".env.test")
}

// Credentials returns the sandbox API key and secret key. It skips the test
// unless YC_SANDBOX=1, loads .env.test when present (variables already set in
// the environment win), and skips when YC_API_KEY or YC_SECRET_KEY is empty.
func Credentials(t *testing.T) (apiKey, secretKey string) {
	t.Helper()
	if os.Getenv("YC_SANDBOX") != "1" {
		t.Skip("sandbox test: set YC_SANDBOX=1 to run against the YellowCard sandbox")
	}
	if err := dotenv.Load(EnvTestPath(t)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("sandbox test: %v", err)
	}
	apiKey = os.Getenv("YC_API_KEY")
	secretKey = os.Getenv("YC_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		t.Skip("sandbox test: YC_API_KEY and YC_SECRET_KEY must be set; copy .env.test.example to .env.test and fill them in")
	}
	return apiKey, secretKey
}

// Client returns a transport client for the YellowCard sandbox, gated like
// Credentials.
func Client(t *testing.T) *transport.Client {
	t.Helper()
	apiKey, secretKey := Credentials(t)
	return transport.New(apiKey, secretKey, baseURL, &http.Client{Timeout: timeout})
}

// RequireWrite skips a state-changing sandbox test unless
// YC_SANDBOX_WRITE=1.
func RequireWrite(t *testing.T) {
	t.Helper()
	if os.Getenv("YC_SANDBOX_WRITE") != "1" {
		t.Skip("sandbox test changes state: set YC_SANDBOX_WRITE=1 to run it")
	}
}

// UniqueSequenceID returns a fresh sequenceId for a sandbox test:
// "sdk-test-" followed by 26 random base32 characters, 35 in total.
func UniqueSequenceID(t *testing.T) string {
	t.Helper()
	return "sdk-test-" + rand.Text()
}
