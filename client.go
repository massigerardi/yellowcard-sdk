package yellowcard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// sdkVersion is the SDK version sent in the User-Agent. REL-06 sets the
// release value.
const sdkVersion = "0.1.0-dev"

// userAgent identifies the SDK on every request (CD-23).
const userAgent = "yellowcard-sdk-go/" + sdkVersion

// maxResponseBytes is the largest response body the client accepts (CD-18).
const maxResponseBytes = 10 << 20

type httpClient struct {
	credentials *credentials
	baseURL     string
	http        *http.Client
}

// credentials holds the API key and secret key behind a pointer. fmt cannot
// call httpClient.String through an unexported field, and for a bad verb
// such as %s on a service struct it prints the *httpClient raw; the pointer
// makes that print an address instead of the credentials (FND-11).
type credentials struct {
	apiKey    string
	secretKey string
}

// newHTTPClient copies cfg.httpClient so that redirects can be refused without
// mutating the caller's client.
func newHTTPClient(apiKey, secretKey string, cfg *config) *httpClient {
	httpCopy := *cfg.httpClient
	httpCopy.CheckRedirect = refuseRedirect
	return &httpClient{
		credentials: &credentials{apiKey: apiKey, secretKey: secretKey},
		baseURL:     cfg.baseURL,
		http:        &httpCopy,
	}
}

// refuseRedirect stops the HTTP client from following any redirect, so a 3xx
// is returned to do as is (CD-7).
func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// do executes an authenticated API request and decodes the JSON response into out.
// Pass nil body for GET/DELETE requests. Pass a non-nil value to serialize as JSON.
func (c *httpClient) do(ctx context.Context, method, path string, body, out any) error {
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
	req.Header.Set("User-Agent", userAgent)
	timestamp := time.Now().UTC().Format(timestampLayout)
	req.Header.Set("X-YC-Timestamp", timestamp)
	req.Header.Set("Authorization", "YcHmacV1 "+c.credentials.apiKey+":"+sign(c.credentials.secretKey, timestamp, req.Method, req.URL.EscapedPath(), bodyBytes))

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("yellowcard: http: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := readResponseBody(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return newAPIError(method, req.URL.EscapedPath(), resp.StatusCode, respBody)
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("yellowcard: decode response: %w", err)
		}
	}
	return nil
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

func (c *httpClient) get(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodGet, path, nil, out)
}

func (c *httpClient) post(ctx context.Context, path string, body, out any) error {
	return c.do(ctx, http.MethodPost, path, body, out)
}

func (c *httpClient) put(ctx context.Context, path string, body, out any) error {
	return c.do(ctx, http.MethodPut, path, body, out)
}

func (c *httpClient) delete(ctx context.Context, path string) error {
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}
