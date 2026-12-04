# Project Research Summary

**Project:** YellowCard Go SDK (`github.com/massigerardi/yellowcard-sdk`)
**Domain:** Open-source Go client library for an HMAC-signed B2B crypto/fiat payments REST API
**Researched:** 2026-11-28
**Confidence:** MEDIUM-HIGH (Go/stack patterns HIGH; YellowCard API behavior MEDIUM, nothing sandbox-verified yet; webhook algorithm LOW-MEDIUM)

## Executive Summary

This is a thin, single-package Go SDK over about 70 YellowCard operations, of which v0.x covers seven documentation sections plus Reference Data. No official or community YellowCard SDK exists in any language, and the docs' own code snippets sign requests incorrectly. Being correct against the real sandbox is therefore the whole value. Mature Go SDKs (stripe-go, go-github, openai-go) show the shape to use: one flat package, a shared signed transport, prefix-based type naming, open-set string enums, and value types that own their JSON (money and time), with webhook verification as pure functions plus an `http.Handler` adapter.

Do not start with services. Start with a foundations phase that ends in a gate: one real signed GET against `sandbox.api.yellowcard.io` must succeed. The current code has broken signing, the wrong sandbox host, wrong paths, `int` money and `time.Time` timestamps, and its tests pass only because they round-trip the SDK's own structs. After the gate, build GET-only Reference Data (this proves query signing and the type decoders on live data, and supplies the network/channel IDs that money-movement tests need). Then the POST lifecycles (Receives, Sends, Payments), then Fees, Webhooks, WaaS, and Release. Every service requirement ships its methods, spec-fixture tests, a sandbox test and an example together.

The main risks are: (1) signing bytes or path that differ from what is actually sent; (2) YellowCard docs that contradict each other (mixed ISO/ms timestamps, number vs string amounts, trailing-slash routes that collide, `startAt` semantics, webhook casing); (3) money marshalled wrong (shopspring's default is a JSON string, the spec wants numbers); (4) factory jobs each inventing their own shared types if foundations are not merged first. Mitigation: known-answer signing vectors, a fake server that independently verifies signatures, verbatim spec JSON fixtures, a contract-decision log with a "sandbox-verified" column, and a strict rule that no service job is queued until the foundation requirements have merged.

## Key Findings

### Recommended Stack

Standard library plus exactly one runtime dependency. Dev tooling is installed as binaries and never enters `go.mod`: a library's test-only requires still end up in consumers' module graphs. (Source: STACK.md, verified on go1.27.3.)

**Core technologies:**
- **Go, `go 1.27.0` directive, CI on latest 1.27.x:** the user's recorded decision. Gives stdlib `uuid`, `errors.AsType`, `testing/synctest`, `T.Context()`, `new(expr)`, and the v2-backed `encoding/json`. Do not add a `toolchain` line.
- **`github.com/shopspring/decimal` v1.6.0:** lossless arbitrary precision (needed for 18-decimal token amounts), zero transitive deps, actively maintained again. govalues and udecimal are rejected because they cap at 19 digits.
- **`encoding/json` v1 API:** do not import `encoding/json/v2` in v0.x.
- **stdlib `crypto/hmac` + `sha256` + `base64`:** request signing and webhook verification, compared with `hmac.Equal`.
- **Tooling:** golangci-lint v2.15 (v2 config, disable the `modernize` omitzero analyzer), govulncheck, `go mod tidy -diff`, Dependabot, Keep a Changelog, annotated tags. No goreleaser, testify, godotenv or google/uuid.

**Critical type rules:**
- SDK-owned `Amount struct{ decimal.Decimal }` with its own `MarshalJSON` that emits a JSON number. Never set the global `decimal.MarshalJSONWithoutQuotes`. Unmarshal accepts both numbers and strings (vault balances are strings). Never use `omitzero` on `Amount` (it drops real zeros); optional amounts are `*Amount` + `omitempty`. In tests, compare with `.Equal()`.
- SDK-owned `Timestamp` that **accepts both Unix-ms and ISO-8601** on decode (already reflected in PROJECT.md). The `X-YC-Timestamp` header is ISO-8601 and is formatted separately.
- **Naming conflict:** ARCHITECTURE calls the money type `Decimal`, STACK calls it `Amount`. **Recommend `Amount`.** It avoids confusion with `decimal.Decimal` and says what the type means.

### Expected Features

**Must have (table stakes, P1):**
- Foundations: correct `YcHmacV1` signing (body hash only for POST/PUT with a body), sandbox host, exact path constants including trailing slashes, path escaping, `*APIError{StatusCode, Code, Message, RawBody}` with code-based helpers (`IsNotFound`, `IsUnauthorized`, `IsInvalidState`, `IsExpired`), open-set typed enums with separate `Status` (lowercase) and `EventType` (uppercase) types, and a decision on how explicit `false` gets serialized (`directSettlement`, `active`).
- REF-01..06 Reference Data (rates, networks, channels, crypto channels, country config, balances).
- PAY-01..07 Payments (payouts), SND-01..04 Sends (Africa), RCV-01..06 Receives (Africa), FEE-01.
- WHK-01..04 webhook CRUD (note: `PUT /business/webhooks/` takes the ID **in the body**) and WHK-05..07 verify/parse/event constants.
- VLT-01..05 Vaults, CTX-01..04 custody Transactions (EXTERNAL destination is tested offline only, because it needs the out-of-scope travel-rule callback config).
- Required, validated `SequenceID` with `GetBySequenceID` lookup. QA: sandbox tests, docs, PII/secret redaction.

**Should have (differentiators worth including in v0.x):**
- DIF-01 `WebhookHandler` with multi-key `SecretLookup` keyed by the payload's `apiKey`. This is near table stakes, because internally triggered events are signed by the oldest `api_write` key.
- DIF-02 `Status.IsTerminal()` / `IsPendingAction()`.
- DIF-05 sandbox magic-value constants (the SDK's own sandbox tests use them).
- Exported `Client.Do` escape hatch for endpoints v0.x does not cover (ARCHITECTURE).

**Defer (v0.x+1):**
- DIF-03 `iter.Seq2` iterators (wait until `startAt`/cursor semantics are verified), DIF-06 webhook test helpers, DIF-07 recovery helper (ship the README recipe now), DIF-08 `Raw` fields on resources, DIF-09 Africa corridor validation.

**Anti-features (do not build):** POST retries, auto-generated `sequenceId`, closed-enum validation, polling helpers, caching, webhook timestamp windows (YellowCard signs no timestamp, so a window would be fake security), re-marshalling JSON to verify, a merged Payments/Sends service.

### Architecture Approach

A single `package yellowcard` with Stripe-style naming (`<Resource><Action>Params` for requests, singular nouns for responses, a `Custody` prefix for WaaS types, type-prefixed enum constants). Types are shared only where the spec uses the same component schema. Payments and Sends return the same `Payment` resource, so they share an internal implementation behind two thin facades. Receives are not a copy: they use a different path and the `collections` envelope key.

**Major components:**
1. **`auth.go`:** pure `sign(timestamp, method, signedPath, body []byte)`, pinned by known-answer vectors in `testdata/`.
2. **`client.go` transport:** marshal once, then sign the bytes and path of the built `*http.Request`. Cap response size with `LimitReader`, surface redirects instead of following them, send a versioned User-Agent, use a default `http.Client{Timeout: 30s}`. `New()` returns `(*Client, error)`.
3. **`errors.go` / `types.go`:** `APIError` that keeps the evidence (body, method, path, request ID), predicates built on `errors.AsType`, `Amount`, `Timestamp`, shared enums.
4. **Services** (Payments, ReferenceData, Sends, Receives, Fees, Webhooks, Vaults, Transactions): own their paths, params and `Validate()`, which checks only spec-required fields.
5. **Webhook verification:** package-level `VerifyWebhookSignature` (raw bytes, constant-time) → `ParseWebhookEvent` → `WebhookHandler`. Depends only on `types.go`, so it can be built in parallel with the services.
6. **Test layers:** offline `httptest` tests on verbatim spec fixtures with a fake server that verifies signatures; opt-in sandbox tests; examples compiled in CI.

### Critical Pitfalls

1. **Signature doesn't cover the bytes or path actually sent:** sign from the built request, add openssl-generated KATs, and have the fake server verify every request. Open question: is the query string part of the signed path?
2. **Trusting one docs page:** keep a contract-decision log with a sandbox-verified column, record sandbox fixtures in `testdata/sandbox/`, and have specs cite log IDs.
3. **Round-trip tests (the repo's main test smell):** fake servers must return verbatim spec JSON, never SDK-encoded structs. Add a "mutation check" lens to the factory review.
4. **Money marshalling and closed enums:** golden JSON must show numbers. Unknown statuses and legacy `PAYMENT.*`/`COLLECTION.*` events must decode.
5. **Unsafe retries / accept-deny races:** the SDK never retries POSTs. `sequenceId` is required. Document a recipe: after a timeout, call `GetBySequenceID` before resubmitting. Expiry is 5 to 10 minutes and `PENDING_LIQUIDITY` lasts 2 hours, so sandbox tests assert via `Get` with polling.
6. **Secrets and PII leaks:** redaction tests for `%v`, `%+v`, `%#v` and `slog`. `.env*` is gitignored except `.env.test.example`. Sandbox CI never runs on `pull_request`.

## Researcher Conflicts (resolved here)

| Topic | STACK | ARCHITECTURE | Recommendation |
|-------|-------|--------------|----------------|
| Sandbox test gating | `YC_SANDBOX=1` env var + `t.Skip`, no build tag. Tagged files rot because `go vet`, gopls and lint skip them | `//go:build integration` + `t.Skip` without creds, plus `YC_SANDBOX_WRITE=1` for mutations | **Use STACK's env-var gating.** Tests stay compiled, vetted and linted, and still never hit the network unless asked. Also adopt ARCHITECTURE's `YC_SANDBOX_WRITE=1` second gate for state-mutating tests and its `uniqueSequenceID(t)` helper. Always run with `-count=1`. PROJECT.md allows either, so this is a refinement, not an override. |
| `.env.test` loader location | ~25-line stdlib parser in a `_test.go` file | `internal/dotenv`, shared with examples | **`internal/dotenv`.** Examples need it too, and an internal package adds no dependency. Env vars already set must always win over the file. |
| Money type name | `Amount` | `Decimal` | **`Amount`** (see above). |
| Timestamp encoding | ms-first, tolerant of RFC 3339 | per-resource | **One tolerant type** that decodes both and is marshalled per field's spec format (already in PROJECT.md). The gap audit records which format each field uses. |
| Go floor | Supports 1.27, but notes 1.26 as a reach alternative to reconsider before the first tag | n/a | **Keep 1.27 (user decision).** Flagged as an open question below, not overridden. |

## Implications for Roadmap

Suggested phases: 8. These match the PITFALLS phase topics, but Reference Data moves ahead of the money-movement services, and Receives comes first among those.

### Phase 1: Gap Audit + Foundations
**Rationale:** Signing is the single point of failure, and factory jobs would otherwise each invent their own shared types.
**Delivers:** gap report and schema map (operation → component schema → Go type), audit of the uncommitted `receive.go` WIP, contract-decision log, `errors.go`, `types.go` (`Amount`, `Timestamp`, enum pattern, explicit-false policy), `auth.go` with KATs, rewritten transport, `Client.Do`, test harness (route server + reference signer + `testdata/` layout), `internal/dotenv` + sandbox harness, AGENTS.md naming grammar, `go.mod` bump + decimal dependency.
**Gate:** a signed GET succeeds against the sandbox.
**Avoids:** Pitfalls 1, 2, 3, 5, 6, 11, 12; factory type drift.

### Phase 2: Reference Data
**Rationale:** GET-only. It proves query signing, envelopes and the type decoders on live data (including ms timestamps), and yields the network and channel IDs that Phase 3 sandbox tests need.
**Delivers:** REF-01..06 and the `ReferenceData` service. Also the place to settle the pagination shape (page object first, no invented iterators).

### Phase 3: Receives (Africa)
**Rationale:** The existing WIP already needs refactoring, and it sets the naming and type rulings that Sends and Payments then follow. It is also the first POST and body-hash path.
**Delivers:** RCV-01..06 (submit, get, by-sequence, accept, deny, cancel, refund, list with the `collections` envelope).
**Gate:** a signed POST succeeds and a submit → get → accept/deny lifecycle passes in the sandbox.
**Avoids:** Pitfalls 9 and 10.

### Phase 4: Payments + Sends
**Rationale:** Both return the same `Payment` resource. Build the internal payout implementation once and expose two facades. SND jobs are small once PAY-07 exists.
**Delivers:** PAY-01..07, SND-01..04 (including fail-pending-liquidity), the `sequenceId` recovery recipe, DIF-02 `IsTerminal`.

### Phase 5: Fees
**Rationale:** Small. Reuses the send enums and amount types, and needs a valid channel from Phase 2.
**Delivers:** FEE-01 (fee config, send fee estimate) with explicit-false serialization.

### Phase 6: Webhooks
**Rationale:** The verification core is pure and depends only on `types.go`. **It can be queued in parallel with Phases 2 to 5 once Phase 1 has merged.** Management CRUD and the captured-delivery KAT need the sandbox.
**Delivers:** WHK-05..07 + DIF-01 handler with multi-key lookup, WHK-01..04 CRUD, a KAT from a real sandbox delivery (settles HMAC vs plain hash).
**Avoids:** Pitfall 8.

### Phase 7: Wallets as a Service (Vaults + Transactions)
**Rationale:** An independent product surface that nothing earlier depends on. Internal dependency: Vaults → Transactions → custody webhook accessor.
**Delivers:** VLT-01..05, CTX-01..04 (EXTERNAL offline only, INTERNAL in the sandbox), `CUSTODY.*` constants, `WebhookEvent.CustodyTransaction()`.

### Phase 8: Release
**Delivers:** CI (vet, `-race`, golangci-lint, govulncheck, tidy check, build examples), a separate manual/nightly `sandbox.yml`, README coverage table and Go-version note, godoc pass, CHANGELOG, CONTRIBUTING, one example per service verified against the sandbox, DIF-05 sandbox constants if not done earlier, `v0.1.0` tag and proxy warm-up.

### Phase Ordering Rationale

- Dependencies: `1 → everything`; `2 → sandbox tests in 3/4/5`; `3 → naming rulings for 4`; `PAY-07 → SND-*`; `4 → 5`; `1 → 6a (parallel)`; `VLT → CTX → custody accessor`.
- GET before POST validates decoders and auth before money-moving types depend on them.
- Each service requirement's acceptance criteria include a passing local sandbox test. Examples and sandbox tests are not left for Release, or Release becomes a scramble to find out which calls actually work.
- Factory constraint: requirements must be atomic and must list their cross-requirement dependencies explicitly. No service requirement is queued before Phase 1's foundation requirements have merged.

### Research Flags

Phases likely needing `/gsd-plan-phase --research-phase`:
- **Phase 1:** whether the query string is signed, the redirect behavior, the explicit-false policy, and how the WIP audit is scoped.
- **Phase 3 / 4:** `channelType`-only vs `channelId`, `startAt` 0- vs 1-based, 404 codes (`CollectionNotFoundError` vs `NotFoundError`), whether `PaymentExpired` also applies to receives, and whether the sandbox balance is pre-funded or payouts park in `pending_liquidity`.
- **Phase 6:** the webhook digest (HMAC vs plain hash), case sensitivity of `state`, the DELETE response body, and the type of `executedAt` on SEND/RECEIVE events.
- **Phase 7:** how a sandbox vault gets funded is undocumented. The CTX-01 sandbox test may only be able to assert `created → failed`.

Phases with standard patterns (skip research): **Phase 2** (GET-only, simple), **Phase 5**, **Phase 8** (STACK.md already specifies CI and release in full).

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | Versions and JSON behavior verified by running code on go1.27.3 and checking proxy.golang.org and the GitHub API |
| Features | MEDIUM | Operation catalog copied from the OpenAPI spec and vendor docs, but the docs contradict each other and nothing has been observed in the sandbox |
| Architecture | MEDIUM-HIGH | Go SDK patterns HIGH (stripe-go, go-github, openai-go). YellowCard transport specifics LOW-MEDIUM |
| Pitfalls | MEDIUM | Go mechanics HIGH. YellowCard behavior "documented, not observed". Webhook algorithm LOW |

**Overall confidence:** MEDIUM-HIGH. How to build it is clear. What the API actually does still has to be verified in the sandbox.

### Gaps to Address

- **Go floor (open question, user decision stands):** PROJECT.md fixes 1.27. STACK notes that a 1.26 floor would widen reach (1.26 is supported until Feb 2027) and would cost only stdlib `uuid`. Revisit before the first public tag. Do not change it without the user.
- Query string in the signed path. Wire behavior for amounts with more than 2 decimal places (the backend may parse them as float64).
- Webhook digest algorithm and replay story. Needs a captured sandbox delivery.
- Pagination semantics per list endpoint (offset `startAt` vs cursor). Do not invent iterators before this is verified.
- Sandbox funding for payouts and custody vaults. This may limit which lifecycle transitions sandbox tests can assert.
- Webhook `state` casing, DELETE body, receive 404/expired codes.

## Sources

### Primary (HIGH confidence)
- Go 1.27 toolchain (executed locally), go.dev/ref/mod, pkg.go.dev for shopspring/decimal, the stdlib `uuid`/`synctest`/`httptest`
- proxy.golang.org and GitHub releases for decimal, golangci-lint, govulncheck and the GitHub Actions versions
- stripe-go v85 to v87 CHANGELOG/README, go-github v93, openai-go v3, twilio-go, aws-sdk-go-v2

### Secondary (MEDIUM confidence)
- YellowCard OpenAPI reference (B2B Payments + Africa variant) via the `yellowcard` MCP server
- docs.yellowcard.engineering: authentication, webhooks, events, errors, sandbox testing, environments (updated Sep 2026)

### Tertiary (LOW confidence)
- YellowCard recipe snippets (Node/Python/Go), which are known to be incorrect and used only as counter-examples
- Webhook signature wording ("base64 encoded sha256 hash ... using the secretkey"), which is ambiguous

---
*Research completed: 2026-11-28*
*Ready for roadmap: yes*
