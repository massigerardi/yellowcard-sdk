---
last_mapped_commit: f01d28a2caded7ebb25f9297d615807795537187
last_mapped_at: 2026-11-28
---
# Codebase Concerns

**Analysis Date:** 2026-11-28

## Summary

The SDK compiles cleanly (`go vet ./...` reports nothing) and its unit tests pass, but the tests encode the current (incorrect) behavior rather than the YellowCard API contract. The most serious problems are:

1. The HMAC signature is wrong for both GET and POST, so every authenticated call is likely rejected (`auth.go`).
2. The default sandbox URL is wrong (`yellowcard.go:12`).
3. Several response types do not match the documented API shape (networks envelope, millisecond timestamps, float amounts), so decoding fails or silently loses data.
4. The SDK covers roughly 12 of about 69 API operations.

Items are grouped by category and roughly ordered by severity within each group.

## Tech Debt

**Authentication signing is incorrect (critical, see Security):**
- Issue: `sign()` accepts `body interface{}` but `authHeaders` passes a `string`. The nil check at `auth.go:19` is therefore always true, even for GET requests with an empty body, and the body is re-encoded with `json.Marshal` (`auth.go:20`), which double-encodes the already-serialized JSON as a quoted string.
- Files: `auth.go:14`, `auth.go:19-24`, `auth.go:28-30`, `client.go:40-50`
- Impact: Every authenticated request is signed incorrectly. GET requests carry a hash of `""` that the scheme does not include, and POST requests sign a JSON-encoded string literal rather than the raw bytes sent on the wire.
- Fix approach: Change `sign` to take `body []byte` and hash the exact bytes written to the request body (empty/nil for GET). Compute the signature from the same byte slice that is sent. Verify against the YellowCard spec's reference implementation with fixed-vector tests (see Test Coverage Gaps).

**Sandbox base URL is wrong:**
- Issue: `SandboxBaseURL` is `https://sandbox.yellowcard.io`. The spec and the rest of the code's doc comments use `https://sandbox.api.yellowcard.io`.
- Files: `yellowcard.go:12`, `options.go:25-28`, `README.md:163`, `CLAUDE.md:48`
- Impact: `WithSandbox()` points at a host that does not serve the API. Doc comments in `networks.go:36`, `receive.go:253`, `receive.go:263`, `receive.go:273`, `receive.go:283`, `receive.go:293` reference `sandbox.api.yellowcard.io`, so the code is internally inconsistent.
- Fix approach: Set `SandboxBaseURL = "https://sandbox.api.yellowcard.io"` and update `README.md:163` and `CLAUDE.md:48`.

**Networks response envelope and types are wrong:**
- Issue: The API returns `{"networks":[...]}`, but `NetworksService.List` decodes a bare `[]Network` (`networks.go:38`, `networks.go:43`). `Network.CreatedAt` and `Network.UpdatedAt` are `time.Time` (`networks.go:15`, `networks.go:17`) while the API returns Unix-millisecond numbers. The `channelId` filter is not supported (`networks.go:37-47`). The `country` query value is concatenated without escaping (`networks.go:41`, and the same pattern at `networks.go:52` in `Channels`).
- Files: `networks.go:13-23`, `networks.go:35-47`, `networks.go:50-61`, `networks_test.go:19`
- Impact: Decoding fails for any real response (wrong envelope and wrong timestamp type). `networks_test.go:19` encodes a bare array, so the test passes while the production path is broken. A country value containing `&` or `#` silently changes the query.
- Fix approach: Decode `struct{ Networks []Network \`json:"networks"\` }`. Introduce a millisecond timestamp type (for example `type UnixMilli time.Time` with a custom `UnmarshalJSON`) and use it for all `createdAt`/`updatedAt` fields. Add `channelId` to the list parameters and build the query with `url.Values` as `rates.go` already does.

**Rates types and filters are incomplete:**
- Issue: `Rate.UpdatedAt` is `time.Time` (`rates.go:20`) but the API sends milliseconds. `List` requires `currency` (`rates.go:25-27`), but the spec treats it as optional. The `locale` filter is missing. The `len(q) > 0` check at `rates.go:31` is always true because `currency` has just been set unconditionally, so it is dead logic.
- Files: `rates.go:14-41`, `rates_test.go`
- Impact: Decoding fails on real responses. Callers cannot request localized rates. Required-currency validation returns a bare `fmt.Errorf` (`rates.go:26`), unlike the typed `*ValidationError` used elsewhere.
- Fix approach: Use the millisecond timestamp type, make `currency` optional and add `locale` in `url.Values`, drop the dead branch, and return `*ValidationError` for client-side validation.

**Receive amounts are typed as integers:**
- Issue: Amount and fee fields are `int`, but the API returns decimal amounts. Affected fields: `ReceivePaymentRequest.Amount` and `LocalAmount` (`receive.go:105-106`), `Payment.Amount` (`receive.go:26`), `ConvertedAmount` (`receive.go:33`), `ServiceFeeAmountLocal` and `ServiceFeeAmountUSD` (`receive.go:35-36`), `PartnerFeeAmountLocal` and `PartnerFeeAmountUSD` (`receive.go:37-38`).
- Impact: Any response with a fractional amount fails to decode, and fractional request amounts cannot be expressed at all.
- Fix approach: Use `float64` (or a decimal type such as `shopspring/decimal` if money precision matters, which it likely does for a payments SDK).

**Receive request always sends zero amounts:**
- Issue: `ReceivePaymentRequest` has no `omitempty` on any JSON tag (`receive.go:96-112`). `amount` and `localAmount` are therefore always serialized, even when the caller set only one of them. `Validate` accepts either field (`receive.go:147-149`), so a valid `localAmount`-only request sends `"amount":0` as well.
- Files: `receive.go:96-112`, `receive.go:147-149`
- Impact: The API may reject or misinterpret the explicit zero. Other optional fields (`redirectUrl`, `settlementInfo`, `country`, `currency`, `channelType`) are also sent as empty strings or zero values.
- Fix approach: Add `omitempty` to optional fields and use pointers or `omitempty` for amounts once the spec's required shape is confirmed.

**Receive endpoint paths are wrong:**
- Issue: `GetBySequenceID` uses `/v2/business/receive/sequence-id/%s` (`receive.go:296`), while the spec path is `/business/receive/sequence-id/{id}`. `List` uses `/business/receive` (`receive.go:326`), while the spec uses `/business/receives/`. `TestPaymentsService_GetBySequenceID` (`receive_test.go:129-146`) only checks the suffix, so it accepts the wrong prefix.
- Files: `receive.go:296`, `receive.go:326`, `receive_test.go:129-146`
- Impact: Both calls hit endpoints that do not exist on the documented API.
- Fix approach: Correct both paths and make the tests assert the exact path.

**Path parameters are not escaped:**
- Issue: Resource identifiers are interpolated directly into paths with `fmt.Sprintf` and no `url.PathEscape`: `receive.go:246` (`Get`), `receive.go:256` (`Accept`), `receive.go:266` (`Deny`), `receive.go:276` (`Cancel`), `receive.go:286` (`Refund`), `receive.go:296` (`GetBySequenceID`).
- Files: `receive.go:246`, `receive.go:256`, `receive.go:266`, `receive.go:276`, `receive.go:286`, `receive.go:296`
- Impact: An ID or sequence ID containing `/`, `?`, `#`, or `..` changes the request target. Because the caller's `sequenceID` is often derived from application data (order numbers, usernames), this is a realistic path-manipulation vector on a signed endpoint.
- Fix approach: Wrap every interpolated segment in `url.PathEscape`.

**`Validate()` does not match the documented contract:**
- Issue: `channelId` is required unconditionally (`receive.go:133`), but the current spec no longer documents it as required. `channelType` is not required (`receive.go:184-192` only checks it when set). `country` and `currency` are required only when `channelType` is set (`receive.go:190-191`), and `country` and `currency` are never required on their own. `customerUID` is required (`receive.go:135`) and `recipient.dob` is required for retail (`receive.go:166`) with no format check.
- Files: `receive.go:121-207`, `receive_test.go:275-408`
- Impact: Requests the API would accept are rejected locally, and requests missing `currency` or `country` can pass validation and fail at the API.
- Fix approach: Reconcile the rules with the current spec and add tests for each rule.

**Country-specific rules are hard-coded:**
- Issue: Nigeria-specific additional ID handling is hard-coded in `isNigeria` (`receive.go:211-214`) and applied at `receive.go:172`. Other country rules will need the same treatment.
- Files: `receive.go:171-175`, `receive.go:209-214`
- Impact: Rule drift as the API evolves. Each new country requires a code change and a release.
- Fix approach: Keep rules in a table keyed by country and document the source spec version next to it.

**Package-level constants are overly generic:**
- Issue: `receive.go` exports unprefixed constants such as `Retail`, `Institution`, `Bank`, `Momo`, `CreatedAt`, `UpdatedAt`, `Desc`, `Asc` (`receive.go:63-72`). `ChannelType` and `OrderBy` (`receive.go:55-61`) are defined but `Validate` compares against bare strings (`receive.go:186`).
- Files: `receive.go:55-72`, `receive.go:186`
- Impact: Exported names like `CreatedAt` and `UpdatedAt` pollute the package namespace and will collide with future service or field names. Constants and the validation logic can drift apart.
- Fix approach: Prefix or nest the constants (for example `SortByCreatedAt`) and use the typed constants inside `Validate`.

**Inconsistent naming:**
- Issue: `Network.Id` (`networks.go:13`) and `Payment.Id` (`receive.go:31`) use `Id`, while `Channel.ID` (`networks.go:27`) uses `ID`. `ReceivePaymentRequest.ChannelId` and `Payment.ChannelId` mix `Id` and `ID` conventions across the package.
- Files: `networks.go:13`, `networks.go:27`, `receive.go:31`
- Impact: Confusing API surface; a field rename later is a breaking change.
- Fix approach: Standardize on Go initialisms (`ID`) and do it before a v1 release.

**Terminology: "payments" means receives:**
- Issue: `PaymentsService` wraps `/business/receive` (collections), and `ReceivePaymentRequest` is the collection request. YellowCard's "payments" (sends/payouts) are not implemented.
- Files: `receive.go:96`, `receive.go:232-241`, `yellowcard.go:18`, `yellowcard.go:32`
- Impact: Users will assume `Payments` covers outgoing payments. This is misleading in a payments SDK.
- Fix approach: Rename to `Receives` or `Collections` before adding sends, and keep a deprecated alias if needed.

**Stale `url` struct tags on `ReceiveQuery`:**
- Issue: `ReceiveQuery` has `url:"...,omitempty"` tags (`receive.go:218-227`) that nothing reads. The actual encoding is hand-written in `List` (`receive.go:303-329`).
- Files: `receive.go:216-228`, `receive.go:302-337`
- Impact: Misleading; a future switch to a reflection-based encoder would silently change behavior.
- Fix approach: Remove the tags, or generate the query from them.

**Unused fields:**
- Issue: `httpClient` is stored on `Client` (`yellowcard.go:17`, `yellowcard.go:31`) but never read afterwards. `Payment.ApiKey` (`receive.go:30`) mirrors a credential field from the response into a struct that is easy to log.
- Files: `yellowcard.go:17`, `yellowcard.go:31`, `receive.go:30`
- Impact: Dead field and a credential-shaped field that is likely to appear in logs.
- Fix approach: Remove `Client.http` if unused. Drop `ApiKey` from `Payment` unless the spec requires it in responses.

**Changes are uncommitted:**
- Issue: `git status` shows `receive.go`, `receive_test.go`, `errors.go`, `.gitignore`, `README.md`, and `examples/quickstart/main.go` modified and not committed. `factory/` and `.claude/` are untracked. `.gitignore` excludes `.planning`, so this document will not be committed.
- Files: `receive.go`, `receive_test.go`, `errors.go`, `.gitignore`, `factory/`
- Impact: Risk that the verified-in-session fixes are lost or that partial work is committed.
- Fix approach: Commit the intended changes in logical groups, and decide whether `factory/` belongs in the repository (`.gitignore` only excludes `/factory/jobs/`).

## Known Bugs

**Every authenticated request is signed incorrectly:**
- Symptoms: API calls return 401 or signature-mismatch errors (expected; not observed in tests because the tests only check the header prefix).
- Files: `auth.go:14-35`, `client.go:50`
- Trigger: Any request. GET requests include a hash of the empty string that the scheme does not define. POST requests hash `json.Marshal(rawBody)`, which is a quoted JSON string, not the raw body.
- Workaround: None inside the SDK. Confirmed in-session by a probe test comparing against a reference implementation of the documented scheme.

**Networks list cannot decode the real response:**
- Symptoms: `Networks.List` returns a decode error (`yellowcard: decode response`) against the documented `{"networks":[...]}` envelope, and also fails on millisecond timestamps.
- Files: `networks.go:38`, `networks.go:15`, `networks.go:17`
- Trigger: Any successful call.
- Workaround: Decode the raw response manually.

**Rates and receive decoding fail on real data:**
- Symptoms: `Rates.List` fails on `updatedAt` milliseconds (`rates.go:20`). `Payments.Get`, `Accept`, `Deny`, `Cancel`, `Refund`, `GetBySequenceID`, and `List` fail when any amount field is fractional (`receive.go:26`, `receive.go:33`, `receive.go:35-38`) or when `createdAt`/`updatedAt`/`expiresAt` are millisecond numbers (`receive.go:43-45`, the same type mismatch as networks; verify against the spec).
- Files: `rates.go:20`, `receive.go:26-45`
- Trigger: Real API responses with fractional amounts or numeric timestamps.
- Workaround: None.

**Sandbox option targets a non-existent host:**
- Symptoms: `WithSandbox()` requests fail at the DNS or TLS layer, or hit a host that does not serve the API.
- Files: `yellowcard.go:12`, `options.go:25-28`
- Trigger: Using `WithSandbox()`.
- Workaround: `WithBaseURL("https://sandbox.api.yellowcard.io")`.

**Wrong GetBySequenceID and List paths:**
- Symptoms: 404 from the API for `GetBySequenceID` and `List`.
- Files: `receive.go:296`, `receive.go:326`
- Trigger: Calling either method.
- Workaround: None.

**`IsNotFound` and `IsUnauthorized` miss wrapped errors:**
- Symptoms: `IsNotFound(fmt.Errorf("x: %w", apiErr))` returns false.
- Files: `errors.go:40-49`, `errors.go:17-26`
- Trigger: Any caller that wraps SDK errors with `%w`, which is standard Go practice.
- Workaround: Unwrap manually before calling the helpers.
- Fix approach: Replace `err.(*APIError)` with `errors.As`.

**Non-JSON error bodies are discarded:**
- Symptoms: `APIError` has an empty `Code` and `Message` when the server returns HTML or plain text (for example a gateway 502 page), so the status is the only signal.
- Files: `client.go:65-68`
- Trigger: Proxy or gateway errors.
- Workaround: None. Consider keeping the first N bytes of the raw body on `APIError`.

## Security Considerations

**Request signing (critical):**
- Risk: Signatures do not match the documented scheme (see Tech Debt). Beyond the functional failure, a signature that does not cover the exact request body does not protect body integrity, which is the main purpose of the scheme.
- Files: `auth.go:14-35`, `client.go:40-50`
- Current mitigation: None effective. The API key and secret are sent through the signing function, but the signature is not verifiable by the server.
- Recommendations: Fix the signing input as described, add a conformance test against fixed vectors from the spec, and add a test that the signed bytes equal the transmitted bytes.

**Test for signing checks only determinism:**
- Risk: `TestSign` (`auth_test.go:8-27`) only asserts that the output is non-empty, deterministic, and differs with the secret. It uses the path `/v2/business/payments` and a map body that the production code never sends. A broken signature would pass.
- Files: `auth_test.go:8-27`
- Current mitigation: None.
- Recommendations: Add known-answer tests computed from the spec's reference implementation, covering GET with no body, POST with a JSON body, and the exact timestamp format.

**Path injection through identifiers:**
- Risk: Caller-supplied IDs are concatenated into paths (see Tech Debt), enabling requests to unintended endpoints under the same signed credentials.
- Files: `receive.go:246`, `receive.go:256`, `receive.go:266`, `receive.go:276`, `receive.go:286`, `receive.go:296`, `networks.go:41`, `networks.go:52`
- Current mitigation: None.
- Recommendations: `url.PathEscape` for path segments and `url.Values` for all query parameters.

**Timestamp format and replay window:**
- Risk: The timestamp is an RFC 3339 string with one-second precision (`auth.go:29`). The `CLAUDE.md` describes Unix milliseconds, and the spec may require a specific format. Format mismatches cause rejection; a permissive server with a wide clock window makes captured requests replayable within that window.
- Files: `auth.go:29`, `auth.go:32`, `CLAUDE.md:29`
- Current mitigation: None in the SDK.
- Recommendations: Match the spec's timestamp format exactly (confirm against the spec) and document the replay window assumption.

**Headers in code do not match documentation:**
- Risk: `CLAUDE.md:29` documents `YC-API-Key`, `YC-Signature`, and `YC-Timestamp` headers. The code sends `X-YC-Timestamp` and `Authorization: YcHmacV1 <key>:<sig>` (`auth.go:31-34`). `README.md:174` matches the code. Developers following `CLAUDE.md` will write code that does not work.
- Files: `CLAUDE.md:29`, `auth.go:31-34`, `README.md:174`
- Current mitigation: `README.md` is correct.
- Recommendations: Update `CLAUDE.md:29` to the actual headers after the signing fix.

**Sensitive data in structs:**
- Risk: `Recipient` holds personal data (date of birth, ID numbers, phone, email, address; `receive.go:74-87`). `Payment` holds `ApiKey` (`receive.go:30`), and `Client` holds the secret key in an unexported field (`client.go:13-14`). None of these types implement a redacting `String()` or `GoString()`, so `fmt.Printf("%+v", ...)` or structured logs leak values.
- Files: `receive.go:30`, `receive.go:74-87`, `client.go:12-17`
- Current mitigation: Fields are unexported (`secretKey`) or not logged by the SDK.
- Recommendations: Implement `String()` on `httpClient` and on request types that carry PII, and remove `ApiKey` from `Payment`.

**No size limit on response bodies:**
- Risk: `io.ReadAll(resp.Body)` (`client.go:60`) reads the full response into memory, so a misbehaving or hostile endpoint can exhaust memory.
- Files: `client.go:60`
- Current mitigation: None.
- Recommendations: Wrap the body with `io.LimitReader` (for example 10 MiB).

**Error body not size-limited or sanitized:**
- Risk: `json.Unmarshal(respBody, apiErr)` (`client.go:67`) decodes any body into `APIError`. Because `APIError` has no json tag on `StatusCode`, a response body containing a `StatusCode` key overwrites the HTTP status.
- Files: `client.go:65-68`, `errors.go:5-10`
- Current mitigation: None.
- Recommendations: Decode into a separate DTO and set `StatusCode` from the HTTP response only, tagging it `json:"-"`.

**No default HTTP timeout:**
- Risk: `defaultConfig` uses `http.DefaultClient` (`options.go:12-14`), which has no timeout. A stalled connection blocks the calling goroutine indefinitely unless the caller sets a context deadline.
- Files: `options.go:10-15`, `client.go:54`
- Current mitigation: Callers may pass `WithHTTPClient` or a context deadline.
- Recommendations: Default to a client with a sensible timeout (for example 30 seconds).

**`WithBaseURL` accepts any URL:**
- Risk: No scheme or host validation. An `http://` base URL would send signed credentials in clear text. A trailing slash produces `//business/...`.
- Files: `options.go:20-23`, `client.go:44`
- Current mitigation: None.
- Recommendations: Validate that the base URL is `https://` (allowing `http://` only for `localhost` in tests) and strip trailing slashes.

## Performance Bottlenecks

**Not a current concern at the SDK level:**
- Problem: The client makes one HTTP request per call with no caching, pagination helper, or retry logic. This is acceptable for a thin SDK, but `Receives.List` and `Networks.List` have no pagination beyond the `startAt`/`perPage` pass-through.
- Files: `receive.go:302-337`, `networks.go:35-47`
- Cause: Pagination is exposed only as raw query parameters.
- Improvement path: Consider an iterator (`iter.Seq2`, Go 1.23+) once the go.mod minimum allows it (currently `go 1.22`, `go.mod:3`).

## Fragile Areas

**Validation rules tied to a specific spec snapshot:**
- Files: `receive.go:121-207`, `receive.go:209-214`
- Why fragile: Required fields and enums are hard-coded and already differ from the current spec (`channelId`, `channelType`, `country`, `currency`). Each API change requires editing `Validate`.
- Safe modification: Add a test per rule before changing it, and record the spec version in a comment.
- Test coverage: `receive_test.go:275-408` covers the current rules, including the stale ones, so tests will fail only when the intended behavior is changed deliberately.

**Decoders depend on exact JSON shapes:**
- Files: `networks.go:13-23`, `rates.go:14-21`, `receive.go:21-47`, `accounts.go:9-13`
- Why fragile: Any envelope change, type change (number vs string vs timestamp), or added required field breaks decoding for the entire call. Go's `json.Unmarshal` returns an error for the whole response.
- Safe modification: Use contract tests recorded from the sandbox, and keep decoders tolerant of unknown fields (the default).
- Test coverage: Tests use `json.NewEncoder` with the SDK's own structs (`networks_test.go:19`, `receive_test.go:101`), so the tests round-trip the struct tags and cannot detect a mismatch with the API.

**Shared `httpClient` is the only transport:**
- Files: `client.go:30-77`
- Why fragile: All services depend on `do()`. Changes to signing, error handling, or content negotiation affect every endpoint at once. No middleware or hook exists for logging, retries, or tracing beyond replacing the whole `*http.Client`.
- Safe modification: Add changes behind `Option`s and cover them with `client_test.go`.

## Scaling Limits

**Coverage of the API surface:**
- Current capacity: About 12 of roughly 69 documented operations are implemented: receives (create, get, get by sequence ID, list, accept, deny, cancel, refund), rates (list), networks (list), channels (list), and accounts (list).
- Limit: Sends and payouts, webhooks and signature verification, bank resolution, quotes and fees, settlements, conversions, RFQ, custody, sub-wallets, virtual accounts, and travel rule are absent.
- Scaling path: Add services in the order of the integrator's needs. Sends/payouts and webhook signature verification are the most consequential gaps for a payments integrator. Follow the "Adding a new service" steps in `CLAUDE.md`.

**Webhook gap:**
- Current capacity: No webhook receiver or signature verification exists.
- Limit: Consumers must poll `Receives.Get` to learn of state changes. Signature verification for incoming webhooks, which the spec defines, is not implemented anywhere.
- Scaling path: Add `webhooks.go` with a `Verify(body []byte, headers http.Header, secret string) (Event, error)` function that shares the signing primitive once it is fixed.

## Dependencies at Risk

**No third-party dependencies:**
- Risk: `go.mod` has no `require` block. This is a strength, but it also means JSON handling, timestamps, and money types are all hand-rolled.
- Impact: Time-format and decimal-precision bugs (see Tech Debt) have no library to lean on.
- Migration plan: If decimal money types are introduced, add one well-maintained decimal package and document it.

**Go version floor:**
- Risk: `go.mod:3` specifies `go 1.22`. Go 1.22 is past its support window as of this analysis.
- Impact: Users on older toolchains are not warned.
- Migration plan: Raise the floor when the next minimum is adopted.

## Missing Critical Features

**Sends and payouts:**
- Problem: The SDK cannot create or track outgoing payments.
- Blocks: Any payout or disbursement flow. This is the most common reason a payments integrator adopts the API.

**Webhook verification:**
- Problem: No incoming webhook handling or signature verification.
- Blocks: Event-driven status updates and secure callback handling.

**Bank account resolution:**
- Problem: The bank account lookup endpoint is not wrapped. `BankInfo` (`receive.go:15-19`) is only a response field.
- Blocks: Validating recipient accounts before sending money.

**Quotes and fees:**
- Problem: No quote endpoint, so fees and rates cannot be locked before a transaction.
- Blocks: Showing exact amounts to end users before they commit.

**Settlements, conversions, RFQ, custody, sub-wallets, virtual accounts, travel rule:**
- Problem: None are implemented.
- Blocks: Treasury operations, multi-wallet setups, and compliance-driven flows.

## Test Coverage Gaps

**Signing is not verified against the spec:**
- What's not tested: The exact bytes signed, the GET versus POST body handling, the timestamp format, and the header names against the spec.
- Files: `auth_test.go:8-27`, `client_test.go:21-62`
- Risk: The most critical defect in the repository (signing) passes every test. Any regression, or a fix that is itself wrong, will not be caught.
- Priority: High

**Wire-level assertions are too loose:**
- What's not tested: `TestPaymentsService_GetBySequenceID` checks only a path suffix (`receive_test.go:131`), so the wrong `/v2` prefix passes. `TestNetworksService_List` asserts a bare array response (`networks_test.go:19`), which enshrines the envelope bug. Tests round-trip the SDK's own structs, so mismatches with the API are invisible.
- Files: `receive_test.go:129-146`, `networks_test.go:11-39`, `receive_test.go:45-75`
- Risk: Tests give false confidence. Five of the known defects above are covered by passing tests.
- Priority: High

**Path escaping and query encoding:**
- What's not tested: IDs containing `/`, `?`, or `#`; country values containing `&`.
- Files: `receive.go:246-296`, `networks.go:37-52`
- Risk: Path injection and query manipulation go unnoticed.
- Priority: Medium

**Error helpers with wrapped errors:**
- What's not tested: `IsNotFound`/`IsUnauthorized` on errors wrapped with `%w`.
- Files: `errors.go:17-26`, `errors_test.go`
- Risk: Callers using standard wrapping get false negatives.
- Priority: Medium

**Non-JSON error bodies and oversized responses:**
- What's not tested: HTML error pages, empty bodies on 4xx, and very large responses.
- Files: `client.go:60-68`
- Risk: Confusing errors and unbounded memory use.
- Priority: Low

**Validation rule drift:**
- What's not tested: Each documented rule against the current spec (`channelId`, `channelType`, `country`, `currency`), and date-of-birth format.
- Files: `receive.go:121-207`, `receive_test.go:275-408`
- Risk: Valid requests are rejected locally, and invalid requests pass.
- Priority: Medium

**No end-to-end or contract tests:**
- What's not tested: Any call against the real sandbox, and any recorded fixture from it. `examples/quickstart/main.go` is not run by tests and uses placeholder credentials.
- Files: `examples/quickstart/main.go`
- Risk: Every defect above is invisible until a real integrator hits it.
- Priority: High. Add an opt-in sandbox test behind a build tag or environment variable.

---

*Concerns audit: 2026-11-28*
