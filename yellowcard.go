// Package yellowcard provides a Go client for the YellowCard API,
// a crypto exchange and payment platform serving African markets.
//
// Usage:
//
//	client, err := yellowcard.New("api-key", "secret-key")
//	if err != nil {
//		log.Fatal(err)
//	}
//	rates, err := client.ReferenceData.ListRates(ctx, yellowcard.RateListParams{})
//
// # Optional booleans
//
// Request fields that must sometimes be sent as false and sometimes omitted,
// such as directSettlement and active, are *bool with json:",omitempty".
// Callers write new(false) or new(true) to send a value; nil omits the field
// so the server default applies. The SDK exports no Bool helper. See
// docs/CONTRACT-DECISIONS.md CD-14.
package yellowcard

import (
	"context"
	"errors"
)

const (
	// DefaultBaseURL is the production API origin.
	DefaultBaseURL = "https://api.yellowcard.io"
	// SandboxBaseURL is the sandbox API origin (CD-19).
	SandboxBaseURL = "https://sandbox.api.yellowcard.io"
)

// Client is the entry point for all YellowCard API operations.
type Client struct {
	http          *httpClient
	ReferenceData *ReferenceDataService
	Receives      *ReceivesService
	Payments      *PaymentsService
	Sends         *SendsService
}

// New creates a new YellowCard API client. It returns an error, and no client,
// when the base URL is not https (http is allowed only for localhost,
// 127.0.0.1 and ::1), has no host, carries userinfo, has a path other than a
// single trailing slash, or has a query or fragment (CD-5). It also rejects a
// nil client passed to WithHTTPClient. Errors never echo the credentials or
// the base URL.
func New(apiKey, secretKey string, opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}
	baseURL, err := validateBaseURL(cfg.baseURL)
	if err != nil {
		return nil, err
	}
	if cfg.httpClient == nil {
		return nil, errors.New("yellowcard: HTTP client must not be nil")
	}
	cfg.baseURL = baseURL
	hc := newHTTPClient(apiKey, secretKey, cfg)
	c := &Client{http: hc}
	c.ReferenceData = &ReferenceDataService{client: hc}
	c.Receives = &ReceivesService{client: hc}
	c.Payments = &PaymentsService{core: payoutCore{client: hc, basePath: pathPayments, sequenceIDPath: pathPaymentsSequenceID, listPath: pathPaymentsList}}
	c.Sends = &SendsService{core: payoutCore{client: hc, basePath: pathSend, sequenceIDPath: pathSendSequenceID, listPath: pathSends}}
	return c, nil
}

// Do sends a signed request to any endpoint, including ones the SDK does not
// wrap yet. path must start with /, include the /business prefix and use
// already-escaped segments (url.PathEscape). A query string is allowed and is
// never signed (CD-1, CD-22). A non-nil body is JSON-encoded once, and a
// non-nil out receives the decoded JSON response. A non-2xx response returns
// *APIError. Do never retries.
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	return c.http.do(ctx, method, path, body, out)
}
