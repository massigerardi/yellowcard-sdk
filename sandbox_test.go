package yellowcard

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/ambulando/yellowcard-sdk/internal/dotenv"
)

// sandboxClient returns a Client for the YellowCard sandbox. It skips the test
// unless YC_SANDBOX=1, loads .env.test when present (variables already set in
// the environment win), and skips when YC_API_KEY or YC_SECRET_KEY is empty.
func sandboxClient(t *testing.T) *Client {
	t.Helper()
	if os.Getenv("YC_SANDBOX") != "1" {
		t.Skip("sandbox test: set YC_SANDBOX=1 to run against the YellowCard sandbox")
	}
	if err := dotenv.Load(".env.test"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("sandbox test: %v", err)
	}
	apiKey := os.Getenv("YC_API_KEY")
	secretKey := os.Getenv("YC_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		t.Skip("sandbox test: YC_API_KEY and YC_SECRET_KEY must be set; copy .env.test.example to .env.test and fill them in")
	}
	client, err := New(apiKey, secretKey, WithSandbox())
	if err != nil {
		t.Fatalf("sandbox test: %v", err)
	}
	return client
}

// requireSandboxWrite skips a state-changing sandbox test unless
// YC_SANDBOX_WRITE=1.
func requireSandboxWrite(t *testing.T) {
	t.Helper()
	if os.Getenv("YC_SANDBOX_WRITE") != "1" {
		t.Skip("sandbox test changes state: set YC_SANDBOX_WRITE=1 to run it")
	}
}

// uniqueSequenceID returns a fresh sequenceId for a sandbox test:
// "sdk-test-" followed by 26 random base32 characters, 35 in total.
func uniqueSequenceID(t *testing.T) string {
	t.Helper()
	return "sdk-test-" + rand.Text()
}

func TestSandboxClient_SkipsWithoutFlag(t *testing.T) {
	t.Setenv("YC_SANDBOX", "")
	reached := false
	passed := t.Run("skip", func(t *testing.T) {
		sandboxClient(t)
		reached = true
	})
	if !passed {
		t.Error("subtest failed, want skip")
	}
	if reached {
		t.Error("sandboxClient returned without skipping")
	}
}

func TestRequireSandboxWrite_SkipsWithoutFlag(t *testing.T) {
	t.Setenv("YC_SANDBOX_WRITE", "")
	reached := false
	passed := t.Run("skip", func(t *testing.T) {
		requireSandboxWrite(t)
		reached = true
	})
	if !passed {
		t.Error("subtest failed, want skip")
	}
	if reached {
		t.Error("requireSandboxWrite returned without skipping")
	}
}

func TestUniqueSequenceID_Format(t *testing.T) {
	first := uniqueSequenceID(t)
	second := uniqueSequenceID(t)
	if first == second {
		t.Errorf("two calls returned the same value %q", first)
	}
	for _, sequenceID := range []string{first, second} {
		suffix, found := strings.CutPrefix(sequenceID, "sdk-test-")
		if !found {
			t.Errorf("%q lacks prefix \"sdk-test-\"", sequenceID)
		}
		if len(sequenceID) != 35 {
			t.Errorf("len(%q) = %d, want 35", sequenceID, len(sequenceID))
		}
		if strings.Trim(suffix, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") != "" {
			t.Errorf("suffix of %q has characters outside A-Z and 2-7", sequenceID)
		}
	}
}
