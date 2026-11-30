# Roadmap: YellowCard Go SDK

## Overview

The first public release (v0.x) turns a brownfield client with broken signing, wrong hosts and paths, and self-round-tripping tests into an SDK whose every call is proven against the real YellowCard sandbox. Phase 1 audits the gaps and rebuilds the shared foundations: signing, transport, money and time types, errors, and the offline and sandbox test harnesses. It ends at a hard gate, a signed GET that succeeds against the sandbox. After that, the documentation sections are built as vertical slices. Each slice ships its methods, spec-fixture tests, sandbox tests and a runnable example together. Webhooks and Wallets as a Service need only the foundations, so they run in parallel with the Reference Data → Receives → Payments & Sends chain. A cross-service phase adds the helpers that span several services. The release phase then adds CI, PII masking, documentation and the `v0.1.0` tag.

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [ ] **Phase 1: Audit & Foundations** - Gap report, contract-decision log, correct signing/transport/types/errors, test harnesses; gate is a signed sandbox GET
- [ ] **Phase 2: Reference Data & Sandbox Values** - Rates, channels, crypto channels, networks, country config, balances, plus the `sandbox` magic-value package
- [ ] **Phase 3: Receives (Africa)** - Full collection lifecycle through a `Receives` service that replaces the misnamed `PaymentsService`
- [ ] **Phase 4: Payments & Sends** - Payout lifecycle for generic payments and Africa sends on one shared implementation, plus safe create-recovery
- [ ] **Phase 5: Fees, Quotes & Bank Resolution** - Fee configuration, quotes and bank account holder resolution before money moves
- [ ] **Phase 6: Webhooks** - Registration management plus verify/parse/route of incoming deliveries and a ready-made handler
- [ ] **Phase 7: Wallets as a Service** - Vaults, deposit addresses, custody sends, fee estimates and custody transaction listing
- [ ] **Phase 8: Cross-Service Helpers** - Status classification, list iterators, Africa corridor checks, custody data from webhook events
- [ ] **Phase 9: Release** - CI, PII masking, docs, changelog, and a locally cut `v0.1.0` tag

## Dependencies

`Depends on` lists only **direct** dependencies (the transitive reduction). Phases reached through a listed phase are implied. This matters to the factory: `factory/bin/gsd backlog` makes every requirement of a phase wait on all unticked requirements of the phases it lists, so listing extra phases would serialize work that can run in parallel.

| Phase | Depends on | Why |
|-------|------------|-----|
| 1 Audit & Foundations | Nothing | Shared transport and types; every later call relies on them |
| 2 Reference Data & Sandbox Values | 1 | Needs the signed transport, `Amount`, `Timestamp` and the sandbox harness |
| 3 Receives (Africa) | 2 | Sandbox tests need live network/channel IDs and the `sandbox` magic values |
| 4 Payments & Sends | 3 | Follows the naming, validation and POST-signing rulings first proven on Receives (reaches 2 through 3) |
| 5 Fees, Quotes & Bank Resolution | 2 | Needs channels and the sandbox bank accounts; does not need Payments |
| 6 Webhooks | 1 | Verification and parsing depend only on foundation types; a sandbox delivery can be triggered via `Client.Do` or the dashboard |
| 7 Wallets as a Service | 1 | An independent product surface; none of its requirements need another service |
| 8 Cross-Service Helpers | 4, 6, 7 | Iterators need every list endpoint, `CustodyStatus` comes from 7, `WebhookEvent` from 6, corridor rules apply to 3 and 4 |
| 9 Release | 5, 8 | Masking, coverage table and examples need every service (reaches all phases through 5 and 8) |

Parallel lanes once Phase 1 has merged: **2 → 3 → 4** (with **5** branching off 2), **6**, and **7**. Phase 8 joins 4, 6 and 7, and Phase 9 comes last. Critical path: 1 → 2 → 3 → 4 → 8 → 9.

## Phase Details

### Phase 1: Audit & Foundations
**Goal:** Every request the SDK sends is signed, addressed and decoded correctly, proven by one signed GET against the real sandbox, and every gap and spec ambiguity is on record before any service work starts.
**Depends on:** Nothing
**Requirements:** AUD-01, AUD-02, FND-01, FND-02, FND-03, FND-04, FND-05, FND-06, FND-07, FND-08, FND-09, FND-10, FND-11
**Success Criteria** (what must be TRUE):
  1. Maintainer can open `docs/GAP-REPORT.md` and find every in-scope operation with its spec path, method, component schema, current SDK method and gap status. Each change saved on `wip/pre-planning` has a keep/rework/discard verdict. `docs/CONTRACT-DECISIONS.md` lists every known spec ambiguity with the chosen SDK behaviour and a sandbox-verified column.
  2. With `.env.test` and `YC_SANDBOX=1`, a signed `GET /business/account` sent through `Client.Do` succeeds against `https://sandbox.api.yellowcard.io`. This is the foundations gate. Without the flag, `go test ./...` makes no network calls and the sandbox tests skip with a clear message.
  3. The signer matches openssl-generated known-answer vectors for GET, bodyless POST, and POST/PUT with a body. The offline fake server rejects any request its independent reference signer cannot reproduce. User-supplied path segments arrive escaped, and endpoint paths arrive exactly as declared, trailing slashes included.
  4. Developer creates a client with `New` (non-https base URLs other than localhost are rejected). Any API error can be checked with `IsNotFound`, `IsUnauthorized`, `IsForbidden`, `IsValidation`, `IsInvalidState` or `IsExpired`, even when wrapped. Amounts sent as numbers or strings decode into `Amount`, timestamps sent as Unix ms or ISO-8601 decode into `Timestamp`, and unknown enum values decode without error. Fields that must be sent as `false` follow one documented pattern.
  5. Printing a `Client` or any credential-bearing type with `%v`, `%+v`, `%#v` or `slog` never shows the secret key. The module builds, vets and passes offline tests on Go 1.26 and 1.27, with `shopspring/decimal` as its only runtime dependency.
**Gate:** FND-10. Every later phase reaches this phase through its dependencies, so no service requirement can start before the foundations have merged.
**Research:** Needed. Settle whether the query string is part of the signed path, how bodyless POSTs are signed, how redirects behave, and the explicit-false serialization policy. Scope the WIP audit by diffing `wip/pre-planning` against `main`.
**Plans:** 13 plans (one per requirement, D-14) in 5 waves

Plans:
**Wave 1**
- [ ] 01-01-PLAN.md — AUD-01: docs/GAP-REPORT.md operation gap tables and wip/pre-planning verdicts (wave 1)
- [ ] 01-03-PLAN.md — FND-01: go 1.26 floor, shopspring/decimal v1.6.0, Amount type, green on 1.26 and 1.27 (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*
- [ ] 01-02-PLAN.md — AUD-02: docs/CONTRACT-DECISIONS.md with CD-1..CD-23 and the error-code table (wave 2)
- [ ] 01-04-PLAN.md — FND-02: YcHmacV1 signer over exact path and bytes, openssl known-answer vectors (wave 2)
- [ ] 01-07-PLAN.md — FND-05: Amount JSON and Timestamp (Unix ms and ISO-8601) (wave 2)
- [ ] 01-08-PLAN.md — FND-06: open-set enums and the explicit-false *bool pattern (wave 2)

**Wave 3** *(blocked on Wave 2 completion)*
- [ ] 01-05-PLAN.md — FND-03: New returns (*Client, error), base URL validation, sandbox host, timeout, User-Agent, no redirects, size cap (wave 3)
- [ ] 01-09-PLAN.md — FND-07: path constants, url.PathEscape, url.Values in existing services (wave 3)

**Wave 4** *(blocked on Wave 3 completion)*
- [ ] 01-06-PLAN.md — FND-04: full APIError, ValidationError, six unwrapping predicates (wave 4)
- [ ] 01-10-PLAN.md — FND-08: fake server with independent reference signer, AGENTS.md pattern and Code style (wave 4)
- [ ] 01-11-PLAN.md — FND-09: internal/dotenv, YC_SANDBOX gating, uniqueSequenceID, .env.test.example (wave 4)
- [ ] 01-13-PLAN.md — FND-11: credential redaction across fmt verbs and slog (wave 4)

**Wave 5** *(blocked on Wave 4 completion)*
- [ ] 01-12-PLAN.md — FND-10: Client.Do and the human-run sandbox gate, CONTRACT-DECISIONS sandbox column, CHANGELOG (wave 5, checkpoint)

### Phase 2: Reference Data & Sandbox Values
**Goal:** As a Go developer integrating YellowCard, I want to look up rates, channels, networks, country config and balances and import the documented sandbox test values, so that I can build valid requests and sandbox tests from live reference data.
**Mode:** mvp
**Depends on:** Phase 1
**Requirements:** REF-01, REF-02, REF-03, REF-04, REF-05, REF-06, REF-07, EXT-02
**Success Criteria** (what must be TRUE):
  1. Developer can list exchange rates (optionally by currency and locale), payment channels (optionally by country), crypto channels (networks keyed by name) and networks (optionally by country and channel). Developer can also get country config and account balances. Rates and balances decode as `Amount`, and millisecond timestamps decode as `Timestamp`.
  2. Requesting country config without both a country and a currency fails locally with a `*ValidationError` and no network call.
  3. Every Reference Data method passes its opt-in sandbox test against `https://sandbox.api.yellowcard.io`, which proves that requests with query strings are signed correctly.
  4. Developer can import the `sandbox` package for the documented success and failure bank accounts, momo numbers per country, crypto addresses per network and refund markers. Its godoc marks it as sandbox-only.
  5. Developer can run `examples/referencedata` with `.env.test` and see live rates, channels and balances from the sandbox.
**Research:** Not needed. The endpoints are GET-only with standard patterns, and the sandbox magic values come from the docs' sandbox-testing page.
**Plans:** TBD

### Phase 3: Receives (Africa)
**Goal:** As a Go developer collecting payments in Africa, I want to submit, look up, accept, deny, cancel, refund and list receives through the Receives service, so that I can run the whole collection lifecycle from Go with bad requests rejected before they reach the API.
**Mode:** mvp
**Depends on:** Phase 2
**Requirements:** RCV-01, RCV-02, RCV-03, RCV-04, RCV-05, RCV-06, RCV-07
**Success Criteria** (what must be TRUE):
  1. Developer uses `client.Receives` (the misnamed `PaymentsService` is gone) to submit a receive with a required `sequenceId` and get it back by ID or by sequence ID. The result decodes into a `Collection` with every documented field.
  2. An invalid receive fails locally with a `*ValidationError` before any network call. Examples: missing required fields, both or neither of amount and localAmount, momo without account number or network, a malformed `redirectUrl`.
  3. Developer can accept, deny, cancel or refund a receive. Acting on a receive in the wrong state returns an error for which `IsInvalidState` is true. Developer can list receives by date, paging and sort.
  4. The submit, get, accept and deny flow passes its opt-in sandbox tests against the real sandbox, which proves both body-hash and bodyless POST signing.
  5. Developer can run `examples/receives` (submit, get, accept) against the sandbox using values from the `sandbox` package.
**Research:** Needed. Settle `channelType`-only vs `channelId`, whether `startAt` is 0- or 1-based, and the receive 404 code (`CollectionNotFoundError` vs `NotFoundError`). Find out whether `PaymentExpired` also applies to receives. Decide which WIP pieces to rework, per the AUD-01 verdicts.
**Plans:** 7 plans (one per requirement, D-13) in 4 waves

Plans:
**Wave 1**
- [ ] 03-01-PLAN.md — RCV-01: ReceivesService replaces PaymentsService; Collection with every documented field; shared ID guard and bodyless-action helper (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*
- [ ] 03-02-PLAN.md — RCV-02: Submit with ReceiveSubmitParams and public Validate; sandbox submit probe (wave 2, checkpoint)
- [ ] 03-03-PLAN.md — RCV-03: Get and GetBySequenceID, 404 as IsNotFound; sandbox lookup and not-found probe (wave 2, checkpoint)
- [ ] 03-06-PLAN.md — RCV-06: List with date, paging and sort filters; sandbox startAt probe for CD-13 (wave 2, checkpoint)

**Wave 3** *(blocked on Wave 2 completion)*
- [ ] 03-04-PLAN.md — RCV-04: Accept and Deny as bodyless POSTs; sandbox verifies CD-2 (wave 3, checkpoint)
- [ ] 03-05-PLAN.md — RCV-05: Cancel and Refund, invalid state as IsInvalidState; refund happy path (wave 3, checkpoint)

**Wave 4** *(blocked on Wave 3 completion)*
- [ ] 03-07-PLAN.md — RCV-07: examples/receives (validate, submit, get, accept) against the sandbox (wave 4, checkpoint)

**Cross-cutting constraints:** <!-- gsd:generated -->
- An empty, `.` or `..` ID returns `*ValidationError` with Field `id` and sends no request (D-08)

### Phase 4: Payments & Sends
**Goal:** As a Go developer sending payouts, I want to submit, look up, accept, deny, fail and list payments and Africa sends, so that I can run the whole payout lifecycle from Go and recover safely when a create call times out.
**Mode:** mvp
**Depends on:** Phase 3
**Requirements:** PAY-01, PAY-02, PAY-03, PAY-04, PAY-05, PAY-06, PAY-07, SND-01, SND-02, SND-03, SND-04, SND-05, EXT-04
**Success Criteria** (what must be TRUE):
  1. Developer can submit a payment through `client.Payments`, or an Africa send through `client.Sends`, with a required `sequenceId`. Both return a `*Payment` with every documented field. Missing spec-required fields, or a bad amount/localAmount combination, fail locally before any network call.
  2. Developer can get a payment or send by ID or by sequence ID; a missing one gives an error for which `IsNotFound` is true. Developer can accept or deny it, fail one stuck in `PENDING_LIQUIDITY` or `PENDING_PROVIDER`, and list them by date, paging and sort. Listing sends never hits the custody `GET /business/sends/{id}` route.
  3. After a timeout or 5xx on a create call, developer can follow the README recipe and use the retry-recovery helper to look the resource up by sequence ID before resubmitting. The SDK never retries on its own.
  4. The submit, get and accept flow passes its opt-in sandbox tests for both payments and sends. Any transition the sandbox cannot reach (for example an unfunded balance parking in `pending_liquidity`) is recorded in `docs/CONTRACT-DECISIONS.md`.
  5. Developer can run `examples/payments` and `examples/sends` against the sandbox.
**Research:** Needed. Find out whether the sandbox balance is pre-funded or payouts park in `pending_liquidity`, and the payment 404 codes. Check the 5–10 minute expiry window against sandbox test timing, and the 24-hour default list window.
**Plans:** 13 plans (one per requirement, D-13) in 4 waves

Plans:
**Wave 1**
- [ ] 04-01-PLAN.md — PAY-01: Payment type, D-03 shared detail types, payoutCore and Client.Payments/Client.Sends wiring (wave 1)

**Wave 2** *(blocked on Wave 1 completion)*
- [ ] 04-02-PLAN.md — PAY-02: Payments.Submit with PaymentSubmitParams and Validate (D-15, D-18); CD-42, CD-43 (wave 2, checkpoint)
- [ ] 04-03-PLAN.md — PAY-03: Payments.Get and GetBySequenceID on the shared core, 404 as IsNotFound (wave 2, checkpoint)
- [ ] 04-04-PLAN.md — PAY-04: Payments.Accept and Deny as bodyless POSTs; CD-44 post-accept status (wave 2, checkpoint)
- [ ] 04-05-PLAN.md — PAY-05: Payments.FailPendingLiquidity, invalid state, funded-sandbox skip; CD-45 (wave 2, checkpoint)
- [ ] 04-06-PLAN.md — PAY-06: Payments.List with PaymentListParams on the shared core; CD-46 shared payout collection (wave 2, checkpoint)

**Wave 3** *(blocked on Wave 2 completion)*
- [ ] 04-07-PLAN.md — PAY-07: examples/payments (validate, submit, get, accept) against the sandbox (wave 3, checkpoint)
- [ ] 04-08-PLAN.md — SND-01: Sends.Submit on the shared core; CD-28 verified (wave 3, checkpoint)
- [ ] 04-09-PLAN.md — SND-02: Sends.Get and GetBySequenceID (wave 3, checkpoint)
- [ ] 04-10-PLAN.md — SND-03: Sends.Accept, Deny and FailPendingLiquidity (wave 3, checkpoint)
- [ ] 04-11-PLAN.md — SND-04: Sends.List at exactly /business/sends/, never the custody route; CD-17 verified (wave 3, checkpoint)
- [ ] 04-13-PLAN.md — EXT-04: ShouldLookUpBeforeResubmit, D-17 transport marker, lag-aware README recipe; CD-47, CD-48 duplicate-sequenceId probe (wave 3, checkpoint)

**Wave 4** *(blocked on Wave 3 completion)*
- [ ] 04-12-PLAN.md — SND-05: examples/sends (submit, get by sequence ID, accept) against the sandbox (wave 4, checkpoint)

**Cross-cutting constraints:** <!-- gsd:generated -->
- An empty, `.` or `..` id returns `*ValidationError` with Field `id` and sends no request
- The example always targets the sandbox (`yellowcard.WithSandbox()`), loads credentials only from `.env.test` or the environment, takes no flags and no base URL, and exits with a clear message when credentials are missing
- `go build ./...` and `go vet ./...` cover the example; README documents how to run it and CHANGELOG `[Unreleased]` has the Added line

### Phase 5: Fees, Quotes & Bank Resolution
**Goal:** As a Go developer preparing a payout, I want to fetch fee configuration, request a quote and resolve a bank account, so that I can show exact costs and confirm the account holder before money moves.
**Mode:** mvp
**Depends on:** Phase 2
**Requirements:** FEE-01, FEE-02, FEE-03, FEE-04
**Success Criteria** (what must be TRUE):
  1. Developer can get the fee configuration for a transaction type, country, currency, channel type and `directSettlement` flag (sent even when `false`). Service-fee and partner-fee schedules decode with their tiers.
  2. Developer can request a quote and read the quoted amounts, rate and fees as `Amount` values.
  3. Developer can resolve a bank account and see the account holder for the sandbox success account. The sandbox failure account returns a typed error.
  4. Fee config, quote and bank resolution pass their opt-in sandbox tests, and developer can run `examples/fees` against the sandbox.
**Research:** Not needed. The explicit-false serialization policy is settled in Phase 1, and the sandbox bank accounts come from the Phase 2 `sandbox` package.
**Plans:** TBD

### Phase 6: Webhooks
**Goal:** As a Go developer reacting to YellowCard events, I want to manage webhook registrations and verify, parse and route incoming deliveries through a ready-made HTTP handler, so that my service acts only on authentic events without polling.
**Mode:** mvp
**Depends on:** Phase 1
**Requirements:** WHK-01, WHK-02, WHK-03, WHK-04, WHK-05, WHK-06, WHK-07, WHK-08, WHK-09, WHK-10, WHK-11
**Success Criteria** (what must be TRUE):
  1. Developer can list, create, update and delete webhook registrations, and each call passes its opt-in sandbox test. `active` is sent even when `false`, and a partial update can pause a webhook.
  2. Developer can verify a raw delivery body against its signature in constant time, without re-marshalling JSON. The body parses into a typed `WebhookEvent` whose unknown fields and custody payloads decode cleanly. Developer can route events with the `SEND.*`, `RECEIVE.*` and `CUSTODY.*` constants or with `IsSend`/`IsReceive`/`IsCustody`. The legacy `PAYMENT.*`/`COLLECTION.*` names remain as deprecated constants.
  3. Developer can mount `WebhookHandler` with a `SecretLookup` that serves several API keys. It caps body size, answers 2xx to a correctly signed delivery, and answers 401 to a tampered or unknown-key one.
  4. Developer can unit-test their own handler with `webhooktest.Sign` and the event builder. The signature algorithm is pinned by a known-answer vector captured from a real sandbox delivery and recorded in `docs/CONTRACT-DECISIONS.md`.
  5. Developer can run `examples/webhooks` to manage registrations and serve a verifying handler.
**Research:** Needed. Settle the digest algorithm (HMAC-SHA256 vs plain hash), the casing of `state`, the DELETE response body, and the type of `executedAt` on SEND/RECEIVE events. Work out how to receive a real sandbox delivery (a public URL), and trigger it with `Client.Do` or the dashboard so this phase never waits on the Receives or Payments phases.
**Plans:** TBD

### Phase 7: Wallets as a Service
**Goal:** As a Go developer offering crypto custody, I want to create and inspect vaults, generate deposit addresses, send from vaults, estimate send fees and list custody transactions, so that I can run wallet custody for my users from Go.
**Mode:** mvp
**Depends on:** Phase 1
**Requirements:** VLT-01, VLT-02, VLT-03, VLT-04, VLT-05, VLT-06, CTX-01, CTX-02, CTX-03, CTX-04, CTX-06
**Success Criteria** (what must be TRUE):
  1. Developer can create, list and get vaults, and read each asset's available and pending balances as `Amount` (decoded from strings) with its deposit address. Developer can read the crypto config (supported tokens, address regex, memo requirement) and generate a deposit address for a vault and token.
  2. Developer can create a custody send to an INTERNAL, EXTERNAL or USD_BALANCE destination, with missing destination fields rejected locally, and get it back by ID or by sequence ID.
  3. Developer can estimate a custody send's gas fee and gas token, and list custody transactions with ISO date filters and cursor pagination.
  4. Vault and custody transaction methods pass their opt-in sandbox tests. Only INTERNAL sends are sandbox-tested, and anything an unfunded sandbox vault cannot exercise is recorded in `docs/CONTRACT-DECISIONS.md`. Developer can run `examples/vaults` and `examples/transactions` against the sandbox.
**Research:** Needed. How a sandbox vault gets funded is undocumented, so the CTX-01 sandbox test may only be able to assert `created → failed`. EXTERNAL destinations stay offline-only, because the travel-rule callback config is v2 scope.
**Plans:** TBD

### Phase 8: Cross-Service Helpers
**Goal:** As a Go developer using several YellowCard services, I want to classify statuses, iterate whole lists, check documented Africa corridor rules locally and read custody transactions from webhook events, so that I write less glue code and catch corridor mistakes before calling the API.
**Mode:** mvp
**Depends on:** Phase 4, Phase 6, Phase 7
**Requirements:** EXT-01, EXT-03, EXT-05, CTX-05
**Success Criteria** (what must be TRUE):
  1. Developer can call `Status.IsTerminal()`, `Status.IsPendingAction()` and `CustodyStatus.IsTerminal()`, and a test covers the classification of every documented status.
  2. Developer can range with `iter.Seq2` over every payment, send and receive in a list (offset paging) and every custody transaction (cursor paging). The paging behaviour each iterator relies on is confirmed in the sandbox and recorded in `docs/CONTRACT-DECISIONS.md`.
  3. A payment, send or receive that breaks an Africa corridor rule stated explicitly in the spec fails locally with a `*ValidationError`. Examples: Nigerian retail without an additional ID, a South Africa or Côte d'Ivoire receive without `redirectUrl`. Each rule's test cites its spec source.
  4. Developer can read the custody transaction from a `CUSTODY.*` webhook event through `WebhookEvent.CustodyTransaction()`.
**Research:** Light. Reuse the paging semantics already logged by the Receives, Payments & Sends and WaaS phases. Extract only the corridor rules the spec states explicitly, with citations.
**Plans:** TBD

### Phase 9: Release
**Goal:** The SDK ships as a locally tagged v0.1.0 open-source release with CI, personal data masked in logs, complete docs and a repeatable release procedure.
**Depends on:** Phase 5, Phase 8
**Requirements:** REL-01, REL-02, REL-03, REL-04, REL-05, REL-06
**Success Criteria** (what must be TRUE):
  1. Every pull request runs CI on Go 1.26 and 1.27: vet, offline `-race` tests, golangci-lint v2, govulncheck, `go mod tidy -diff` and a build of every example. A separate sandbox workflow runs only on manual dispatch and nightly, and fails if it made zero sandbox calls.
  2. Printing any request, response or event type that carries sender/recipient KYC data or an `apiKey` with `%v`, `%+v`, `%#v` or `slog` shows masked values, with a test per type.
  3. A new user can follow the README quickstart, see which endpoints are covered per docs section, read the Go version policy and run the sandbox tests. Every exported symbol has godoc, enforced by the linter.
  4. `CHANGELOG.md` (Keep a Changelog 1.1.0), `CONTRIBUTING.md` and the Dependabot config are committed. Maintainer can follow `docs/RELEASING.md` to create an annotated `v0.1.0` tag locally; pushing it stays a human step.
**Research:** Not needed. STACK.md already specifies CI, tooling and the release procedure in full.
**Plans:** TBD

## Progress

**Execution Order:**
Phase 1 first. Once it has merged, three lanes run in parallel: 2 → 3 → 4 (with 5 after 2), 6, and 7. Phase 8 starts when 4, 6 and 7 are complete, and Phase 9 runs last.

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Audit & Foundations | 0/TBD | Not started | - |
| 2. Reference Data & Sandbox Values | 0/TBD | Not started | - |
| 3. Receives (Africa) | 0/TBD | Not started | - |
| 4. Payments & Sends | 0/TBD | Not started | - |
| 5. Fees, Quotes & Bank Resolution | 0/TBD | Not started | - |
| 6. Webhooks | 0/TBD | Not started | - |
| 7. Wallets as a Service | 0/TBD | Not started | - |
| 8. Cross-Service Helpers | 0/TBD | Not started | - |
| 9. Release | 0/TBD | Not started | - |
