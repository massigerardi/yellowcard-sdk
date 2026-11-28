package yellowcard

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
)

// timestampLayout is the X-YC-Timestamp format: UTC with milliseconds (CD-4).
const timestampLayout = "2006-01-02T15:04:05.000Z"

// sign returns the YcHmacV1 signature: the standard-base64 HMAC-SHA256, keyed
// by secretKey, over timestamp + path + method, with the standard-base64
// SHA-256 of body appended when hasSignedBody reports true.
//
// path is the escaped request path as sent (req.URL.EscapedPath()) and never
// includes the query string (CD-1). The body hash is appended only for POST or
// PUT with a non-empty body (CD-2); GET and DELETE are never hashed (CD-3).
// timestamp is the same string sent in X-YC-Timestamp (CD-4). body is the exact
// bytes sent, marshalled once by the caller (CD-6).
func sign(secretKey, timestamp, method, path string, body []byte) string {
	message := timestamp + path + method
	if hasSignedBody(method, body) {
		bodyHash := sha256.Sum256(body)
		message += base64.StdEncoding.EncodeToString(bodyHash[:])
	}
	mac := hmac.New(sha256.New, []byte(secretKey))
	// hash.Hash.Write never returns an error.
	mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// hasSignedBody reports whether the body hash is part of the signature: only
// for POST or PUT with a non-empty body (CD-2, CD-3).
func hasSignedBody(method string, body []byte) bool {
	return (method == http.MethodPost || method == http.MethodPut) && len(body) > 0
}
