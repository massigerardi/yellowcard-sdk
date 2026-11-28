---
last_mapped_commit: f01d28a2caded7ebb25f9297d615807795537187
last_mapped_at: 2026-11-28
---
# External Integrations

**Analysis Date:** 2026-11-28

## APIs & External Services

**YellowCard Business API (the only external service):**
- Purpose: crypto-to-fiat payment platform for African markets. Used for exchange rates, payment-channel/network discovery, business account balances, and collection ("receive") payments.
- SDK/Client: this repository itself. Hand-written `net/http` client; no vendor SDK.
- Auth: `YcHmacV1` request signing using an API key and secret passed to `New()` (see Authentication below).
- Base URLs (`yellowcard.go`):
  - Production: `https://api.yellowcard.io` (`DefaultBaseURL`)
  - Sandbox: `https://sandbox.yellowcard.io` (`SandboxBaseURL`, selected by `WithSandbox()`)
  - Override: `WithBaseURL(url)` in `options.go`
- Divergence: the official sandbox host per the YellowCard OpenAPI spec is `https://sandbox.api.yellowcard.io`. The code's `SandboxBaseURL` uses `https://sandbox.yellowcard.io`, while the doc comments in `receive.go` (lines ~253-293) and `networks.go` (line ~36) cite `https://sandbox.api.yellowcard.io`. The two disagree; the constant is the value actually used at runtime.

**Endpoints called (path relative to base URL):**

| Method | Path | Go call site | Purpose |
|--------|------|--------------|---------|
| GET | `/business/rates?currency={code}` | `rates.go` `RatesService.List` | Buy/sell exchange rates; `currency` required |
| GET | `/business/networks[?country=]` | `networks.go` `NetworksService.List` | Supported blockchain networks |
| GET | `/business/channels[?country=]` | `networks.go` `NetworksService.Channels` | Payment channels (mobile money, bank) |
| GET | `/business/account` | `accounts.go` `AccountsService.List` | Business account balances |
| POST | `/business/receive` | `receive.go` `PaymentsService.Create` | Submit a collection request (validated locally first) |
| GET | `/business/receive/{id}` | `receive.go` `PaymentsService.Get` | Fetch a payment by YellowCard ID |
| POST | `/business/receive/{id}/accept` | `receive.go` | Accept a payment |
| POST | `/business/receive/{id}/deny` | `receive.go` | Deny a payment |
| POST | `/business/receive/{id}/cancel` | `receive.go` | Cancel a payment |
| POST | `/business/receive/{id}/refund` | `receive.go` | Refund a payment |
| GET | `/v2/business/receive/sequence-id/{sequenceID}` | `receive.go` `GetBySequenceID` | Fetch by caller-assigned sequence ID |
| GET | `/business/receive[?...]` | `receive.go` (list, line ~326) | List payments with query filters |

Note: `GetBySequenceID` is the only call using a `/v2` prefix; all others are unversioned. This is inconsistent and should be verified against the spec. The `auth_test.go` fixture also signs a `/v2/business/payments` path, which is not a route the SDK calls.

**Other service references:** none. No SDKs for blockchain nodes, payment processors, or cloud providers are present.

## Data Storage

**Databases:**
- None. The SDK stores no data. It is stateless apart from the HTTP client and in-memory config.

**File Storage:**
- Local filesystem only for source and the `factory/` tooling directory. The SDK does not read or write files at runtime.

**Caching:**
- None.

## Authentication & Identity

**Auth Provider:**
- YellowCard API key + shared secret (HMAC). Implemented in `auth.go`.
  - Inputs: `apiKey`, `secretKey` strings supplied to `yellowcard.New()`; stored on `httpClient` (`client.go`).
  - Headers sent on every request (`client.go` `do()` via `authHeaders`):
    - `X-YC-Timestamp`: `time.Now().UTC().Format(time.RFC3339)` (ISO-8601 compatible)
    - `Authorization: YcHmacV1 <apiKey>:<base64 HMAC-SHA256 signature>`
  - Signed message: `timestamp + path + METHOD + base64(sha256(rawBody))`, HMAC keyed by `secretKey`. Order matches the spec.

**Divergence from the spec (verified against the code, not yet against the live API):**

1. **Body hash is computed over a JSON-encoded string, not the raw body.** `authHeaders(apiKey, secretKey, method, path, body string)` passes `body` (a `string`) into `sign(..., body interface{})`. Inside `sign`, `json.Marshal(body)` is applied to the string, producing a quoted JSON literal (e.g. `"{\"amount\":100}"`), and that is what gets hashed. The spec requires `base64(sha256(rawBody))` of the exact bytes sent.
2. **Body hash is included for GET/DELETE too.** `sign` tests `if body != nil`. Because `body` is always a non-nil `interface{}` holding a string, the hash is always written, including `""` for requests with no body. The spec includes the body hash only for POST/PUT.
3. **Signed path includes the query string.** For `GET /business/rates?currency=USD`, the `path` value passed to `sign` is the full path-with-query. Whether the spec signs the query string is not confirmed in this repo; verify.
4. **No tests verify conformance.** `auth_test.go` (`TestSign`) only asserts determinism and that different secrets produce different signatures. No test pins the expected HMAC output for a known input.

Net effect: requests with a body (POST) and all GET requests are likely to be rejected with 401 by the live API if the spec is as stated. Fixing requires hashing the exact marshalled bytes and including the hash only for POST/PUT. Reference: `client.go` `do()` (line ~27-35 for body marshal, ~50 for `authHeaders` call) and `auth.go` `sign()`/`authHeaders()`.

**Credential handling:**
- Keys are held in memory only. No `.env` loading, no keychain integration.
- Response models include a field `ApiKey` (`json:"apiKey"`) on `Payment` in `receive.go`, meaning the API may echo the key in payment payloads. Consumers should avoid logging `Payment` values.

## Monitoring & Observability

**Error Tracking:**
- None. Errors are returned to the caller as `*APIError` (`errors.go`) or wrapped `fmt.Errorf` values (`yellowcard: ...` prefix).

**Logs:**
- None. The SDK does not log. Consumers may inject their own transport via `WithHTTPClient(hc)` (`options.go`) for tracing.

## CI/CD & Deployment

**Hosting:**
- Not applicable. Library distributed via Git tags and the Go module proxy.

**CI Pipeline:**
- None detected (no `.github/workflows/`, no `.gitlab-ci.yml`, no `.circleci/`).

## Environment Configuration

**Required configuration (programmatic, not env vars):**
- API key and secret key: arguments to `yellowcard.New(apiKey, secretKey, ...)`
- Environment selection: `WithSandbox()` or `WithBaseURL(...)`
- Optional: `WithHTTPClient(*http.Client)` for timeouts (default client has none)

**Secrets location:**
- Not stored in this repository. Examples use placeholders. Consumers are expected to load secrets from their own environment or secret manager.

## Webhooks & Callbacks

**Incoming:**
- None implemented. There is no HTTP handler, no signature verification, and no `X-YC-Signature` handling anywhere in the repository. The spec's webhook signing scheme is not implemented.
- Related field only: `ReceivePaymentRequest.RedirectUrl` (`receive.go`, json `redirectUrl`) is a customer-redirect URL sent to YellowCard, not a webhook endpoint.

**Outgoing:**
- None. The SDK makes only the synchronous REST calls listed above.

## Gaps To Close

- Fix request signing per the Divergence list above, and add a test that pins the signature for a known timestamp, method, path, and body.
- Reconcile the sandbox host (`sandbox.yellowcard.io` vs `sandbox.api.yellowcard.io`) and the `/v2` path prefix on `GetBySequenceID`.
- Implement webhook receipt with `X-YC-Signature` verification if the integrating service needs payment status callbacks.

---

*Integration audit: 2026-11-28*
