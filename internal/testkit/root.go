// Package testkit holds the test helpers that more than one package needs:
// module-root paths for testdata/ and .env.test, the documented-property
// walkers, the formatter outputs of the redaction tests and the
// *shared.ValidationError matchers. It imports no package of this module
// except shared.
package testkit

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Root returns the module root: the nearest directory, from the working
// directory up, that holds go.mod. go test runs each package in its own
// directory, so tests resolve testdata/ and .env.test against Root.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("testkit: no go.mod above the working directory")
		}
		dir = parent
	}
}

// Path joins elem onto the module root and fails the test when the root
// cannot be found.
func Path(t testing.TB, elem ...string) string {
	t.Helper()
	root, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(append([]string{root}, elem...)...)
}
