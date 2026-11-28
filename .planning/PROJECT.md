# YellowCard Go SDK

## What This Is

An open-source Go client library (`github.com/ambulando/yellowcard-sdk`) for the YellowCard B2B Payments API, the crypto/fiat payments platform described at https://docs.yellowcard.engineering/reference. It is for Go developers who integrate YellowCard payouts, collections, fees, webhooks and wallet custody into their own services. The first public release (v0.x) covers seven documentation sections end to end. Later releases add the rest of the API.

## Core Value

Every SDK call works against the real YellowCard sandbox (`https://sandbox.api.yellowcard.io`). That means signing is correct, paths are correct, and the request and response shapes match the spec. Wide coverage is worth nothing if the calls don't work.

## Requirements

### Validated

<!-- Inferred from existing code (commit f01d28a). Only the structural pieces are trusted. Endpoint behavior is NOT validated: see CONCERNS.md. -->

- ✓ Single-package, zero-dependency client with `New(apiKey, secretKey, opts...)` and functional options (`WithBaseURL`, `WithSandbox`, `WithHTTPClient`): existing
- ✓ Shared authenticated transport (`httpClient.do`) used by every service, with a context-first API: existing
- ✓ Typed errors: `*APIError` for HTTP >= 400, `*ValidationError` for local validation, with `IsNotFound` / `IsUnauthorized` helpers: existing
- ✓ Local request validation runs before any network I/O (`ReceivePaymentRequest.Validate`): existing pattern
- ✓ Offline unit tests based on `httptest`, with `go test ./...` needing no credentials: existing

### Active

<!-- v0.x scope. Hypotheses until verified against the sandbox. -->

- [ ] Gap audit: every implemented and in-scope endpoint compared with the spec, including the uncommitted work in progress in `receive.go`, `receive_test.go`, `errors.go`, README and quickstart
- [ ] Foundations fixed: `YcHmacV1` signing (raw-body hash only for POST/PUT), sandbox URL, a timestamp type that accepts both millisecond and ISO-8601 values (the spec uses both), decimal money type, path/query escaping, error handling
- [ ] **Payments API**: payouts (`/business/payments`), plus Reference Data (rates, networks, channels, crypto channels, country config, account balances)
- [ ] **Sends (Africa)**: `/business/send` lifecycle (submit, get, by sequence ID, accept, deny, fail-pending-liquidity, list)
- [ ] **Receives (Africa)**: `/business/receive` lifecycle (submit, get, by sequence ID, accept, deny, cancel, refund, list)
- [ ] **Fees, Quotes & Bank Resolution**: fee configuration, quotes (`/business/api/quote`), bank account resolution (`/business/details/bank`)
- [ ] **Webhooks**: webhook registration management (create, list, update, delete) plus verification and parsing of incoming webhook signatures
- [ ] **Wallets as a Service: Vaults**: create, list, get vaults, crypto config, deposit addresses
- [ ] **Wallets as a Service: Transactions**: create, get custody sends, fee estimate, list custody transactions
- [ ] Opt-in sandbox integration tests for every in-scope endpoint, using credentials from `.env.test`
- [ ] Extras: `Client.Do` escape hatch, `Status.IsTerminal()`, a `sandbox` package of magic test values, `iter.Seq2` list iterators, webhook `http.Handler` and test helpers, retry-recovery helper, Africa corridor validation (documented rules only)
- [ ] Open-source release quality: GitHub Actions CI, a runnable example per service, full godoc and README with a coverage table, CHANGELOG and CONTRIBUTING, and a v0.x tag

### Out of Scope

- Remaining API areas in v0.x (settlements, crypto conversions, fiat settlement/convert, collections alias, RFQ, conversions, sub-wallets, virtual accounts, travel rule, recon, callback config): these come after the first release
- Asia, LatAm and USD regional request variants: v0.x follows the generic reference plus the Africa send/receive shapes
- Retries, rate limiting and caching inside the SDK: callers control them through `ctx` and `WithHTTPClient`. A thin SDK does not hide network behavior.
- Backward compatibility with the current exported API: nothing depends on it before v1, so we break it freely to get the naming right
- A v1.0.0 stability promise: the first release is v0.x, while the remaining sections are still to come

## Context

- **Brownfield.** The codebase map is in `.planning/codebase/` (mapped at f01d28a on 2026-11-28). `CONCERNS.md` lists the critical defects: signing hashes a JSON-encoded string and always includes a body hash. The sandbox host is wrong (`sandbox.yellowcard.io` instead of `sandbox.api.yellowcard.io`). The `GetBySequenceID` (`/v2` prefix) and `List` (`/business/receive` instead of `/business/receives/`) paths are wrong. The networks envelope is wrong. Timestamps are typed `time.Time` but the API sends milliseconds. Amounts are typed `int` but the API sends decimals. Path segments are not escaped. `IsNotFound` misses wrapped errors. The tests round-trip the SDK's own structs, so they pass despite these bugs.
- **Naming bug.** The current `PaymentsService` wraps `/business/receive` (collections), while YellowCard's "payments" are payouts. This gets fixed by mirroring the documentation sections.
- **Uncommitted work in progress.** About 500 lines in `receive.go`, `receive_test.go`, `errors.go`, `README.md` and `examples/quickstart/main.go`. Phase 1 audits it rather than committing it blindly.
- **Spec source.** The YellowCard OpenAPI reference ("Yellowcard B2B Payments API" plus the Africa variant), available through the `yellowcard` MCP server (`list-endpoints`, `get-endpoint`). The spec defines auth as `X-YC-Timestamp` (ISO-8601, within 5 minutes) and `Authorization: YcHmacV1 <apiKeyId>:<sig>`. The signature is a base64 HMAC-SHA256 of `timestamp + path + method`, with `+ base64(sha256(rawBody))` appended for POST/PUT. Amounts are in USD. `*Local` fields and `convertedAmount` are in local currency.
- **Execution model.** Work is built by the software factory (`.claude/skills/factory/SKILL.md`). `/factory from-gsd <phase>` queues each phase's requirements in `factory/backlog.md`, one requirement per job, and each job goes through spec → build → 4-lens review → approve → merge to `main`, then gets ticked in `REQUIREMENTS.md`. Requirements must therefore be atomic, independently buildable and reviewable, with explicit cross-requirement dependencies.
- **Agent guidance.** Factory agents read a tracked `AGENTS.md` in their worktree. `CLAUDE.md` stays gitignored and private.

## Constraints

- **Tech stack**: Go, minimum version `go 1.26` (CI tests on 1.26 and 1.27; the dev machine has go1.27.3). Standard library plus one decimal library (e.g. `shopspring/decimal`) for money. No other runtime dependencies without a recorded decision.
- **Testability**: Every in-scope endpoint must be testable against `https://sandbox.api.yellowcard.io`. Sandbox tests are opt-in (build tag or env var) and skip cleanly when `.env.test` is absent, so `go test ./...` stays offline. `.env.test` is never committed.
- **API shape**: Services mirror the documentation sections (Payments, Sends, Receives, Fees, Webhooks, Vaults, Transactions, Reference Data), even where endpoints overlap.
- **Breaking changes**: Allowed freely before v1.0.0.
- **Git**: Planning lives in `.planning/` on `main`. Factory jobs branch from `main` and merge into it. Never push without being asked. **Never add `Co-Authored-By` or AI-attribution trailers to commits.**
- **Security**: Secrets are never logged or echoed. Types that carry credentials or PII must not leak them through `%v`. Path segments are escaped. Response bodies are size-limited.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Mirror documentation sections as services (Payments, Sends, Receives, ...) | Matches what integrators read in the YellowCard docs | — Pending |
| Group rates, networks, channels, country config and accounts as "Reference Data" (part of the Payments API docs section) | They are lookup data that payments and sends depend on, not a separate product | — Pending |
| Decimal library for money amounts | Exact precision matters in a payments SDK. Ends the zero-dependency policy, deliberately | — Pending |
| Break the public API freely before v1 | Nobody depends on it yet. Fixing the `PaymentsService`-is-receives naming now is cheap | — Pending |
| Webhooks = management plus incoming signature verification | Event-driven integrators need both. Polling is a poor substitute | — Pending |
| Generic reference plus Africa variants for v0.x | The in-scope Sends/Receives sections are the Africa ones. Other regions come later | — Pending |
| Go 1.26 minimum (changed from 1.27 after research) | 1.26 is supported until Feb 2027, so more projects can adopt the SDK. Only stdlib `uuid` is lost | — Pending |
| Bank resolution and quotes pulled into v0.x | High value for payouts: confirm the account holder and lock amounts before sending | — Pending |
| All researched extras in v0.x (iterators, webhook test helpers, retry helper, corridor validation) | User chose a fuller first release. Iterators and corridor rules must first be checked in the sandbox | — Pending |
| Sandbox tests gated by `YC_SANDBOX=1` (plus `YC_SANDBOX_WRITE=1`), not a build tag | Tagged tests aren't checked by vet, lint or gopls and rot | — Pending |
| `Amount` (decimal wrapper) and a tolerant `Timestamp` as SDK-owned types | The global decimal JSON switch would affect integrators. The spec mixes ms and ISO timestamps | — Pending |
| Opt-in sandbox tests, `.env.test` credentials | Keeps `go test ./...` offline and fast. Contract confidence comes from the real sandbox | — Pending |
| Phase 1 = gap report plus foundation fixes | Shared transport bugs (signing, URL, types) would make every later service fail | — Pending |
| Release as a v0.x GitHub tag | Signals that the API may still change while the remaining sections land | — Pending |
| Execute through the software factory, one requirement per job | Each change gets spec, a 4-lens review and an approval gate | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check: still the right priority?
3. Audit Out of Scope: reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-11-28 after requirements definition*
