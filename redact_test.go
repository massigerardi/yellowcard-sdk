package yellowcard

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// Both credentials share the token SENTINEL, so a partial leak of either is caught.
const (
	redactTestAPIKey    = "redact-test-api-key-SENTINEL"
	redactTestSecretKey = "redact-test-secret-SENTINEL"
)

// redactionOutputs formats value with every formatter FND-11 covers, keyed by
// formatter name.
func redactionOutputs(value any) map[string]string {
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

func TestRedact_HTTPClientFormatters(t *testing.T) {
	client, err := New(redactTestAPIKey, redactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]any{"*httpClient": client.http, "httpClient": *client.http} {
		outputs := redactionOutputs(value)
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

func TestRedact_ClientFormatters(t *testing.T) {
	client, err := New(redactTestAPIKey, redactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]any{"*Client": client, "Client": *client} {
		outputs := redactionOutputs(value)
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
// raw, without calling httpClient.String, so only the credentials pointer
// keeps them out of the output.
func TestRedact_ServiceFormatters(t *testing.T) {
	client, err := New(redactTestAPIKey, redactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{
		"*ReferenceDataService": client.ReferenceData,
		"ReferenceDataService":  *client.ReferenceData,
		"*ReceivesService":      client.Receives,
		"ReceivesService":       *client.Receives,
	}
	for name, value := range values {
		for formatter, output := range redactionOutputs(value) {
			if strings.Contains(output, "SENTINEL") {
				t.Errorf("%s output of %s contains a credential", formatter, name)
			}
		}
	}
}

func TestRedact_StringIsStable(t *testing.T) {
	client, err := New(redactTestAPIKey, redactTestSecretKey, WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	if client.http.String() != client.http.String() {
		t.Error("httpClient String differs between calls")
	}
	if client.http.GoString() != client.http.String() {
		t.Error("httpClient GoString differs from String")
	}
	if client.String() != client.String() {
		t.Error("Client String differs between calls")
	}
	if client.GoString() != client.String() {
		t.Error("Client GoString differs from String")
	}
}

func TestRedact_EmptyCredentials(t *testing.T) {
	client, err := New("", "", WithBaseURL("https://api.yellowcard.io"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fmt.Sprintf("%v", client.http), redactedValue) {
		t.Errorf("%%v output of httpClient with empty credentials does not contain %s", redactedValue)
	}
}

func TestRedact_NilValues(t *testing.T) {
	var nilClient *Client
	var nilHTTPClient *httpClient
	for name, value := range map[string]any{"nil *Client": nilClient, "nil *httpClient": nilHTTPClient, "Client{}": Client{}} {
		for formatter, output := range redactionOutputs(value) {
			if strings.Contains(output, "SENTINEL") {
				t.Errorf("%s output of %s contains a credential", formatter, name)
			}
		}
	}
	if fmt.Sprintf("%v", nilClient) != "<nil>" {
		t.Errorf("%%v output of nil *Client is not <nil>")
	}
	if fmt.Sprintf("%v", nilHTTPClient) != "<nil>" {
		t.Errorf("%%v output of nil *httpClient is not <nil>")
	}
}
