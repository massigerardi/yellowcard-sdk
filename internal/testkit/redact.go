package testkit

import (
	"bytes"
	"fmt"
	"log/slog"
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
