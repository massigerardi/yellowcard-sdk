#!/bin/sh
# Regenerates the YcHmacV1 known-answer signing vectors outside Go, using only
# printf and openssl. Run from the repository root:
#
#	sh testdata/signing/generate.sh > testdata/signing/vectors.json
#
# signature = base64(HMAC-SHA256(secret, timestamp + path + METHOD [+ base64(sha256(body))]))
# The body hash is appended only for POST and PUT with a non-empty body.
# Always printf, never echo: a trailing newline changes every hash.
set -eu

SECRET='kat-secret-0123456789'
TIMESTAMP='2026-01-02T03:04:05.678Z'

hmac_base64() {
	printf '%s' "$1" | openssl dgst -sha256 -hmac "$SECRET" -binary | openssl base64 -A
}

sha256_base64() {
	printf '%s' "$1" | openssl dgst -sha256 -binary | openssl base64 -A
}

separator=''

# vector name method path body body_json_escaped
vector() {
	message="$TIMESTAMP$3$2"
	case "$2" in
	POST | PUT)
		if [ -n "$4" ]; then
			message="$message$(sha256_base64 "$4")"
		fi
		;;
	esac
	signature=$(hmac_base64 "$message")
	printf '%s  {\n' "$separator"
	printf '    "name": "%s",\n' "$1"
	printf '    "secret": "%s",\n' "$SECRET"
	printf '    "timestamp": "%s",\n' "$TIMESTAMP"
	printf '    "method": "%s",\n' "$2"
	printf '    "path": "%s",\n' "$3"
	printf '    "body": "%s",\n' "$5"
	printf '    "signature": "%s"\n' "$signature"
	printf '  }'
	separator=',
'
}

printf '[\n'
vector get-account GET /business/account '' ''
vector post-bodyless-accept POST /business/receive/r-1/accept '' ''
vector post-payments-body POST /business/payments \
	'{"amount":100.5,"sequenceId":"seq-1"}' \
	'{\"amount\":100.5,\"sequenceId\":\"seq-1\"}'
vector put-webhooks-body PUT /business/webhooks/ \
	'{"active":false,"id":"wh-1"}' \
	'{\"active\":false,\"id\":\"wh-1\"}'
vector get-escaped-segment GET /business/receive/a%2Fb '' ''
vector delete-webhook DELETE /business/webhooks/wh-1 '' ''
printf '\n]\n'
