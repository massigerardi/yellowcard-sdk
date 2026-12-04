package yellowcard

import (
	"fmt"
	"strings"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
)

func TestRedact_ClientFormatters(t *testing.T) {
	client, err := New(testkit.RedactTestAPIKey, testkit.RedactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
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
	}
}

// TestRedact_ServiceFormatters covers the services that hold the transport
// in an unexported field. A bad verb such as %s makes fmt print that field
// raw, without calling transport.Client.String, so only the credentials
// pointer keeps them out of the output.
func TestRedact_ServiceFormatters(t *testing.T) {
	client, err := New(testkit.RedactTestAPIKey, testkit.RedactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{
		"*referencedata.Service": client.ReferenceData,
		"referencedata.Service":  *client.ReferenceData,
		"*receives.Service":      client.Receives,
		"receives.Service":       *client.Receives,
		"*payments.Service":      client.Payments,
		"payments.Service":       *client.Payments,
		"*sends.Service":         client.Sends,
		"sends.Service":          *client.Sends,
	}
	for name, value := range values {
		for formatter, output := range testkit.RedactionOutputs(value) {
			if strings.Contains(output, "SENTINEL") {
				t.Errorf("%s output of %s contains a credential", formatter, name)
			}
		}
	}
}

func TestRedact_StringIsStable(t *testing.T) {
	client, err := New(testkit.RedactTestAPIKey, testkit.RedactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	firstTransportString := client.http.String()
	secondTransportString := client.http.String()
	if firstTransportString != secondTransportString {
		t.Error("transport.Client String differs between calls")
	}
	if client.http.GoString() != client.http.String() {
		t.Error("transport.Client GoString differs from String")
	}
	firstClientString := client.String()
	secondClientString := client.String()
	if firstClientString != secondClientString {
		t.Error("Client String differs between calls")
	}
	if client.GoString() != client.String() {
		t.Error("Client GoString differs from String")
	}
}

func TestRedact_NilValues(t *testing.T) {
	var nilClient *Client
	var nilHTTPClient *transport.Client
	for name, value := range map[string]any{"nil *Client": nilClient, "nil *transport.Client": nilHTTPClient, "Client{}": Client{}} {
		for formatter, output := range testkit.RedactionOutputs(value) {
			if strings.Contains(output, "SENTINEL") {
				t.Errorf("%s output of %s contains a credential", formatter, name)
			}
		}
	}
	if fmt.Sprintf("%v", nilClient) != "<nil>" {
		t.Errorf("%%v output of nil *Client is not <nil>")
	}
	if fmt.Sprintf("%v", nilHTTPClient) != "<nil>" {
		t.Errorf("%%v output of nil *transport.Client is not <nil>")
	}
}
