package sandboxtest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSandboxClient_SkipsWithoutFlag(t *testing.T) {
	t.Setenv("YC_SANDBOX", "")
	reached := false
	passed := t.Run("skip", func(t *testing.T) {
		Client(t)
		reached = true
	})
	if !passed {
		t.Error("subtest failed, want skip")
	}
	if reached {
		t.Error("Client returned without skipping")
	}
}

func TestRequireSandboxWrite_SkipsWithoutFlag(t *testing.T) {
	t.Setenv("YC_SANDBOX_WRITE", "")
	reached := false
	passed := t.Run("skip", func(t *testing.T) {
		RequireWrite(t)
		reached = true
	})
	if !passed {
		t.Error("subtest failed, want skip")
	}
	if reached {
		t.Error("RequireWrite returned without skipping")
	}
}

func TestUniqueSequenceID_Format(t *testing.T) {
	first := UniqueSequenceID(t)
	second := UniqueSequenceID(t)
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

// TestEnvTestPath_IsInModuleRoot proves that sandbox tests in every package
// load the .env.test next to go.mod, not one in their own directory.
func TestEnvTestPath_IsInModuleRoot(t *testing.T) {
	path := EnvTestPath(t)
	if filepath.Base(path) != ".env.test" {
		t.Errorf("EnvTestPath = %q, want a file named .env.test", path)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), "go.mod")); err != nil {
		t.Errorf("directory of %q holds no go.mod: %v", path, err)
	}
	workingDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) == workingDir {
		t.Errorf("EnvTestPath = %q, want it outside the package directory %q", path, workingDir)
	}
}

func TestRandomReceiveUUID_IsVersion4(t *testing.T) {
	uuidPattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first := RandomReceiveUUID(t)
	second := RandomReceiveUUID(t)
	for _, uuid := range []string{first, second} {
		if len(uuid) != 36 {
			t.Errorf("len(%q) = %d, want 36", uuid, len(uuid))
		}
		if !uuidPattern.MatchString(uuid) {
			t.Errorf("%q is not a lowercase version 4 UUID", uuid)
		}
	}
	if first == second {
		t.Errorf("two calls both returned %q, want different values", first)
	}
}
