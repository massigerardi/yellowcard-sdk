package transport

import "fmt"

// redactedValue replaces every credential in formatted output (FND-11).
const redactedValue = "[REDACTED]"

// String describes the transport with its base URL. The API key and secret
// key are never printed, only redactedValue (FND-11).
func (c Client) String() string {
	return fmt.Sprintf("transport.Client{baseURL: %q, apiKey: %s, secretKey: %s}", c.baseURL, redactedValue, redactedValue)
}

// GoString returns the same text as String, so %#v never prints the
// credentials either (FND-11).
func (c Client) GoString() string {
	return c.String()
}
