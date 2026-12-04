# Pitfalls Research

**Domain:** Open-source Go SDK for a signed B2B crypto/fiat payments API (YellowCard: payouts, sends, receives, fees, webhooks, wallet custody)
**Researched:** 2026-11-28
**Confidence:** MEDIUM overall
- Go language, `encoding/json`, module and release mechanics: **HIGH** (go.dev reference, pkg.go.dev, well-established stdlib behavior).
- YellowCard behavior: **MEDIUM**. Quoted from the vendor's raw docs (`docs.yellowcard.engineering/*.md`, updated Sep 2026), but the docs **contradict each other** in several places (see Pitfall 4) and nothing has been checked against the live sandbox yet. The research seam rates the `webfetch` provider LOW. Treat every YellowCard claim below as "documented, not yet observed".
- Webhook signature algorithm: **LOW**. The docs are ambiguous (see Pitfall 8).

> **Phase names used below.** No ROADMAP exists yet, so pitfalls map to the phase *topics* implied by PROJECT.md:
> **P1 Audit+Foundations** (gap report, transport, signing, shared types, errors, test harness) ·
> **P2 Payments+Reference Data** · **P3 Sends** · **P4 Receives** · **P5 Fees** · **P6 Webhooks** ·
> **P7 WaaS Vaults+Transactions** · **P8 Release** (CI, docs, tag).
> The roadmapper should map these to real phase numbers.

---

## Critical Pitfalls

### Pitfall 1: The signature doesn't cover the bytes actually sent

**What goes wrong:**
Every authenticated call returns `401 AuthenticationError "invalid apiKey signature combination"`. The current code (`auth.go`) has two compounding bugs. `sign()` takes `body interface{}` but receives a `string`, so `body != nil` is always true, which means GET requests get a body hash too. It then runs `json.Marshal` on the already-serialized JSON string, so it hashes `"\"{...}\""`, a quoted string literal, not the payload.

**Why it happens:**
- The signer is designed as a function of a *value* rather than of the *wire bytes*. Any path that encodes twice can drift: `json.Marshal` versus `json.Encoder` (the Encoder adds a trailing `\n`), HTML escaping of `<>&` (on by default in both), or map key ordering if a caller passes a `map`.
- The docs state the rule clearly: "the JSON must be byte-for-byte identical to what is sent (whitespace and key ordering matter)", and the body hash applies "for POST and PUT requests" only.
- **Ambiguity:** many YellowCard POSTs have no body (`/send/{id}/accept`, `/deny`, `/fail-pending-liquidity`, receive `/accept`, `/deny`, `/cancel`, `/refund`). The auth page says "for POST and PUT" and does not mention bodyless POSTs. The endpoint reference pages say "POST/PUT requests *with a body*". There are three candidate behaviors: (a) no hash appended, (b) `base64(sha256(""))` appended, (c) the SDK sends `{}` and hashes that. Only the sandbox can settle this.

**How to avoid:**
- `sign(secret, timestamp, method, path string, body []byte) string`. Marshal **once** in `do()`, keep the `[]byte`, pass that exact slice to both `sign` and `bytes.NewReader`. Never re-marshal inside the signer.
- Append the body hash only when `method` is POST or PUT. For bodyless POSTs, write the choice down as a decision with a sandbox probe result. Make it a single branch in `sign` so it is a one-line change if the probe disagrees.
- Known-answer tests (KAT): generate vectors **outside Go** (for example `printf '%s' "$msg" | openssl dgst -sha256 -hmac "$secret" -binary | base64`) and commit them under `testdata/`. Cover at least: a GET with no body, a POST with a JSON body, a bodyless POST, and a PUT. A KAT produced by the code under test proves nothing.
- Add a fake-server test that recomputes the signature **from what the server actually received** (`r.URL.Path`, `r.Method`, `io.ReadAll(r.Body)`, the `X-YC-Timestamp` header) using an independent implementation written from the doc text, and returns 401 on mismatch. Every service test then gets signature checking for free.

**Warning signs:**
- `TestSign` only asserts "non-empty, deterministic, differs with secret" (this is the current state).
- The signer's signature mentions `any`/`interface{}`.
- The sandbox returns 401 on POST but 200 on GET, or the reverse.

**Phase to address:** P1 Audit+Foundations (blocking: no later phase can be sandbox-verified until this passes).

---

### Pitfall 2: The signed path isn't the path on the wire

**What goes wrong:**
GET calls with filters, list calls, and calls through a custom base URL all fail with 401, while simple calls work.

**Why it happens:**
- **Query string:** the docs say "The query string was included in the signed message. It must not be." Services that build `path + "?" + q.Encode()` and pass the whole string to the signer break every filtered list call (rates by currency, networks by country, receives by date range, custody transactions by cursor).
- **`/business` prefix:** the docs list "The signed request path omits the `/business` prefix" as a top cause of 401s. The Environments page lists the server as `https://sandbox.api.yellowcard.io/business`. If a user (or the SDK) sets the base URL to include `/business` and the services use relative paths like `/payments`, the SDK signs `/payments` while the wire path is `/business/payments`.
- **Trailing slash:** the spec's list path is `/business/receives/`, with a trailing slash. Normalizing it away on either side breaks the signature, or produces a 404 or a redirect.
- **Escaping:** once `url.PathEscape` is added (a CONCERNS fix), the signed path must be the *escaped* form that goes on the wire (`req.URL.EscapedPath()`), not the raw `fmt.Sprintf` result.
- **Redirects:** Go's `http.Client` follows 301/302/307/308 by default. The redirected request carries the *old* signature for the *new* path, so it fails with 401. On 301/302 Go also turns POST into GET and drops the body. If the host changes, Go strips `Authorization`.

**How to avoid:**
- Derive the signed path from the built request: `path := req.URL.EscapedPath()` (or `RawPath`, falling back to `Path`) **after** `http.NewRequest`. Never sign a hand-assembled string. This makes the query exclusion and the `/business` prefix correct by construction.
- Keep the base URL as scheme+host only (`https://sandbox.api.yellowcard.io`). In `WithBaseURL`, reject or strip a trailing `/` and a trailing `/business`, or document that paths are absolute. Validate `https` (allow `http` only for `localhost`/`127.0.0.1`).
- The default client sets `CheckRedirect: func(...) error { return http.ErrUseLastResponse }` and surfaces 3xx as an `*APIError`. If a caller passes `WithHTTPClient`, document that redirects must stay disabled.
- Tests assert the **exact** `r.URL.Path` and `r.URL.RawQuery`, not `strings.HasSuffix`. The current `GetBySequenceID` test accepts the wrong `/v2` prefix because it only checks a suffix.

**Warning signs:**
- Path-building code that concatenates `?`.
- A test containing `HasSuffix(r.URL.Path` or `Contains(r.URL.Path`.
- 401s only on endpoints that have filters.

**Phase to address:** P1 Audit+Foundations. Re-verify in every service phase with an exact-path test.

---

### Pitfall 3: Timestamp header and signed timestamp differ, or are stale

**What goes wrong:**
There are three failure modes. Intermittent 401s happen when the header and the signed string are formatted separately (for example, one call to `time.Now()` for the header and another for the signature, landing on either side of a second boundary). Persistent 401s happen on machines with clock drift beyond the 5-minute window. And 401s appear after retries, when a caller's retrying `RoundTripper` replays a request whose signature was computed minutes earlier.

**Why it happens:**
- The docs say: "The timestamp used to compute the signature differs from the value sent in the `X-YC-Timestamp` header. They must be identical." The format is "ISO8601". The docs example is `2022-01-11T15:48:37.424Z` (UTC, millisecond precision, `Z`). The current code uses `time.RFC3339` (second precision). That is probably accepted, but it doesn't match the documented example.
- Retries and clock skew are invisible in unit tests because tests never control the clock.

**How to avoid:**
- Compute `ts := now().UTC().Format("2006-01-02T15:04:05.000Z")` **once** per request and use that same string for both the header and the signature. Make `now` an injectable `func() time.Time` on `httpClient` (unexported, set in tests) so KATs are deterministic.
- Sign inside `do()` per attempt. Document that retries must wrap the **SDK method call**, not the transport, because a transport-level retry reuses a stale signature and possibly a drained body.
- Error docs: `IsUnauthorized` godoc should list clock skew as a likely cause, because the API's 401 is deliberately generic.

**Warning signs:**
- Two `time.Now()` calls in the auth path.
- No clock injection in tests.
- A user report that it "works locally, 401 in container" (container clock drift).

**Phase to address:** P1 Audit+Foundations.

---

### Pitfall 4: Trusting one docs page. YellowCard's docs contradict themselves

**What goes wrong:**
Types are "fixed" to match one page and break against another, or against reality. The planning docs already show this. CONCERNS.md and PROJECT.md prescribe "millisecond timestamps" as a blanket foundation fix, but the spec types send/receive/custody `createdAt`, `updatedAt` and `expiresAt` as **ISO date-time strings** (`"2026-04-12T10:02:11.000Z"`). Only networks (and some webhook payloads such as VIBAN `executedAt`) use **Unix-millisecond numbers** (`1707818937000`). Applying `UnixMilli` everywhere would break every Receive decode that currently "only" fails on amounts.

**Contradictions found during this research:**

| Topic | Source A | Source B |
|---|---|---|
| Timestamp representation | Networks: `number` ms | Receives/Sends/Custody: `string` date-time |
| Status casing | Events guide: `PENDING_APPROVAL`, `COMPLETE` (UPPER) | OpenAPI enums: `pending_approval`, `complete` (lower snake) |
| Status set | Events guide: 19 statuses | Receive OpenAPI enum: 30+ (`pre_created`, `pending_kyc`, `pending_provider`, `pending_provider_liquidity`, `pending_document`, `rejected`, `settlement_failed`, ...) |
| PENDING_LIQUIDITY exit | Events guide: `PENDING_LIQUIDITY` only | Fail-pending-liquidity reference: `pending_liquidity` **or** `pending_provider` |
| Webhook `state` value | Webhooks guide: prefix required, `RECEIVE.COMPLETE` | Create Webhook reference example: `"state": "complete"` |
| Webhook signing key | Webhooks guide: secret of "the apiKey the initial request was made with" | Virtual-accounts Webhooks page: "oldest active key with `api_write`", else the oldest active key |
| Error codes | Errors guide: `PaymentValidationError`, `PaymentExpired`, `PaymentInvalidState`, `PaymentNotFound` | Endpoint references: only `ValidationError`, `AuthenticationError`, `InternalServerError` |
| Bodyless POST signing | Auth guide: "For POST and PUT" | Endpoint references: "POST/PUT requests with a body" |

**Why it happens:**
Docs are maintained as separate guide pages plus generated OpenAPI. The factory's spec→build→review loop will faithfully implement whichever page the spec writer happened to read, and the 4-lens review cannot catch a contradiction it never sees.

**How to avoid:**
- In P1, produce a **contract decision log** (part of the gap report) listing each contradiction, the chosen interpretation, and a "verified in sandbox: yes/no" column. Factory specs cite the decision ID instead of re-deriving it.
- Build **tolerant shared types** in P1 before any service work:
  - `Timestamp` with `UnmarshalJSON` accepting a JSON number (ms), a numeric string, an RFC 3339/ISO string, and `null`. Exposed as a `time.Time` accessor. Marshals in the per-field format the spec requires for requests (rare).
  - `Status` as a named `string` type with case-insensitive comparison helpers (`strings.EqualFold`), or normalization to lowercase on decode.
- **Record real sandbox responses** as golden fixtures (`testdata/sandbox/<endpoint>.json`, PII scrubbed) the first time each endpoint is called. They outrank the docs.

**Warning signs:**
- A spec or PR cites one page for a type decision.
- A type change from `time.Time` to `UnixMilli` (or the reverse) is applied repo-wide in one commit.
- The status enum is copied verbatim from the Events guide.

**Phase to address:** P1 Audit+Foundations (decision log and shared types). Every service phase adds fixtures.

---

### Pitfall 5: Tests that round-trip the SDK's own structs (the repo's main test smell)

**What goes wrong:**
The test server encodes the SDK's response struct with `json.NewEncoder(w).Encode(sdkType{...})`, and the SDK decodes it back into the same struct. The test can only fail if the struct cannot round-trip *itself*. Wrong JSON tags, wrong envelopes, wrong types and wrong paths all pass. CONCERNS.md counts **five known defects covered by passing tests** (networks bare-array envelope, `/v2` sequence-ID prefix, `int` amounts, `time.Time` timestamps, signing).

**Why it happens:**
Writing a struct literal is easier than writing JSON. LLM-generated tests (the factory's build agents) strongly default to this pattern, and reviewers see "100% of methods tested".

**How to avoid (make these hard rules in AGENTS.md for factory jobs):**
1. **Response fixtures are raw bytes**: either spec examples copied verbatim from the OpenAPI `example` blocks into `testdata/spec/*.json`, or recorded sandbox responses. They are served with `w.Write(fixture)`. No SDK type may appear in the fake server's response path.
2. **Request assertions decode into `map[string]any`** (or compare against a golden JSON file with `json.Compact`), never into the SDK request type. This catches `omitempty` mistakes, wrong tag names and a stray `"amount":0`.
3. **Assert exact method, path, raw query and auth headers** on every call, and verify the signature through the fake-server verifier (Pitfall 1).
4. **Field-level assertions after decode**: check that `Amount` equals `decimal.RequireFromString("250.5")`, that `CreatedAt` equals the fixture instant, and that unknown statuses survive.
5. **Mutation sanity check in review**: the reviewer flips one JSON tag or one path segment and confirms a test fails. Add this to the factory's review lens checklist.
6. Do the gap audit **before** rewriting tests: delete or rewrite tests that enshrine bugs, rather than "fixing" code to keep them green.

**Warning signs:**
- `json.NewEncoder(w).Encode(` followed by an SDK type in `_test.go`.
- `HasSuffix` path checks.
- A test file with no `testdata/` reference.
- Coverage is high while sandbox calls fail.

**Phase to address:** P1 Audit+Foundations (harness, fixture layout, AGENTS.md rule). Enforced in every service phase's review.

---

### Pitfall 6: Money handled as `int`/`float64`, or `decimal` marshalled the wrong way

**What goes wrong:**
There are several distinct traps:
- `int` (current code): any fractional amount (`250.5`) fails the **entire** response decode.
- `float64`: `0.1+0.2` drift and lossy formatting (`1e+06`). Fee math in callers silently mis-rounds.
- `shopspring/decimal` **marshals as a quoted JSON string by default** (`"250.5"`). The spec types all amounts (`amount`, `localAmount`, `convertedAmount`, `rate`, fee fields, custody `amount` and `networkFee`, fee-config numbers) as JSON **`number`**. Sending `"amount":"250.5"` will likely be rejected with a `400 ValidationError`.
- The "fix" `decimal.MarshalJSONWithoutQuotes = true` is a **package-level global**. Setting it inside a library changes JSON output for every other user of `shopspring/decimal` in the integrator's binary. That is a nasty action-at-a-distance bug.
- `decimal.DivisionPrecision` is also global (default 16). Don't touch it. Use `DivRound`.
- `omitempty` **does nothing for struct types**, and `decimal.Decimal` is a struct. The Receive rule "supply either `amount` or `localAmount`, never both" therefore becomes impossible to satisfy: both are always sent, one as `0`.
- USD and local currency confusion: `amount` is USD. `localAmount`, `*Local` fees and `convertedAmount` are local currency. `rate` is local units per 1 USD. Custody amounts are in **token units**, and `networkFee` is in the **network's native asset**. A single generic `Amount` type invites mixing them.

**How to avoid:**
- Define an SDK-owned money type in P1, for example `type Amount struct{ d decimal.Decimal }` (or `type Amount decimal.Decimal`), with:
  - `MarshalJSON` → bare JSON number (`d.String()` unquoted). No global flags.
  - `UnmarshalJSON` accepting a JSON number **and** a quoted string (APIs drift), with `null` → zero/unset.
  - `IsZero()`, so Go 1.24+ **`omitzero`** tags work: `json:"amount,omitzero"`. Go 1.27 supports `omitzero`.
- Request XOR fields (`amount`/`localAmount`): use `omitzero` plus `Validate()` enforcing "exactly one set", with a test asserting the absent key is **missing** from the marshalled JSON.
- Field naming and godoc make the currency explicit (`AmountUSD`/`LocalAmount`, or doc comments stating the unit). Custody amounts get godoc saying "token units, not USD".
- Never round inside the SDK. Pass through exactly what the API returns.
- Fixture tests include values like `250.5`, `0.000001`, `1e-7` and `100000000` to catch formatting regressions (shopspring can emit exponent forms for some constructions; assert the marshalled output).

**Warning signs:**
- `float64` or `int` on any amount, rate or fee field.
- Any assignment to `decimal.MarshalJSONWithoutQuotes` or `decimal.DivisionPrecision`.
- `omitempty` on a decimal field.
- Marshalled request golden files containing `"amount":"`.

**Phase to address:** P1 Audit+Foundations (type plus tests). P3/P4/P7 apply it per field.

---

### Pitfall 7: Closed enums that break on new status or event values

**What goes wrong:**
The SDK models statuses as a closed set (validation on decode, `switch` with an error default, or `UnmarshalJSON` rejecting unknown values). YellowCard adds `pending_provider_liquidity`, and every integrator's decode fails, or their state machine panics, in production.

**Why it happens:**
The two sources list 19 and 30+ statuses respectively, and the gap is growing. Webhook events are mid-migration (`PAYMENT.*` → `SEND.*`, `COLLECTION.*` → `RECEIVE.*`, `SETTLEMENT.*` → `CRYPTO_SEND.*`/`CRYPTO_RECEIVE.*`/`CONVERT.*`). Accounts set to "both" receive **both formats**, so duplicates under different names arrive.

**How to avoid:**
- Use `type SendStatus string` (and `ReceiveStatus`, `CustodyStatus`, `EventType`) with exported constants for the known values. **Never validate on decode.** Unknown values pass through as-is.
- Helpers like `IsTerminal()` and `IsPending()` return false for unknown values, and godoc says so.
- Compare case-insensitively (Pitfall 4).
- Webhook event parsing maps legacy and v2 names to a canonical form (`Event.Canonical()`) but preserves the raw name.
- Request-side enums (`customerType`, `channelType`, sort order) are typed constants, but `Validate()` should only reject values the docs explicitly forbid, not "anything not in my list".
- Fixture test: decode a response with `"status":"some_future_status"` and assert no error.

**Warning signs:**
- `default: return fmt.Errorf("unknown status")` in decoding code.
- `UnmarshalJSON` on an enum type.
- Event constants for only one naming generation.

**Phase to address:** P1 (pattern and shared types). P3/P4 (send/receive statuses), P6 (event names), P7 (custody statuses are lowercase `created/processing/complete/failed`).

---

### Pitfall 8: Webhook verification that is forgeable, replayable or always failing

**What goes wrong:**
There are six ways this breaks:
- **Always fails**: verifying against re-encoded JSON (`json.Marshal(decodedEvent)`) instead of the raw request bytes. Go HTTP middleware (body parsers, `r.ParseForm`, logging middleware) may already have drained `r.Body`.
- **Forgeable**: comparing signatures with `==` (timing side channel), or skipping verification when the header is missing.
- **Wrong algorithm**: the docs only say "a base64 encoded sha256 hash of the request body using the secretkey". That is *probably* `base64(HMAC-SHA256(secret, rawBody))`, but it could be read as `sha256(body+secret)`. **Unverified, LOW confidence.**
- **Wrong key**: the signing key is documented two ways (the originating `apiKey`, or the oldest active `api_write` key). Integrators with several keys (key rotation, separate read/write keys) verify against the wrong secret.
- **Replayable**: YellowCard's webhook signature covers **only the body**. There is no timestamp header and no nonce, so a captured webhook verifies forever.
- **Lost events**: custody webhooks are "delivered once, with no retry". A slow handler that does work inline before returning 2xx can lose the event. Retry semantics for payment webhooks are not documented.

**How to avoid:**
- API shape: `webhook.Verify(rawBody []byte, signatureHeader string, secret []byte) error` and `webhook.Parse(rawBody []byte) (Event, error)`, plus an `http.Handler` helper that reads `io.LimitReader(r.Body, 1<<20)` itself **before** any decode. Never accept an already-decoded struct.
- Decode the header with `base64.StdEncoding` (trim whitespace; consider also accepting `RawStdEncoding`), then `hmac.Equal(expected, got)`. Missing or empty header → error, never pass.
- **Key selection**: provide `VerifyWithResolver(rawBody, header, func(apiKeyID string) ([][]byte, error))`. It extracts `apiKey` from the untrusted payload *only* to pick candidate secrets, tries each candidate with constant-time compare, and returns the verified `Event`. Document that no other payload field may be trusted before verification succeeds.
- **Replay and forgery mitigation is the integrator's job, so document it prominently:** (1) allowlist YellowCard's static production webhook IP, (2) dedupe on `(id, event)`, or `(id, status)` for custody, (3) treat the webhook as a **trigger** and re-fetch the authoritative object via `Sends.Get`/`Receives.Get`/`Transactions.Get` before moving money. The docs recommend exactly this for custody. Re-fetching neutralizes both replay and payload tampering.
- Godoc and examples: "return 2xx immediately, process asynchronously, reconcile periodically via List endpoints".
- **Probe in P6**: register a webhook in the sandbox, capture a real delivery (headers plus raw body), and commit it as a fixture with the secret *redacted*, plus a test vector built from a throwaway sandbox key. Settle the algorithm and key-selection questions before writing the verifier.

**Warning signs:**
- A verifier signature that takes `Event` or `map[string]any`.
- `==` or `bytes.Equal` on signatures.
- Tests that sign with the SDK's own helper and verify with the same helper (circular).
- No captured real webhook in `testdata/`.

**Phase to address:** P6 Webhooks (plus a sandbox webhook probe as its first task). Shares nothing with request signing except primitives, and that should be made explicit: request signing covers `timestamp+path+method+bodyhash`, webhook signing covers body only.

---

### Pitfall 9: Unsafe retries and misunderstood idempotency (`sequenceId`)

**What goes wrong:**
A `POST /business/send` times out on the client side after the server accepted it. The integrator (or the SDK) retries, and two payouts go out, or the second call gets an undocumented duplicate error that the integrator treats as failure. They mark the order failed while the money moves.

**Why it happens:**
- `sequenceId` is described as a "Partner-supplied idempotency key", but its **scope, retention and duplicate behavior are undocumented**. The `POSSIBLE_DUPLICATE` value in the `errorCode` enum is not linked to it. Custody sends constrain it to 3–64 characters, and it is required there.
- A timeout leaves the outcome **unknown**, not failed.

**How to avoid:**
- The SDK **never auto-retries** (already an Out-of-Scope decision; keep it). Don't set `Idempotency-Key`/`X-Idempotency-Key` headers either: Go's `http.Transport` treats such requests as replayable and may silently retry them on connection reuse errors.
- Make `sequenceId` **required** in `Validate()` for every create (send, receive, custody send). Check its length (3–64 for custody, and apply the same until another limit is confirmed) and charset. Path-escape it in `GetBySequenceID`.
- Document the recovery recipe in godoc and README: on timeout or a network error from a create call, call `GetBySequenceID` with the same `sequenceId`. A 404 means it is safe to resubmit with the same `sequenceId`. A found object means adopt it.
- Typed error helper: `IsDuplicate(err)`, once the sandbox reveals what a duplicate submit actually returns. Probe it in P3: submit the same `sequenceId` twice and record the response.
- `examples/` must show `sequenceId` derived from the integrator's own order ID, never `uuid.New()` per attempt, which defeats idempotency.

**Warning signs:**
- An example generating a fresh `sequenceId` inside a retry loop.
- `sequenceId` optional in request structs.
- A README with no "what to do on timeout" section.

**Phase to address:** P3 Sends (probe plus docs), P4 Receives, P7 Transactions. Error helper pattern in P1.

---

### Pitfall 10: Accept/deny and PENDING_LIQUIDITY state-machine races

**What goes wrong:**
- `Accept` is called after the approval window: sends and receives in `pending_approval` **expire after 5 minutes in production, 10 in sandbox**. Integrators who test in sandbox and run slow compliance checks get `PaymentExpired` in production.
- A retried `Accept` after a lost response gets `PaymentInvalidState`. The integrator treats it as failure, although the first accept succeeded.
- A webhook (`SEND.PROCESSING`) arrives **before** the `Accept` HTTP response returns. The integrator's handler sees an unknown transition.
- `FailPendingLiquidity` races a balance top-up. The send may already be `processing` or `complete`. The reference documents no 404 or 409, and no idempotency for this endpoint. `pending_liquidity` also **auto-fails after 2 hours**.
- `forceAccept`-style flows skip `pending_approval` entirely, so code that always calls `Accept` errors.

**How to avoid:**
- Typed helpers: `IsExpired(err)` and `IsInvalidState(err)`, keyed on `APIError.Code`. Document that after any state-transition error, callers should `Get` the object and act on the observed status, not on the error.
- Godoc on `Accept`/`Deny` states the window (5 min prod, 10 min sandbox) and that it differs between environments.
- Godoc on `FailPendingLiquidity` lists both precondition statuses (`pending_liquidity`, `pending_provider`) and the 2-hour auto-fail.
- Sandbox tests for these flows **assert outcomes via a follow-up `Get`**, not via the action's response alone, and use polling with a deadline rather than `time.Sleep(fixed)`.
- Don't encode a client-side state machine in the SDK. Expose statuses and helpers only.

**Warning signs:**
- Sandbox tests that pass because the 10-minute window hides slowness.
- `Accept` examples without error-branch handling.
- Tests with a fixed `time.Sleep`.

**Phase to address:** P3 Sends and P4 Receives.

---

### Pitfall 11: Sandbox integration tests that give false green, flake, or leak secrets

**What goes wrong:**
- **Silent skip = false green.** `if os.Getenv("YC_API_KEY") == "" { t.Skip() }` makes CI green when secrets are missing. That is always the case for fork PRs, where GitHub withholds secrets, and whenever a secret is renamed. The release ships "sandbox-verified" with zero sandbox calls.
- **IP allowlisting.** YellowCard authenticates against a dashboard IP allowlist ("whitelist both your IPv4 and IPv6 addresses"). GitHub-hosted runners have changing IPs, so sandbox tests in CI fail with 401/403 that look exactly like signing bugs. The docs don't say whether the sandbox enforces the allowlist. **Unverified.**
- **Shared state.** All tests share one sandbox partner account: balances, webhooks list, vaults. Tests that assert "list returns N items", or that create webhooks without deleting them, flake and accumulate junk. A test that deletes "all webhooks" wipes a teammate's config.
- **Expiry timing.** Receives and sends left in `pending_approval` expire after 10 minutes. Tests that create and then accept later in the suite fail when the suite is slow.
- **Magic values ignored.** Sandbox outcomes are driven by test data: bank `1111111111` succeeds and `0000000000` fails, mobile money `+{cc}1111111111` / `+{cc}0000000000`, names containing `Successful`/`Failure`/`RefundSuccess`/`RefundFailure` (case-sensitive), and per-network success/failure crypto addresses. Random test data produces non-deterministic outcomes, or manual-review states.
- **Credential leaks.** `t.Logf("%+v", req)`, `httputil.DumpRequestOut` in debug helpers, or printing the `Authorization` header end up in public CI logs. GitHub masks exact secret strings but **not** derived values such as signatures, or the secret embedded in a longer string.
- **`.env.test` committed.** The current `.gitignore` does **not** list `.env*`. One `git add .` publishes the sandbox keys.

**How to avoid:**
- Gate with a build tag (`//go:build sandbox`) **and**, when the tag is set, **fail, don't skip** if credentials are missing: `t.Fatal("sandbox tag set but YC_SANDBOX_API_KEY missing")`. Plain `go test ./...` never compiles these tests, so it stays offline.
- Add `.env*` (with a `!.env.example` exception) to `.gitignore` **in P1**, plus a CI secret-scan step (gitleaks or similar) in P8.
- The CI sandbox job runs only on `push` to `main`/tags or `workflow_dispatch`, never on `pull_request` from forks. Print the count of sandbox tests executed and fail if it is 0. Treat sandbox CI as optional until the IP-allowlist question is answered. The fallback is running sandbox tests locally before tagging, with the result recorded in the release checklist.
- Each test uses a unique `sequenceId` prefix (`sdk-test-<runID>-<name>`), creates its own resources, and cleans up with `t.Cleanup` (delete webhooks, cancel receives). Never assert global counts. Filter lists by the IDs the test created.
- Centralize magic values in `sandbox_test.go` constants, quoted from the sandbox guide.
- Serialize sandbox tests (no `t.Parallel()`) until rate limits are known. They are undocumented.
- Redaction: the test helper's HTTP logger redacts `Authorization`, `X-YC-Signature` and PII fields. Lint rule or review check: no `%+v` of request objects in tests.

**Warning signs:**
- `t.Skip` keyed on an env var inside a sandbox test.
- A green CI run whose log shows `SKIP` for every sandbox test.
- 401 only in CI.
- Webhook list growing in the sandbox dashboard.
- `.env.test` showing in `git status` as untracked rather than ignored.

**Phase to address:** P1 (harness, gating, `.gitignore`). Each service phase adds tests following the rules. P8 adds CI wiring and secret scanning.

---

### Pitfall 12: PII and credentials leaking through `%v`, logs and errors

**What goes wrong:**
Receive and send requests carry `dob` (MM/DD/YYYY), `idNumber`, `idType`, `additionalIdNumber`, phone, email and address. A common integrator line, `log.Printf("submitting %+v", req)`, writes KYC data to logs, which is a regulatory problem (NDPR/POPIA/GDPR) for the integrator. The SDK also has `Payment.ApiKey` (credential-shaped) and `httpClient.secretKey`. Printing `*httpClient` with `%+v` prints the secret.

**Why it happens:**
- Go's `fmt` uses `String()` for `%v`/`%+v`, but only on types that implement it. `%#v` uses `GoString()`. `slog` uses `LogValue()`. `json.Marshal`, a common "log as JSON" pattern, bypasses all of these.
- Error messages that embed the request body or the raw response body. The API may echo submitted PII back in validation messages.

**How to avoid:**
- Group PII into dedicated types (`Sender`, `Recipient`, `Destination` with KYC fields). Implement `String()`, `GoString()` and `LogValue() slog.Value` returning a redacted form (`{Name:"J*** D**", IDNumber:"[REDACTED]", DOB:"[REDACTED]"}`). Unit-test all three verbs plus slog.
- `httpClient` implements `String()`/`GoString()` that omit the secret. Don't store the secret as `string` in any exported struct.
- Drop `ApiKey` from response types (the spec says `apiKey` is stripped from responses anyway). Webhook `Event.APIKey` is a key **ID**, not a secret. Name it `APIKeyID` to avoid confusion.
- `APIError` may carry a truncated raw body (a CONCERNS recommendation for non-JSON errors). Cap it at about 512 bytes and **never** include the request body in errors.
- README "Security" section: don't `json.Marshal` request objects into logs. Redaction only covers fmt and slog.
- `dob` is a `string` validated against `MM/DD/YYYY` (or a custom `Date` type that marshals that way). Never use `time.Time`, which marshals to RFC 3339 and also invites timezone-shift bugs on dates.

**Warning signs:**
- Request types with PII and no `String()`.
- `%+v` in examples.
- An `ApiKey` field in a response struct.
- `time.Time` on `dob`.

**Phase to address:** P1 (pattern for `httpClient`, `APIError`), P3/P4 (send/receive PII types), P7 (custody `senderDetails`/`travelRuleData` carry PII too), P8 (README Security section).

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Encode SDK struct in fake server instead of raw fixture | Fast to write tests | Tests can't detect any API mismatch (the current state) | **Never** |
| `HasSuffix`/`Contains` path assertions | Tolerates refactors | Lets the wrong prefixes through (`/v2` bug) | Never: assert the exact path |
| `float64` for amounts "until decimal lands" | No dependency | Every caller's arithmetic inherits drift. Changing the type later is a breaking API change | Never in a payments SDK |
| Setting `decimal.MarshalJSONWithoutQuotes = true` in `init()` | One line to get JSON numbers | Mutates JSON output for every package in the user's binary | Never: use an owned wrapper type |
| Blanket `UnixMilli` timestamp type for all fields | One type | Breaks receive/send/custody decoding, which use ISO strings | Only for fields verified as numeric (networks) |
| Hard-coded country rules in `Validate()` | Catches errors before network I/O | Drifts with the spec. Valid requests rejected | Keep minimal: only rules quoted in the spec, table-driven, citing spec date |
| `t.Skip` when sandbox creds are absent | Offline `go test` | False-green CI | Only without the `sandbox` build tag. With the tag, fail |
| Copying status enums from the Events guide | Quick | Missing 10+ values, wrong casing | Never: union of sources plus pass-through unknowns |
| Skipping the gap audit and committing the uncommitted ~500 lines of WIP | Saves a day | Locks in `int` amounts, wrong paths, and tests that enshrine them | Never: P1 audits first |
| Exporting service request types from shared generic `Amount` without unit docs | Less code | USD/local/token-unit mix-ups in caller code | Acceptable only with explicit godoc per field |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| Request signing | Signing a re-marshalled value, or the path with the query string | Sign `req.URL.EscapedPath()` plus the exact body bytes. Body hash for POST/PUT only. Bodyless POST behavior verified in sandbox |
| Base URL | `https://sandbox.yellowcard.io` (current bug) or including `/business` in the base | `https://sandbox.api.yellowcard.io` (prod `https://api.yellowcard.io`), with services using absolute `/business/...` paths |
| Timestamps (auth) | Separate `time.Now()` calls for header and signature | One string, `2006-01-02T15:04:05.000Z` UTC, reused |
| Timestamps (data) | One type for all fields | Tolerant `Timestamp` type (ms number or ISO string) |
| Receive create | Sending both `amount` and `localAmount` (one as 0) | `omitzero` plus exactly-one validation |
| Country rules | Hard-coding Nigeria only | Spec lists NG (additional ID), ZA/CI (`redirectUrl` required), momo countries (`source.accountNumber` + `networkId`), MX/AR/BR/CO (`recipient.alias`). Africa-only in v0.x, table-driven |
| Webhook create/update | `Active bool json:"active,omitempty"` makes it impossible to deactivate (false is omitted) | `*bool` or `omitzero` on a tri-state type for update requests |
| Webhook `state` | Guessing `complete` versus `RECEIVE.COMPLETE` | Probe the sandbox. Expose as a string with constants for both generations |
| Webhook delivery | Re-encoding JSON before verifying | Verify raw bytes, then parse, then re-fetch the authoritative object |
| Custody sends | Treating `amount` as USD, or omitting travel-rule data | Token units. External sends require `travelRuleData`, `countryCode`, `senderDetails`. Partner must host the travel-rule callback (10 s timeout, failure fails the send) |
| Custody tokens | Free-form currency strings | `token` is `CURRENCY_NETWORK` (for example `USDT_TRC20`). Typed constants plus pass-through |
| Custody deposits | One address per customer for account-based tokens | Address is shared per vault for account-based tokens (one customer per vault). Unique per customer only for UTXO/memo assets. Document in godoc |
| Custody list | Infinite loop on a repeated cursor | Stop when `nextCursor` is null, absent or empty. Guard against the same cursor twice |
| Receives list | Wrong path `/business/receive` | `/business/receives/` (trailing slash, signed as such) |
| Error decoding | `json.Unmarshal(body, apiErr)` lets a body key overwrite `StatusCode` | Decode into a private DTO. `StatusCode` tagged `json:"-"` and set from the HTTP response |
| Error helpers | Type assertion `err.(*APIError)` | `errors.As` (the WIP `asAPIError` still uses a type assertion) |
| HTTP client | `http.DefaultClient` (no timeout, follows redirects) | Own client: 30 s timeout, `CheckRedirect` → `ErrUseLastResponse` |
| Response size | `io.ReadAll` unbounded | `io.LimitReader` (about 10 MiB) |

## Performance Traps

Scale is modest (a thin client used by integrator backends), so only a few traps matter.

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| Pagination iterator that fetches all pages eagerly | Memory spikes, slow first result on large receive histories | `iter.Seq2[T, error]` that fetches lazily and stops on `break`. Respect `ctx` | Thousands of receives or custody transactions per query |
| New `http.Client`/Transport per call | Connection churn, TLS handshakes, ephemeral port exhaustion | One client per `yellowcard.Client`. Document reuse | Hundreds of calls per second |
| Not draining or closing response bodies | Connections not reused | `defer resp.Body.Close()` plus limited read (already done; keep in refactors) | Sustained traffic |
| Unbounded webhook body read | Memory DoS on the integrator's endpoint | `io.LimitReader(r.Body, 1<<20)` in the handler helper | Any internet-exposed endpoint |
| Unknown rate limits in sandbox tests | Random 429s or 5xx in CI | Serial tests, back off on 429 in the **test harness only** | Parallel test runs |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| Unescaped path segments (`id`, `sequenceId`) | Path manipulation on a signed endpoint (`../`, `?`, `#`) | `url.PathEscape` on every segment. Test with `a/b?c#d` |
| `http://` base URL accepted | Signed requests and credentials in clear text | Enforce `https`, except loopback |
| Webhook signature compared with `==` | Timing oracle for forging | `hmac.Equal` on decoded bytes |
| Webhook verification optional or skippable | Forged "COMPLETE" events release goods | Handler helper refuses unsigned payloads. Docs push the re-fetch-before-acting pattern |
| No webhook replay defense (scheme has no timestamp) | Captured webhook replayed indefinitely | Dedupe on `(id, event)`, IP allowlist, re-fetch the authoritative state |
| Secret in a `%+v`-printable struct | Secret in logs and crash dumps | Redacting `String`/`GoString` on `httpClient`. Test it |
| PII in logs via `%+v`/slog/error strings | Regulatory exposure for integrators | Redacting `String`/`GoString`/`LogValue`. No request bodies in errors |
| `.env.test` not gitignored (current state) | Sandbox keys published in an OSS repo | `.env*` in `.gitignore` in P1. Secret scanning in CI |
| Example code with realistic-looking keys | Copy-paste leaks, scanners flag the repo | Read from env vars (`YC_API_KEY`, `YC_SECRET_KEY`). Never inline placeholders that look like keys |
| Signature or derived values in CI logs | Not masked by GitHub (only exact secrets are) | Redact `Authorization`/`X-YC-Signature` in test HTTP logging |
| Debug mode that logs the canonical string plus secret | Credential leak | Debug output may include the canonical string (timestamp+path+method+bodyhash, no secret) to diagnose 401s. Never the secret or the HMAC key |

## UX Pitfalls

(For SDK users, meaning integrator developers.)

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| `PaymentsService` that actually wraps receives (current) | Integrators "send" money through the collections API | Services mirror the docs sections (`Payments`, `Sends`, `Receives`, `Fees`, `Webhooks`, `Vaults`, `Transactions`, `ReferenceData`). Rename before v0.1.0 |
| Generic 401 with no hints | Hours lost debugging signing | `APIError` godoc and an `IsUnauthorized` doc listing the documented 401 causes (wrong env key, `/business` prefix, query string signed, base64url, timestamp mismatch, skew) |
| Unprefixed exported constants (`Retail`, `Bank`, `CreatedAt`, `Desc`) | Namespace collisions as services are added | Prefix by type (`CustomerTypeRetail`, `SortByCreatedAt`). Fix in P1 |
| Mixed `Id`/`ID` naming | Churn and a breaking rename later | Go initialisms everywhere, before the first tag |
| `Validate()` stricter than the API | Valid requests rejected locally, with no workaround | Validate only spec-required fields. Allow skipping validation via the raw call path, or keep rules minimal |
| Webhook helper that only returns `map[string]any` | Integrators hand-parse | Typed `Event` with `Type`, `ID`, `SequenceID`, `Status`, `ExecutedAt`, raw payload access |
| No "what to do on timeout" guidance | Double payouts | README idempotency section with the `GetBySequenceID` recipe |

## "Looks Done But Isn't" Checklist

- [ ] **Signing:** KATs generated outside Go (openssl) for GET, POST with body, bodyless POST, PUT. Fake server verifies every request's signature from received bytes. **One real sandbox call per HTTP method succeeds.**
- [ ] **Signing path:** a filtered GET (`rates?currency=NGN`) and `List` with trailing slash succeed in the sandbox.
- [ ] **Each endpoint:** a raw fixture (spec example **and**, once available, a recorded sandbox response) decodes with field-level assertions. Exact method, path and query asserted.
- [ ] **Amounts:** marshalled request golden file shows `"amount":250.5` (a JSON number, unquoted). Absent XOR field is missing from the JSON. No `float64`/`int` money fields (`grep`).
- [ ] **Timestamps:** decode works for both ms numbers and ISO strings. Auth header and signed timestamp are the same string.
- [ ] **Enums:** a fixture with an unknown status decodes without error. Mixed case handled.
- [ ] **Errors:** `IsNotFound(fmt.Errorf("x: %w", apiErr))` returns true. HTML 502 body yields a useful `APIError`. A body with a `StatusCode` key cannot override the HTTP status.
- [ ] **Escaping:** IDs containing `/`, `?`, `#` produce an escaped wire path, and the signature is still valid.
- [ ] **Webhooks:** verifier tested against a **captured real sandbox delivery**, not a self-signed payload. Missing header → error. Legacy and v2 event names both parse.
- [ ] **Webhook update:** `active=false` actually reaches the wire.
- [ ] **Sandbox tests:** with the `sandbox` tag and no creds, the suite **fails**. CI log shows a non-zero executed count. Resources cleaned up.
- [ ] **PII:** `fmt.Sprintf("%v|%+v|%#v", recipient)` and slog output contain no DOB or ID number. `%+v` of `*httpClient` contains no secret.
- [ ] **Repo hygiene:** `.env*` ignored. No keys in examples. `go.sum` committed. `go mod tidy` diff is empty in CI.
- [ ] **Release:** pkg.go.dev renders docs (recognized license). Tag not moved after push. `go list -m github.com/massigerardi/yellowcard-sdk@v0.1.0` resolves via proxy.
- [ ] **Uncommitted WIP:** audited line by line against the spec in P1, not committed as-is.

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| Published a tag with broken signing or types | MEDIUM | You **cannot** delete or move a tag once `proxy.golang.org`/`sum.golang.org` has seen it (moving it causes `checksum mismatch`/`SECURITY ERROR` for users). Publish a fixed higher version whose `go.mod` contains `retract v0.1.0 // broken signing`. The retracting version must be higher than all others |
| Tag moved or force-pushed after proxy fetch | HIGH | Don't. If it happened, publish a new version immediately and retract both. Users with the old checksum stay pinned to the cached content |
| Sandbox keys committed | HIGH | Rotate keys in the YellowCard dashboard **first**, then purge history (git filter-repo). Treat as compromised even if purged (forks and caches exist) |
| Shipped closed enums or wrong timestamp type | MEDIUM | Pre-v1 allows breaking changes. Switch to tolerant types in the next v0.x and note it in CHANGELOG |
| Tests enshrining bugs discovered later | LOW–MEDIUM | Replace with raw-fixture tests. Fix code. The mutation check confirms the new tests bite |
| Webhook verifier implemented with the wrong algorithm | MEDIUM | Ship a fix behind the same API. Because integrators were told to re-fetch authoritative state, the impact is limited to rejected (not forged) events |
| Accidentally tagged `v1.x` or `v2.x` | HIGH | `v1` ends the freedom to break. `v2+` requires the `/v2` module path suffix, or tags are treated as `+incompatible` only without go.mod. Retract immediately and continue on v0 |

## Open-Source Release Pitfalls (Go module specifics)

| Pitfall | Prevention | Phase |
|---------|------------|-------|
| `go` directive too high. PROJECT sets `go 1.27`, which forces every consumer onto Go ≥1.27 (since Go 1.21 the directive is mandatory). Go 1.26 is still a supported release, and `GOTOOLCHAIN=local` environments fail to build | Set `go` to the lowest version providing the needed features: `omitzero` needs 1.24 and `iter` needs 1.23, so `go 1.25`/`1.26` is enough. Revisit the "Go 1.27 minimum" decision. Run CI on a matrix of the minimum and the latest. The current `go 1.22` line is also stale | P1 (decision), P8 (CI matrix) |
| Unwanted `toolchain` line added by `go get` on the dev machine | Review `go.mod` diffs. Remove the `toolchain` line in a library unless intended | P8 |
| Moving or deleting tags | Tag only from CI-green `main`. Never force-push tags. Retract instead (see Recovery) | P8 |
| Starting at v1.0.0 or later accidentally | First tag `v0.1.0`. Release checklist asserts the tag matches `^v0\.` | P8 |
| Dependency hygiene with the new decimal dep | Pin `shopspring/decimal` (pkg.go.dev showed v1.6.0 and flagged a newer module version; confirm the current major line and its JSON defaults before pinning). Commit `go.sum`. CI runs `go mod tidy -diff` (or `go mod tidy && git diff --exit-code`), `go vet` and `govulncheck` | P1 (add dep), P8 (CI) |
| pkg.go.dev hides docs for unrecognized licenses | Keep a standard OSI license text, unmodified, in `LICENSE`/`LICENSE.md`. After the first tag, check pkg.go.dev shows "Documentation" and not "not displayed due to license restrictions" | P8 |
| Weak godoc | Package doc in `doc.go` (auth model, sandbox vs prod, money semantics, idempotency recipe, webhook verification). `Example*` functions in `example_test.go`. These compile under `go vet` and render on pkg.go.dev, unlike `examples/*/main.go` | P8 (incrementally per service) |
| Examples that hard-code or print credentials | Env vars only. Examples never `fmt.Println` a request or client | Each service phase, plus P8 |
| `factory/` and `.claude/` tooling leaking into the published module | Decide in P1: ignore or `.gitattributes export-ignore`. Module zips include all files under the module root (except nested modules), so stray files bloat downloads and may expose internal prompts or job logs | P1 / P8 |
| CLAUDE.md/AGENTS.md describing the wrong auth headers (`YC-API-Key`, ...) | Fix docs with the signing change. Factory agents read AGENTS.md, so wrong guidance propagates into generated code | P1 |

## Factory-Execution Pitfalls (specific to this project's workflow)

| Pitfall | Why It Happens | Prevention |
|---------|----------------|------------|
| Parallel service jobs each invent their own `Amount`/`Timestamp`/`Status`/pagination types | One requirement per job, with no shared foundation yet | P1 must land the shared types, test harness, fixture conventions and AGENTS.md rules **before** any service job is queued. Make the dependencies explicit in REQUIREMENTS |
| Spec writer reads one docs page, so the contradiction is baked in | Pitfall 4 | Specs cite contract-decision-log IDs. Review lens checks "fixture source cited" |
| 4-lens review approves round-trip tests | Reviewers check presence, not bite | Add "mutation check" and "no SDK types in fake-server responses" to the review checklist |
| Sandbox verification deferred to the end | Offline tests are green, so jobs merge | Each service requirement's acceptance criteria include "sandbox test passes locally, output attached to job". At minimum one call per endpoint |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| 1. Signature bytes mismatch | P1 | openssl-generated KATs pass. Fake-server verifier on all tests. Sandbox GET, POST, bodyless POST and PUT succeed |
| 2. Signed path ≠ wire path / redirects | P1 | Filtered GET and trailing-slash list succeed in sandbox. Redirect test shows 3xx surfaced, not followed |
| 3. Timestamp mismatch / skew | P1 | Injected clock KAT. Single-format assertion on header == signed string |
| 4. Docs contradictions | P1 (decision log), all service phases (fixtures) | Decision log exists with a sandbox-verified column. Recorded fixtures in `testdata/sandbox/` |
| 5. Round-trip tests | P1 (harness, AGENTS.md), all service phases | grep finds no SDK types encoded in fake servers. Mutation check recorded in review |
| 6. Money types and marshalling | P1 (type), P3/P4/P5/P7 (fields) | Golden JSON shows numbers. XOR omission test. No float/int money (grep) |
| 7. Closed enums | P1 (pattern), P3/P4/P6/P7 | Unknown-status fixture decodes. Legacy and v2 events parse |
| 8. Webhook verification | P6 | Verified against a captured real sandbox delivery. Constant-time compare. Resolver for multiple keys |
| 9. Idempotency / retries | P3, P4, P7 | Duplicate-`sequenceId` probe recorded. `sequenceId` required and validated. README recipe |
| 10. Accept/deny and liquidity races | P3, P4 | `IsExpired`/`IsInvalidState` helpers. Sandbox tests assert through `Get` with polling |
| 11. Sandbox test false-green and leaks | P1 (harness, `.gitignore`), P8 (CI, secret scan) | Tag-without-creds fails. CI shows executed count > 0. `.env*` ignored |
| 12. PII and credential leaks | P1 (`httpClient`, `APIError`), P3/P4/P7 (PII types), P8 (docs) | `%v`/`%+v`/`%#v`/slog redaction tests pass |
| Release: go directive, tags, license, deps | P1 (decision, dep), P8 | CI matrix on the min Go version. `go mod tidy` diff empty. pkg.go.dev renders. Tag `v0.x` |
| Factory: shared types first | P1 ordering | No service requirement queued before P1's foundation requirements merge |

## Sources

Vendor docs (raw markdown fetched 2026-11-28; seam provider tier LOW for `webfetch`; official source, not yet sandbox-verified):
- Authentication and 401 causes: https://docs.yellowcard.engineering/docs/authentication-api.md (updated 2026-09-29)
- Webhooks (signature, custody no-retry, v2 event names): https://docs.yellowcard.engineering/docs/webhooks-api.md (updated 2026-09-25)
- Virtual-account webhooks (signing-key selection rule): https://docs.yellowcard.engineering/docs/webhooks
- Events and statuses (expiry 5/10 min, PENDING_LIQUIDITY 2 h): https://docs.yellowcard.engineering/docs/events-api.md
- Errors: https://docs.yellowcard.engineering/docs/errors-api.md
- Sandbox magic values: https://docs.yellowcard.engineering/docs/sandbox-testing-api.md
- Environments (sandbox host): https://docs.yellowcard.engineering/v1.0.23/docs/environments-api
- References: `get-networks.md` (ms timestamps), `get-receive.md` (ISO timestamps, 30+ statuses), `create-send.md` (custody `sequenceId` 3–64, statuses), `get-send-by-sequence-id.md` ("idempotency key", `POSSIBLE_DUPLICATE`), `fail-pending-liquidity-send.md`, `accept-send.md`, `submit-receive-africa.md` (amount XOR localAmount, country rules, dob MM/DD/YYYY), `create-webhook.md` (`state`, `active` default true), `list-transactions.md` (`nextCursor`), `get-transaction-fee-config.md` (numeric fees). All under https://docs.yellowcard.engineering/reference/
- Docs index: https://docs.yellowcard.engineering/llms.txt

Go ecosystem (HIGH):
- Go Modules Reference (retract, `/v2` suffix, `+incompatible`, mandatory `go` directive, `toolchain`): https://go.dev/ref/mod
- shopspring/decimal (`MarshalJSONWithoutQuotes` and `DivisionPrecision` are package globals, quoted-string default, `NullDecimal`): https://pkg.go.dev/github.com/shopspring/decimal
- stdlib behavior relied on: `encoding/json` `omitempty` ignores structs, `omitzero` (Go 1.24+); `net/http` redirect handling and replayable-request retries; `crypto/hmac.Equal`; `fmt` Stringer/GoStringer; `log/slog.LogValuer`.

Project inputs: `.planning/PROJECT.md`, `.planning/codebase/CONCERNS.md`, current `auth.go`, `client.go`, `errors.go`, `receive.go`, `.gitignore`.

---
*Pitfalls research for: Go SDK for the YellowCard B2B Payments API*
*Researched: 2026-11-28*
