// Package webhooktest helps callers unit-test their own webhook handlers, in
// the way net/http/httptest helps test HTTP handlers. Sign produces the
// X-YC-Signature value for a body, Event builds a delivery payload and
// NewRequest returns a signed request ready to serve to a handler. It is meant
// for tests and makes no network call.
package webhooktest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

// Sign returns the X-YC-Signature header value for body: the standard-base64
// HMAC-SHA256 of the exact bytes of body keyed with secret (CD-12). It never
// modifies or re-encodes body, so it also signs payloads Event does not model,
// such as custody events.
//
// webhooks.VerifyWebhookSignature rejects an empty secret, so a body signed
// with "" never verifies.
func Sign(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	// hash.Hash.Write never returns an error.
	mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
