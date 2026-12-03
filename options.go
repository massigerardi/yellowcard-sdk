package yellowcard

import (
	"errors"
	"net/http"
	"net/url"
	"time"
)

// defaultTimeout bounds every request made with the default HTTP client.
const defaultTimeout = 30 * time.Second

type config struct {
	baseURL    string
	httpClient *http.Client
}

func defaultConfig() *config {
	return &config{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
}

// Option configures the client.
type Option func(*config)

// WithBaseURL overrides the API base URL. The URL must be https (http is
// allowed only for localhost, 127.0.0.1 and ::1) and origin only: no path
// other than a single trailing slash, no query, no fragment and no userinfo.
// New rejects any other value (CD-5).
func WithBaseURL(url string) Option {
	return func(c *config) { c.baseURL = url }
}

// WithSandbox points the client at the YellowCard sandbox environment.
func WithSandbox() Option {
	return WithBaseURL(SandboxBaseURL)
}

// WithHTTPClient replaces the default HTTP client (e.g. to set timeouts or add
// tracing). The client is copied, so the caller's value is never mutated. Its
// Timeout and Transport are kept, redirects are always refused (CD-7), and a
// nil client is rejected by New.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *config) { c.httpClient = hc }
}

// validateBaseURL checks rawURL against the origin-only rule (CD-5, D-16) and
// returns it as scheme://host with no trailing slash. Error messages never echo
// rawURL, because it may carry userinfo.
func validateBaseURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", errors.New("yellowcard: base URL is not a valid URL")
	}
	if u.Host == "" {
		return "", errors.New("yellowcard: base URL must include a scheme and host")
	}
	if u.Scheme != "https" && (u.Scheme != "http" || !isLoopbackHost(u.Hostname())) {
		return "", errors.New("yellowcard: base URL must use https (http is allowed only for localhost)")
	}
	if u.User != nil {
		return "", errors.New("yellowcard: base URL must not contain userinfo")
	}
	if u.Path != "" && u.Path != "/" {
		return "", errors.New("yellowcard: base URL must not contain a path")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("yellowcard: base URL must not contain a query or fragment")
	}
	return u.Scheme + "://" + u.Host, nil
}

// isLoopbackHost reports whether host is one of the loopback names that may
// use plain http.
func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
