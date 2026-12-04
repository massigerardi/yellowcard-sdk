// Package yellowcard provides a Go client for the YellowCard API,
// a crypto exchange and payment platform serving African markets.
//
// The services live in their own packages: referencedata, receives, payments,
// sends, fees, webhooks, vaults and transactions. Errors, Amount, Timestamp,
// the enums and CustodyTransaction live in shared.
//
// Usage:
//
//	client, err := yellowcard.New("api-key", "secret-key")
//	if err != nil {
//		log.Fatal(err)
//	}
//	rates, err := client.ReferenceData.ListRates(ctx, referencedata.RateListParams{})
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

	"github.com/massigerardi/yellowcard-sdk/fees"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
	"github.com/massigerardi/yellowcard-sdk/payments"
	"github.com/massigerardi/yellowcard-sdk/receives"
	"github.com/massigerardi/yellowcard-sdk/referencedata"
	"github.com/massigerardi/yellowcard-sdk/sends"
	"github.com/massigerardi/yellowcard-sdk/transactions"
	"github.com/massigerardi/yellowcard-sdk/vaults"
	"github.com/massigerardi/yellowcard-sdk/webhooks"
)

const (
	// DefaultBaseURL is the production API origin.
	DefaultBaseURL = "https://api.yellowcard.io"
	// SandboxBaseURL is the sandbox API origin (CD-19).
	SandboxBaseURL = "https://sandbox.api.yellowcard.io"
)

// Client is the entry point for all YellowCard API operations.
type Client struct {
	http          *transport.Client
	ReferenceData *referencedata.Service
	Receives      *receives.Service
	Payments      *payments.Service
	Sends         *sends.Service
	Fees          *fees.Service
	Webhooks      *webhooks.Service
	Vaults        *vaults.Service
	Transactions  *transactions.Service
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
	hc := transport.New(apiKey, secretKey, cfg.baseURL, cfg.httpClient)
	c := &Client{http: hc}
	c.ReferenceData = referencedata.NewService(hc)
	c.Receives = receives.NewService(hc)
	c.Payments = payments.NewService(hc)
	c.Sends = sends.NewService(hc)
	c.Fees = fees.NewService(hc)
	c.Webhooks = webhooks.NewService(hc)
	c.Vaults = vaults.NewService(hc)
	c.Transactions = transactions.NewService(hc)
	return c, nil
}

// Do sends a signed request to any endpoint, including ones the SDK does not
// wrap yet. path must start with /, include the /business prefix and use
// already-escaped segments (url.PathEscape). A query string is allowed and is
// never signed (CD-1, CD-22). A non-nil body is JSON-encoded once, and a
// non-nil out receives the decoded JSON response. A non-2xx response returns
// *shared.APIError. Do never retries.
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	return c.http.Do(ctx, method, path, body, out)
}
