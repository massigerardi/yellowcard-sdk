# Requirements: YellowCard Go SDK

**Defined:** 2026-11-28
**Core Value:** Every SDK call works against the real YellowCard sandbox (`https://sandbox.api.yellowcard.io`): correct signing, correct paths, and request and response shapes that match the spec.

## Definition of Done (applies to every endpoint requirement)

The software factory builds one requirement per job. An endpoint requirement is done only when all of these hold:

1. The method and its types have godoc. Names follow the AGENTS.md grammar (`<Resource><Action>Params`, `Custody` prefix for WaaS types, enum constants prefixed with their type).
2. An offline unit test decodes a **verbatim spec JSON fixture** from `testdata/` through the fake server, which also verifies the request signature. Path and method are asserted exactly. The test must never round-trip the SDK's own structs.
3. An opt-in sandbox test (`YC_SANDBOX=1`, plus `YC_SANDBOX_WRITE=1` when it changes state) passes locally against `https://sandbox.api.yellowcard.io` with `.env.test` credentials. If the sandbox cannot exercise it (for example an unfunded vault), the reason is recorded in `docs/CONTRACT-DECISIONS.md`.
4. `go build ./...`, `go vet ./...` and `go test ./...` (offline) pass.
5. A `CHANGELOG.md` `[Unreleased]` entry is added.

## v1 Requirements

Requirements for the first public release (v0.x tag). Each one maps to a roadmap phase.

### Audit

- [x] **AUD-01**: Maintainer can read `docs/GAP-REPORT.md`, which maps every in-scope operation (the 7 documentation sections plus Reference Data, quote and bank resolution) to its spec path, method, component schema, current SDK method if any, and gap status. It also gives a keep / rework / discard verdict for each change in the pre-planning work-in-progress saved on branch `wip/pre-planning` (`receive.go`, `receive_test.go`, `errors.go`, `README.md`, `examples/quickstart/main.go`; diff it against `main`).
- [x] **AUD-02**: Maintainer can consult `docs/CONTRACT-DECISIONS.md`, a log of every spec ambiguity with the chosen SDK behaviour and a "sandbox-verified" column. It covers: whether the query string is in the signed path, how bodyless POSTs are signed, the timestamp format of each field, amounts as number vs string, status and event casing, the webhook digest algorithm, whether `startAt` is 0- or 1-based, how explicit-false booleans are sent, and error codes.

### Foundations

- [x] **FND-01**: Module declares `go 1.26` and depends on `github.com/shopspring/decimal` v1.6.0 as its only runtime dependency. Build, vet and offline tests pass on Go 1.26 and 1.27.
- [x] **FND-02**: Every request is signed with `YcHmacV1` over the exact path and body bytes of the request actually sent. The body hash is appended only for POST/PUT requests that have a body. One timestamp string is used in both the header and the signature. Known-answer vectors generated outside Go (openssl) in `testdata/` pin the result.
- [x] **FND-03**: Developer creates a client with `New(apiKey, secretKey, opts...) (*Client, error)`. It validates the base URL (https only, except localhost) and strips trailing slashes. `WithSandbox()` targets `https://sandbox.api.yellowcard.io`. The default HTTP client has a 30s timeout. The client sends a versioned `User-Agent`, never follows redirects, and caps response body size.
- [x] **FND-04**: Developer gets `*APIError{StatusCode, Code, Message, RawBody, Method, Path}` for HTTP >= 400. `StatusCode` always comes from the HTTP response, never from the body. `IsNotFound`, `IsUnauthorized`, `IsForbidden`, `IsValidation`, `IsInvalidState` and `IsExpired` also work on wrapped errors.
- [x] **FND-05**: Developer works with an `Amount` type (wraps `decimal.Decimal`). It decodes JSON numbers and strings, encodes as a JSON number, and never touches the decimal package's global settings. Developer also works with a `Timestamp` type that decodes both Unix-millisecond and ISO-8601 values.
- [x] **FND-06**: Shared enums (`Status`, `EventType`, `ChannelType`, `CustomerType`, `AccountType`) are open-set string types with type-prefixed constants. Unknown values decode without error. Request fields that must be sent when `false` (`directSettlement`, `active`) use one documented pattern.
- [x] **FND-07**: Every user-supplied path segment is escaped with `url.PathEscape`, and every query is built with `url.Values`. Endpoint paths are exact constants, including trailing slashes (for example `/business/sends/` vs `/business/sends/{id}`). Existing services are migrated to this pattern.
- [x] **FND-08**: Offline test harness: a route-based fake server serves verbatim spec JSON from `testdata/` and checks each request's signature with an independent reference signer. The pattern is documented so every later requirement's tests use it.
- [x] **FND-09**: Sandbox test harness: `internal/dotenv` loads `.env.test`, and variables already set in the environment win. Sandbox tests run only with `YC_SANDBOX=1` (mutating tests also need `YC_SANDBOX_WRITE=1`) and skip with a clear message otherwise. A `uniqueSequenceID(t)` helper is provided, and `.env.test.example` is committed.
- [x] **FND-10**: Developer can call any endpoint through an exported signed `Client.Do(ctx, method, path, body, out)`. A sandbox test proves that a signed GET (`/business/account`) succeeds against the sandbox. This is the foundations gate.
- [x] **FND-11**: `Client` and every credential-bearing type never print the secret key through `%v`, `%+v`, `%#v` or `slog`. Tests check each formatter.

### Reference Data (Payments API docs section)

- [x] **REF-01**: Developer can list exchange rates with an optional currency and locale (`GET /business/rates`). Millisecond timestamps and decimal rates decode correctly.
- [x] **REF-02**: Developer can list payment channels with an optional country filter (`GET /business/channels`), getting every documented channel field and limit.
- [x] **REF-03**: Developer can list crypto channels (`GET /business/channels/crypto`), with the networks map keyed by network name.
- [x] **REF-04**: Developer can list networks with optional country and channelId filters (`GET /business/networks`), decoding the `{"networks": [...]}` envelope.
- [x] **REF-05**: Developer can get the per-country payment config for a country and currency (`GET /business/country/config`). Both values are required and validated locally.
- [x] **REF-06**: Developer can get account balances (`GET /business/account`), with each balance as an `Amount` and its currency type.
- [x] **REF-07**: Developer can run `examples/referencedata` against the sandbox using `.env.test`.

### Receives (Africa)

- [x] **RCV-01**: A `Receives` service replaces the misnamed `PaymentsService`. The `Collection` response type covers every documented field (`bankInfo`, `reference`, `redirectUrl`, refund fees, `settlementStatus`) and decodes verbatim spec fixtures.
- [x] **RCV-02**: Developer can submit a receive (`POST /business/receive`) with the Africa request shape and a required `sequenceId`. Validation runs locally before any network call: required fields, amount xor localAmount, `source.accountType`, momo requires `accountNumber` and `networkId`, and `redirectUrl` must be a valid http(s) URL when set.
- [x] **RCV-03**: Developer can get a receive by ID or by sequence ID (`GET /business/receive/{id}`, `/business/receive/sequence-id/{id}`, no `/v2` prefix).
- [x] **RCV-04**: Developer can accept or deny a receive (`POST /business/receive/{id}/accept|deny`). Bodyless POST signing is verified against the sandbox.
- [x] **RCV-05**: Developer can cancel or refund a receive (`POST /business/receive/{id}/cancel|refund`). An invalid-state response surfaces as `IsInvalidState`.
- [x] **RCV-06**: Developer can list receives with date, paging and sort filters (`GET /business/receives/`), decoding the `collections` envelope.
- [x] **RCV-07**: Developer can run `examples/receives` (submit, get, accept) against the sandbox using the sandbox magic values.

### Payments (payouts)

- [x] **PAY-01**: The `Payment` response type covers every documented field (fees, rate, `errorCode`, `expiresAt`, nested `settlementInfo` and `metaData`). An internal payout implementation, parameterised by base path, is shared by `Payments` and `Sends`.
- [x] **PAY-02**: Developer can submit a payment (`POST /business/payments`) with the generic request type and a required `sequenceId`. Spec-required fields and the amount xor localAmount rule are validated locally.
- [x] **PAY-03**: Developer can get a payment by ID or by sequence ID (`GET /business/payments/{id}`, `/business/payments/sequence-id/{id}`). A 404 maps to `IsNotFound`.
- [x] **PAY-04**: Developer can accept or deny a payment (`POST /business/payments/{id}/accept|deny`), getting the updated `*Payment`.
- [x] **PAY-05**: Developer can fail a payment stuck in `PENDING_LIQUIDITY` or `PENDING_PROVIDER` (`POST /business/payments/{id}/fail-pending-liquidity`).
- [x] **PAY-06**: Developer can list payments with date, paging and sort filters (`GET /business/payments/`, `payments` envelope). The godoc documents the 24-hour default window and the both-dates rule.
- [x] **PAY-07**: Developer can run `examples/payments` (submit, get, accept) against the sandbox.

### Sends (Africa)

- [x] **SND-01**: Developer can submit a send (`POST /business/send`) with the Africa request shape, using the same validation as payments and returning `*Payment`.
- [x] **SND-02**: Developer can get a send by ID or by sequence ID (`GET /business/send/{id}`, `/business/send/sequence-id/{id}`).
- [x] **SND-03**: Developer can accept, deny or fail-pending-liquidity a send (`POST /business/send/{id}/accept|deny|fail-pending-liquidity`).
- [x] **SND-04**: Developer can list sends (`GET /business/sends/` with the trailing slash, `payments` envelope). This never collides with the custody `GET /business/sends/{id}`.
- [x] **SND-05**: Developer can run `examples/sends` against the sandbox.

### Fees, Quotes & Bank Resolution

- [x] **FEE-01**: Developer can get the transaction fee configuration (`POST /business/fees/get-config`) for a transaction type, country, currency, channel type and `directSettlement`, which is sent even when `false`. Service-fee and partner-fee schedules decode with their tiers.
- [x] **FEE-02**: Developer can request a quote (`POST /business/api/quote`) and get the quoted amounts, rate and fees as `Amount` values.
- [x] **FEE-03**: Developer can resolve a bank account (`POST /business/details/bank`) to confirm the account holder before sending. Sandbox success and failure account numbers are covered.
- [x] **FEE-04**: Developer can run `examples/fees` (fee config, quote, bank resolution) against the sandbox.

### Webhooks

- [x] **WHK-01**: Developer can verify an incoming webhook with `VerifyWebhookSignature(rawBody, signatureHeader, secret)`. It computes the HMAC over the raw bytes, base64-encodes it and compares in constant time. It never re-marshals JSON.
- [x] **WHK-02**: Developer can parse a verified body into a typed `WebhookEvent` (id, sequenceId, status, apiKey, event type, errorCode, executedAt as a tolerant `Timestamp`, raw JSON). Unknown fields and custody payloads decode without error.
- [x] **WHK-03**: Developer can route events with `EventType` constants for `SEND.*`, `RECEIVE.*` and `CUSTODY.*`, and with the helpers `IsSend()`, `IsReceive()` and `IsCustody()`. The legacy `PAYMENT.*` and `COLLECTION.*` names exist as deprecated constants.
- [x] **WHK-04**: Developer can mount a `WebhookHandler(SecretLookup, func(ctx, *WebhookEvent) error) http.Handler`. It size-limits the body, looks up the secret by the payload's `apiKey` (so multiple keys work), verifies, parses, and responds 2xx or 401. `StaticSecret(id, secret)` is provided.
- [x] **WHK-05**: Developer can unit-test their own handlers with `webhooktest.Sign(body, secret)` and an event builder that produce correctly signed payloads.
- [x] **WHK-06**: Developer can list registered webhooks (`GET /business/webhooks/`).
- [x] **WHK-07**: Developer can create a webhook (`POST /business/webhooks/`) with a URL, an event state filter, and an `active` flag that is sent even when `false`.
- [x] **WHK-08**: Developer can update a webhook (`PUT /business/webhooks/`, ID in the body). Pointer fields allow partial updates, so a webhook can be paused.
- [x] **WHK-09**: Developer can delete a webhook (`DELETE /business/webhooks/{id}`). The response body is decoded leniently.
- [x] **WHK-10**: The webhook digest algorithm (HMAC-SHA256 or plain hash) is confirmed against a real sandbox delivery, and a known-answer vector from that delivery is added to `testdata/`. The result is recorded in `docs/CONTRACT-DECISIONS.md`.
- [x] **WHK-11**: Developer can run `examples/webhooks` (manage registrations, and serve a verifying handler).

### Wallets as a Service: Vaults

- [x] **VLT-01**: Developer can create a vault by name (`POST /business/vaults`).
- [x] **VLT-02**: Developer can list vaults (`GET /business/vaults`, `vaults` envelope).
- [x] **VLT-03**: Developer can get a vault's details (`GET /business/vaults/{vaultId}`), with each asset's available and pending balances decoded from strings as `Amount`, plus its deposit address.
- [x] **VLT-04**: Developer can get the crypto configuration (`GET /business/vaults/config`): supported tokens, address regex and memo requirement.
- [x] **VLT-05**: Developer can generate a deposit address for a vault and token (`POST /business/addresses`).
- [x] **VLT-06**: Developer can run `examples/vaults` against the sandbox.

### Wallets as a Service: Transactions

- [x] **CTX-01**: Developer can create a custody send (`POST /business/sends`) to an INTERNAL, EXTERNAL or USD_BALANCE destination, with local validation of each destination's required fields. The sandbox test uses INTERNAL only, because EXTERNAL needs the out-of-scope travel-rule callback config.
- [x] **CTX-02**: Developer can get a custody send by ID or sequence ID (`GET /business/sends/{id}`, no trailing slash).
- [x] **CTX-03**: Developer can estimate a custody send fee for a token and amount (`POST /business/sends/fee`), getting the gas fee and gas token.
- [x] **CTX-04**: Developer can list custody transactions with their filters and cursor pagination (`GET /business/transactions`), with ISO date filters.
- [x] **CTX-05**: Developer can read the custody transaction from a `CUSTODY.*` webhook event through `WebhookEvent.CustodyTransaction()`.
- [x] **CTX-06**: Developer can run `examples/transactions` against the sandbox.

### Extras

- [x] **EXT-01**: Developer can call `Status.IsTerminal()`, `Status.IsPendingAction()` and `CustodyStatus.IsTerminal()`, with each status's classification covered by a test.
- [x] **EXT-02**: Developer can import a `sandbox` package that exports the documented magic test values (success and failure bank accounts, momo numbers per country code, crypto addresses per network, refund markers). It is clearly named and documented as sandbox-only, and the SDK's own sandbox tests use it.
- [x] **EXT-03**: Developer can iterate every page of a list with `iter.Seq2` helpers: offset paging for payments, sends and receives, and cursor paging for custody transactions. The paging behaviour is first confirmed in the sandbox and recorded in `docs/CONTRACT-DECISIONS.md`.
- [x] **EXT-04**: Developer can use a retry-recovery helper and the README recipe: after a timeout or 5xx on a create call, look the resource up with `GetBySequenceID` before resubmitting. The SDK itself never retries.
- [x] **EXT-05**: Africa corridor rules that the spec states explicitly are checked locally on payments, sends and receives, for example Nigerian retail requiring an additional ID and South Africa and Côte d'Ivoire receives requiring `redirectUrl`. Each rule has a test and cites its spec source.

### Release

- [x] **REL-01**: A GitHub Actions CI workflow runs on every pull request on Go 1.26 and 1.27: `go vet`, `go test -race` (offline), golangci-lint v2, govulncheck, `go mod tidy -diff`, and a build of every example.
- [x] **REL-02**: A separate sandbox workflow runs on manual dispatch and nightly (never on `pull_request`) with repository secrets and `-count=1`, and fails if it made zero sandbox calls.
- [x] **REL-03**: Personal data in request, response and event types (sender and recipient KYC, `apiKey`) is masked in `%v`, `%+v`, `%#v` and `slog` output, with tests for each type.
- [x] **REL-04**: The README has a quickstart, a coverage table by docs section, the Go version policy and a sandbox-testing guide. Every exported symbol has godoc, which `go vet` and the linter confirm.
- [x] **REL-05**: `CHANGELOG.md` (Keep a Changelog 1.1.0), `CONTRIBUTING.md` (setup, sandbox tests, commit rules) and Dependabot config are committed.
- [x] **REL-06**: Maintainer can follow `docs/RELEASING.md` to cut an annotated `v0.1.0` tag and warm the Go module proxy. The tag is created locally, and pushing it is a human step.

## v2 Requirements

Deferred to a later release. Tracked, but not in the current roadmap.

### Remaining API surface

- **NXT-01**: Travel-rule `/business/callback-config` plus a callback handler (unblocks EXTERNAL custody sends in the sandbox)
- **NXT-02**: `/business/collections` aliases
- **NXT-03**: Settlements and fiat settlement
- **NXT-04**: Crypto conversions and currency conversion
- **NXT-05**: RFQ and auto-conversions
- **NXT-06**: Sub-wallets
- **NXT-07**: Virtual accounts and virtual bank onboarding
- **NXT-08**: Reconciliation report and travel-rule configuration
- **NXT-09**: Asia, LatAm and USD regional request variants
- **NXT-10**: `Raw` JSON field on every main resource

## Out of Scope

| Feature | Reason |
|---------|--------|
| Built-in retries or backoff on POST | A retried create after an ambiguous failure can pay twice. Callers use the `GetBySequenceID` recovery recipe (EXT-04) |
| Auto-generated `sequenceId` | Hides the idempotency key from the caller, so they can't recover after a crash. It is required and validated instead |
| Closed-enum validation | YellowCard adds statuses and events often. Strict decoding would break production on an API change |
| Polling helper with a built-in ticker | Hides network behaviour. `IsTerminal()` plus an example loop, and webhooks, cover the need |
| Webhook timestamp or replay window | YellowCard signs no timestamp, so a window would be fake security. Handlers are told to be idempotent and to re-fetch the resource |
| Webhook IP allow-listing in the SDK | The IPs are environment-specific and spoofable behind proxies. This is the operator's job |
| Caching rates or channels | Stale rates give wrong quotes, and channels go inactive without notice |
| Merging Payments and Sends into one service | Breaks the "mirror the docs sections" decision. Two thin services share internal code instead |
| Undocumented `channelId` request field | Not in the spec, so it can't be tested. Revisit only if the sandbox rejects requests without it |
| v1.0.0 stability promise | The first release is v0.x while the remaining API sections land |

## Intra-phase Dependencies

For `/factory from-gsd <phase> --after ...`. Requirements of one phase run in parallel unless they are listed here. Cross-phase needs are covered by each phase's `Depends on` line in ROADMAP.md, so they are not repeated as `--after`. Write ranges out in full when passing them to `--after`: the bridge only reads the IDs that are written out, so `REF-01..REF-06` would mean just REF-01 and REF-06.

- **Phase 1 (Audit & Foundations):** FND-02, FND-03, FND-04, FND-05, FND-06, FND-07 after FND-01 · FND-08 after FND-02 · FND-09 after FND-01 · FND-10 after FND-02, FND-03, FND-09 · FND-11 after FND-03 · AUD-02 after AUD-01
- **Phase 2 (Reference Data & Sandbox Values):** REF-07 after REF-01..REF-06 · EXT-02 has no intra-phase dependency
- **Phase 3 (Receives):** RCV-02..RCV-06 after RCV-01 · RCV-04, RCV-05 after RCV-02 (they need a receive to act on) · RCV-07 after RCV-02..RCV-04
- **Phase 4 (Payments & Sends):** PAY-02..PAY-06 after PAY-01 · SND-01..SND-04 after PAY-01 · SND-01 after PAY-02 · PAY-07 after PAY-02..PAY-04 · SND-05 after SND-01..SND-03 · EXT-04 after PAY-03, SND-02 (the helper wraps the sequence-ID lookups; the receive lookup RCV-03 comes from Phase 3)
- **Phase 5 (Fees, Quotes & Bank Resolution):** FEE-04 after FEE-01..FEE-03
- **Phase 6 (Webhooks):** WHK-02 after WHK-01 · WHK-04 after WHK-01..WHK-03 · WHK-05 after WHK-01 · WHK-10 after WHK-01, WHK-07 · WHK-11 after WHK-04, WHK-06..WHK-09
- **Phase 7 (Wallets as a Service):** VLT-03, VLT-05 after VLT-01 · CTX-01 after VLT-01 · VLT-06 after VLT-01..VLT-05 · CTX-06 after CTX-01..CTX-04
- **Phase 8 (Cross-Service Helpers):** none. Its cross-phase needs come in through `Depends on: Phase 4, Phase 6, Phase 7`: EXT-03 needs PAY-06, SND-04, RCV-06 and CTX-04; CTX-05 needs CTX-02 and WHK-02; EXT-01 needs the `CustodyStatus` type from Phase 7.
- **Phase 9 (Release):** REL-06 after REL-01..REL-05 (the tag is cut last)

## Traceability

Which phases cover which requirements. Filled in during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| AUD-01 | Phase 1 | Complete |
| AUD-02 | Phase 1 | Complete |
| FND-01 | Phase 1 | Complete |
| FND-02 | Phase 1 | Complete |
| FND-03 | Phase 1 | Complete |
| FND-04 | Phase 1 | Complete |
| FND-05 | Phase 1 | Complete |
| FND-06 | Phase 1 | Complete |
| FND-07 | Phase 1 | Complete |
| FND-08 | Phase 1 | Complete |
| FND-09 | Phase 1 | Complete |
| FND-10 | Phase 1 | Complete |
| FND-11 | Phase 1 | Complete |
| REF-01 | Phase 2 | Complete |
| REF-02 | Phase 2 | Complete |
| REF-03 | Phase 2 | Complete |
| REF-04 | Phase 2 | Complete |
| REF-05 | Phase 2 | Complete |
| REF-06 | Phase 2 | Complete |
| REF-07 | Phase 2 | Complete |
| RCV-01 | Phase 3 | Complete |
| RCV-02 | Phase 3 | Complete |
| RCV-03 | Phase 3 | Complete |
| RCV-04 | Phase 3 | Complete |
| RCV-05 | Phase 3 | Complete |
| RCV-06 | Phase 3 | Complete |
| RCV-07 | Phase 3 | Complete |
| PAY-01 | Phase 4 | Complete |
| PAY-02 | Phase 4 | Complete |
| PAY-03 | Phase 4 | Complete |
| PAY-04 | Phase 4 | Complete |
| PAY-05 | Phase 4 | Complete |
| PAY-06 | Phase 4 | Complete |
| PAY-07 | Phase 4 | Complete |
| SND-01 | Phase 4 | Complete |
| SND-02 | Phase 4 | Complete |
| SND-03 | Phase 4 | Complete |
| SND-04 | Phase 4 | Complete |
| SND-05 | Phase 4 | Complete |
| FEE-01 | Phase 5 | Complete |
| FEE-02 | Phase 5 | Complete |
| FEE-03 | Phase 5 | Complete |
| FEE-04 | Phase 5 | Complete |
| WHK-01 | Phase 6 | Complete |
| WHK-02 | Phase 6 | Complete |
| WHK-03 | Phase 6 | Complete |
| WHK-04 | Phase 6 | Complete |
| WHK-05 | Phase 6 | Complete |
| WHK-06 | Phase 6 | Complete |
| WHK-07 | Phase 6 | Complete |
| WHK-08 | Phase 6 | Complete |
| WHK-09 | Phase 6 | Complete |
| WHK-10 | Phase 6 | Complete |
| WHK-11 | Phase 6 | Complete |
| VLT-01 | Phase 7 | Complete |
| VLT-02 | Phase 7 | Complete |
| VLT-03 | Phase 7 | Complete |
| VLT-04 | Phase 7 | Complete |
| VLT-05 | Phase 7 | Complete |
| VLT-06 | Phase 7 | Complete |
| CTX-01 | Phase 7 | Complete |
| CTX-02 | Phase 7 | Complete |
| CTX-03 | Phase 7 | Complete |
| CTX-04 | Phase 7 | Complete |
| CTX-05 | Phase 8 | Complete |
| CTX-06 | Phase 7 | Complete |
| EXT-01 | Phase 8 | Complete |
| EXT-02 | Phase 2 | Complete |
| EXT-03 | Phase 8 | Complete |
| EXT-04 | Phase 4 | Complete |
| EXT-05 | Phase 8 | Complete |
| REL-01 | Phase 9 | Complete |
| REL-02 | Phase 9 | Complete |
| REL-03 | Phase 9 | Complete |
| REL-04 | Phase 9 | Complete |
| REL-05 | Phase 9 | Complete |
| REL-06 | Phase 9 | Complete |

**Coverage:**
- v1 requirements: 77 total
- Mapped to phases: 77
- Unmapped: 0 ✓

Requirements per phase: 1 → 13 · 2 → 8 · 3 → 7 · 4 → 13 · 5 → 4 · 6 → 11 · 7 → 11 · 8 → 4 · 9 → 6.

---
*Requirements defined: 2026-11-28*
*Last updated: 2026-11-28 after roadmap creation (traceability filled, intra-phase dependencies keyed to phase numbers)*
