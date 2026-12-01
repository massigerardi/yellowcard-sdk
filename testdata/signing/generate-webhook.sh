#!/bin/sh
# Regenerates the webhook signature known-answer vectors outside Go, using only
# printf and openssl. Run from the repository root:
#
#	sh testdata/signing/generate-webhook.sh > testdata/signing/webhook-vectors.json
#
# signature = base64(HMAC-SHA256(secret, body))
# The body is signed exactly as delivered: no timestamp, path or method (CD-12).
# Always printf, never echo: a trailing newline changes every hash.
set -eu

SECRET='kat-webhook-secret-0123456789'

hmac_base64() {
	printf '%s' "$1" | openssl dgst -sha256 -hmac "$SECRET" -binary | openssl base64 -A
}

separator=''

# vector name body body_json_escaped
vector() {
	signature=$(hmac_base64 "$2")
	printf '%s  {\n' "$separator"
	printf '    "name": "%s",\n' "$1"
	printf '    "secret": "%s",\n' "$SECRET"
	printf '    "body": "%s",\n' "$3"
	printf '    "signature": "%s"\n' "$signature"
	printf '  }'
	separator=',
'
}

printf '[\n'
vector send-complete-compact \
	'{"apiKey":"kat-key-id-1","event":"SEND.COMPLETE","executedAt":"2026-01-02T03:04:05.678Z","id":"pay-1","sequenceId":"seq-1","status":"complete"}' \
	'{\"apiKey\":\"kat-key-id-1\",\"event\":\"SEND.COMPLETE\",\"executedAt\":\"2026-01-02T03:04:05.678Z\",\"id\":\"pay-1\",\"sequenceId\":\"seq-1\",\"status\":\"complete\"}'
vector receive-failed-spaced-unordered \
	'{"id": "rcv-1", "sequenceId": "seq-2", "status": "failed", "apiKey": "kat-key-id-1", "event": "RECEIVE.FAILED", "executedAt": "2026-01-02T03:04:05.678Z"}' \
	'{\"id\": \"rcv-1\", \"sequenceId\": \"seq-2\", \"status\": \"failed\", \"apiKey\": \"kat-key-id-1\", \"event\": \"RECEIVE.FAILED\", \"executedAt\": \"2026-01-02T03:04:05.678Z\"}'
printf '\n]\n'
