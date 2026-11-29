package yellowcard

import "fmt"

// redactedValue replaces every credential in formatted output (FND-11).
const redactedValue = "[REDACTED]"

// String describes the transport with its base URL. The API key and secret
// key are never printed, only redactedValue (FND-11).
func (c httpClient) String() string {
	return fmt.Sprintf("yellowcard.httpClient{baseURL: %q, apiKey: %s, secretKey: %s}", c.baseURL, redactedValue, redactedValue)
}

// GoString returns the same text as String, so %#v never prints the
// credentials either (FND-11).
func (c httpClient) GoString() string {
	return c.String()
}

// String describes the client with its base URL. The API key and secret key
// are never printed, only redactedValue (FND-11). It is safe on a zero Client.
func (c Client) String() string {
	baseURL := ""
	if c.http != nil {
		baseURL = c.http.baseURL
	}
	return fmt.Sprintf("yellowcard.Client{baseURL: %q, apiKey: %s, secretKey: %s}", baseURL, redactedValue, redactedValue)
}

// GoString returns the same text as String, so %#v never prints the
// credentials either (FND-11).
func (c Client) GoString() string {
	return c.String()
}
