package transport

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
)

func TestRedact_HTTPClientFormatters(t *testing.T) {
	client := New(testkit.RedactTestAPIKey, testkit.RedactTestSecretKey, "https://api.yellowcard.io", &http.Client{})
	for name, value := range map[string]any{"*Client": client, "Client": *client} {
		outputs := testkit.RedactionOutputs(value)
		for formatter, output := range outputs {
			if strings.Contains(output, "SENTINEL") {
				t.Errorf("%s output of %s contains a credential", formatter, name)
			}
		}
		if !strings.Contains(outputs["%v"], redactedValue) {
			t.Errorf("%%v output of %s does not contain %s", name, redactedValue)
		}
		if !strings.Contains(outputs["%v"], "https://api.yellowcard.io") {
			t.Errorf("%%v output of %s does not contain the base URL", name)
		}
	}
}

func TestRedact_EmptyCredentials(t *testing.T) {
	client := New("", "", "https://api.yellowcard.io", &http.Client{})
	if !strings.Contains(fmt.Sprintf("%v", client), redactedValue) {
		t.Errorf("%%v output of Client with empty credentials does not contain %s", redactedValue)
	}
}
