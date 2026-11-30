# Phase 3: Receives (Africa) - Research

**Researched:** 2026-11-30
**Domain:** Go SDK service for the YellowCard collection (receive) lifecycle: request validation, bodyless-POST actions, offset-paged list, sandbox contract probes
**Confidence:** HIGH for spec shapes and the codebase; MEDIUM for sandbox runtime behaviour (answered only by the D-10 probes)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Carried forward (not re-decided)
- Phase 1 D-01..D-05 code style (minimum code, small files under 300 lines, one-thing functions, no commented-out code, explicit errors) applies to every plan, as written in `AGENTS.md` "Code style".
- Phase 1 D-09: `DirectSettlement` is `*bool` with `omitempty`; callers write `new(false)`.
- Phase 1 D-10 / D-18 and CD-15: `IsInvalidState` = Code `PaymentInvalidState`, `IsExpired` = Code `PaymentExpired`, `IsNotFound` = status 404 (covers both `CollectionNotFoundError` and `NotFoundError`).
- `docs/CONTRACT-DECISIONS.md` already settles: CD-2 (bodyless POST: no body, no hash, no Content-Type), CD-8 (receive timestamps are ISO strings, decoded with `Timestamp`), CD-10 (lowercase open-set `Status`), CD-13 (`startAt` passed through unchanged), CD-17 / CD-20 (exact path constants, `/business/receives/` keeps its trailing slash, no `/v2`), CD-28 (Africa shape only), CD-29 (list sends only the dates the caller sets; godoc documents the 24-hour default window), CD-30 (no `channelId` in the submit request; the response `channelId` is decoded), CD-31 (one `Collection` type for every receive response, union of fields), CD-32 (`settlementInfo` rules, no `walletTag`), CD-33 (NG additional ID goes to EXT-05; institution email not required).
- `docs/GAP-REPORT.md` "WIP verdicts" apply: keep the `Validate()` + `errors.Join` pattern, the `validReceiveRequest()` fixture-builder pattern, `hasValidationError` / `flattenErrors`, and the "invalid request never reaches the server" test. Rework or discard the rest as listed there.

#### Collection type breadth (RCV-01)
- **D-01:** `Collection` models **every documented field** of the receive responses (union across submit, get, actions and list per CD-31), including the full response `source` object (all ~45 documented properties of the generic payout schema: bank, momo, PIX, routing, sort code, Asia KYC fields and so on), `recipient` (including `additionalId*`, `business*`, `alias`), `bankInfo` (`branchCode`, `paymentLink`, `pixCopyPasteCode`, `qrCodeImageSrc`), `settlementInfo`, `travelRuleData`, `reference`, `redirectUrl`, every fee pair (service, network, partner, refund), `refundRetry`, `forceAccept`, `directSettlement`, `fiatSettlement`, `settlementStatus`, `errorCode`, `fiatWallet`, `customerUID`. Money is `Amount`, time is `Timestamp`, `status` is `Status`. No `apiKey` (the spec strips it). The `source` struct will be large and mostly empty for Africa receives. That is accepted.
- **D-02:** Nested types are **receive-specific** (named for collections, e.g. `CollectionSource`, `CollectionRecipient`, `CollectionBankInfo`; exact names are Claude's discretion within the AGENTS.md naming grammar). No neutral shared types for Phase 4: Phase 4 decides on reuse when it reads the Payments/Sends schemas (avoids a speculative abstraction, Phase 1 D-01).
- **D-03:** `metaData` decodes into a typed struct with only the documented `isHighVolume` and `multisigEnabled` booleans. Undocumented keys are dropped. No `map[string]any` and no custom `UnmarshalJSON`.
- **D-04:** No PII masking in Phase 3. `Collection`, its recipient and source types are left for REL-03 (Phase 9), which masks every service with one pattern.

#### Validation strictness (RCV-02)
- **D-05:** `Validate()` enforces exactly: the submit-receive-africa schema's `required` list, plus the explicit RCV-02 rules: amount **xor** localAmount, `source.accountType` present, momo requires `source.accountNumber` and `source.networkId`, `redirectUrl` must parse as an absolute `http` or `https` URL when set, plus the CD-32 `settlementInfo` rules when `directSettlement` is true. Rules stated only in field descriptions (the retail KYC set per `customerType`, the NG additional ID, institution email) are **not** checked locally.
- **D-06:** `sequenceId` is checked for non-empty only. No length or charset check unless the receive spec itself states one.
- **D-07:** The request enums `customerType`, `source.accountType` and `channelType` **reject values outside the submit spec's documented sets** (`retail` / `institution`, `bank` / `momo`, `bank` / `momo`), using the FND-06 constants (`CustomerTypeRetail`, `CustomerTypeInstitution`, `AccountTypeBank`, `AccountTypeMomo`, `ChannelTypeBank`, `ChannelTypeMomo`). This is a deliberate exception to CD-25's "no per-endpoint enum check" for the receive-submit request. RCV-02 records it as a new numbered CD entry that cites CD-25. Responses still decode unknown values (open-set types unchanged). — **Reversibility:** reversible — pre-v1, and removing a local check widens accepted input without breaking callers.
- **D-08:** `func (p ReceiveSubmitParams) Validate() error` is public. It returns `errors.Join` of `*ValidationError` with JSON dotted field paths (`source.accountNumber`, `settlementInfo.walletAddress`). `Submit` calls it first and sends no request on failure. ID-taking methods reject an empty or dot-segment ID with `*ValidationError` before building the path (AGENTS.md rule).

#### Sandbox coverage
- **D-09:** Every endpoint requirement (RCV-02..RCV-06) has an opt-in sandbox test (`YC_SANDBOX=1`; mutating ones also `YC_SANDBOX_WRITE=1`), using `uniqueSequenceID(t)` and values from `github.com/ambulando/yellowcard-sdk/sandbox`. Submit, get, accept and deny are the success-criteria minimum.
- **D-10:** The sandbox tests also probe the open contract questions, and each result is written into `docs/CONTRACT-DECISIONS.md` (sandbox-verified column or error-code table):
  - **Bodyless POST (RCV-04):** accept with no body succeeds, so CD-2 is marked sandbox-verified.
  - **redirectUrl omitted (RCV-02):** a submit without `redirectUrl` for a non-ZA/CI country is accepted. Record the result.
  - **Not found (RCV-03):** `Get` of a random UUID returns 404 and `IsNotFound`. Record which code the API sends (`CollectionNotFoundError` or `NotFoundError`).
  - **Invalid state (RCV-05):** an action on a receive in the wrong state (e.g. refund a still-pending receive, or cancel an accepted one) asserts `IsInvalidState`, so CD-15 is marked sandbox-verified for receives.
  - **startAt base (RCV-06):** list with `startAt` 0 and 1 and compare, and record whether the base is 0 or 1 and whether the unit is items or pages in CD-13. EXT-03 still owns the iterators but consumes this result.
- **D-11:** The refund sandbox test runs the **full happy path**: submit with the `sandbox.RefundSuccessMarker` name marker, accept, poll `Get` until `complete` (about 2 minutes), then `Refund` and assert a refund status (`pending_refund`, `refund_processing` or `refunded`). If the receive is not `complete` within the timeout, the test calls `t.Skip` with a clear message rather than failing. The invalid-state probe (D-10) still covers the error path.
- **D-12:** Sandbox tests are run **by the user at a per-requirement `checkpoint:human-verify`**: the user runs `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run Sandbox<...> ./...` and reports the result. Agents never read `.env.test` or handle credentials (Phase 1 D-13). Each CD update in D-10 is written from the reported result.

#### Plan shape and route
- **D-13:** **One plan per requirement** (7 plans: RCV-01..RCV-07), each mapping 1:1 to a factory job run through `/factory from-gsd 3`. Dependencies follow REQUIREMENTS.md: RCV-02..RCV-06 after RCV-01; RCV-04 and RCV-05 after RCV-02; RCV-07 after RCV-02, RCV-03 and RCV-04.
- **D-14:** **Per-operation files**, mirroring Phase 2: `receives.go` (the `ReceivesService` struct, path constants, and the `Collection` types, or a separate `collection.go` if `receives.go` would pass 300 lines), `receives_submit.go`, `receives_lookup.go`, `receives_actions.go`, `receives_list.go`, each with its own `_test.go`. This keeps parallel factory jobs from editing the same file. RCV-01 deletes `receive.go` and `receive_test.go`, removes `PaymentsService` and the `Client.Payments` field, and adds `Client.Receives`. (Phase 4 PAY-01 re-adds a `Payments` service for generic payments.)
- **D-15:** Method set on `ReceivesService`: `Submit(ctx, ReceiveSubmitParams)`, `Get(ctx, id)`, `GetBySequenceID(ctx, sequenceID)`, `Accept(ctx, id)`, `Deny(ctx, id)`, `Cancel(ctx, id)`, `Refund(ctx, id)`, `List(ctx, ReceiveListParams)`.
- **D-16:** Every method except `List` returns `(*Collection, error)`, including the four actions (the spec returns the full collection). `List` returns `([]Collection, error)`, decoded from the `collections` envelope.
- **D-17:** RCV-01 removes the receive calls from `examples/quickstart/main.go` (it keeps only reference-data calls, per the WIP verdict) and replaces the README "Payments" section with a "Receives" section for the new API, so the module builds and the README stays accurate. REL-04 does the final README rewrite. Each requirement job adds its own `CHANGELOG.md` `[Unreleased]` entry and README line (Phase 2 pattern).

### Claude's Discretion
- Exact Go names of the nested receive types (D-02), within the AGENTS.md naming grammar and initialism rule.
- Whether the `Collection` types live in `receives.go` or a separate `collection.go` (D-14); decide by the 300-line limit.
- `ReceiveListParams` field types: dates as `time.Time` formatted for the query vs `string`; sort fields as typed open-set enums. Pick the simplest form consistent with CD-29 and CD-38's precedent, and record anything non-obvious.
- Type of `errorCode` (plain `string` or an open-set typed string with constants for the documented values).
- Poll interval and exact timeout for the refund happy path (D-11), within about 2 minutes.
- `testdata/spec/` fixture slugs for each receive operation, following the AGENTS.md slug rule.

### Deferred Ideas (OUT OF SCOPE)
None. The discussion stayed within phase scope. Related items already owned elsewhere: corridor rules → EXT-05, list iterators → EXT-03 (consumes D-10's startAt result), PII masking → REL-03, LATAM receive shape → NXT-09.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| RCV-01 | `Receives` service replaces `PaymentsService`; `Collection` covers every documented field and decodes verbatim spec fixtures | § Collection field inventory (the union equals the get-receive schema, 101 properties); § Collection Go type skeleton; § line-count estimate (split into `collection.go`); § Fixtures (verbatim example plus an all-properties fixture); § Pattern 4 (DisallowUnknownFields plus non-zero walker); § Removal inventory (`paths_test.go`, quickstart, README) |
| RCV-02 | Submit with Africa shape and required `sequenceId`; local validation before any network call | § Submit request schema (verbatim `required` list and enums); § Validate rule table; § Pattern 2; § Pitfalls 3, 4 and 7; § sandbox probe for redirectUrl omitted |
| RCV-03 | Get by ID or sequence ID, no `/v2` | § Path constants; § ID segment guard; § not-found probe design (use a well-formed UUID); spec 404 code `NotFoundError` |
| RCV-04 | Accept or deny, bodyless POST verified against the sandbox | § Pattern 3 (untyped `nil` body); § Pitfall 1 (typed nil sends `null`); § the existing fake server already flags a Content-Type on an empty body |
| RCV-05 | Cancel or refund; invalid state surfaces as `IsInvalidState` | § Spec state rules (cancel only in `pending`/`processing`, refund only `complete`); § invalid-state probe design; § refund happy-path poll design |
| RCV-06 | List with date, paging and sort filters, `collections` envelope | § List query params (verbatim); § `ReceiveListParams` recommendation; § startAt probe design (perPage 2, distinguishes base and unit) |
| RCV-07 | `examples/receives` (submit, get, accept) against the sandbox | § examples/referencedata pattern; § sandbox values; § keep-idea `errors.As` demo |
</phase_requirements>

## Summary

The phase is a rework of the existing `receive.go` into a properly typed `ReceivesService`. The spec is fully available, and most of the contract questions are already settled in `docs/CONTRACT-DECISIONS.md`. I read all eight receive reference pages (raw Markdown with the embedded OpenAPI JSON, the same source CONTRACT-DECISIONS used) and found three things the planner must know.

1. **The `Collection` union is exactly the get-receive response schema: 101 properties, 38 top-level.** Every field in the submit (201) response also appears in the get, action and list schemas, and the get, sequence-id, accept, deny, cancel and refund schemas are identical. That makes "union of fields" (CD-31) mechanical.
2. **Three items in D-01's list are not in any receive response schema.** `settlementInfo` is mentioned only in prose. The response `source` has 38 properties, not ~45. And the guide lists `depositId`, `withdrawalId` and `refundSessionId`, which no reference schema has. See Open Questions 1 and 2.
3. **Every receive page (submit, get, sequence-id, accept, deny, cancel, refund) shares one byte-identical response `example` object with only 18 keys, and the list item example is the same object.** A verbatim-example fixture therefore cannot prove "every documented field" or satisfy the AGENTS.md mutation rule. RCV-01 needs a second fixture assembled from the per-property `example` values (all 101 properties have one), plus `DisallowUnknownFields` in the test.

The spec answers the roadmap's research questions. **channelType vs channelId:** the request `required` list contains `channelType` and no `channelId`, so CD-30 holds, and the submit sandbox test verifies it. **Receive 404 code:** the reference pages give `NotFoundError`. The errors guide's `CollectionNotFoundError` is described as a bank-account resolution failure, so it is not a receive-lookup code. `IsNotFound` is status-based, so both are covered. **startAt:** the spec says "Pagination offset", minimum 0. The guide's example (perPage 10, page 2 at startAt 11) implies a 1-based item offset. They conflict, and only the probe can settle it. **PaymentExpired:** the errors guide says only "On approve or Deny. (payment request has expired)". Receives do expire (the `forceAccept` description says an uncompleted collection moves to `expired` at `expiresAt`), but no receive page lists the code. Treat it as plausible and unverified. A sandbox probe would have to wait past `expiresAt` (30 minutes in the spec example), so it is not part of the D-10 set.

**Primary recommendation:** RCV-01 creates `collection.go` (types, ~150 lines) and `receives.go` (service, path constants, the shared ID guard and the shared bodyless-action helper). Each later job then owns a disjoint file. Split D-14's single `receives_actions.go` into `receives_accept_deny.go` (RCV-04) and `receives_cancel_refund.go` (RCV-05), because those two plans run in parallel.

## Architectural Responsibility Map

The tiers of a library (no browser or server tiers here):

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Path building, ID guard, escaping | Service layer (`receives.go`) | — | AGENTS.md: services are the only layer that knows API paths |
| Request validation (`Validate`) | Request type (`ReceiveSubmitParams`, `receives_submit.go`) | Service (`Submit` calls it first) | D-08: public method on the params value; no network |
| Signing, body bytes, Content-Type, size cap, redirect refusal | Transport (`client.go`, unchanged) | — | Already correct for bodyless POST when the body is untyped `nil` (client.go:56-72) |
| Response decoding (`Collection`) | Types (`collection.go`) using `Amount`, `Timestamp`, `Status` | — | FND-05/06 types do the tolerant decoding |
| Error classification | `errors.go` predicates (unchanged) | — | CD-15: `IsInvalidState`, `IsNotFound` and `IsExpired` already exist |
| Contract verification | Opt-in sandbox tests, run by the human (D-12) | `docs/CONTRACT-DECISIONS.md` | Probe results become CD rows |

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go stdlib (`net/url`, `encoding/json`, `errors`, `time`, `context`, `crypto/rand`) | go 1.26 module floor; dev toolchain go1.27.3 | Everything: URL parsing for `redirectUrl`, query building, JSON, error joining | [VERIFIED: go.mod:3 `go 1.26`; `go version` output `go1.27.3 darwin/arm64`] |
| `github.com/shopspring/decimal` (via `Amount`) | v1.6.0 | Money fields | [VERIFIED: go.mod:5 `require github.com/shopspring/decimal v1.6.0`], the only allowed runtime dependency (AGENTS.md:81-82) |

### Supporting (in-repo, reuse; do not re-create)
| Asset | Location | Use |
|-------|----------|-----|
| `Amount` | amount.go | Every money and rate field; `*Amount` with `omitempty` for the request xor |
| `Timestamp` | timestamp.go | `createdAt`, `updatedAt`, `expiresAt` (ISO strings, CD-8) |
| `Status`, `ChannelType`, `CustomerType`, `AccountType` | enums.go | Response decoding and the D-07 checks |
| `*ValidationError`, `IsNotFound`, `IsInvalidState`, `IsExpired` | errors.go | Local validation and predicates |
| `newFakeServer`, `fakeRoute`, `recorded()`, `refSign` | fakeserver_test.go | Offline tests |
| `sandboxClient`, `requireSandboxWrite`, `uniqueSequenceID` | sandbox_test.go | Sandbox tests |
| `sandbox.SuccessBankAccount`, `SuccessMomoNumber`, `RefundSuccessMarker` | sandbox/sandbox.go | Sandbox tests and the example |
| `timestampLayout` | auth.go:11 | Formatting list `startDate`/`endDate` |

**Installation:** none. No new dependency.

## Package Legitimacy Audit

This phase installs no external packages. It uses only the Go standard library and the existing `shopspring/decimal` v1.6.0 (already in `go.mod`, approved in FND-01).

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| (none new) | — | — | — | — | — | — |

**Packages removed due to [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

## Spec Facts (verbatim)

Source for this section: `https://docs.yellowcard.engineering/reference/<slug>.md`, fetched 2026-11-30 with curl. The embedded OpenAPI JSON was parsed with Python. The `yellowcard` MCP server tools were not loaded in this session, so the docs Markdown was used, as in Phase 1. Page `updatedAt` for submit-receive-africa is `2026-11-11T13:19:24.000Z`. [VERIFIED: docs.yellowcard.engineering reference pages]

### Operations

| Slug | Method + path | operationId | Request body | Responses |
|------|---------------|-------------|--------------|-----------|
| `submit-receive-africa` | `POST /business/receive` | `submitReceive` | yes | 201, 400, 401, 500 |
| `get-receive` | `GET /business/receive/{id}` | `getReceive` | — | 200, 400, 401, 404, 500 |
| `get-receive-by-sequence-id` | `GET /business/receive/sequence-id/{id}` | `getReceiveBySequenceId` | — | 200, 400, 401, 404, 500 |
| `accept-receive` | `POST /business/receive/{id}/accept` | `acceptReceive` | **none** | 200, 400, 401, 500 |
| `deny-receive` | `POST /business/receive/{id}/deny` | `denyReceive` | **none** | 200, 400, 401, 500 |
| `cancel-receive` | `POST /business/receive/{id}/cancel` | `cancelReceive` | **none** | 200, 400, 401, 500 |
| `refund-receive` | `POST /business/receive/{id}/refund` | `refundReceive` | **none** | 200, 400, 401, 500 |
| `list-receives` | `GET /business/receives/` | `listReceives` | — | 200, 400, 401, 500 |

The 404 schema on get-receive: `"code": {"type": "string", "example": "NotFoundError"}, "message": {... "example": "resource not found"}`. Every 400 example is `"ValidationError"` / `"invalid request parameters"`. No receive page documents `PaymentInvalidState` or `PaymentExpired`.

**State rules in page prose:**
- Accept: "Approves a collection awaiting approval and releases it for processing."
- Deny: "Rejects a collection awaiting approval; it moves to `denied`."
- Cancel: "You can only cancel a receive when it's in `pending` or `processing` state. If we receive the collection after it's cancelled a refund is triggered for the receive."
- Refund: "Refunds a completed collection back to the payer; the collection moves through `pending_refund` → `refund_processing` → `refunded`."
- `forceAccept`: "unless `forceAccept` is true, the collection starts in `pending_approval` and must be accepted before it is processed; a collection that is not completed before `expiresAt` moves to `expired`."
- Accept page note: "When the channel id selected requires a redirect for the receive to be made then the `redirectUrl` field is required ... Currently only South African Receive channel requires a `redirectUrl`" and "the `redirectUrl` has to be a valid url with the `http://` or `https://` scheme included."

### Submit request schema (Africa)

Top-level `required`, verbatim: `['sequenceId', 'channelType', 'country', 'currency', 'customerType', 'customerUID', 'source', 'recipient']`

`source.required`: `['accountType']`. `settlementInfo.required`: `['cryptoCurrency', 'cryptoNetwork']`. `recipient` has **no** `required` list. No request field has `pattern`, `maxLength` or `minLength`, so D-06's "non-empty only" for `sequenceId` stands.

| JSON path | Type | Enum | Description (abridged, spec words) |
|-----------|------|------|-------------------------------------|
| `sequenceId` | string | — | "Your unique reference for this collection (idempotency key)." |
| `channelType` | string | `['bank', 'momo']` | "Collection rail" |
| `country` | string | — | "ISO-3166 alpha-2 country code. Two uppercase letters." |
| `currency` | string | — | "Local currency code." |
| `amount` | number | — | "Value in USD. supply either `amount` or `localAmount`, never both." |
| `localAmount` | number | — | "Value in local currency. supply either `amount` or `localAmount`, never both." |
| `forceAccept` | boolean | — | see state rules above |
| `customerType` | string | `['retail', 'institution']` | "Determines which `recipient` fields are required." |
| `customerUID` | string | — | "Your identifier for the payer." |
| `walletId` | string | — | "Sub-wallet to credit instead of the default partner wallet." |
| `directSettlement` | boolean | — | "Set true to settle the collection directly as crypto via settlementInfo" |
| `redirectUrl` | string | — | "Required on hosted-checkout channels, for example in South Africa and Côte d'Ivoire, and must be a valid http/https URL." |
| `recipient.name`, `.country`, `.phone`, `.email`, `.address`, `.dob`, `.idType`, `.idNumber` | string | — | "Required when `customerType` is `retail`" (description only, not checked, D-05) |
| `recipient.additionalIdType`, `.additionalIdNumber` | string | — | "Required for Nigerian payers (`country` NG) when `customerType` is `retail`" (EXT-05, CD-33) |
| `recipient.businessName`, `.businessId` | string | — | "Required when `customerType` is `institution`" (description only) |
| `recipient.verifiableCredentials` | object, `additionalProperties: true`, no properties | — | "Optional verifiable-credentials payload used for tbDEX flows." |
| `source.accountName` | string | — | "Name on the payer account." |
| `source.accountNumber` | string | — | "Required for `momo`." |
| `source.accountType` | string | `['bank', 'momo']` | required |
| `source.networkId` | string | — | "Required when `accountType` is `momo`." |
| `settlementInfo.walletAddress` | string | — | "Required unless `internalVault` is true." |
| `settlementInfo.cryptoCurrency` | string | `['USDT', 'USDC', 'PYUSD', 'RLUSD', 'EURC', 'ETH']` | required |
| `settlementInfo.cryptoNetwork` | string | `['TRC20', 'ERC20', 'BASE', 'POLYGON', 'SOL', 'XLM', 'BTC', 'TON', 'XRP', 'CELO', 'AVAX', 'ADA', 'APTOS']` | required |
| `settlementInfo.cryptoAmount`, `.cryptoLocalRate`, `.cryptoUSDRate` | number | — | no description |
| `settlementInfo.internalVault` | boolean | — | "Requires destinationVaultId." |
| `settlementInfo.destinationVaultId` | string | — | "Custody vault credited ... when internalVault is true" |

The operation description, verbatim: "Mobile-money (`momo`) countries: `source.accountNumber` (international format) and `source.networkId` are required." It also states the NG, ZA/CI and LATAM `recipient.alias` rules (EXT-05 and NXT-09).

The spec's request examples (`nigeriaBankTransfer`, `kenyaMobileMoney`, `southAfricaEft`) omit unused optional fields entirely. The NG bank example's source is only `{"accountType": "bank", "accountName": "Adaeze Okafor"}`, and it sends `localAmount` 80000.

### Collection field inventory (response)

Presence is shown for the submit (S) response and the get, sequence-id, accept, deny, cancel, refund and list-item (G) responses. **G is a superset of S**, so the union is the get-receive schema. Top-level properties (38):

`id`, `channelId`, `channelType` (enum `bank`/`momo`), `partnerId`, `currency`, `country`, `amount` (number, "Transaction value in USD"), `convertedAmount` (number, local), `rate` (number), `recipient` (object), `source` (object), `sequenceId`, `reason` (G only), `createdAt` / `updatedAt` / `expiresAt` (string; the examples are ISO, e.g. `'2026-04-12T10:02:11.000Z'`), `status` (enum = the 30 values in `enums.go`), `bankInfo` (object), `reference`, `refundRetry` (number), `serviceFeeAmountUSD`, `serviceFeeAmountLocal`, `networkFeeAmountUSD`, `networkFeeAmountLocal`, `partnerFeeAmountUSD`, `partnerFeeAmountLocal`, `refundFeeAmountUSD`, `refundFeeAmountLocal` (all number), `forceAccept`, `directSettlement`, `fiatSettlement` (boolean), `settlementStatus` (string, no enum, "Sub-status of the settlement leg", example `'settlement_complete'`), `errorCode` (string enum, below), `redirectUrl`, `travelRuleData` (object), `metaData` (object, G only), `fiatWallet`, `customerUID`.

`errorCode` enum, verbatim: `['EXPIRED', 'INVALID_RECIPIENT', 'VALIDATION_FAILED', 'INVALID_NETWORK', 'INVALID_CURRENCY', 'INSUFFICIENT_BALANCE', 'REFUSED', 'GATEWAY_TIMEOUT', 'PROVIDER_ERROR', 'POSSIBLE_DUPLICATE', 'NEGATIVE_CRYPTO_AMOUNT', 'FRAUD_CHECK', 'NAME_MISMATCH', 'OTHER_ERROR', 'RECEIVE_AMOUNT_MISMATCH', 'REFUNDED', 'REFUND_FAILED', 'SERVICE_UNAVAILABLE']`

- `recipient` (13): `name`, `country`, `phone`, `address`, `dob`, `email`, `idNumber`, `idType`, `additionalIdNumber`, `additionalIdType`, `businessName`, `businessId`, `alias` (G only).
- `source` (**38**, not ~45): `accountNumber`, `accountType` (enum `bank`/`momo`), `accountBank`, `networkId`, `networkName`, `country`, `accountName`, `phoneNumber`, `branch`, `branchCode`, `swiftCode`, `routingNumber`, `firstName`, `lastName`, `email`, `phone`, `businessName`, `businessId`, `businessAddress`, `documentReferenceNumber`, `taxId`, `bankAccountType`, `outboundTransactionType`, `city`, `address`, `state`, `postalCode`, `memo`, `sortCode`, `bankName`, `bankAddress`, `bankCity`, `bankPostalCode`, `bankCountry`, `pixKeyType` (enum `['CPF', 'CNPJ', 'EMAIL', 'PHONE', 'RANDOM_KEY']`), `idType`, `idNumber`, `occupation`. The submit (S) response has only `accountBank`, `accountName`, `accountNumber`, `accountType`, `country`, `networkId`, `networkName`.
- `bankInfo` (7): `name`, `accountNumber`, `accountName`, `branchCode`, `paymentLink`, `pixCopyPasteCode` (G only), `qrCodeImageSrc` (G only; the example is a `data:image/png;base64,...` URI).
- `travelRuleData` (3): `firstName`, `lastName`, `purpose`.
- `metaData` (2): `isHighVolume`, `multisigEnabled` (both boolean; schema description "Internal pricing keys are stripped from responses").
- **Not present in any receive response schema:** `settlementInfo` (appears only in the `directSettlement` description), `apiKey` (stripped: "The apiKey field and internal pricing metadata are stripped from responses"), `walletId`.
- The list guide (`docs/list-collections-guide-api.md`) also names `depositId`, `withdrawalId` and `refundSessionId`. They are not in any reference schema.

### Response example (the same bytes on all 7 single-object pages and the list item)

```json
{
  "id": "1239227d-f33a-4d7a-8520-0a0cf41988fb",
  "channelId": "05ec29bc-a6c0-4045-8ef1-8701fa991d12",
  "partnerId": "00e9b0ed-5391-4cbe-a372-ae30836519f3",
  "currency": "NGN",
  "country": "NG",
  "amount": 50,
  "convertedAmount": 80000,
  "rate": 1600,
  "sequenceId": "PAYIN-2026-00088",
  "status": "pending",
  "createdAt": "2026-04-12T10:02:11.000Z",
  "updatedAt": "2026-04-12T10:04:47.000Z",
  "bankInfo": {
    "name": "First Bank of Nigeria",
    "accountNumber": "3012345678",
    "accountName": "Yellow Card Financial"
  },
  "reference": "TX-NGN-001"
}
```

The example sits in the `schema.example` key, not in `examples`. The list-receives schema has no envelope example, only `collections.items.example`, and that equals the object above. The JSON above is reformatted (indent 2) from the parsed spec. The executor should copy it from the spec, via the MCP `get-endpoint` or the page Markdown, rather than from this file.

### List query parameters (verbatim)

| name | schema | description |
|------|--------|-------------|
| `startDate` | string, `format: date-time` | "ISO start date (e.g. 2023-02-13T10:08:57.307Z)" |
| `endDate` | string, `format: date-time` | "ISO end date" |
| `startAt` | integer, `minimum: 0` | "Pagination offset" |
| `perPage` | integer, `minimum: 0` | "Items per page" |
| `rangeBy` | string enum `["createdAt", "updatedAt"]` | "Field the date range applies to" |
| `sortBy` | string enum `["createdAt", "updatedAt"]` | "Field to sort by" |
| `orderBy` | string enum `["asc", "desc"]` | "Sort direction" |

The guide (`list-collections-guide-api.md`) gives the defaults startDate "24 hours ago", endDate "Current date", perPage `100`, rangeBy and sortBy `createdAt`, orderBy `desc`. It also says: "if `perPage` is 10 for example, then to get items on page 2, `startAt` will have to be 11 as items 1 to 10 will be on page 1. Both `startDate` and `endDate` have to be provided else the default is used." [VERIFIED: docs.yellowcard.engineering/docs/list-collections-guide-api.md]

### Errors guide (verbatim rows)

| Code | HTTP | Description |
|------|------|-------------|
| PaymentExpired | 400 | On approve or Deny. (payment request has expired) |
| PaymentInvalidState | 400 | Payment is in an invalid state for the requested operation |
| PaymentNotFound | 404 | The payment with the given id does not exist. |
| CollectionNotFoundError | 404 | Failed to resolve the bank account number (no match for the provided bank account number on the selected bank) |

[VERIFIED: docs.yellowcard.engineering/docs/errors-api.md]

### Sandbox guide (receive-relevant)

- "You can use a success account number to get a `complete` status on your receive/send while a failure account results in a `failed` status." The success bank number is `1111111111`, and success momo is `+{countryCode}1111111111`.
- Momo receive example source: `{"accountNumber": "+2341111111111", "accountType": "momo", "networkId": "20823163-f55c-4fa5-8cdb-d59c5289a137"}`.
- Receive refunds: "Put the marker in the receive's `recipient` name. 1. Submit a receive with a success source account number (e.g. `1111111111`) and the marker in `recipient.name` ... 2. Wait for the receive to reach `complete`. 3. Call ... refund". Without a marker, "refunds ... may be routed for manual handling". The guide states no completion time. [VERIFIED: docs.yellowcard.engineering/docs/sandbox-testing-api.md]

## Codebase Facts (read this session)

- `Client` today, verbatim from [VERIFIED: yellowcard.go:34-38]:
  ```go
  type Client struct {
  	http          *httpClient
  	Payments      *PaymentsService
  	ReferenceData *ReferenceDataService
  }
  ```
  It is wired at yellowcard.go:61 `c.Payments = &PaymentsService{client: hc}`.
- The enum constants D-07 uses, verbatim: [VERIFIED: enums.go:57-58] `ChannelTypeBank ChannelType = "bank"`, `ChannelTypeMomo ChannelType = "momo"`; [VERIFIED: enums.go:75-76] `CustomerTypeRetail CustomerType = "retail"`, `CustomerTypeInstitution CustomerType = "institution"`; [VERIFIED: enums.go:86-87] `AccountTypeBank AccountType = "bank"`, `AccountTypeMomo AccountType = "momo"`.
- Error codes, verbatim: [VERIFIED: errors.go:13-14] `codePaymentInvalidState = "PaymentInvalidState"`, `codePaymentExpired = "PaymentExpired"`. The predicates unwrap through `errors.AsType` (errors.go:108, 114).
- The timestamp layout, verbatim: [VERIFIED: auth.go:11] `const timestampLayout = "2006-01-02T15:04:05.000Z"`.
- Transport [VERIFIED: client.go:56-72]: `if body != nil { bodyBytes, err = json.Marshal(body) ... }` and `if len(bodyBytes) > 0 { req.Header.Set("Content-Type", "application/json") }`. Calling `s.client.post(ctx, path, nil, &out)` with **untyped** `nil` already produces a bodyless POST with no hash and no Content-Type (CD-2).
- Fake server [VERIFIED: fakeserver_test.go:104-106] reports `Content-Type %q set on an empty body`, and routes are keyed exactly `r.Method+" "+path` with no query (fakeserver_test.go:108).
- Sandbox values, verbatim: [VERIFIED: sandbox/sandbox.go:17] `const SuccessBankAccount = "1111111111"`; [VERIFIED: sandbox/sandbox.go:26-27] `func SuccessMomoNumber(countryCode string) string { return "+" + countryCode + "1111111111" }`; [VERIFIED: sandbox/sandbox.go:95] `const RefundSuccessMarker = "RefundSuccess"`.
- `uniqueSequenceID` returns `"sdk-test-" + rand.Text()`, 35 characters [VERIFIED: sandbox_test.go:48-51].
- Current `receive.go` (209 lines) holds `pathReceive*` constants with `%s` formats (receive.go:13-22), plus the non-grammar types `SortRangeBy`, `OrderBy` and the bare constants `CreatedAt`, `UpdatedAt`, `Desc`, `Asc` (receive.go:67-76). All of it goes in RCV-01.
- `receive_test.go` defines `samplePayment`, `testPaymentAction` and `isAPIError`, used only in receive_test.go. `newTestHTTPClient` is defined elsewhere (it is used by auth_test.go, client_test.go, errors_test.go and paths_test.go), so deleting receive_test.go breaks nothing else. [VERIFIED: grep this session]
- **`paths_test.go:123-230` `TestServicePaths_Receives` references `PaymentsService`, `ReceivePaymentRequest`, `ReceiveQuery` and `Desc`.** RCV-01 must delete it, or the build breaks. Do not re-add receive rows to this shared file in later jobs (parallel conflict). Each job asserts exact method and path in its own test via `recorded()`.
- `wip/pre-planning` exists at `639893227bb73393fb31b056c446e770e7bbf402` (GAP-REPORT cites `6398932`, the same commit). Its `hasValidationError` and `flattenErrors` are not defined on main, so the names are free in package `yellowcard`.
- Baseline: `go build ./...`, `go vet ./...` and `go test ./...` pass offline on go1.27.3 [VERIFIED: run this session].

## Architecture Patterns

### System Architecture Diagram

```
caller code
   │  ReceiveSubmitParams / id / ReceiveListParams
   ▼
ReceivesService method ──► local guard ──(fail)──► *ValidationError (errors.Join), no request sent
   │                       (Validate / ID segment guard)
   │ (pass)
   ▼
path builder: constant + url.PathEscape(id) + action suffix ; list: + "?" + url.Values.Encode()
   │
   ▼
httpClient.do (client.go): marshal body once (nil → no body) → sign(timestamp, method, escaped path, body bytes)
   │                        → HTTPS to sandbox/production → size-capped read
   ├── non-2xx ──► *APIError{StatusCode, Code, Message} ──► IsNotFound / IsInvalidState / IsExpired / IsValidation
   ▼
json.Unmarshal into Collection (or {"collections": [...]})  ── Amount / Timestamp / Status decode tolerantly
   │
   ▼
*Collection / []Collection back to caller
```

### Recommended File Layout and Ownership

| File | Owner job | Contents | Est. lines |
|------|-----------|----------|-----------|
| `collection.go` | RCV-01 | `Collection`, `CollectionRecipient`, `CollectionSource`, `CollectionBankInfo`, `CollectionTravelRuleData`, `CollectionMetaData` | ~150 |
| `collection_test.go` | RCV-01 | All-properties fixture decode with `DisallowUnknownFields` and a non-zero walker; literal-JSON test for the false/zero fields and unknown enum values | ~120 |
| `receives.go` | RCV-01 | `ReceivesService`, path constants, `receivePath(id, suffix)` ID guard, `postReceiveAction(ctx, id, suffix)` | ~60 |
| `receives_test.go` | RCV-01 | Guard tests (empty, `.`, `..` rejected, no request sent), escaping test, `Client.Receives` wired | ~80 |
| `receives_submit.go` | RCV-02 | `ReceiveSubmitParams`, `ReceiveRecipient`, `ReceiveSource`, `ReceiveSettlementInfo`, `Validate`, `Submit` | ~200 (split a `receives_submit_validate.go` if it passes 300) |
| `receives_submit_test.go` | RCV-02 | `validReceiveSubmitParams()` builder, Validate rule table, never-reaches-server test, fixture decode, body assertions via `map[string]any`, sandbox submit | ~250 |
| `receives_lookup.go` (+test) | RCV-03 | `Get`, `GetBySequenceID` | ~35 |
| `receives_accept_deny.go` (+test) | RCV-04 | `Accept`, `Deny` | ~25 |
| `receives_cancel_refund.go` (+test) | RCV-05 | `Cancel`, `Refund` | ~25 |
| `receives_list.go` (+test) | RCV-06 | `ReceiveListParams`, `DateField`, `SortOrder`, `values()`, `List` | ~80 |
| `examples/receives/main.go` | RCV-07 | submit, get, accept against the sandbox | ~100 |

**Line-count reasoning for D-14:** `Collection` has 38 fields, and its nested types have 13 + 38 + 7 + 3 + 2 = 63. With one line per field, struct braces and 2-4 godoc lines per type, that comes to ~125 lines, or ~150 with a few inline unit comments (`// USD`, `// local currency`). Adding the service, constants and two helpers (~60) gives `receives.go` ~210 lines. That is under 300, but REL-03 (PII masking of these exact types) will add `String`/`LogValue` methods later. **Recommendation: put the types in a separate `collection.go`.** [ASSUMED estimate; based on field counts verified above]

**Deviation from D-14 that the planner should take (or ask about):** D-14 names one `receives_actions.go`, but RCV-04 and RCV-05 both run after RCV-02 and not after each other. They would edit the same file in parallel, which D-14 itself is meant to prevent. Use `receives_accept_deny.go` (RCV-04) and `receives_cancel_refund.go` (RCV-05), with the shared `postReceiveAction` helper created by RCV-01 in `receives.go`. The alternative is to keep one file and add `--after RCV-04` to RCV-05.

Shared files that every job edits anyway: `README.md`, `CHANGELOG.md` and `docs/CONTRACT-DECISIONS.md`. Phase 2 accepted merge friction on the first two. CD edits come from the D-12 checkpoint results.

### Pattern 1: Shared ID guard and bodyless action (RCV-01, in `receives.go`)
**What:** One function validates and escapes the ID segment. One function runs every bodyless action, so RCV-04 and RCV-05 are three-line methods.
**Example:**
```go
// Source: pattern from AGENTS.md:74-78 (escape, dot-segment guard) and client.go:115-121
const (
	pathReceive           = "/business/receive"
	pathReceiveSequenceID = "/business/receive/sequence-id/"
	pathReceives          = "/business/receives/" // trailing slash kept (CD-17)
)

// ReceivesService covers the Receives docs section: submit, look up, accept,
// deny, cancel, refund and list collections (receives).
type ReceivesService struct{ client *httpClient }

// pathSegment rejects an empty or dot-segment value with *ValidationError,
// because url.PathEscape leaves "", "." and ".." unchanged, and returns the
// escaped segment.
func pathSegment(field, value string) (string, error) {
	if value == "" || value == "." || value == ".." {
		return "", &ValidationError{Field: field, Message: "must be a non-empty ID other than . or .."}
	}
	return url.PathEscape(value), nil
}

// postReceiveAction sends a bodyless POST to /business/receive/{id}/<action>
// (CD-2) and decodes the returned collection.
func (s *ReceivesService) postReceiveAction(ctx context.Context, id, action string) (*Collection, error) {
	segment, err := pathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.post(ctx, pathReceive+"/"+segment+"/"+action, nil, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
```
`pathSegment` is generic (sends and payouts in Phase 4 need the same guard). If no such helper exists in the package yet (it does not; grep found none), RCV-01 owns it. Name it so that it cannot collide with Phase 4 jobs.

### Pattern 2: Validate (RCV-02)
**What:** A value-receiver `Validate` collects every violation with `errors.Join` (the WIP keep pattern, GAP-REPORT). `Submit` calls it before the network.

The rule table, final and derived from D-05..D-07 and the spec above:

| # | Field (ValidationError.Field) | Rule | Source |
|---|-------------------------------|------|--------|
| 1 | `sequenceId` | non-empty | spec `required`; D-06 |
| 2 | `channelType` | non-empty, and in {`ChannelTypeBank`, `ChannelTypeMomo`} | spec `required` + enum; D-07 |
| 3 | `country` | non-empty | spec `required` |
| 4 | `currency` | non-empty | spec `required` |
| 5 | `customerType` | non-empty, and in {`CustomerTypeRetail`, `CustomerTypeInstitution`} | spec `required` + enum; D-07 |
| 6 | `customerUID` | non-empty | spec `required` |
| 7 | `source.accountType` | non-empty, and in {`AccountTypeBank`, `AccountTypeMomo`} | `source.required`; D-07 |
| 8 | `amount` | exactly one of `Amount`, `LocalAmount` non-nil (one error covers both and neither) | RCV-02 xor |
| 9 | `source.accountNumber`, `source.networkId` | non-empty when `source.accountType == AccountTypeMomo` | field descriptions + RCV-02 |
| 10 | `redirectUrl` | when non-empty: `url.Parse` ok, `Scheme` is `http` or `https`, `Host` non-empty | RCV-02; spec "valid http/https URL" |
| 11 | `settlementInfo` | non-nil when `DirectSettlement != nil && *DirectSettlement` | CD-32; "required when directSettlement is true" |
| 12 | `settlementInfo.cryptoCurrency`, `settlementInfo.cryptoNetwork` | non-empty (when rule 11 applies) | CD-32 |
| 13 | `settlementInfo.walletAddress` | non-empty unless `InternalVault` (when rule 11 applies) | CD-32 |

`recipient` and `source` are "required" objects. As Go value structs they are always present, so there is no presence check. The recipient KYC set, the NG additional ID and institution email are **not** checked (D-05, CD-33).

```go
// Source: WIP keep pattern (docs/GAP-REPORT.md WIP verdicts), countryconfig.go:46-55
func (p ReceiveSubmitParams) Validate() error {
	var violations []error
	violations = append(violations, requiredReceiveFields(p)...)
	violations = append(violations, receiveAmountViolation(p)...)
	violations = append(violations, receiveSourceViolations(p.Source)...)
	violations = append(violations, receiveRedirectURLViolation(p.RedirectURL)...)
	violations = append(violations, receiveSettlementViolations(p)...)
	return errors.Join(violations...)
}

func isHTTPURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
```
Each helper returns `[]error`, so every function does one thing (D-03).

### Pattern 3: Request struct shape (RCV-02)

Required fields carry no `omitempty`. Optional fields carry `omitempty`, so the body matches the spec examples, which omit unused fields. Do not send `""` for unset KYC fields.
```go
// Source: spec submit-receive-africa request schema (verbatim field list above); AGENTS.md:66-73
type ReceiveSubmitParams struct {
	SequenceID       string                 `json:"sequenceId"`
	ChannelType      ChannelType            `json:"channelType"`
	Country          string                 `json:"country"`
	Currency         string                 `json:"currency"`
	Amount           *Amount                `json:"amount,omitempty"`      // USD; set exactly one of Amount and LocalAmount
	LocalAmount      *Amount                `json:"localAmount,omitempty"` // local currency
	CustomerType     CustomerType           `json:"customerType"`
	CustomerUID      string                 `json:"customerUID"`
	Recipient        ReceiveRecipient       `json:"recipient"`
	Source           ReceiveSource          `json:"source"`
	ForceAccept      bool                   `json:"forceAccept,omitempty"`
	WalletID         string                 `json:"walletId,omitempty"`
	DirectSettlement *bool                  `json:"directSettlement,omitempty"` // D-09, CD-14
	SettlementInfo   *ReceiveSettlementInfo `json:"settlementInfo,omitempty"`
	RedirectURL      string                 `json:"redirectUrl,omitempty"`
}
```
- No `ChannelID` field (CD-30) and no `Reason` (not in the Africa request schema).
- `ReceiveSettlementInfo`: `WalletAddress`, `CryptoCurrency`, `CryptoNetwork` as plain `string`. CD-25-style pass-through: D-07's strict check covers only the three named enums. `CryptoAmount`, `CryptoLocalRate` and `CryptoUSDRate` are `*Amount` with `omitempty`. `InternalVault bool` with `omitempty`. `DestinationVaultID string` with `omitempty`.
- `ReceiveRecipient`: the 12 request recipient strings with `omitempty`, plus `VerifiableCredentials json.RawMessage` with `omitempty` (see Open Question 3).
- Request-side nested names (`ReceiveRecipient`, `ReceiveSource`, `ReceiveSettlementInfo`) and response-side names (`Collection*`) never collide. [ASSUMED naming; within Claude's discretion]

### Pattern 4: Proving "every documented field" without round-tripping (RCV-01)

```go
// Source: AGENTS.md testing rules 1 and 6; stdlib encoding/json Decoder.DisallowUnknownFields
func TestCollection_DecodesEveryDocumentedProperty(t *testing.T) {
	raw, err := os.ReadFile("testdata/spec/get-receive-properties.json")
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields() // a spec key with no struct field fails (renamed or missing tag)
	var collection Collection
	if err := decoder.Decode(&collection); err != nil {
		t.Fatal(err)
	}
	// Walk the struct with reflect and fail on any zero leaf, except the documented
	// false or 0 examples (forceAccept, directSettlement, fiatSettlement,
	// metaData.isHighVolume, metaData.multisigEnabled, refundRetry), which a
	// separate inline-JSON test sets to true and non-zero.
}
```
The two directions together catch a flipped tag (the spec key becomes unknown, and the field stays zero) and a missing field (an unknown key) with ~40 lines instead of ~100 hand-written asserts. Also assert 3-4 typed values (`Amount` equality on a fee, `Timestamp` equality on `createdAt`, `Status` equal to `StatusPending` from the verbatim fixture) to prove the types, not only presence.

### Pattern 5: List params (RCV-06)

```go
// Source: list-receives query params (verbatim above); channels.go:77-84 values() pattern; auth.go:11
type ReceiveListParams struct {
	StartDate time.Time // zero omits; sent in UTC as 2006-01-02T15:04:05.000Z
	EndDate   time.Time
	StartAt   int       // 0 omits; base and unit unverified (CD-13)
	PerPage   int       // 0 omits (server default 100 per the guide)
	RangeBy   DateField // createdAt or updatedAt
	SortBy    DateField
	OrderBy   SortOrder // asc or desc
}

func (p ReceiveListParams) values() url.Values {
	query := url.Values{}
	if !p.StartDate.IsZero() {
		query.Set("startDate", p.StartDate.UTC().Format(timestampLayout))
	}
	// ... EndDate likewise; StartAt and PerPage via strconv.Itoa when > 0; enums when non-empty
	return query
}
```
- **Dates as `time.Time`.** The spec is `format: date-time` with a millisecond `Z` example, which is exactly `timestampLayout`. CD-38's date-only layout applies to custody lists only. Record this in the RCV-06 CHANGELOG or godoc, as CD-29 requires.
- **`StartAt` as `int`, omitted at 0.** It works for either base: under 0-based paging, 0 is the default, and under 1-based paging, omitting is safer than sending 0. The probe sends an explicit `startAt=0` through `Client.Do`, not through `List` (see the sandbox design).
- **Enums:** `DateField` (`DateFieldCreatedAt = "createdAt"`, `DateFieldUpdatedAt = "updatedAt"`) and `SortOrder` (`SortOrderAsc = "asc"`, `SortOrderDesc = "desc"`), open-set and type-prefixed, defined in `receives_list.go`. Phase 4 lists (PAY-06, SND-04) take the same three params. Neutral names avoid a rename then, and PAY-06 can move them to `enums.go`. This does not conflict with D-02, which is about `Collection` nested types. [ASSUMED naming]
- Godoc must state CD-29: the server defaults to the last 24 hours, and both dates must be set, or the default window is used.

### Anti-Patterns to Avoid
- **Passing a typed nil or an empty struct as the action body.** `post(ctx, path, (*T)(nil), &out)` or `struct{}{}` marshals to `null` or `{}`, which adds a body hash and a Content-Type and breaks CD-2. Pass the literal `nil`.
- **`fmt.Sprintf` path formats with `%s`** (the old receive.go:15-20). Use constant + escaped segment concatenation, the Phase 2 style.
- **Round-trip tests** (the old `samplePayment` encoder). Fixtures come from the spec; request bodies are asserted via `map[string]any` (AGENTS.md rule 1).
- **Asserting a suffix path** (the WIP `strings.HasSuffix`). Use exact method + `RequestURI`.
- **Bare enum constants** (`Desc`, `CreatedAt`). Type-prefixed only.
- **`t.Logf("%+v", collection)` in sandbox tests.** It prints recipient PII (REL-03 not yet done). Log `ID`, `SequenceID`, `Status` and `ErrorCode` only.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| URL validation for `redirectUrl` | a regex | `net/url.Parse` + scheme/host check | Handles IPv6, ports and userinfo; url.Parse lowercases the scheme |
| Query strings | string concatenation | `url.Values` + `Encode()` | AGENTS.md rule; escaping |
| UUID for the not-found probe | a `github.com/google/uuid` dependency | 16 bytes from `crypto/rand` + `fmt.Sprintf("%x-%x-%x-%x-%x", ...)` with the version/variant bits set | No new dependency allowed |
| Aggregated validation errors | a custom multi-error type | `errors.Join` + `*ValidationError` | Existing pattern; callers use `errors.As` |
| Money or time decoding | float64, `time.Time` | `Amount`, `Timestamp` | CD-8, CD-9 |
| Field-coverage assertions | 100 hand-written `if` lines | `Decoder.DisallowUnknownFields` + reflect non-zero walk | Both directions of tag drift caught |

**Key insight:** the transport, signing, error typing and decoding are already correct. This phase is types, guards and tests. Any new helper in `client.go` is a smell.

## Runtime State Inventory

This phase renames a public API (`PaymentsService` → `ReceivesService`, `Client.Payments` → `Client.Receives`).

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| Stored data | None. The library stores nothing. Sandbox receives created by tests persist server-side under unique `sdk-test-*` sequence IDs and expire on their own | none |
| Live service config | None. No webhook registrations or dashboards reference the Go type names | none |
| OS-registered state | None | none |
| Secrets and env vars | `YC_API_KEY`, `YC_SECRET_KEY`, `YC_SANDBOX` and `YC_SANDBOX_WRITE` are unchanged | none |
| Build artifacts / consumers | In-repo references to the old API: `paths_test.go:123-230`, `examples/quickstart/main.go:44-78`, `README.md` "### Payments" (lines 90-130) and line 182 (`client.Payments.Get` in the error-handling snippet) | Code edits in RCV-01. External consumers are pre-v1 (breaking changes allowed), so add a CHANGELOG "Changed (breaking)" entry |

## Common Pitfalls

### Pitfall 1: A typed nil body breaks bodyless signing
**What goes wrong:** Accept is signed with a body hash, or sends `null` with `Content-Type: application/json`. The sandbox then returns 401, or 400 for an unexpected body.
**Why it happens:** `body any` holding `(*T)(nil)` is `!= nil` (client.go:57).
**How to avoid:** Pass the literal `nil` in `postReceiveAction`. The offline test asserts `len(recorded()[0].Body) == 0` and no Content-Type (the fake server already reports the latter).
**Warning signs:** The fake server message "Content-Type ... set on an empty body".

### Pitfall 2: The not-found probe uses a non-UUID ID and gets 400
**What goes wrong:** `Get(ctx, "does-not-exist")` returns 400 `ValidationError` ("invalid request parameters"), not 404. The ID is "Unique collection identifier (UUID)".
**How to avoid:** Generate a syntactically valid random UUIDv4 for D-10's not-found probe. Log `StatusCode` and `Code` before asserting, so the human can report the code for the CD error table.

### Pitfall 3: Tolerant types are still strict about `""`
**What goes wrong:** A sandbox response with `"amount": ""` or `"expiresAt": ""` fails the whole decode. `Amount` treats an empty string as an error (amount.go godoc, CD-9). `Timestamp` with `""` fails `time.Parse`.
**How to avoid:** Nothing to change pre-emptively (null decodes fine). The sandbox tests surface it. If it happens, record it and widen the type in a follow-up. Do not silently loosen it in this phase.
**Warning signs:** `yellowcard: decode response: yellowcard: invalid amount ""`.

### Pitfall 4: Sending empty optional strings
**What goes wrong:** Without `omitempty`, an unset `recipient.additionalIdType` goes out as `""`. The server may validate present-but-empty fields differently from absent ones.
**How to avoid:** Put `omitempty` on every optional request field (Pattern 3). Assert absence in the request-body test with `map[string]any` (`_, present := body["redirectUrl"]` is false when unset).

### Pitfall 5: The paged list is not stable while the probe runs
**What goes wrong:** With `orderBy=desc`, a receive created mid-probe shifts every page, and the startAt comparison gives a false answer.
**How to avoid:** The probe sets both dates (a fixed past window ending before the probe starts), `sortBy=createdAt` and `orderBy=asc`.

### Pitfall 6: The invalid-state probe picks a state that is actually allowed
**What goes wrong:** "Cancel an accepted one" can succeed, because cancel is allowed in `pending`/`processing`, which is where an accepted receive goes.
**How to avoid:** Use a state the spec forbids. **Cancel a freshly submitted receive in `pending_approval`** (cancel is allowed only in `pending`/`processing`), or **refund a `pending_approval` receive** (refund needs `complete`). Then deny it to tidy up.

### Pitfall 7: The xor check and zero amounts
**What goes wrong:** Callers set `Amount: &Amount{}` intending "unset".
**How to avoid:** Document that presence (non-nil) is what counts. A zero amount is sent and the server decides. Do not add a positivity rule (it is not in D-05).

### Pitfall 8: HTML escaping in a redirectUrl with a query
`json.Marshal` turns `&` into `&`. CD-6 keeps this, because the server hashes raw bytes. The submit sandbox test could use a redirectUrl with `?a=1&b=2` to verify CD-6 at no extra cost. That would make `redirectUrl` present, though, so run it as a second submit, separate from the D-10 redirectUrl-omitted probe. [optional]

## Sandbox Probe Designs (D-10, D-11)

Every probe test logs the facts the CD update needs, then asserts. The human pastes the output at the D-12 checkpoint.

**Shared submit fixture for sandbox tests** (helper in `receives_submit_test.go`, unique name, e.g. `sandboxReceiveSubmitParams(t, name string)`): NG bank receive, `ChannelType: ChannelTypeBank`, `Country: "NG"`, `Currency: "NGN"`, `LocalAmount: 80000` (the spec example value), `CustomerType: CustomerTypeRetail`, `CustomerUID: "sdk-test"`, the full retail recipient from the spec `nigeriaBankTransfer` example (including the NG additional ID, because the server may enforce it even though the SDK does not), and `Source{AccountType: AccountTypeBank, AccountNumber: sandbox.SuccessBankAccount, AccountName: name}`. No `redirectUrl`. [ASSUMED: NG bank receive is enabled for the sandbox account and 80000 NGN is within limits. If the first run fails with a limit or channel error, switch to values from `ReferenceData.GetCountryConfig` for NG/NGN.]

| Probe | Test (owner) | Steps | Records into |
|-------|--------------|-------|--------------|
| Body-hash POST, no channelId, redirectUrl optional | `TestSandboxSubmitReceive` (RCV-02, write) | Submit fixture; assert ID non-empty, `SequenceID` echoes; log status | CD-6, CD-30 → `yes (date, RCV-02)`; redirectUrl-omitted note on CD-33's row or a new CD |
| Lookup + not found | `TestSandboxGetReceive` (RCV-03, write for the lookup part) | Submit; `Get(id)` and `GetBySequenceID(seq)` return the same ID; random UUID → `IsNotFound`; log `Code` | CD-8, CD-20 verified; Error codes table: actual 404 code for receives |
| Bodyless POST | `TestSandboxAcceptDenyReceive` (RCV-04, write) | Submit → Accept → no error; submit second → Deny → status `denied` | CD-2 → verified |
| Invalid state | `TestSandboxReceiveInvalidState` (RCV-05, write) | Submit (no forceAccept, so `pending_approval`) → Cancel → assert `IsInvalidState`, logging status and code; then Deny | CD-15 verified for receives, or a new finding if the code differs |
| Refund happy path | `TestSandboxRefundReceive` (RCV-05, write) | Submit with name `"Ada " + sandbox.RefundSuccessMarker + " Okafor"` → Accept → poll `Get` every 5 s up to 150 s for `StatusComplete` (else `t.Skip`) → Refund → status in {`pending_refund`, `refund_processing`, `refunded`} | Note in CD-15 or GAP; Discretion: 5 s / 150 s |
| startAt base and unit | `TestSandboxListReceives` (RCV-06; read-only for the list, but it needs ≥4 receives in the window, so it submits 4 when `YC_SANDBOX_WRITE=1`) | Fixed window [now−7d, probe start], `sortBy=createdAt`, `orderBy=asc`, `perPage=2`; fetch the reference `perPage=10` page with no startAt; then `startAt` 0, 1, 2 **via `client.Do`** (so an explicit 0 is sent); log the ID lists | CD-13 (EXT-03 reads it) |

**Reading the startAt probe** (reference order R = [r0, r1, r2, r3, ...]):
- 0-based item offset: startAt 0 → [r0, r1], 1 → [r1, r2], 2 → [r2, r3]
- 1-based item offset (the guide): 0 → error, or the same as 1; 1 → [r0, r1]; 2 → [r1, r2]
- 0-based page index: 0 → [r0, r1], 1 → [r2, r3]
- 1-based page index: 1 → [r0, r1], 2 → [r2, r3]

`perPage=2` is required. With `perPage=1`, items and pages are indistinguishable.

PaymentExpired: not probed. It needs a receive to pass `expiresAt` (30 minutes in the spec example). Godoc on Accept and Deny says `IsExpired` may be true per the errors guide, and the CD-15 row notes "receives: unverified".

## Code Examples

### Bodyless action methods (RCV-04, RCV-05)
```go
// Accept approves a receive awaiting approval (status pending_approval) and
// returns the updated collection. It sends a POST with no body (CD-2). An
// empty or dot-segment id returns *ValidationError and sends no request.
// https://sandbox.api.yellowcard.io/business/receive/{id}/accept
func (s *ReceivesService) Accept(ctx context.Context, id string) (*Collection, error) {
	return s.postReceiveAction(ctx, id, "accept")
}
```

### Offline action test (fake server, exact path, empty body)
```go
// Source: fakeserver_test.go conventions; countryconfig_test.go:15-32
client, server := newFakeServer(t, map[string]fakeRoute{
	"POST /business/receive/a%2Fb/accept": {status: http.StatusOK, fixture: "spec/accept-receive.json"},
})
collection, err := client.Receives.Accept(context.Background(), "a/b")
// assert err == nil; recorded()[0].Method == "POST";
// RequestURI == "/business/receive/a%2Fb/accept"; len(Body) == 0; collection.Status == StatusPending
```
An invalid-state test uses a route with `status: http.StatusBadRequest` and a fixture containing `{"code":"PaymentInvalidState",...}`. The spec documents that code only in `errors-api.md`, which gives no JSON example. Assemble the fixture from the errors-guide code plus the reference page's 400 envelope shape, and note that provenance in the test godoc.

### Fixture slugs (Claude's discretion; recommended)
- Verbatim example (one copy per slug, so each job owns its file): `testdata/spec/submit-receive-africa.json`, `get-receive.json`, `get-receive-by-sequence-id.json`, `accept-receive.json`, `deny-receive.json`, `cancel-receive.json`, `refund-receive.json`.
- `testdata/spec/list-receives.json`: `{"collections": [<item example>]}`. The envelope key comes from the schema, the item is verbatim.
- `testdata/spec/get-receive-properties.json`: one object assembled from **every** per-property `example` of the get-receive 200 schema (all 101 have one; verified). It is a new suffix convention. The RCV-01 test godoc states the provenance. It is owned by RCV-01.
- `testdata/spec/receive-invalid-state.json` (RCV-05) and `receive-not-found.json` (RCV-03, `{"code":"NotFoundError","message":"resource not found"}` from the get-receive 404 schema examples).

## State of the Art

| Old Approach (receive.go) | Current Approach | When Changed | Impact |
|---------------------------|------------------|--------------|--------|
| `PaymentsService.Create` | `ReceivesService.Submit` | RCV-01/02 | Breaking rename |
| `int` amounts, `time.Time` | `Amount`, `Timestamp` | FND-05 | Decimal-safe; ISO and ms tolerant |
| `ChannelId` sent | no channelId | CD-30 | Matches spec `required` |
| `fmt.Sprintf("%s")` paths | escaped segment + dot guard | FND-07 | Path-injection safe |
| `ReceiveQuery` with `url:` tags (unused) | `ReceiveListParams.values()` | RCV-06 | Phase 2 style |

**Deprecated/outdated:** `SortRangeBy`, `OrderBy` and the bare constants `CreatedAt`, `UpdatedAt`, `Desc`, `Asc` are removed (naming grammar).

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | The NG bank receive with `localAmount` 80000 and `SuccessBankAccount` as the source account is accepted by the sandbox and reaches `complete` after accept | Sandbox probes | Sandbox tests fail on limits or channel; switch to country-config values or a momo receive |
| A2 | The success account number applies to `source.accountNumber` on a **bank** receive (the guide shows only a momo receive example) | Sandbox probes | Refund happy path never reaches `complete`; D-11 skip path triggers |
| A3 | Sandbox completion happens within ~150 s | D-11 design | Refund test skips; no failure |
| A4 | Line estimates (~150 for collection.go, ~200 for receives_submit.go) | File layout | A file nears 300; split validation into its own file |
| A5 | Names `ReceiveRecipient`/`ReceiveSource`/`ReceiveSettlementInfo`, `Collection*`, `DateField`, `SortOrder`, `pathSegment`, `postReceiveAction` | Patterns | Rename only; discretion items |
| A6 | `settlementStatus` decodes into `Status` (its example `settlement_complete` is a `Status` constant); `errorCode` stays plain `string` | Collection types | Low; both are open strings at runtime |
| A7 | The server returns a `PaymentInvalidState` code for cancel in `pending_approval` | Invalid-state probe | The probe reveals a different code; CD-15 then needs a decision (not a silent fix) |

## Open Questions

1. **D-01 lists `settlementInfo` as a response field, but no receive response schema documents it.**
   - What we know: the get, submit, action and list schemas have no `settlementInfo` property. It appears only in the `directSettlement` description ("the crypto leg is handled via settlementInfo"). The schemas have no `additionalProperties` either.
   - Recommendation: follow D-01's own principle, "every documented field", and **omit** it. Add it when a sandbox response shows it (the RCV-02/05 sandbox runs with directSettlement would reveal it). Raise this with the user at plan time, because D-01 names it explicitly. If the user wants it anyway, reuse the request-side `ReceiveSettlementInfo` type for decoding (no new type).
2. **Guide-only fields `depositId`, `withdrawalId` and `refundSessionId`** (list guide), and the "~45" source count (actually 38).
   - Recommendation: the reference schemas are the source of truth (CD-31 cites them). Omit the guide-only fields. Correct "~45" to 38 in the plan.
3. **`recipient.verifiableCredentials`** (request, an opaque object for tbDEX).
   - Recommendation: `json.RawMessage` with `omitempty`. It is documented in the Africa shape, costs one line, and invents no structure. The alternative is to omit it and point to `Client.Do`.
4. **`settlementInfo.destinationVaultId` when `internalVault` is true** ("Requires destinationVaultId") is a description-only rule outside CD-32.
   - Recommendation: do not check it (D-05 limits checks to CD-32). Mention it in godoc.
5. **One `receives_actions.go` (D-14) vs two parallel jobs.** See File Layout. Recommendation: split the files.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | all | ✓ | go1.27.3 (module floor 1.26) | — |
| Network to `sandbox.api.yellowcard.io` + `.env.test` | sandbox tests, the example (human-run, D-12) | not probed (agents must not read `.env.test`) | — | Tests skip cleanly without `YC_SANDBOX=1` |
| golangci-lint | AGENTS.md "if installed" | ✗ | — | `go vet` (CI adds lint in REL-01) |

**Missing dependencies with no fallback:** none for the offline gates. The sandbox gates need the human run (D-12).

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` (no assertion library), fake server `fakeserver_test.go`, sandbox gate `sandbox_test.go` |
| Config file | none |
| Quick run command | `go test -count=1 -run 'Receive|Collection' ./...` |
| Full suite command | `go build ./... && go vet ./... && go test ./... && go test -race ./...` |
| Sandbox (human, D-12) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run 'TestSandbox.*Receive' ./...` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| RCV-01 | Every documented property decodes; no unknown spec key; typed values (`Amount`, `Timestamp`, `Status`); unknown enum values decode | unit (fixture) | `go test -run 'TestCollection_' ./...` | ❌ Wave 0: `collection_test.go`, `testdata/spec/get-receive-properties.json` |
| RCV-01 | `Client.Receives` wired; `Payments` gone; ID guard rejects `""`, `.`, `..` without a request; segment escaped | unit (fake server) | `go test -run 'TestReceivesService_' ./...` | ❌ `receives_test.go` |
| RCV-02 | Validate rule table (13 rules, each with a positive and a negative case); D-07 enum rejection; joined errors carry dotted fields | unit | `go test -run 'TestReceiveSubmitParams_Validate' ./...` | ❌ `receives_submit_test.go` |
| RCV-02 | Invalid params never reach the server (`len(recorded()) == 0`) | unit (fake server) | `go test -run 'TestReceivesService_Submit_InvalidNeverSent' ./...` | ❌ |
| RCV-02 | POST `/business/receive` exact; body via `map[string]any` (no `channelId`; optional fields absent; `directSettlement:false` sent for `new(false)`); 201 fixture decodes | unit (fake server) | `go test -run 'TestReceivesService_Submit' ./...` | ❌ `testdata/spec/submit-receive-africa.json` |
| RCV-02 | Submit accepted by the real sandbox (body-hash signing, no channelId, no redirectUrl) | sandbox (write) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxSubmitReceive ./...` | ❌ |
| RCV-03 | GET exact paths (no `/v2`); escaped IDs; 404 fixture → `IsNotFound` | unit (fake server) | `go test -run 'TestReceivesService_Get' ./...` | ❌ |
| RCV-03 | Lookup by ID and by sequence ID agree; random UUID → `IsNotFound`; code logged | sandbox | `... -run TestSandboxGetReceive` | ❌ |
| RCV-04 | Accept/Deny: exact POST path, `len(Body)==0`, no Content-Type, fixture decodes | unit (fake server) | `go test -run 'TestReceivesService_(Accept|Deny)' ./...` | ❌ |
| RCV-04 | Bodyless POST accepted by the sandbox; deny → `denied` | sandbox (write) | `... -run TestSandboxAcceptDenyReceive` | ❌ |
| RCV-05 | Cancel/Refund exact paths, empty body; `PaymentInvalidState` fixture → `IsInvalidState` and `IsValidation` | unit (fake server) | `go test -run 'TestReceivesService_(Cancel|Refund)' ./...` | ❌ `testdata/spec/receive-invalid-state.json` |
| RCV-05 | Invalid-state probe; refund happy path (skip on timeout) | sandbox (write) | `... -run 'TestSandbox(ReceiveInvalidState|RefundReceive)'` | ❌ |
| RCV-06 | Query encoding per field (dates in `timestampLayout` UTC, zero values omitted, escaping); exact `/business/receives/` with trailing slash; `collections` envelope decodes | unit (fake server) | `go test -run 'TestReceivesService_List' ./...` | ❌ `testdata/spec/list-receives.json` |
| RCV-06 | startAt base/unit probe logged | sandbox | `... -run TestSandboxListReceives` | ❌ |
| RCV-07 | Example builds | build | `go build ./examples/...` | ❌ `examples/receives/main.go` |
| RCV-07 | Example runs submit → get → accept | manual (human, sandbox) | `go run ./examples/receives` | ❌ |

### Sampling Rate
- **Per task commit:** `go test -count=1 -run 'Receive|Collection' ./... && go vet ./...`
- **Per wave merge:** `go build ./... && go vet ./... && go test ./... && go test -race ./...`
- **Phase gate:** full suite green, plus each requirement's sandbox test reported passing (or a recorded CD reason) at its `checkpoint:human-verify`, before `/gsd-verify-work`.

### Wave 0 Gaps
- [ ] `testdata/spec/*.json`: 7 verbatim copies + list envelope + properties fixture + 2 error fixtures (each owned by its requirement's job)
- [ ] RCV-01 must delete `TestServicePaths_Receives` in `paths_test.go` in the same commit that deletes `receive.go`, or the build breaks
- [ ] A UUID helper for the not-found probe (test-only, unique name, e.g. `randomReceiveUUID(t)`)
- [ ] No framework install needed

## Security Domain

`security_enforcement: true`, ASVS level 1.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes (existing) | YcHmacV1 signing in `client.go`/`auth.go`. This phase adds no auth code; it must not bypass `do()` |
| V3 Session Management | no | stateless signed requests |
| V4 Access Control | no | server-side |
| V5 Input Validation | yes | `Validate()` (D-05..D-08), `pathSegment` dot-segment guard + `url.PathEscape`, `url.Values` for queries, `redirectUrl` scheme allow-list (http/https only, which blocks `javascript:` and `file:`) |
| V6 Cryptography | no new | reuse the signer; never hand-roll |
| V7 Error Handling and Logging | yes | Errors never echo credentials; sandbox tests log only ID, status and code, never `%+v` of PII-bearing types (REL-03 pending) |
| V8 Data Protection | partial | PII in `Collection`/`ReceiveRecipient` is unmasked until REL-03 (D-04, accepted). Do not add logging |
| V12 / V13 API | yes (existing) | 10 MiB response cap (CD-18; `qrCodeImageSrc` can be large), redirects refused (CD-7) |

### Known Threat Patterns

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Path traversal or injection via `id` (`../account`, `a/b`) | Tampering | `pathSegment`: reject `""`, `.`, `..`; `url.PathEscape` everything else; offline test with `"a/b c?d"` |
| Query injection via list params | Tampering | `url.Values.Encode()` |
| Open redirect or scheme abuse via `redirectUrl` | Spoofing | http/https + host required locally; the server also validates |
| Double submit after timeout | Repudiation / financial | SDK never retries; `GetBySequenceID` recovery (EXT-04) documented in Submit godoc |
| Credential exposure in tests | Information disclosure | Agents never read `.env.test` (D-12); the human runs sandbox tests |
| PII in logs | Information disclosure | No logging in the library; tests log IDs only |

## Project Constraints (from CLAUDE.md / AGENTS.md)

- Go module floor 1.26; stdlib + `shopspring/decimal` only; no new runtime dependency.
- Files under 300 lines; functions do one thing; no commented-out code; explicit error handling; imports grouped stdlib / external / internal.
- Errors: `*APIError` for HTTP ≥ 400 (never wrapped by services), `*ValidationError` for local checks, other errors wrapped with the `yellowcard:` prefix and `%w`.
- Paths are exact constants with significant trailing slashes; every user segment uses `url.PathEscape` with an empty/dot guard; every query uses `url.Values`.
- Enums are open-set with type-prefixed constants; initialisms `ID`, `URL`, `API`; params `<Resource><Action>Params`; responses are singular nouns (`Collection`).
- Testing rules 1-7 (no round-trip, exact method and path, reference-signer verification, sandbox opt-in with `uniqueSequenceID` and `sandbox` values, mutation check, formatter safety); new test helper names unique in package `yellowcard`.
- Sandbox runs with `-count=1`; never read or commit `.env.test`; never push; **no `Co-Authored-By` or AI-attribution trailers**; factory job branches never edit `.planning/`.
- Each job adds its own `CHANGELOG.md` `[Unreleased]` entry and README line.

## Sources

### Primary (HIGH confidence)
- docs.yellowcard.engineering/reference/{submit-receive-africa, get-receive, get-receive-by-sequence-id, accept-receive, deny-receive, cancel-receive, refund-receive, list-receives}.md: OpenAPI JSON parsed this session (schemas, required lists, enums, examples, page prose)
- docs.yellowcard.engineering/docs/list-collections-guide-api.md: defaults, startAt example, both-dates rule
- docs.yellowcard.engineering/docs/errors-api.md: transaction error codes
- docs.yellowcard.engineering/docs/sandbox-testing-api.md: magic values, refund simulation
- Repository files read this session: `yellowcard.go`, `enums.go`, `errors.go`, `client.go`, `receive.go`, `channels.go`, `countryconfig.go`, `networks.go`, `fakeserver_test.go`, `sandbox_test.go`, `sandbox_gate_test.go`, `countryconfig_test.go`, `paths_test.go`, `amount.go`, `timestamp.go`, `sandbox/sandbox.go`, `examples/quickstart/main.go`, `examples/referencedata/main.go`, `AGENTS.md`, `docs/CONTRACT-DECISIONS.md`, `docs/GAP-REPORT.md`, `CHANGELOG.md`, and `git diff main wip/pre-planning`

### Secondary (MEDIUM confidence)
- none

### Tertiary (LOW confidence)
- Sandbox runtime behaviour (A1-A3, A7): only the D-12 runs can confirm it

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH. No new dependencies; all reused types read this session.
- Spec shapes: HIGH. Parsed from the official OpenAPI JSON this session.
- Architecture and file plan: HIGH for the patterns (they mirror Phase 2); MEDIUM for the line estimates.
- Sandbox behaviour: MEDIUM/LOW. That is exactly what D-10 probes.

**Research date:** 2026-11-30
**Valid until:** 2026-12-30 (spec pages updated 2026-11-11; re-check `updatedAt` on the reference pages before executing)
