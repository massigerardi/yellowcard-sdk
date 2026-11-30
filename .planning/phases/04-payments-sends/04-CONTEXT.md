# Phase 4: Payments & Sends - Context

**Gathered:** 2026-11-30
**Status:** Ready for planning (after the sandbox probe in D-12 is run)

<domain>
## Phase Boundary

Phase 4 delivers `client.Payments` (`/business/payments...`) and `client.Sends` (`/business/send...`, list at `/business/sends/`) covering the full payout lifecycle, plus the create-call recovery story:

- **PAY-01:** the `Payment` response type (every documented field) and the internal payout core shared by both services, parameterised by base path.
- **PAY-02 / SND-01:** `Submit` with a required `sequenceId` and local validation before any network call.
- **PAY-03 / SND-02:** `Get` and `GetBySequenceID` (404 → `IsNotFound`).
- **PAY-04 / SND-03:** `Accept` and `Deny`; **PAY-05 / SND-03:** `FailPendingLiquidity` for payouts stuck in `pending_liquidity` or `pending_provider`.
- **PAY-06 / SND-04:** `List` with date, paging and sort filters (`payments` envelope for both); the sends list never touches the custody `GET /business/sends/{id}`.
- **PAY-07 / SND-05:** `examples/payments` and `examples/sends` runnable against the sandbox.
- **EXT-04:** an exported "may have reached the server" predicate plus a README recovery recipe built on `GetBySequenceID`. The SDK never retries.

The spec documents `/business/payments...` and `/business/send...` identically (same request and response schemas, same status codes). This settles CD-24: the PAY-* paths are real and stay as written in REQUIREMENTS.md.

Only the Africa request shape is modelled (CD-28). LatAm/Asia/USD bodies are NXT-09, corridor rules are EXT-05, list iterators are EXT-03, PII masking is REL-03, custody sends are a later phase. None of these is built here.

</domain>

<decisions>
## Implementation Decisions

### Carried forward (not re-decided)
- Phase 1 D-01..D-05 code style (minimum code, files under 300 lines, one-thing functions, explicit errors), as written in `AGENTS.md`.
- Payout responses carry an undocumented `apiKey`: `Payment` never models it, and no test or example logs a raw response (`support-confirmations.md`).
- Phase 3 D-01 / D-03 pattern: the response type models **every documented field**; money is `Amount`, time is `Timestamp`, `status` is the open-set `Status`; `metaData` is a typed struct with only `isHighVolume` and `multisigEnabled`. D-04: no PII masking until REL-03.
- Phase 3 D-05 / D-06 / D-08 validation pattern: the submit schema's `required` list plus amount **xor** localAmount; `sequenceId` non-empty only; public `Validate()` returning `errors.Join` of `*ValidationError` with JSON dotted paths; `Submit` sends nothing on failure; ID-taking methods reject empty, `.` and `..` IDs before building a path (`pathSegment`).
- Phase 3 D-09 / D-12 sandbox pattern: every endpoint requirement gets an opt-in sandbox test (`YC_SANDBOX=1`, mutating ones also `YC_SANDBOX_WRITE=1`), run **by the user** at a per-requirement human checkpoint; agents never read `.env.test`. Each observed result is written into `docs/CONTRACT-DECISIONS.md`.
- Phase 3 D-13 / D-14 plan shape: one plan per requirement, each a factory job; per-operation files with their own `_test.go` so parallel jobs don't edit the same file.
- `docs/CONTRACT-DECISIONS.md`: CD-2 (bodyless POST, sandbox-verified), CD-10 (lowercase open-set status), CD-13 (`startAt` is a 0-based item offset, sandbox-verified by RCV-06), CD-15 (`IsNotFound` = any 404; `IsInvalidState` = `PaymentInvalidState`), CD-17 / CD-20 (exact path constants; `/business/payments/` and `/business/sends/` keep their trailing slash; no `/v2`), CD-28 (Africa only), CD-29 (list sends only the dates the caller sets; godoc documents the 24-hour default window and the both-dates rule).

### Payment and Send types
- **D-01:** **One request type**, Africa send shape, shared by `Payments.Submit` and `Sends.Submit` (working name `PaymentSubmitParams`). The 5 extra fields of the generic payments submit (`accountType`, `cuit`, `identificationNumber`, `identificationType`, `purposeOfRemittance`) are **not** modelled (CD-28); callers needing them use `Client.Do` until NXT-09.
- **D-02:** **One `Payment` response type** for both services; the two response schemas are byte-identical (41 top-level fields).
- **D-03:** The response nested types are **shared with Phase 3's `Collection`**. PAY-01 renames `CollectionSource` (38 fields, identical to `Payment.destination`), `CollectionRecipient` (= `Payment.sender` minus `verifiableCredentials`, which the shared type gains) and `CollectionMetaData` to neutral names and uses them in both `Collection` and `Payment`. This resolves Phase 3 D-02's deferral. `settlementInfo` differs (21 payment fields vs 8 on receives) and gets its own payment type. — **Reversibility:** costly — pre-v1 breaking rename of exported types; every Phase 3 test and the README Receives section that names them must change in the same job.
- **D-04:** Request-side types are shared **only where field sets match exactly**. The Africa send `destination` (receive `source` + `accountBank`) and `sender` (receive recipient minus `verifiableCredentials`) are near-matches, not matches, so by default they are payment-specific types.
- **D-15:** `Validate()` on the payout request enforces the **YellowCard-confirmed base rules** (`.planning/research/spec/support-confirmations.md`, observed in `04-SANDBOX-PROBE.md`) in addition to the spec's `required` list and amount xor localAmount. This deliberately goes beyond Phase 3 D-05's "spec `required` list only" for payouts, because the server rejects these requests:
  - `destination`: `accountNumber`, `accountType`, `accountName`, `networkId` required.
  - `sender` by `customerType`: `retail`, **or unset** (the sandbox treats unset as retail), requires `name`, `country`, `phone`, `address`, `dob`, `email`, `idType`, `idNumber`. `institution` requires `businessId`, `businessName`, `email`.
  - Nigeria-only rules (`additionalIdType` required, retail `additionalIdType` must be `BVN`) are **not** checked here. They stay with EXT-05.
  - Recorded as a new CD entry citing the support confirmations and the probe. Sandbox tests and examples send an NG retail sender with `additionalIdType: BVN` (the production rule) and a `networkId` taken from `ReferenceData.ListNetworks`. — **Reversibility:** reversible — pre-v1; dropping a local check only widens accepted input.
- **D-05:** The send request **rejects enum values outside the documented set**, like receives (Phase 3 D-07 / CD-40): `channelType` and `destination.accountType` must be `bank` or `momo`, using the existing `ChannelType*` / `AccountType*` constants. Recorded as a new numbered CD entry citing CD-40 and CD-25. Responses still decode unknown values. — **Reversibility:** reversible — pre-v1; removing the check only widens accepted input.
- **D-18 (extends D-05/D-15, decided 2026-11-30 at plan time):** `Validate()` also **rejects a `sender.customerType` outside `retail` / `institution`** (unset stays allowed and is treated as retail per D-15), so a typo cannot silently skip the D-15 sender checks. Recorded in the same CD entry as D-05. — **Reversibility:** reversible — pre-v1; removing the check only widens accepted input.

### Retry-recovery helper (EXT-04)
- **D-06:** **Predicate + README recipe only.** One exported function reports that a create call may have reached the server; the README recipe then calls `GetBySequenceID` and resubmits with the same `sequenceId` only on `IsNotFound`. No lookup helper, no `Recover` methods, no retries anywhere in the SDK.
- **D-07:** "May have reached the server" = client timeouts, `context.DeadlineExceeded` / `context.Canceled` during the call, connection reset / unexpected EOF after the request was written, and any `*APIError` with status 5xx. Any 4xx (including 429) is **not** ambiguous: the request was rejected.
- **D-16 (amends D-06):** The recipe is **lag-aware**. A `GetBySequenceID` miss (`IsNotFound`: 404, `PaymentNotFound` or `CollectionNotFoundError`, sandbox-verified in `04-SANDBOX-PROBE.md`) is treated as "safe to resubmit" only after the caller has retried the lookup a few times with a short delay, because a lookup straight after create can miss (read-after-write lag, `support-confirmations.md`). The recipe shows that loop with the same `sequenceId`. The SDK itself still never retries or polls (D-06). Delay and attempt count: planner's discretion, documented in the README.
- **D-08:** The predicate and recipe cover **every create call**: `Payments.Submit`, `Sends.Submit` and `Receives.Submit`. No Phase 3 code changes; the recipe mentions all three.
- **D-17 (widens D-07, decided 2026-11-30 at plan time):** A **2xx response whose body fails to read or decode** also counts as "may have reached the server": the resource was created, but the caller got no usable `*Payment`. `client.go` wraps those failures in a small unexported-or-exported marker error type the predicate recognises (planner picks the name); the existing `yellowcard: decode response:` wording and `%w` chain stay intact. — **Reversibility:** reversible — pre-v1; narrowing the predicate later only makes it more conservative.
- **D-19 (decided 2026-11-30 at plan time):** EXT-04 adds an opt-in write sandbox subtest, `TestSandboxResubmitSameSequenceID`, that submits a payout and then resubmits with the same `sequenceId`, recording what the API does (error code, or a second resource) in a new CD entry. The README recipe's resubmit step is worded to match the observed behaviour.

### Sandbox and funding
- **D-09:** The accept sandbox test passes when `Accept` returns a status past `pending_approval` (`processing`, `pending_liquidity`, `pending_provider` or `complete`). `complete` is not required. The observed post-accept status is recorded in `docs/CONTRACT-DECISIONS.md`.
- **D-10:** `FailPendingLiquidity` is proven by: submit + accept, poll `Get` briefly until `pending_liquidity` or `pending_provider`, call fail, assert `failed`. If the payout never parks (for example a funded sandbox that completes), the test calls `t.Skip` with a clear message. The test also asserts `IsInvalidState` when failing a fresh `pending_approval` payout, so the error path is always covered.
- **D-11:** Sandbox tests use the documented test accounts from the `sandbox` package (`SuccessBankAccount`, `SuccessMomoNumber`). The not-found probe records which code the API sends (documented: `PaymentNotFound`, 404).
- **D-12:** **Probe before planning.** Before `/gsd-plan-phase 4`, the user runs a throwaway probe (built on `Client.Do`, not committed) against the sandbox: submit + get + accept a send and a payment, poll status for a short while, get a random ID, and a list call without dates. Its output is saved as `.planning/phases/04-payments-sends/04-SANDBOX-PROBE.md`; the researcher and planner treat it as observed fact (funding behaviour, post-accept status, not-found code, list default window).

### Job split and order
- **D-13:** **PAY-01 = types + skeleton:** the `Payment` type and its payment-specific nested types, the D-03 neutral rename, the internal payout core (base path, `pathSegment` reuse, a bodyless-action helper), and `Client.Payments` / `Client.Sends` wired in `New()` with **no public methods yet**. Each later job adds one operation to the core plus its public method(s).
- **D-14:** Dependencies: PAY-02..PAY-06 after PAY-01 (parallel with each other); **SND-x after its PAY twin**: SND-01 after PAY-02, SND-02 after PAY-03, SND-03 after PAY-04 and PAY-05, SND-04 after PAY-06. EXT-04 after PAY-02 and PAY-03. PAY-07 after PAY-02, PAY-03, PAY-04. SND-05 after SND-01, SND-02, SND-03.

### Claude's Discretion
- Exact Go names: the neutral names for the D-03 shared types, the payment `settlementInfo` type, the EXT-04 predicate (research suggested `IsRetryableCreate`; pick a name that says "look it up before resubmitting"), and the internal payout core type.
- Method names on both services (mirror `ReceivesService`: `Submit`, `Get`, `GetBySequenceID`, `Accept`, `Deny`, `FailPendingLiquidity`, `List`).
- List params: whether `PaymentListParams` reuses `DateField` / `SortOrder` from `receives_list.go` (RCV-06 named them without a `Receive` prefix for this) — reuse is the default.
- File layout per operation (shared `payouts_*.go` core files vs `payments_*.go` / `sends_*.go`), within D-13 / D-14 and the 300-line limit.
- Where the EXT-04 example lives (godoc `Example` and/or one of the examples programs).
- Poll interval and timeout for D-10, and the probe's exact calls in D-12.
- `testdata/spec/` fixture slugs (from `.planning/research/spec/openapi/*.json` examples).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Scope and requirements
- `.planning/ROADMAP.md` § "Phase 4: Payments & Sends": goal, success criteria, research questions
- `.planning/REQUIREMENTS.md` § Payments (PAY-01..PAY-07), § Sends (SND-01..SND-05), EXT-04, and Out of Scope (built-in retries, auto-generated sequenceId)
- `.planning/PROJECT.md` "Key Decisions" and Constraints
- `.planning/phases/04-payments-sends/04-SANDBOX-PROBE.md`: observed sandbox behaviour from the D-12 probe (MUST read). It covers funding, the status flow, error codes, required fields beyond the spec, and the shared payout list.
- `.planning/research/spec/support-confirmations.md`: YellowCard-confirmed field rules for send `destination` / `sender` and receive `source` / `recipient` (MUST read; the basis of D-15).

### API spec snapshot (committed, fetched 2026-11-30)
- `.planning/research/spec/README.md` — index, sources and notes (identical payments/sends schemas, trailing slashes, custody route, missing payments reference pages)
- `.planning/research/spec/openapi/payments-*.json` — the only source for `/business/payments...` (no reference pages exist)
- `.planning/research/spec/openapi/sends-*.json`, `sends-submit-africa.json` (the D-01 request shape), `sends-custody-get.json` (the route SND-04 must not hit)
- `.planning/research/spec/reference/*.md` — send reference pages
- `.planning/research/spec/docs/sandbox-testing-api.md` (test accounts), `errors-api.md` / `error-codes.md` (`PaymentNotFound`, `PaymentInvalidState`), `disbursement-user-journey.md`, `events-api.md`, `kyc-metadata.md`, `payment-reasons-api.md`

### Contract decisions and audit
- `docs/CONTRACT-DECISIONS.md`: CD-2, CD-10, CD-13, CD-15, CD-17, CD-20, CD-24 (now settled, see Phase Boundary), CD-25, CD-28, CD-29, CD-37 (custody send lookup), CD-40, and the "Error codes" table
- `docs/GAP-REPORT.md` § Payments / Sends rows

### Conventions and prior phases
- `AGENTS.md`: architecture rules, naming grammar, code style, testing rules, Definition of Done
- `.planning/phases/03-receives-africa/03-CONTEXT.md`: Phase 3 decisions D-01..D-19 (the pattern this phase mirrors)
- `.planning/phases/01-audit-foundations/01-CONTEXT.md`: Phase 1 decisions
- `.planning/research/FEATURES.md` (DIF-07 retry-recovery note, payout rows), `.planning/research/PITFALLS.md`

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `receives.go`: `pathSegment(field, value)` (ID check + escape) and the bodyless-action pattern in `postReceiveAction`, the model for the payout core's action helper.
- `collection.go`: `CollectionSource`, `CollectionRecipient`, `CollectionMetaData` (to be renamed and shared per D-03), `ReceiveSettlementInfo`.
- `receives_submit.go`: `ReceiveSubmitParams.Validate()` and its helpers (amount xor, enum checks) — the pattern for `PaymentSubmitParams.Validate()`.
- `receives_list.go`: `DateField`, `SortOrder` and their constants, `ReceiveListParams.values()` (date formatting in UTC with milliseconds, only set filters sent).
- `enums.go`: `Status` including `StatusPendingApproval`, `StatusProcessing`, `StatusPendingLiquidity`, `StatusPendingProvider`, `StatusFailed`; `ChannelType*`, `AccountType*`.
- `errors.go`: `*APIError`, `*ValidationError`, `IsNotFound`, `IsInvalidState`.
- `fakeserver_test.go`: `newFakeServer(t, routes)`, `recorded()`, signature checking.
- `sandbox_test.go`: `sandboxClient(t)`, `requireSandboxWrite(t)`, `uniqueSequenceID(t)`; `sandbox/sandbox.go`: test accounts.
- `examples/receives/`: the pattern for `examples/payments` and `examples/sends`.

### Established Patterns
- Exact path constants per service; one file per operation with its own test; verbatim spec fixtures in `testdata/spec/<slug>.json`; each job adds its own README line and CHANGELOG `[Unreleased]` entry.
- Sandbox results recorded in `docs/CONTRACT-DECISIONS.md` via a rework round after the user reports the run.

### Integration Points
- `yellowcard.go`: `Client` gains `Payments` and `Sends` fields, wired in `New()` (PAY-01).
- `collection.go` + Phase 3 tests + README § Receives: touched by the D-03 rename in PAY-01.
- `client.go` transport errors: the EXT-04 predicate classifies errors returned from `do()` (wrapped `yellowcard: http: %w` errors and `*APIError`).

</code_context>

<specifics>
## Specific Ideas

- The user prefers learning sandbox facts **before** planning (D-12) rather than discovering them mid-phase as in Phase 3.
- Correctness over coverage for money movement: the recovery helper deliberately does the minimum, and anything ambiguous is treated as "look it up first".

</specifics>

<deferred>
## Deferred Ideas

- **Receive validation gap (Phase 3 follow-up):** per the support confirmations, receive `source.networkId` is required for every account type, and `recipient` KYC follows the same `customerType` rules as the send `sender`. Phase 3 requires `networkId` only for momo and checks no recipient KYC. This is not in Phase 4 scope (no Phase 3 code changes beyond D-03's rename). Candidate home: EXT-05, or a small follow-up job.
- **Nigeria rules:** `additionalIdType` required, and retail `additionalIdType` must be `BVN`. These belong to EXT-05.
- **Custody sends:** `senderDetails`, the mandatory `endUserId` and the 3-hour deposit expiry go to the custody phase (CD-39).
- Other items already owned elsewhere: generic LatAm/Asia/USD submit fields → NXT-09, list iterators → EXT-03, PII masking → REL-03.

</deferred>

---

*Phase: 04-payments-sends*
*Context gathered: 2026-11-30*
