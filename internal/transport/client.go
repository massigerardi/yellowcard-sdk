// Package transport is the signed HTTP client that every service package
// shares. It marshals the body once, signs the request that is actually sent
// (YcHmacV1), refuses redirects, caps the response size and turns a non-2xx
// response into a *shared.APIError. Only yellowcard.New builds one.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

// sdkVersion is the release version sent in the User-Agent. The release
// commit sets it (see docs/RELEASING.md).
const sdkVersion = "0.1.0"

// UserAgent identifies the SDK on every request (CD-23).
const UserAgent = "yellowcard-sdk-go/" + sdkVersion

// maxResponseBytes is the largest response body the client accepts (CD-18).
const maxResponseBytes = 10 << 20

// Client is the signed HTTP client shared by all services.
type Client struct {
	credentials *credentials
	baseURL     string
	http        *http.Client
}

// credentials holds the API key and secret key behind a pointer. fmt cannot
// call Client.String through an unexported field, and for a bad verb such as
// %s on a service struct it prints the *Client raw; the pointer makes that
// print an address instead of the credentials (FND-11).
type credentials struct {
	apiKey    string
	secretKey string
}

// New copies sender so that redirects can be refused without mutating the
// caller's client. baseURL must already be validated.
func New(apiKey, secretKey, baseURL string, sender *http.Client) *Client {
	httpCopy := *sender
	httpCopy.CheckRedirect = refuseRedirect
	return &Client{
		credentials: &credentials{apiKey: apiKey, secretKey: secretKey},
		baseURL:     baseURL,
		http:        &httpCopy,
	}
}

// BaseURL returns the origin every request is sent to.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// HTTPClient returns the copied *http.Client that sends every request.
func (c *Client) HTTPClient() *http.Client {
	return c.http
}

// refuseRedirect stops the HTTP client from following any redirect, so a 3xx
// is returned to Do as is (CD-7).
func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// Do executes an authenticated API request and decodes the JSON response into out.
// Pass nil body for GET/DELETE requests. Pass a non-nil value to serialize as JSON.
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	if !strings.HasPrefix(path, "/") {
		return fmt.Errorf("yellowcard: path %q must start with /", path)
	}
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("yellowcard: marshal request: %w", err)
		}
	}

	// String joining, not url.Parse, keeps a //host path on the configured host.
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("yellowcard: build request: %w", err)
	}
	if len(bodyBytes) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", UserAgent)
	timestamp := time.Now().UTC().Format(TimestampLayout)
	req.Header.Set("X-YC-Timestamp", timestamp)
	req.Header.Set("Authorization", "YcHmacV1 "+c.credentials.apiKey+":"+sign(c.credentials.secretKey, timestamp, req.Method, req.URL.EscapedPath(), bodyBytes))

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("yellowcard: http: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := readResponseBody(resp.Body)
	if err != nil {
		if statusMayBeProcessed(resp.StatusCode) {
			return &shared.UnreadableResponseError{StatusCode: resp.StatusCode, Err: err}
		}
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return newAPIError(method, req.URL.EscapedPath(), resp.StatusCode, respBody)
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return &shared.UnreadableResponseError{StatusCode: resp.StatusCode, Err: fmt.Errorf("yellowcard: decode response: %w", err)}
		}
	}
	return nil
}

// statusMayBeProcessed reports whether a response with status may come from a
// request the server processed: a 2xx, or a 5xx (CD-47).
func statusMayBeProcessed(status int) bool {
	return (status >= 200 && status < 300) || status >= 500
}

// readResponseBody reads at most maxResponseBytes from body and returns an
// error, rather than truncating, when the body is longer (CD-18).
func readResponseBody(body io.Reader) ([]byte, error) {
	respBody, err := io.ReadAll(io.LimitReader(body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("yellowcard: read response: %w", err)
	}
	if len(respBody) > maxResponseBytes {
		return nil, fmt.Errorf("yellowcard: response body exceeds %d bytes", maxResponseBytes)
	}
	return respBody, nil
}

// Get sends a GET request and decodes the response into out.
func (c *Client) Get(ctx context.Context, path string, out any) error {
	return c.Do(ctx, http.MethodGet, path, nil, out)
}

// Post sends a POST request with body and decodes the response into out.
func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPost, path, body, out)
}

// Put sends a PUT request with body and decodes the response into out.
func (c *Client) Put(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPut, path, body, out)
}

// Delete sends a DELETE request without a body.
func (c *Client) Delete(ctx context.Context, path string) error {
	return c.Do(ctx, http.MethodDelete, path, nil, nil)
}
