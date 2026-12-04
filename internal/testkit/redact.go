package testkit

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// Both credentials share the token SENTINEL, so a partial leak of either is caught.
const (
	RedactTestAPIKey    = "redact-test-api-key-SENTINEL"
	RedactTestSecretKey = "redact-test-secret-SENTINEL"
)

// RedactionOutputs formats value with every formatter FND-11 covers, keyed by
// formatter name.
func RedactionOutputs(value any) map[string]string {
	var textBuffer, jsonBuffer bytes.Buffer
	slog.New(slog.NewTextHandler(&textBuffer, nil)).Info("redact", slog.Any("value", value))
	slog.New(slog.NewJSONHandler(&jsonBuffer, nil)).Info("redact", slog.Any("value", value))
	return map[string]string{
		"%v":        fmt.Sprintf("%v", value),
		"%+v":       fmt.Sprintf("%+v", value),
		"%#v":       fmt.Sprintf("%#v", value),
		"%s":        fmt.Sprintf("%s", value),
		"slog text": textBuffer.String(),
		"slog JSON": jsonBuffer.String(),
	}
}

// AssertMasked checks the RedactionOutputs of value and of &value (REL-03):
// no output contains SENTINEL, the %v output contains [REDACTED], and the %v
// and slog JSON outputs contain every string in visible.
func AssertMasked[T any](t testing.TB, value T, visible ...string) {
	t.Helper()
	for _, formatted := range []any{value, &value} {
		outputs := RedactionOutputs(formatted)
		for formatter, output := range outputs {
			if strings.Contains(output, "SENTINEL") {
				t.Errorf("%s output of %T contains personal data: %s", formatter, formatted, output)
			}
		}
		if !strings.Contains(outputs["%v"], "[REDACTED]") {
			t.Errorf("%%v output of %T does not contain [REDACTED]: %s", formatted, outputs["%v"])
		}
		for _, want := range visible {
			for _, formatter := range []string{"%v", "slog JSON"} {
				if !strings.Contains(outputs[formatter], want) {
					t.Errorf("%s output of %T does not contain %q: %s", formatter, formatted, want, outputs[formatter])
				}
			}
		}
	}
}
