# Phase 4: Payments & Sends - Research

**Researched:** 2026-11-30
**Domain:** Go SDK payout lifecycle (YellowCard `/business/payments...` and `/business/send...`), local validation, create-call recovery
**Confidence:** HIGH (spec snapshot read directly, sandbox probe already run, transport error behaviour probed on go1.27.3)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Carried forward (not re-decided)
- Phase 1 D-01..D-05 code style (minimum code, files under 300 lines, one-thing functions, explicit errors), as written in `AGENTS.md`.
- Payout responses carry an undocumented `apiKey`: `Payment` never models it, and no test or example logs a raw response (`support-confirmations.md`).
- Phase 3 D-01 / D-03 pattern: the response type models **every documented field**; money is `Amount`, time is `Timestamp`, `status` is the open-set `Status`; `metaData` is a typed struct with only `isHighVolume` and `multisigEnabled`. D-04: no PII masking until REL-03.
- Phase 3 D-05 / D-06 / D-08 validation pattern: the submit schema's `required` list plus amount **xor** localAmount; `sequenceId` non-empty only; public `Validate()` returning `errors.Join` of `*ValidationError` with JSON dotted paths; `Submit` sends nothing on failure; ID-taking methods reject empty, `.` and `..` IDs before building a path (`pathSegment`).
- Phase 3 D-09 / D-12 sandbox pattern: every endpoint requirement gets an opt-in sandbox test (`YC_SANDBOX=1`, mutating ones also `YC_SANDBOX_WRITE=1`), run **by the user** at a per-requirement human checkpoint; agents never read `.env.test`. Each observed result is written into `docs/CONTRACT-DECISIONS.md`.
- Phase 3 D-13 / D-14 plan shape: one plan per requirement, each a factory job; per-operation files with their own `_test.go` so parallel jobs don't edit the same file.
- `docs/CONTRACT-DECISIONS.md`: CD-2 (bodyless POST, sandbox-verified), CD-10 (lowercase open-set status), CD-13 (`startAt` is a 0-based item offset, sandbox-verified by RCV-06), CD-15 (`IsNotFound` = any 404; `IsInvalidState` = `PaymentInvalidState`), CD-17 / CD-20 (exact path constants; `/business/payments/` and `/business/sends/` keep their trailing slash; no `/v2`), CD-28 (Africa only), CD-29 (list sends only the dates the caller sets; godoc documents the 24-hour default window and the both-dates rule).

#### Payment and Send types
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

#### Retry-recovery helper (EXT-04)
- **D-06:** **Predicate + README recipe only.** One exported function reports that a create call may have reached the server; the README recipe then calls `GetBySequenceID` and resubmits with the same `sequenceId` only on `IsNotFound`. No lookup helper, no `Recover` methods, no retries anywhere in the SDK.
- **D-07:** "May have reached the server" = client timeouts, `context.DeadlineExceeded` / `context.Canceled` during the call, connection reset / unexpected EOF after the request was written, and any `*APIError` with status 5xx. Any 4xx (including 429) is **not** ambiguous: the request was rejected.
- **D-16 (amends D-06):** The recipe is **lag-aware**. A `GetBySequenceID` miss (`IsNotFound`: 404, `PaymentNotFound` or `CollectionNotFoundError`, sandbox-verified in `04-SANDBOX-PROBE.md`) is treated as "safe to resubmit" only after the caller has retried the lookup a few times with a short delay, because a lookup straight after create can miss (read-after-write lag, `support-confirmations.md`). The recipe shows that loop with the same `sequenceId`. The SDK itself still never retries or polls (D-06). Delay and attempt count: planner's discretion, documented in the README.
- **D-08:** The predicate and recipe cover **every create call**: `Payments.Submit`, `Sends.Submit` and `Receives.Submit`. No Phase 3 code changes; the recipe mentions all three.

#### Sandbox and funding
- **D-09:** The accept sandbox test passes when `Accept` returns a status past `pending_approval` (`processing`, `pending_liquidity`, `pending_provider` or `complete`). `complete` is not required. The observed post-accept status is recorded in `docs/CONTRACT-DECISIONS.md`.
- **D-10:** `FailPendingLiquidity` is proven by: submit + accept, poll `Get` briefly until `pending_liquidity` or `pending_provider`, call fail, assert `failed`. If the payout never parks (for example a funded sandbox that completes), the test calls `t.Skip` with a clear message. The test also asserts `IsInvalidState` when failing a fresh `pending_approval` payout, so the error path is always covered.
- **D-11:** Sandbox tests use the documented test accounts from the `sandbox` package (`SuccessBankAccount`, `SuccessMomoNumber`). The not-found probe records which code the API sends (documented: `PaymentNotFound`, 404).
- **D-12:** **Probe before planning.** Before `/gsd-plan-phase 4`, the user runs a throwaway probe (built on `Client.Do`, not committed) against the sandbox: submit + get + accept a send and a payment, poll status for a short while, get a random ID, and a list call without dates. Its output is saved as `.planning/phases/04-payments-sends/04-SANDBOX-PROBE.md`; the researcher and planner treat it as observed fact (funding behaviour, post-accept status, not-found code, list default window).

#### Job split and order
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

### Deferred Ideas (OUT OF SCOPE)
- **Receive validation gap (Phase 3 follow-up):** per the support confirmations, receive `source.networkId` is required for every account type, and `recipient` KYC follows the same `customerType` rules as the send `sender`. Phase 3 requires `networkId` only for momo and checks no recipient KYC. This is not in Phase 4 scope (no Phase 3 code changes beyond D-03's rename). Candidate home: EXT-05, or a small follow-up job.
- **Nigeria rules:** `additionalIdType` required, and retail `additionalIdType` must be `BVN`. These belong to EXT-05.
- **Custody sends:** `senderDetails`, the mandatory `endUserId` and the 3-hour deposit expiry go to the custody phase (CD-39).
- Other items already owned elsewhere: generic LatAm/Asia/USD submit fields → NXT-09, list iterators → EXT-03, PII masking → REL-03.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| PAY-01 | `Payment` type with every documented field; internal payout core shared by `Payments` and `Sends`, parameterised by base path | §"Payment field inventory" (41 fields, verified identical across all 14 payout operations); §Pattern 1 (core); Pitfalls 1, 2, 3 (rename fallout) |
| PAY-02 | Submit payment (`POST /business/payments`), required `sequenceId`, local validation | §Pattern 2 (request type + Validate rule table, D-15/D-05); fixture `submit-send-africa.json`; Pitfall 6 |
| PAY-03 | Get by ID / sequence ID, 404 → `IsNotFound` | Probe: `404 PaymentNotFound` on both routes; existing `IsNotFound` is status-based (errors.go:81-83) |
| PAY-04 | Accept / deny → updated `*Payment` | Probe: accept returns `process`, accept works while still `created`, deny returns `denied`; Pitfall 4 |
| PAY-05 | Fail a payment stuck in `pending_liquidity` / `pending_provider` | Probe: funded sandbox never parks; `400 PaymentInvalidState` on a `created` payout; D-10 skip path; Pitfall 5 |
| PAY-06 | List payments with date/paging/sort, `payments` envelope, godoc 24h window + both-dates rule | Spec list params verified identical to receives; Pattern 3 (reuse `DateField`/`SortOrder`); probe: sends list includes payments |
| PAY-07 | `examples/payments` runnable against sandbox | §Pattern 6 (example shape, network lookup) |
| SND-01 | Submit send (`POST /business/send`), same validation, returns `*Payment` | Same request/response schemas (verified); thin wrapper over core submit |
| SND-02 | Get send by ID / sequence ID | Paths `/business/send/{id}`, `/business/send/sequence-id/{id}` (singular `send`) |
| SND-03 | Accept / deny / fail a send | Bodyless POSTs under `/business/send/{id}/...` (CD-2) |
| SND-04 | List sends at `GET /business/sends/` (trailing slash), never the custody `GET /business/sends/{id}` | Exact constant + fake-server exact-route test; Pitfall 7 |
| SND-05 | `examples/sends` runnable against sandbox | Same as PAY-07 |
| EXT-04 | Retry-recovery predicate + README recipe; SDK never retries | §Pattern 4 (predicate verified against real go1.27.3 transport failures); §Pattern 5 (lag-aware recipe); Open Question 1 |
</phase_requirements>

## Project Constraints (from CLAUDE.md / AGENTS.md)

- Go floor `go 1.26` (go.mod), dev toolchain go1.27.3. Stdlib + `github.com/shopspring/decimal` v1.6.0 only. No new runtime dependency. [VERIFIED: go.mod]
- Single flat package `yellowcard`; services hold `client *httpClient`; services are the only layer that knows paths. Paths are exact constants including trailing slashes; segments go through `url.PathEscape` via `pathSegment`; queries built with `url.Values`.
- Every network method takes `ctx context.Context` first. Return `*APIError` for non-2xx, `*ValidationError` for local validation; wrap other errors with `yellowcard:` prefix and `%w`. Never panic.
- Money is `Amount`; optional amounts `*Amount` with `omitempty`; never `omitzero` on `Amount`; never set decimal globals. Times are `Timestamp`. Enums are open-set string types with type-prefixed constants.
- The SDK never retries, never auto-generates `sequenceId`, never caches, never logs. Do not set `Idempotency-Key` / `X-Idempotency-Key` headers (Go would treat the POST as replayable; see Pitfall 9).
- Naming: `<Resource><Action>Params`, responses singular nouns, initialisms `ID`/`URL`/`API`, enum constants prefixed with their type. Custody types use the `Custody` prefix.
- Files under 300 lines; one-thing functions; no commented-out code; imports grouped stdlib / external / internal.
- Testing rules: no round-trip tests (fixtures are verbatim spec or sandbox-recorded JSON); request bodies asserted as `map[string]any`; exact method + path; every request signature verified by `refSign`; every endpoint requirement has an opt-in sandbox test; mutation check (flipping a JSON tag or path segment must fail a test); credentials/PII must not appear in `%v`/`%+v`/`%#v`. New test helper names must be unique in package `yellowcard`.
- Definition of Done: godoc, spec-fixture offline test through the fake server, a passing sandbox test (or a CD-recorded reason), build/vet/test green, a `CHANGELOG.md` `[Unreleased]` entry.
- Git: never add `Co-Authored-By` or AI-attribution trailers; never commit `.env.test`; never push. Factory job branches never edit `.planning/`.
- Agents never read `.env.test`; sandbox tests are run by the user at a `checkpoint:human-verify`.

## Summary

Phase 4 is a structural copy of Phase 3 (Receives) with three new elements: a shared internal payout core used by two services (`/business/payments...` and `/business/send...`), a stricter `Validate()` (D-15 server-confirmed KYC and destination rules), and an exported "look it up before resubmitting" predicate plus a lag-aware README recipe (EXT-04). The spec snapshot confirms the D-02 premise exactly: all seven payments operations and all seven send operations share one 41-field response schema (submit 201, get, get-by-sequence-id, accept, deny, fail-pending-liquidity, list items), and the list query parameters are the same seven as `ReceiveListParams`. The `destination` and `sender` response objects match the existing `CollectionSource` (38 fields, no differences) and `CollectionRecipient` (plus `verifiableCredentials`), confirming D-03.

The sandbox probe settles the research questions: the sandbox USD balance is funded (~70,874) and payouts complete in 5–15 s, so `pending_liquidity` / `pending_provider` are unreachable and the D-10 success path will `t.Skip` (record in a CD entry). Not-found is `404 PaymentNotFound` on both routes (status-based `IsNotFound` covers it); fail on a `created` payout is `400 PaymentInvalidState`. `Accept` returns status `process` (not in D-09's parenthetical list; the test must accept it, see Pitfall 4). The approval window is 600 s in the spec's own submit example (`createdAt 15:35:24.310Z`, `expiresAt 15:45:24.309Z`) and "5m (10m in sandbox)" in `events-api.md`; sandbox tests accept within seconds, so expiry is not a timing risk. The 24-hour default list window was not boundary-tested, but payouts created minutes earlier appear without dates, and the sends list also returns payouts created through `/business/payments`.

The EXT-04 predicate was probed against the real SDK transport on go1.27.3: client timeouts wrap `context.DeadlineExceeded`, a server FIN after reading the request surfaces as `io.EOF`, an RST as `*net.OpError{Op:"read"}` wrapping `ECONNRESET`, a truncated 2xx body as `io.ErrUnexpectedEOF`, and dial/DNS failures as `*net.OpError{Op:"dial"}`. A D-07-faithful predicate classifies all of these correctly. One gap remains for user confirmation: a 2xx response whose body fails to decode returns a plain `yellowcard: decode response: ...` error that D-07 does not cover, although the payout was certainly created (Open Question 1).

**Primary recommendation:** Build PAY-01 as `payment.go` (type) + `payouts.go` (paths, `payoutCore`, `PaymentsService`/`SendsService`, bodyless-action helper) + shared detail types, and put each later operation's core method and public method in its own `payments_<op>.go` / `sends_<op>.go` file so parallel jobs never edit the same file. Give PAY-01 a `Client.Do`-based sandbox payout body helper so PAY-03..PAY-06 sandbox tests do not wait for PAY-02.

## Architectural Responsibility Map

This is a library; the "tiers" are SDK layers.

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Payout paths and operations (submit/get/accept/deny/fail/list) | Internal payout core (`payoutCore`) | Public services `PaymentsService`, `SendsService` | D-13: one implementation parameterised by base path; services own godoc and the public surface |
| Request validation (required, xor, KYC, enums) | Request type `PaymentSubmitParams.Validate` | Core `submit` calls it before any I/O | Phase 3 D-05/D-08 pattern; Submit sends nothing on failure |
| Path-segment safety | `pathSegment` (receives.go) | — | Reuse; rejects `""`, `.`, `..`, escapes others |
| Signing, transport, size cap, `*APIError` | `httpClient.do` (client.go) | — | Shared transport; unchanged by this phase (unless Open Question 1 is accepted) |
| Error classification (`IsNotFound`, `IsInvalidState`, new EXT-04 predicate) | errors.go / new recovery.go | — | Predicates inspect returned errors only; never retry |
| Retry policy / lookup loop | Caller (README recipe) | — | D-06: the SDK never retries or polls |
| Response decoding of every documented field | `Payment` + shared detail types | `Amount`, `Timestamp`, open-set enums | Phase 3 D-01/D-03 pattern |
| Sandbox evidence | Opt-in tests (`sandbox_test.go` gate) | `docs/CONTRACT-DECISIONS.md` | Run by the user; results recorded in CD rows |

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go stdlib (`net/http`, `encoding/json`, `errors`, `context`, `net`, `io`, `syscall`) | go1.26 floor, go1.27.3 local | Transport, JSON, error classification | Project constraint: stdlib only [VERIFIED: go.mod, `go version`] |
| `github.com/shopspring/decimal` | v1.6.0 (already required) | Backs `Amount` | Already the one allowed dependency [VERIFIED: go.mod] |

### Supporting
None. No new packages.

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `errors.Is(err, syscall.ECONNRESET)` alone | `*net.OpError` with `Op != "dial"` (recommended in addition) | `OpError.Op` is portable across OSes; `ECONNRESET` matching on Windows is unverified [ASSUMED] |
| Embedding the core in each service | A named unexported field (`core payoutCore`) | Embedding an unexported type would still promote any exported method; a named field keeps the core invisible and each public method explicitly documented |

**Installation:** none.

## Package Legitimacy Audit

This phase installs no external packages. `shopspring/decimal` v1.6.0 is already in `go.mod` and was approved in Phase 1.

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| (none new) | — | — | — | — | — | — |

**Packages removed due to [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

## Spec Facts the Planner Needs

### Paths (all verified in `.planning/research/spec/openapi/*.json` and `README.md` of the snapshot)

| Operation | Payments | Sends | Notes |
|-----------|----------|-------|-------|
| Submit | `POST /business/payments` | `POST /business/send` | 201 |
| Get | `GET /business/payments/{id}` | `GET /business/send/{id}` | 200, 404 |
| Get by sequence ID | `GET /business/payments/sequence-id/{id}` | `GET /business/send/sequence-id/{id}` | singular `send`; 200, 404 |
| Accept | `POST /business/payments/{id}/accept` | `POST /business/send/{id}/accept` | no requestBody, 200 |
| Deny | `POST /business/payments/{id}/deny` | `POST /business/send/{id}/deny` | no requestBody, 200 |
| Fail pending liquidity | `POST /business/payments/{id}/fail-pending-liquidity` | `POST /business/send/{id}/fail-pending-liquidity` | no requestBody, 200 |
| List | `GET /business/payments/` | `GET /business/sends/` | trailing slash, plural `sends`; envelope `{"payments": [...]}` for both |
| (NOT this phase) Custody get | — | `GET /business/sends/{id}` | `getCustodySend`, different resource (CD-37) |

[VERIFIED: spec snapshot, payments-*.json / sends-*.json, schemas compared programmatically: payments vs sends get, accept, fail, list and all three submit 201 schemas are equal]

Recommended constants (pattern of receives.go:11-15, which reads verbatim `pathReceive = "/business/receive"`, `pathReceiveSequenceID = "/business/receive/sequence-id/"`, `pathReceives = "/business/receives/"` [VERIFIED: receives.go:11-15]):

```go
const (
	pathPayments           = "/business/payments"
	pathPaymentsSequenceID = "/business/payments/sequence-id/"
	pathPaymentsList       = "/business/payments/"
	pathSend               = "/business/send"
	pathSendSequenceID     = "/business/send/sequence-id/"
	pathSends              = "/business/sends/"
)
```

### Payment field inventory (41 top-level fields; one schema for every payout response)

| JSON key | Go field / type | Note |
|----------|-----------------|------|
| `id`, `channelId`, `partnerId`, `currency`, `country`, `sequenceId`, `sessionId`, `fiatWallet`, `customerUID`, `purposeOfRemittance`, `identificationType`, `identificationNumber`, `cuit`, `generatedDocumentId` | `string` (`ID`, `ChannelID`, `PartnerID`, `SessionID`, `CustomerUID`, `GeneratedDocumentID`, ...) | The 4 generic fields are in the response even though D-01 drops them from the request |
| `channelType` | `ChannelType` | response enum includes `p2p`, `eft`, `card`, ... (open set) |
| `amount`, `convertedAmount`, `rate`, `serviceFeeAmountUSD`, `serviceFeeAmountLocal`, `networkFeeAmountUSD`, `networkFeeAmountLocal`, `partnerFeeAmountUSD`, `partnerFeeAmountLocal`, `totalCryptoReceived`, `fiatReceived` | `Amount` | 11 amounts |
| `sender` | shared `CollectionRecipient` renamed (14 fields incl. new `verifiableCredentials`, `alias`) | `verifiableCredentials`: object, `additionalProperties: true`, no example → `json.RawMessage` (same as `ReceiveRecipient`) |
| `destination` | shared `CollectionSource` renamed (38 fields, exact match) | `accountType` is `AccountType` |
| `reason` | `string` or a new open-set `PaymentReason` (discretion) | enum `gift, bills, groceries, travel, health, entertainment, housing, school-fees, other` |
| `createdAt`, `updatedAt`, `expiresAt` | `Timestamp` | ISO date-time (CD-8) |
| `status` | `Status` | 30-value enum, identical to existing constants |
| `forceAccept`, `directSettlement`, `fiatSettlement`, `documentRequired` | `bool` | examples are `false` |
| `settlementInfo` | new `PaymentSettlementInfo` (value type, documented) | 21 fields, see below |
| `errorCode` | `string` (match `Collection.ErrorCode`) | enum EXPIRED, INVALID_RECIPIENT, ..., POSSIBLE_DUPLICATE, ... SERVICE_UNAVAILABLE |
| `metaData` | shared `CollectionMetaData` renamed | `isHighVolume`, `multisigEnabled` |
| `documentSource` | `string` | enum `GENERATED`, `PARTNER_UPLOADED` (open set; no constants needed) |

`PaymentSettlementInfo` (21): `senderAddress` string, `senderAddresses` []string, `refundAddress` string, `walletAddress` string, `cryptoCurrency` string (enum USDT, USDC, PYUSD, RLUSD, EURC, ETH), `cryptoNetwork` string (enum TRC20 ... APTOS), `cryptoAmount` Amount, `cryptoUSDRate` Amount, `originalQuoteUSD` Amount, `originalQuoteCrypto` Amount, `expiresAt` Timestamp, `transactionHash` string, `transactionHashes` []string, `refundTransactionHash` string, `refundSettlementId` string, `refundStatus` string, `lnInvoice` string, `cryptoLocalRate` Amount, `sourceVaultId` string, `refundToSourceAddress` bool, `refundWalletTag` string. [VERIFIED: sends-get.json 200 schema, read via python this session]

Properties without a non-zero example (must be allow-listed in the "every leaf non-zero" walker, and keys without any example cannot appear in a no-invention fixture): `sender.verifiableCredentials`, `settlementInfo.senderAddresses`, `settlementInfo.transactionHashes`, `settlementInfo.refundTransactionHash`, `settlementInfo.lnInvoice`, `settlementInfo.refundWalletTag`, `generatedDocumentId` (no example); `forceAccept`, `directSettlement`, `fiatSettlement`, `documentRequired`, `metaData.isHighVolume`, `metaData.multisigEnabled` (example `false`). [VERIFIED: sends-get.json]

The model never has an `apiKey` field (carried-forward decision).

### Africa request shape (D-01), from `sends-submit-africa.json`

- Top-level: `sender`, `destination`, `channelType` (enum bank, momo), `sequenceId`, `amount` (USD, >0), `localAmount` (>0), `reason` (enum above), `currency`, `country`, `customerType` (enum retail, institution, **default retail**), `forceAccept`, `customerUID`.
- Spec `required`: `sender`, `destination`, `sequenceId`, `reason`, `channelType`, `country`, `currency`; `x-one-of: [amount, localAmount]`.
- `sender` (12): `name`, `country`, `phone`, `address`, `dob` (MM/DD/YYYY), `email`, `idNumber`, `idType`, `additionalIdType`, `additionalIdNumber`, `businessName`, `businessId`; no `required` list.
- `destination` (5): `accountName`, `accountNumber`, `accountType` (enum bank, momo), `accountBank`, `networkId`; no `required` list.
[VERIFIED: sends-submit-africa.json, read via python this session]

Note: unlike receives, `customerType` and `customerUID` are **not** in the spec `required` list, and `reason` **is**. `customerType` must therefore be `omitempty` so "unset" reaches the server as absent (the sandbox treats it as retail, probe).

### Fixtures available (verbatim)

| Fixture slug (recommended) | Source | Content |
|----------------------------|--------|---------|
| `submit-send-africa.json` | sends-submit-africa.json 201 `examples.southAfrica.value` | ZA payout, `status: created`, `expiresAt` 600 s after `createdAt`, `settlementInfo: {}` |
| `get-send.json`, `get-send-by-sequence-id.json`, `accept-send.json`, `deny-send.json`, `fail-pending-liquidity-send.json` | each op's 200 `schema.example` | identical 22-key object (`id` `ba7d68a4-9fab-51f7-b56c-985d335bd709`, `status: complete`, `sequenceId` `INV-2026-00042`) |
| `list-sends.json` | `{"payments": [<items.example>]}` assembled like Phase 3 `list-receives.json` | list 200 has no envelope example |
| `get-send-properties.json` | assembled from every per-property `example`, nested, nothing invented | for the "decodes every documented property" test |
| `send-not-found.json` | 404 schema example `{"code":"NotFoundError","message":"resource not found"}` | sandbox actually sends `PaymentNotFound`; `IsNotFound` is status-based so either works |
| `send-invalid-state.json` | `errors-api.md` PaymentInvalidState row, as Phase 3 `receive-invalid-state.json` | `{"code":"PaymentInvalidState","message":"Payment is in an invalid state for the requested operation"}` |

The payments paths have no reference pages, and their examples are byte-identical to the send ones, so the payments tests reuse the send-slug fixtures (record this in the plan; the first PAY job that needs a fixture creates it, its SND twin reuses it). [VERIFIED: schema equality check; `.planning/research/spec/README.md` "No `/reference/*.md` page exists for the `/business/payments...` paths"]

## Architecture Patterns

### System Architecture Diagram

```
caller code
   │  client.Payments.Submit(ctx, PaymentSubmitParams)        client.Sends.Submit(...)
   ▼                                                           ▼
PaymentsService ──(core: base=/business/payments)──┐   SendsService ──(core: base=/business/send, list=/business/sends/)
                                                   ▼                         │
                                   payoutCore.submit / get / getBySequenceID / action / list
                                                   │
          ┌──── submit: params.Validate() ── fail ─┴─► joined *ValidationError, no request
          │                ok
          ▼
   pathSegment(id) for ID methods ── "", ".", ".." ─► *ValidationError, no request
          │
          ▼
   httpClient.do: json.Marshal once ─► sign(ts, escaped path, method, body hash if body) ─► http.Client.Do
          │                                                     │
          │                         transport error ◄───────────┤  (timeout, EOF, reset, dial failure)
          │                                                     ▼
          │                         status ≥ 300 ─► *APIError{StatusCode, Code, Message}
          ▼
   2xx ─► json.Unmarshal into *Payment / {"payments": []Payment}
          │
          ▼
caller: on error ─► ShouldLookUpBeforeResubmit(err)? ── yes ─► README recipe: GetBySequenceID loop (fresh ctx)
                                                    └─ no  ─► request rejected (4xx / local validation)
```

### Recommended File Layout (one owner job per file)

```
payment.go                    # PAY-01: Payment, PaymentSettlementInfo (+ PaymentReason if chosen)
payment_test.go               # PAY-01: every-documented-property + verbatim decode tests
payouts.go                    # PAY-01: path constants, payoutCore, PaymentsService, SendsService, postAction helper
payouts_test.go               # PAY-01: wiring, bodyless action through fake server, sandbox payout body/network helpers
details.go (or keep in collection.go)  # PAY-01: renamed shared types (D-03)
collection.go, collection_test.go, collection_walk_test.go, CHANGELOG.md   # PAY-01: rename fallout
payment_submit_params.go (+_test)      # PAY-02: PaymentSubmitParams, PaymentSender, PaymentDestination, Validate
payments_submit.go (+_test)            # PAY-02: core.submit + Payments.Submit
payments_lookup.go (+_test)            # PAY-03: core.get/getBySequenceID + Payments.Get/GetBySequenceID
payments_accept_deny.go (+_test)       # PAY-04: Payments.Accept/Deny
payments_fail.go (+_test)              # PAY-05: Payments.FailPendingLiquidity
payments_list.go (+_test)              # PAY-06: PaymentListParams, core.list, Payments.List
sends_submit.go / sends_lookup.go / sends_actions.go / sends_list.go (+_test)  # SND-01..04 public wrappers only
recovery.go (+_test)                   # EXT-04: predicate (+ optional example_recovery_test.go)
examples/payments/main.go, examples/sends/main.go   # PAY-07, SND-05
```

Go allows methods of one type across files, so `payoutCore` methods live in the file of the job that adds them, which keeps D-13's "each later job adds one operation to the core" free of same-file edits (Phase 3 D-13/D-14). Expected sizes stay well under 300 lines (largest: `payment_submit_params.go` ≈ 200 lines).

### Pattern 1: Payout core shared by two services (PAY-01)

**What:** one unexported struct with the client and the three path roots; services hold it in a named field.
```go
// Source: pattern of receives.go:21 and receives.go:38-48 (postReceiveAction)
type payoutCore struct {
	client         *httpClient
	basePath       string // POST basePath; GET/POST basePath/{id}[/{action}]
	sequenceIDPath string // GET sequenceIDPath{segment}
	listPath       string // GET listPath[?query]
}

// PaymentsService covers ... /business/payments ...
type PaymentsService struct{ core payoutCore }

// SendsService covers ... /business/send ... list at /business/sends/ ...
type SendsService struct{ core payoutCore }

// postAction sends the bodyless POST basePath/{id}/{action} (CD-2).
func (c payoutCore) postAction(ctx context.Context, id, action string) (*Payment, error) {
	segment, err := pathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var payment Payment
	if err := c.client.post(ctx, c.basePath+"/"+segment+"/"+action, nil, &payment); err != nil {
		return nil, err
	}
	return &payment, nil
}
```
Wiring in `New()` (yellowcard.go:59-63 currently reads `hc := newHTTPClient(apiKey, secretKey, cfg)`, `c := &Client{http: hc}`, `c.ReferenceData = &ReferenceDataService{client: hc}`, `c.Receives = &ReceivesService{client: hc}` [VERIFIED: yellowcard.go:59-62]):
```go
c.Payments = &PaymentsService{core: payoutCore{client: hc, basePath: pathPayments, sequenceIDPath: pathPaymentsSequenceID, listPath: pathPaymentsList}}
c.Sends = &SendsService{core: payoutCore{client: hc, basePath: pathSend, sequenceIDPath: pathSendSequenceID, listPath: pathSends}}
```
`postAction` must have a caller in PAY-01 only through a test (as Phase 3 tested `postReceiveAction` directly in receives_test.go); `go vet` does not flag unused unexported methods.

### Pattern 2: Request type and Validate (PAY-02, reused by SND-01)

```go
// PaymentSubmitParams is the Africa-shape body of POST /business/payments and POST /business/send (D-01, CD-28).
type PaymentSubmitParams struct {
	SequenceID   string             `json:"sequenceId"`
	ChannelType  ChannelType        `json:"channelType"`
	Country      string             `json:"country"`
	Currency     string             `json:"currency"`
	Amount       *Amount            `json:"amount,omitempty"`
	LocalAmount  *Amount            `json:"localAmount,omitempty"`
	Reason       string             `json:"reason"`                 // or PaymentReason
	CustomerType CustomerType       `json:"customerType,omitempty"` // unset = retail on the server
	CustomerUID  string             `json:"customerUID,omitempty"`
	ForceAccept  bool               `json:"forceAccept,omitempty"`
	Sender       PaymentSender      `json:"sender"`
	Destination  PaymentDestination `json:"destination"`
}
```
`PaymentSender`: the 12 sender fields, all `omitempty`, `DateOfBirth` with tag `dob` (as `ReceiveRecipient`). `PaymentDestination`: `AccountName`, `AccountNumber`, `AccountType AccountType`, `NetworkID` always sent; `AccountBank` `omitempty`.

Validate rule table (every violation joined, Field = JSON dotted path):

| Rule | Fields | Source |
|------|--------|--------|
| non-empty | `sequenceId`, `reason`, `country`, `currency` | spec `required` |
| enum bank/momo, empty = "is required" | `channelType`, `destination.accountType` | spec required + D-05 (reuse `enumViolations`, receives_submit.go:143-155) |
| exactly one of | `amount` / `localAmount` | spec `x-one-of` |
| non-empty | `destination.accountNumber`, `destination.accountName`, `destination.networkId` | D-15 |
| `customerType` "" or `retail` → non-empty | `sender.name`, `sender.country`, `sender.phone`, `sender.address`, `sender.dob`, `sender.email`, `sender.idType`, `sender.idNumber` | D-15 |
| `customerType` `institution` → non-empty | `sender.businessId`, `sender.businessName`, `sender.email` | D-15 |
| not checked | NG `additionalIdType`/BVN, amount > 0, corridor rules | EXT-05 / Phase 3 parity |

`enumViolations` is generic and exported-package-private in receives_submit.go: `func enumViolations[T ~string](field string, value T, allowed ...T) []error` reports `""` as `"is required"` and an unknown value as `"must be one of bank, momo"` [VERIFIED: receives_submit.go:143-155]. Reuse it; do not copy it.

### Pattern 3: List (PAY-06, SND-04)

`PaymentListParams` has the seven fields of `ReceiveListParams` (`StartDate`, `EndDate`, `StartAt`, `PerPage`, `RangeBy DateField`, `SortBy DateField`, `OrderBy SortOrder`) [VERIFIED: receives_list.go:32-53]. The spec query set for both payout lists is identical: `startDate`, `endDate` (date-time), `startAt` (min 0), `perPage` (min 0), `rangeBy`/`sortBy` (`createdAt`, `updatedAt`), `orderBy` (`asc`, `desc`) [VERIFIED: payments-list.json, sends-list.json]. Reuse `DateField` (`DateFieldCreatedAt = "createdAt"`, `DateFieldUpdatedAt = "updatedAt"`) and `SortOrder` (`SortOrderAsc = "asc"`, `SortOrderDesc = "desc"`) [VERIFIED: receives_list.go:13-28].

To avoid duplicating `values()` without editing Phase 3 code, `PaymentListParams` can be declared with exactly the same field names and types and convert: `func (p PaymentListParams) values() url.Values { return ReceiveListParams(p).values() }` (struct conversion ignores tags; fields must match in name, type and order) [ASSUMED: Go spec conversion rule from training; compile-check in the job]. If the planner prefers independence, copy the 25-line `values()`.

```go
func (c payoutCore) list(ctx context.Context, params PaymentListParams) ([]Payment, error) {
	path := c.listPath
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Payments []Payment `json:"payments"`
	}
	if err := c.client.get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Payments, nil
}
```

### Pattern 4: EXT-04 predicate (verified against real transport failures)

Recommended name: `ShouldLookUpBeforeResubmit(err error) bool` (reads as the action the caller must take; discretion).

```go
// Source: probe in this research session (go1.27.3, SDK transport through httptest)
func ShouldLookUpBeforeResubmit(err error) bool {
	if err == nil {
		return false
	}
	if apiErr, ok := errors.AsType[*APIError](err); ok {
		return apiErr.StatusCode >= 500 // any 4xx, 429 included, was rejected (D-07)
	}
	return isTimeoutOrCancel(err) || isConnectionLost(err)
}

func isTimeoutOrCancel(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	netErr, ok := errors.AsType[net.Error](err)
	return ok && netErr.Timeout()
}

// isConnectionLost reports a connection that failed after it was established,
// so the request may have been written. Dial and DNS failures are excluded.
func isConnectionLost(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) {
		return true
	}
	opErr, ok := errors.AsType[*net.OpError](err)
	return ok && opErr.Op != "dial"
}
```

Probe output (real SDK `Client.Do` POST through httptest servers, go1.27.3), `lookUp` = the function above:

```
client.Timeout               lookUp=true  err="yellowcard: http: Post \"http://127.0.0.1:49434/business/send\": context deadline exceeded (Client.Timeout exceeded while awaiting headers)"
ctx deadline                 lookUp=true  err="... context deadline exceeded"
ctx cancel                   lookUp=true  err="... context canceled"
close after read (FIN)       lookUp=true  err="... Post \"http://127.0.0.1:49442/business/send\": EOF"
reset after read (RST)       lookUp=true  err="... read tcp 127.0.0.1:49445->127.0.0.1:49444: read: connection reset by peer"
partial 201 body             lookUp=true  err="yellowcard: read response: unexpected EOF"
201 undecodable body         lookUp=false err="yellowcard: decode response: invalid character '<' looking for beginning of value"
connection refused           lookUp=false err="... dial tcp 127.0.0.1:49450: connect: connection refused"
503                          lookUp=true  err="yellowcard: POST /business/send: HTTP 503 InternalServerError: x"
dns failure                  lookUp=false err="... dial tcp: lookup nonexistent.invalid: no such host"
```
Facts from the same probe: a client `Timeout` satisfies `errors.Is(err, context.DeadlineExceeded)` on go1.27.3; a FIN is a bare `io.EOF` (no `*net.OpError`); an RST is `*net.OpError{Op:"read"}` and `ECONNRESET`; refused and DNS are `*net.OpError{Op:"dial"}`; every `*url.Error` implements `net.Error`, so "is a net.Error" alone must never be the test. [VERIFIED: local probe, output pasted]

`errors.AsType` is already used in errors.go:108 and 114 (`apiErr, ok := errors.AsType[*APIError](err)`) [VERIFIED: errors.go:106-116]; it accepts the interface type `net.Error` (compiled and vetted in the probe).

Offline tests for the predicate: (a) a table of constructed errors (wrapped `context.DeadlineExceeded`, `&net.OpError{Op: "read"}`, `&net.OpError{Op: "dial"}`, `io.EOF`, `&APIError{StatusCode: 500/503/429/404/400}`, a joined `*ValidationError`, nil); (b) end-to-end cases through the real transport with hijacking httptest servers (FIN, RST via `SetLinger(0)`, client timeout, closed server). These servers do not verify signatures, which is fine because they test transport failures, not request shape (client_test.go already has non-fakeServer transport tests).

### Pattern 5: Lag-aware README recipe (EXT-04, D-16)

```go
payment, err := client.Payments.Submit(ctx, params)
if yellowcard.ShouldLookUpBeforeResubmit(err) {
	// The first request may have created the payout. Use a fresh context:
	// ctx may be the one that just expired.
	lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()
	payment, err = findBySequenceID(lookupCtx, client, params.SequenceID)
	if yellowcard.IsNotFound(err) {
		payment, err = client.Payments.Submit(ctx, params) // same sequenceId, never a new one
	}
}

// findBySequenceID looks the payout up several times, because a lookup straight
// after a create can miss (read-after-write lag). Only a miss on every attempt
// counts as "not created".
func findBySequenceID(ctx context.Context, client *yellowcard.Client, sequenceID string) (*yellowcard.Payment, error) {
	const attempts = 5
	var err error
	for attempt := range attempts {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(2 * time.Second):
			}
		}
		var payment *yellowcard.Payment
		payment, err = client.Payments.GetBySequenceID(ctx, sequenceID)
		if !yellowcard.IsNotFound(err) {
			return payment, err // found, or another failure: never resubmit on it
		}
	}
	return nil, err
}
```
Attempts/delay (5 × 2 s ≈ 8 s) are a recommendation: the probe saw a lookup succeed about 1 s after create; the production lag duration is unknown [ASSUMED]. The recipe must say: a found payout is adopted (accept it if still awaiting approval, within its `expiresAt`); a non-404 lookup error means "still unknown, try later", never "resubmit". The same loop works with `Sends.GetBySequenceID` and `Receives.GetBySequenceID` (D-08).

### Pattern 6: Sandbox helpers that unblock parallel jobs

PAY-03..PAY-06 run in parallel with PAY-02 (D-14), so their sandbox tests cannot call `Payments.Submit`. Phase 3 solved the same problem with `sandboxReceiveBody(sequenceID, recipientName string) map[string]any` used with `client.Do(..., http.MethodPost, "/business/receive", body, &created)` (receives_test.go:139-166, receives_lookup_test.go) [VERIFIED: receives_test.go:139, receives_lookup_test.go:210-214]. PAY-01 should add the payout equivalent in `payouts_test.go`:

- `sandboxPayoutNetwork(t, client) Network`: `client.ReferenceData.ListNetworks(ctx, NetworkListParams{Country: "NG"})`, first network with `Status == NetworkStatusActive`, `AccountNumberType == AccountNumberTypeBank` and a non-empty `Code.Value`. Constants verbatim: `AccountNumberTypeBank AccountNumberType = "bank"`, `NetworkStatusActive NetworkStatus = "active"` [VERIFIED: networks.go:17-32]. Support confirmations: `networkId` = network `id`, `accountBank` = network `code`.
- `sandboxPayoutBody(sequenceID string, network Network) map[string]any`: the probe's successful body: `channelType: bank`, `country: NG`, `currency: NGN`, `localAmount: 16000`, `reason: bills`, `customerType: retail`, `customerUID`, full retail `sender` with `dob` `05/14/1990`, `idType` `BVN`, `additionalIdType` `BVN` (D-15 production rule; the probe used `PASSPORT`, which the sandbox accepted), `destination` with `accountType: bank`, `accountName`, `accountNumber: sandbox.SuccessBankAccount` (`"1111111111"`, sandbox/sandbox.go:17), `accountBank`, `networkId`.
- Reuse `randomReceiveUUID(t)` (receives_lookup_test.go:157) for not-found probes rather than adding a second UUID helper; reuse `uniqueSequenceID(t)` (sandbox_test.go:48-51), `sandboxClient(t)` and `requireSandboxWrite(t)`.

### Anti-Patterns to Avoid
- **Building the sends list path from the get path** (`pathSend + "s/"` or `"/business/sends/" + id`): the custody route lives one segment away (SND-04). Use the exact constant `pathSends`.
- **Embedding `payoutCore` in the services:** a named field keeps it private and forces explicit, documented public methods per service.
- **One shared `payouts.go` that every job edits:** guaranteed merge conflicts across PAY-02..06.
- **`Idempotency-Key` header on POST:** makes Go's transport treat the POST as replayable (Pitfall 9).
- **Treating "is a `net.Error`" as "ambiguous":** every `*url.Error` is a `net.Error`, including DNS and refused failures.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| ID path safety | new escaping | `pathSegment(field, value)` (receives.go:28-33) | rejects `""`, `.`, `..`; tested |
| Enum checks | per-field `if` chains | `enumViolations[T ~string]` (receives_submit.go:143-155) | same messages as receives |
| List query encoding | new `url.Values` builder | `ReceiveListParams.values()` via conversion, or copy | UTC ms layout, only-set filters |
| Not-found / invalid-state | code string matching | `IsNotFound` (status 404), `IsInvalidState` (code `PaymentInvalidState`) | errors.go:81-98, unwrap-aware |
| Timeout detection | string matching on "Client.Timeout" | `errors.Is(err, context.DeadlineExceeded)` + `net.Error.Timeout()` | verified on go1.27.3 |
| Retry/backoff | any retry loop in the SDK | caller-side README recipe | D-06, PROJECT out of scope |
| Random UUID / sequence IDs in tests | new helpers | `randomReceiveUUID`, `uniqueSequenceID` | uniqueness rule for helper names |
| Joined-error inspection in tests | new walkers | `hasValidationError`, `flattenErrors` (receives_submit_test.go:275-298) | already in package |

**Key insight:** almost every building block exists from Phase 3; the new code is the payout type, the core, the stricter Validate and one predicate.

## Runtime State Inventory

D-03 renames exported types, so the rename checklist applies.

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| Stored data | None: the SDK stores nothing; the API never sees Go type names | none |
| Live service config | None: no service config embeds Go type names | none |
| OS-registered state | None | none |
| Secrets/env vars | None: `YC_API_KEY`, `YC_SECRET_KEY`, `YC_SANDBOX`, `YC_SANDBOX_WRITE` unchanged | none |
| Build artifacts | None: library with no published tag yet (pre-v1, breaking allowed) | none |
| Source references (grep, this session) | `CollectionRecipient`/`CollectionSource`/`CollectionMetaData` appear in collection.go:19,20,44,59-76,78-120,142-147; collection_test.go:218,219,222; CHANGELOG.md:23. Not in README.md, examples, docs/ | Edit all in the PAY-01 job; update the CHANGELOG `[Unreleased]` line rather than adding a "renamed" entry (types were never released) |

## Common Pitfalls

### Pitfall 1: Adding `VerifiableCredentials` to the shared customer type breaks Phase 3 tests at compile time
**What goes wrong:** collection_test.go:218 compares `collection.Recipient == CollectionRecipient{}`. A `json.RawMessage` (slice) field makes the struct non-comparable, so the package stops compiling.
**How to avoid:** in PAY-01, change those zero checks to `reflect.ValueOf(collection.Recipient).IsZero()` (or field-wise checks).
**Warning signs:** `invalid operation: ... (struct containing json.RawMessage cannot be compared)`.

### Pitfall 2: The Collection "every documented property" test fails after the rename
**What goes wrong:** `checkCollectionKeys` requires a fixture key for every struct field, and `checkCollectionLeaves` requires every leaf non-zero. The receive properties fixture has no `recipient.verifiableCredentials` (its recipient keys are 13, no `verifiableCredentials`, verified this session), so both checks fail.
**How to avoid:** add `"Recipient.VerifiableCredentials"` to the receive skip/zero allow-lists. Best done by parameterising the walkers (`collectionZeroExampleLeaves` at collection_walk_test.go:13-21 and the hard-coded `"SettlementInfo"` skip) so the Payment test reuses them with its own allow-list.

### Pitfall 3: Payment properties fixture cannot contain keys with no example
**What goes wrong:** AGENTS.md forbids inventing values; seven payment properties have no example at all.
**How to avoid:** the Payment key walker skips those seven keys (listed in "Payment field inventory"), the leaf walker allows them and the six `false` examples to stay zero, and the test comment names them as not covered by a spec example. Do not hand-write values for them. The mutation check still covers their JSON tags only if a later sandbox-recorded fixture carries them; note this as a known gap rather than inventing data.

### Pitfall 4: Accept returns `process`, which D-09's list omits
**What goes wrong:** a test asserting status ∈ {processing, pending_liquidity, pending_provider, complete} fails, because the probe saw `Accept` return `status=process`. `StatusProcess Status = "process"` exists (enums.go:15) [VERIFIED: enums.go:15].
**How to avoid:** assert "status is not `created`, `pending_approval`, `denied`, `failed` or `expired`", or include `StatusProcess` and `StatusPending` in the allowed set. Record the observed status in the CD row (D-09).
Also: `Accept` succeeded while the payout was still `created` (probe), so the test needs no wait before accepting. A retried `Accept` after a lost response may return `PaymentInvalidState` although the first one succeeded [ASSUMED: PITFALLS.md]; godoc should say "look the payout up before treating that as failure".

### Pitfall 5: The D-10 success path is unreachable in this sandbox
**What goes wrong:** the funded sandbox completes payouts in 5–15 s, never parking in `pending_liquidity` / `pending_provider`.
**How to avoid:** poll `Get` every 2 s for at most 45 s; stop and `t.Skip` as soon as the status is terminal (`complete`, `failed`, `denied`, `expired`) or the deadline passes; always run the `IsInvalidState` subtest on a fresh payout (probe: `400 PaymentInvalidState`, message "payment is not in pending_liquidity or pending_provider state"). Record "funded sandbox, parking unreachable" in a new CD row (success criterion 4). Cleanup: `Deny` the fresh payout in `t.Cleanup` so it does not sit until expiry (optional).

### Pitfall 6: Payout Validate diverges from the server in the `customerType` unset case
**What goes wrong:** treating unset `customerType` as "no KYC" lets a request through that the server rejects with `400 PaymentValidationError` ("missing dob in sender").
**How to avoid:** apply the retail rules when `CustomerType` is `""` or `retail` (D-15). Keep `customerType` `omitempty` (spec default retail). Decide what an unknown non-empty `customerType` does (Open Question 2).

### Pitfall 7: Sends list colliding with the custody route
**What goes wrong:** `GET /business/sends/{id}` is custody; `GET /business/sends` without slash also works in production (support confirmations), but CD-17 keeps the documented `/business/sends/`.
**How to avoid:** the SND-04 offline test registers only `GET /business/sends/` in the fake server and asserts the recorded `RequestURI` is exactly `/business/sends/` (zero params) and `/business/sends/?<query>` (with params). The fake server reports any other route. Mutation check: dropping the slash fails the test.

### Pitfall 8: List contents are a shared payout collection
**What goes wrong:** the probe's `GET /business/sends/` returned the two sends **and** the two payments. A test asserting "only sends" or a count fails.
**How to avoid:** sandbox list tests set both dates (now − 1 h, now + 1 min), then look for the ID they created. Godoc on `Sends.List` / `Payments.List` notes that the sandbox returns payouts created through either route; record in a CD row. Whether `GET /business/payments/` also includes sends was not observed; the PAY-06 sandbox test can log it.

### Pitfall 9: Go's transport and POST replay
**What goes wrong:** Go's `persistConn.shouldRetryRequest` retries a request on a reused connection only if nothing was written (`nothingWrittenError`) or the request `isReplayable()`; POST is replayable only with an `Idempotency-Key` or `X-Idempotency-Key` header [VERIFIED: $GOROOT/src/net/http/transport.go:844-889, request.go:1561-1575]. Adding such a header would let the stdlib silently resend a payout.
**How to avoid:** never set those headers; state in the EXT-04 godoc that the SDK and its default transport never resend a written POST.

### Pitfall 10: Lookup with an expired context
**What goes wrong:** after `context.DeadlineExceeded`, the same `ctx` makes `GetBySequenceID` fail instantly with the same error, which the recipe would misread.
**How to avoid:** the README recipe uses `context.WithoutCancel(ctx)` plus a fresh timeout for the lookup loop.

### Pitfall 11: Parallel jobs colliding on shared docs
**What goes wrong:** PAY-02..06 all append to `CHANGELOG.md`, `README.md` and `docs/CONTRACT-DECISIONS.md`; two jobs that each add "CD-42" produce duplicate IDs.
**How to avoid:** the planner pre-assigns new CD numbers per plan (proposal below) and names which existing rows each job updates. Textual merge conflicts at the same insertion point are resolved at merge (Phase 3 merged `main` into job branches the same way).

Proposed CD allocation (planner may renumber):
| CD | Topic | Owner |
|----|-------|-------|
| CD-42 | Payout Validate beyond spec `required` (D-15), citing support-confirmations + probe | PAY-02 |
| CD-43 | Payout request enums strict (D-05), citing CD-40, CD-25 | PAY-02 |
| CD-44 | Funded sandbox: payouts never park; fail-pending-liquidity success path unverified (D-10) | PAY-05 |
| CD-45 | Payments and sends lists read one payout collection | PAY-06 or SND-04 |
| CD-46 | Create-recovery classification (D-07) and lag-aware recipe (D-16) | EXT-04 |
Existing rows to update: CD-24 settled (paths are real, sandbox-verified by probe; PAY-02/PAY-03), CD-15 payout evidence (PAY-03 not-found, PAY-05 invalid state), CD-17 `yes (…, SND-04)`, CD-2 payout bodyless POST (PAY-04), CD-29 payouts (PAY-06), Error codes table: `PaymentNotFound` sandbox row, `InvalidRequestBody` and `PaymentValidationError` observed on payout submit.

## Code Examples

### Payments get by sequence ID (pattern of receives_lookup.go:24-37)
```go
// GetBySequenceID looks a payment up by the sequenceId it was submitted with.
// ... An unknown sequenceId returns an error for which IsNotFound is true
// (404 PaymentNotFound, sandbox 2026-11-30). A miss straight after a create
// can be read-after-write lag; see ShouldLookUpBeforeResubmit.
// https://sandbox.api.yellowcard.io/business/payments/sequence-id/{id}
func (s *PaymentsService) GetBySequenceID(ctx context.Context, sequenceID string) (*Payment, error) {
	return s.core.getBySequenceID(ctx, sequenceID)
}
```

### Offline accept test shape (pattern of receives_accept_deny_test.go)
```go
const wantURI = "/business/payments/ba7d68a4-9fab-51f7-b56c-985d335bd709/accept"
client, server := newFakeServer(t, map[string]fakeRoute{
	"POST " + wantURI: {status: http.StatusOK, fixture: "spec/accept-send.json"},
})
payment, err := client.Payments.Accept(context.Background(), "ba7d68a4-9fab-51f7-b56c-985d335bd709")
// assert payment.ID, payment.Status == StatusComplete (fixture value), exactly one POST to wantURI,
// empty body, no Content-Type (CD-2)
```

### Status constants used by tests (verbatim, enums.go:12-26)
`StatusCreated Status = "created"`, `StatusPendingApproval Status = "pending_approval"`, `StatusProcess Status = "process"`, `StatusProcessing Status = "processing"`, `StatusPending Status = "pending"`, `StatusPendingLiquidity Status = "pending_liquidity"`, `StatusPendingProvider Status = "pending_provider"`, `StatusComplete Status = "complete"`, `StatusExpired Status = "expired"`, `StatusFailed Status = "failed"`, `StatusDenied Status = "denied"` [VERIFIED: enums.go:12-26]

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `errors.As` with a target variable | `errors.AsType[E](err)` | Go 1.26 (already used in errors.go) | Use it in the predicate |
| Client `Timeout` errors detectable only via `net.Error.Timeout()` | Client `Timeout` also satisfies `errors.Is(err, context.DeadlineExceeded)` | observed on go1.27.3 (version where it started: not checked) | Keep the `Timeout()` check too for the 1.26 floor and for TLS/dial timeouts |

**Deprecated/outdated:** README Receives text "if IsNotFound: the submit never reached YellowCard: resubmit with the same sequenceId" is superseded by the lag-aware recipe (D-16); EXT-04 updates that README sentence (docs only, no Phase 3 code change).

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Struct conversion `ReceiveListParams(p)` compiles for an identical-field `PaymentListParams` | Pattern 3 | Low: job copies `values()` instead |
| A2 | 5 attempts × 2 s is enough to ride out read-after-write lag | Pattern 5 | Medium: a longer lag → resubmit while the first exists; duplicate behaviour unknown (Open Question 3) |
| A3 | A retried `Accept` after a lost response returns `PaymentInvalidState` | Pitfall 4 | Low: godoc wording only |
| A4 | `errors.Is(err, syscall.ECONNRESET)` may not match Windows resets; `*net.OpError` Op check covers it | Pattern 4 | Low: OpError branch is the portable fallback |
| A5 | `accountBank` = network `code` is accepted by the sandbox when taken from `NetworkCode.Value` | Pattern 6 | Low: probe sent an `accountBank`; value source per support-confirmations |
| A6 | `customerType` unknown values should be rejected locally | Open Question 2 | Low: reversible pre-v1 |

## Open Questions (RESOLVED)

All five questions were resolved on 2026-11-30 before planning; each is marked below with the decision that closes it.

1. **Should the predicate also cover a 2xx response that fails to read or decode?** — **RESOLVED: yes, CONTEXT D-17** (user confirmed; implemented by 04-13).
   - What we know: `do()` returns `yellowcard: decode response: %w` after a 2xx, and `yellowcard: response body exceeds ...` before the status check (client.go:85-98). For a create, both mean the server answered, so the payout may well exist. The D-07 predicate returns `false` for the decode case (probe). A truncated body is already `true` via `io.ErrUnexpectedEOF`.
   - What's unclear: D-07 lists only timeouts, cancel, reset/EOF and 5xx.
   - Recommendation: include them. Smallest change: in client.go wrap those two failures in an unexported `*responseError{err}` whose `Error()` keeps today's text and `Unwrap()` returns the cause, and let the predicate return true for it. Needs user confirmation because it widens D-07 and touches client.go.

2. **Unknown non-empty `customerType` in Validate.** — **RESOLVED: reject, CONTEXT D-18** (user confirmed; implemented by 04-02, recorded in CD-43).
   - D-05 names only `channelType` and `destination.accountType`; receives reject unknown `customerType` (CD-40). With D-15, an unknown value would skip all sender KYC checks.
   - Recommendation: reject values other than `""`, `retail`, `institution` with `"must be one of retail, institution"`, and record it in the D-05 CD row.

3. **Duplicate `sequenceId` behaviour (affects the recipe's "resubmit with the same sequenceId").** — **RESOLVED: sandbox probe, CONTEXT D-19** (user confirmed; `TestSandboxResubmitSameSequenceID` in 04-13, outcome recorded in CD-48).
   - Unknown whether the server rejects (and with which code), returns the existing payout, or creates a second. `POSSIBLE_DUPLICATE` exists only as a response `errorCode`.
   - Recommendation: add a write sandbox subtest in EXT-04 (submit, then submit the same params again; log status/code/IDs) and record the outcome in CD-46. The recipe wording is final only after that run.

4. **Does `GET /business/payments/` include sends?** — **RESOLVED: observed and recorded by the list sandbox tests (04-06 / 04-11, CD-46).** Not observed at research time. PAY-06's sandbox test can log it; not blocking.

5. **REQUIREMENTS wording vs CONTEXT:** — **RESOLVED: CONTEXT D-01 / D-14 win;** plans cite them. PAY-02 says "generic request type" and the REQUIREMENTS dependency line differs from D-14. CONTEXT (D-01, D-14) is newer and authoritative; plans should cite D-01/D-14 and the factory `--after` flags must follow D-14.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | all | ✓ | go1.27.3 darwin/arm64 | — |
| `gofmt`, `go vet` | verify | ✓ | bundled | — |
| golangci-lint | AGENTS "if installed" | ✗ | — | skip (optional) |
| YellowCard sandbox + `.env.test` | sandbox tests, examples | user-only (agents never read it) | — | tests skip cleanly; user runs at checkpoints |
| CI (`.github/workflows`) | — | ✗ (none in repo) | — | local commands |

**Missing dependencies with no fallback:** none.
**Missing dependencies with fallback:** golangci-lint (optional).

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go `testing` (stdlib), fake server `fakeserver_test.go` (`newFakeServer`, `recorded()`, `refSign`), sandbox gate `sandbox_test.go` |
| Config file | none |
| Quick run command | `go test -count=1 -run 'Payment|Payout|Send|Recovery|ShouldLookUp|Collection' ./... && go vet ./...` |
| Full suite command | `go build ./... && go vet ./... && go test ./... && go test -race ./... && test -z "$(gofmt -l .)"` |
| Sandbox (human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run 'TestSandbox.*(Payment|Send)' -v ./...` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| PAY-01 | Every documented Payment property decodes; no `apiKey` field; verbatim example decodes | unit (fixture) | `go test -count=1 -run '^TestPayment_' ./...` | ❌ Wave 0 |
| PAY-01 | Renamed shared types keep Collection tests green | unit | `go test -count=1 -run '^TestCollection_' ./...` | ✅ (edited) |
| PAY-01 | `Client.Payments`/`Client.Sends` wired with right paths; bodyless action via fake server; unsafe IDs rejected | unit (fake server) | `go test -count=1 -run '^Test(PaymentsService|SendsService|PayoutCore)_' ./...` | ❌ Wave 0 |
| PAY-02 | Validate rule table (required, xor, D-15 KYC, D-05 enums, joined dotted fields) | unit | `go test -count=1 -run '^TestPaymentSubmitParams_Validate' ./...` | ❌ |
| PAY-02 | Invalid params never reach server; body asserted as map | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_Submit' ./...` | ❌ |
| PAY-02 | Sandbox accepts submit | sandbox (write, human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxSubmitPayment -v ./...` | ❌ |
| PAY-03 | Exact GET paths, escaped IDs, 404 → IsNotFound | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_Get' ./...` | ❌ |
| PAY-03 | Lookup by ID and sequence ID agree; random UUID → IsNotFound | sandbox (human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxGetPayment -v ./...` | ❌ |
| PAY-04 | Accept/Deny exact path, empty body, no Content-Type | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_(Accept|Deny)' ./...` | ❌ |
| PAY-04 | Accept leaves approval (incl. `process`); deny → `denied` | sandbox (write, human) | `... -run TestSandboxAcceptDenyPayment ...` | ❌ |
| PAY-05 | Fail exact path; PaymentInvalidState → IsInvalidState | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_FailPendingLiquidity' ./...` | ❌ |
| PAY-05 | Invalid-state subtest always; parked-payout subtest skips on funded sandbox | sandbox (write, human) | `... -run TestSandboxFailPendingLiquidityPayment ...` | ❌ |
| PAY-06 | Query encoding, exact `/business/payments/`, `payments` envelope | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_List' ./...` | ❌ |
| PAY-06 | Created payout found with both dates set | sandbox (write, human) | `... -run TestSandboxListPayments ...` | ❌ |
| PAY-07 | Example builds and vets | build | `go build -o /dev/null ./examples/payments && go vet ./examples/payments` | ❌ |
| SND-01..03 | Same as PAY twins on `/business/send...` paths | unit + sandbox | `go test -count=1 -run '^TestSendsService_' ./...`; `... -run 'TestSandbox.*Send' ...` | ❌ |
| SND-04 | Exact `/business/sends/` (slash), never `/business/sends/{id}` | unit (fake server) | `go test -count=1 -run '^TestSendsService_List' ./...` | ❌ |
| SND-05 | Example builds and vets | build | `go build -o /dev/null ./examples/sends && go vet ./examples/sends` | ❌ |
| EXT-04 | Predicate table (timeouts, cancel, EOF, reset, OpError read vs dial, 5xx vs 4xx/429, ValidationError, nil) + real-transport cases | unit | `go test -count=1 -race -run '^TestShouldLookUpBeforeResubmit' ./...` | ❌ |
| EXT-04 | Duplicate sequenceId probe (Open Question 3) | sandbox (write, human) | `... -run TestSandboxResubmitSameSequenceID ...` | ❌ |

### Sampling Rate
- **Per task commit:** quick run command above.
- **Per wave merge:** full suite command.
- **Phase gate:** full suite green; each requirement's sandbox test reported by the user at its checkpoint (or CD-recorded reason) before `/gsd-verify-work`.

### Wave 0 Gaps
- [ ] `testdata/spec/get-send-properties.json`, `get-send.json` (PAY-01); `submit-send-africa.json` (PAY-02); `get-send-by-sequence-id.json`, `send-not-found.json` (PAY-03); `accept-send.json`, `deny-send.json` (PAY-04); `fail-pending-liquidity-send.json`, `send-invalid-state.json` (PAY-05); `list-sends.json` (PAY-06)
- [ ] Payout sandbox helpers in `payouts_test.go` (PAY-01): `sandboxPayoutNetwork`, `sandboxPayoutBody`
- [ ] Parameterised property walkers in `collection_walk_test.go` (PAY-01)
- No framework install needed.

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes (inherited) | existing `YcHmacV1` signing in `do()`; no change |
| V3 Session Management | no | stateless signed requests |
| V4 Access Control | no | server-side |
| V5 Input Validation | yes | `Validate()` before any I/O; `pathSegment` on every ID; `url.Values` for queries |
| V6 Cryptography | no new crypto | — |
| V7 Error handling / logging | yes | `*APIError.Error()` never includes `RawBody`; no logging; tests/examples print only IDs and statuses |
| V8 Data protection | yes | `Payment` carries sender KYC (PII): masking deferred to REL-03 (carried-forward D-04); `apiKey` never modelled |

### Known Threat Patterns for this phase

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Path manipulation via `id`/`sequenceId` (`../`, `?`, `#`, `/`) | Tampering | `pathSegment` + exact-URI fake-server tests with `a/b c?d` |
| Duplicate payout after ambiguous failure | Repudiation / financial loss | no retries; predicate + lag-aware recipe; no `Idempotency-Key` header (Pitfall 9) |
| Hitting the custody route instead of the fiat list | Tampering (wrong resource) | exact `pathSends` constant + exact-route test |
| Credential leak via `%v` of `client.Payments`/`client.Sends` | Information disclosure | services hold `*httpClient` in unexported fields; add a formatter test (`%v`, `%+v`, `%#v`) asserting the secret never appears (AGENTS testing rule 7) |
| PII/`apiKey` leak through logged raw responses | Information disclosure | tests and examples log only `ID`, `SequenceID`, `Status`, error `Code`; no `RawBody` printing |
| Sandbox values used in production | Tampering | examples hard-wire `WithSandbox()` and the `sandbox` package |

## Sources

### Primary (HIGH confidence)
- `.planning/research/spec/openapi/{payments,sends}-*.json` (YellowCard MCP `get-endpoint` snapshot, 2026-11-30): paths, request/response schemas, examples, list params; compared programmatically this session
- `.planning/phases/04-payments-sends/04-SANDBOX-PROBE.md`: observed sandbox behaviour (funding, statuses, error codes, lists)
- `.planning/research/spec/support-confirmations.md`: vendor-confirmed field rules (D-15), production observations (lag, 600 s expiry)
- `.planning/research/spec/docs/events-api.md` (5 min / 10 min sandbox approval window, PENDING_LIQUIDITY 2 h), `errors-api.md` (PaymentNotFound, PaymentInvalidState, PaymentExpired)
- Local code read this session: receives.go, receives_submit.go, receives_list.go, receives_lookup.go, receives_accept_deny.go, collection.go, collection_test.go, collection_walk_test.go, enums.go, errors.go, client.go, yellowcard.go, options.go, networks.go, sandbox_test.go, fakeserver_test.go, redact.go, AGENTS.md, docs/CONTRACT-DECISIONS.md
- Go source `$GOROOT/src/net/http/transport.go:844-889`, `request.go:1561-1575` (go1.27.3): POST replay rules
- Local transport probe (scratch module, SDK via `replace`), output pasted in Pattern 4

### Secondary (MEDIUM confidence)
- `.planning/research/PITFALLS.md` (retried Accept → PaymentInvalidState; sequenceId scope undocumented)
- Phase 3 plans/validation (`.planning/phases/03-receives-africa/`) for plan and verification shape

### Tertiary (LOW confidence)
- Production read-after-write lag duration (no number available)

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH, no new dependencies; versions read from go.mod and `go version`
- Architecture: HIGH, direct analog of Phase 3 code read this session; schema equality verified programmatically
- Pitfalls: HIGH for compile/test fallout (code read), sandbox statuses (probe) and transport classification (probe); MEDIUM for lag duration and duplicate behaviour (unobserved)

**Research date:** 2026-11-30
**Valid until:** 2026-12-30 (spec snapshot and sandbox behaviour are dated; re-check if the YellowCard spec is re-fetched)
