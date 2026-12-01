package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// maxWebhookBodyBytes caps the delivery body WebhookHandler reads (1 MiB).
const maxWebhookBodyBytes = 1 << 20

// SecretLookup returns the API secret key for apiKeyID, the key ID found in a
// delivery's apiKey field. It returns ok == false when the key is unknown and
// a non-nil err when the lookup itself fails; ctx is the request context.
// apiKeyID comes from the unverified body and must be treated as untrusted
// input.
type SecretLookup func(ctx context.Context, apiKeyID string) (secret string, ok bool, err error)

// StaticSecret returns a SecretLookup that knows one key: it returns secret,
// true for apiKeyID and "", false for any other key ID. It never returns an
// error.
func StaticSecret(apiKeyID, secret string) SecretLookup {
	return func(_ context.Context, requestedID string) (string, bool, error) {
		if requestedID != apiKeyID {
			return "", false, nil
		}
		return secret, true, nil
	}
}

// signingKey holds the only field WebhookHandler reads from a body before it
// is verified.
type signingKey struct {
	APIKey string `json:"apiKey"`
}

// WebhookHandler returns an http.Handler that verifies and parses YellowCard
// webhook deliveries and passes each authentic one to handle. It reads the
// body (at most 1 MiB), looks up the secret for the payload's apiKey with
// lookup, checks the X-YC-Signature header over the exact body bytes (CD-12),
// parses the event and calls handle with the request context. It responds:
//
//   - 200 with an empty body when handle returns nil;
//   - 401 when the body is not a JSON object, lookup does not know the apiKey
//     or returns an empty secret, or the signature does not match;
//   - 413 when the body is larger than 1 MiB;
//   - 400 when the body cannot be read, or a verified body cannot be parsed;
//   - 500 when lookup or handle returns an error, so that YellowCard can
//     retry, or when lookup or handle is nil.
//
// handle is called only for a verified delivery. Responses carry fixed text
// and never echo the body, the key, the signature or an error.
//
// lookup can serve several API keys: internally triggered events are signed by
// the account's oldest api_write key, which may not be the key the request was
// made with. YellowCard signs no timestamp, so a valid delivery can be
// replayed: make handle idempotent and re-fetch the resource before acting.
func WebhookHandler(lookup SecretLookup, handle func(ctx context.Context, event *WebhookEvent) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if lookup == nil || handle == nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		rawBody, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBodyBytes))
		if err != nil {
			writeReadError(w, err)
			return
		}
		var key signingKey
		if err := json.Unmarshal(rawBody, &key); err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		secret, ok, err := lookup(r.Context(), key.APIKey)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if err := VerifyWebhookSignature(rawBody, r.Header.Get("X-YC-Signature"), secret); err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		event, err := ParseWebhookEvent(rawBody)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if err := handle(r.Context(), event); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

// writeReadError answers a failed body read: 413 when the body is over the
// limit, 400 otherwise.
func writeReadError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "request entity too large", http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "bad request", http.StatusBadRequest)
}
