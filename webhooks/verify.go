package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

// ErrInvalidSignature is returned by VerifyWebhookSignature when the signature
// header does not match the body, including when the header is empty. Reject
// the delivery when errors.Is(err, ErrInvalidSignature).
var ErrInvalidSignature = errors.New("yellowcard: invalid webhook signature")

// VerifyWebhookSignature reports whether signatureHeader is YellowCard's
// signature of rawBody. It returns nil on a match, ErrInvalidSignature on any
// mismatch, and a different error when secret is empty.
//
// signatureHeader is the value of the X-YC-Signature header, passed unchanged.
// rawBody must be the request body bytes exactly as received, read before any
// JSON decoding: re-encoded JSON does not verify. secret is the API secret key
// of the key that signed the delivery.
//
// The scheme is the standard-base64 HMAC-SHA256 of rawBody keyed with secret,
// compared in constant time (CD-12, pending confirmation against a sandbox
// delivery). YellowCard signs no timestamp, so a valid delivery can be
// replayed: make handlers idempotent and re-fetch the resource before acting.
func VerifyWebhookSignature(rawBody []byte, signatureHeader string, secret string) error {
	if secret == "" {
		return errors.New("yellowcard: webhook secret is empty")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	// hash.Hash.Write never returns an error.
	mac.Write(rawBody)
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(signatureHeader)) {
		return ErrInvalidSignature
	}
	return nil
}
