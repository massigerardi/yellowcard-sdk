# Phase 3: Receives (Africa) - Context

**Gathered:** 2026-11-30
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 3 delivers a `client.Receives` service (`ReceivesService`) that replaces the misnamed `PaymentsService` and covers the Africa collection lifecycle end to end:

- **RCV-01:** the service and the `Collection` response type (every documented field), with `receive.go` / `receive_test.go` and `Client.Payments` removed.
- **RCV-02:** `Submit` (`POST /business/receive`) with `ReceiveSubmitParams` and local validation before any network call.
- **RCV-03:** `Get` (`GET /business/receive/{id}`) and `GetBySequenceID` (`GET /business/receive/sequence-id/{id}`).
- **RCV-04:** `Accept` and `Deny` (bodyless `POST /business/receive/{id}/accept|deny`).
- **RCV-05:** `Cancel` and `Refund` (bodyless `POST /business/receive/{id}/cancel|refund`), with invalid state surfacing as `IsInvalidState`.
- **RCV-06:** `List` (`GET /business/receives/`) with date, paging and sort filters, decoding the `collections` envelope.
- **RCV-07:** `examples/receives` (submit, get, accept) runnable against the sandbox with values from the `sandbox` package.

Only the Africa request shape is modelled (CD-28). The LATAM receive variant is NXT-09. Corridor rules (Nigerian additional ID, ZA/CI `redirectUrl`) are EXT-05. List iterators are EXT-03. PII masking is REL-03. None of these is built here.

</domain>

<decisions>
## Implementation Decisions

### Carried forward (not re-decided)
- Phase 1 D-01..D-05 code style (minimum code, small files under 300 lines, one-thing functions, no commented-out code, explicit errors) applies to every plan, as written in `AGENTS.md` "Code style".
- Phase 1 D-09: `DirectSettlement` is `*bool` with `omitempty`; callers write `new(false)`.
- Phase 1 D-10 / D-18 and CD-15: `IsInvalidState` = Code `PaymentInvalidState`, `IsExpired` = Code `PaymentExpired`, `IsNotFound` = status 404 (covers both `CollectionNotFoundError` and `NotFoundError`).
- `docs/CONTRACT-DECISIONS.md` already settles: CD-2 (bodyless POST: no body, no hash, no Content-Type), CD-8 (receive timestamps are ISO strings, decoded with `Timestamp`), CD-10 (lowercase open-set `Status`), CD-13 (`startAt` passed through unchanged), CD-17 / CD-20 (exact path constants, `/business/receives/` keeps its trailing slash, no `/v2`), CD-28 (Africa shape only), CD-29 (list sends only the dates the caller sets; godoc documents the 24-hour default window), CD-30 (no `channelId` in the submit request; the response `channelId` is decoded), CD-31 (one `Collection` type for every receive response, union of fields), CD-32 (`settlementInfo` rules, no `walletTag`), CD-33 (NG additional ID goes to EXT-05; institution email not required).
- `docs/GAP-REPORT.md` "WIP verdicts" apply: keep the `Validate()` + `errors.Join` pattern, the `validReceiveRequest()` fixture-builder pattern, `hasValidationError` / `flattenErrors`, and the "invalid request never reaches the server" test. Rework or discard the rest as listed there.

### Collection type breadth (RCV-01)
- **D-01:** `Collection` models **every documented field** of the receive responses (union across submit, get, actions and list per CD-31), including the full response `source` object (all ~45 documented properties of the generic payout schema: bank, momo, PIX, routing, sort code, Asia KYC fields and so on), `recipient` (including `additionalId*`, `business*`, `alias`), `bankInfo` (`branchCode`, `paymentLink`, `pixCopyPasteCode`, `qrCodeImageSrc`), `settlementInfo`, `travelRuleData`, `reference`, `redirectUrl`, every fee pair (service, network, partner, refund), `refundRetry`, `forceAccept`, `directSettlement`, `fiatSettlement`, `settlementStatus`, `errorCode`, `fiatWallet`, `customerUID`. Money is `Amount`, time is `Timestamp`, `status` is `Status`. No `apiKey` (the spec strips it). The `source` struct will be large and mostly empty for Africa receives. That is accepted.
- **D-02:** Nested types are **receive-specific** (named for collections, e.g. `CollectionSource`, `CollectionRecipient`, `CollectionBankInfo`; exact names are Claude's discretion within the AGENTS.md naming grammar). No neutral shared types for Phase 4: Phase 4 decides on reuse when it reads the Payments/Sends schemas (avoids a speculative abstraction, Phase 1 D-01).
- **D-03:** `metaData` decodes into a typed struct with only the documented `isHighVolume` and `multisigEnabled` booleans. Undocumented keys are dropped. No `map[string]any` and no custom `UnmarshalJSON`.
- **D-04:** No PII masking in Phase 3. `Collection`, its recipient and source types are left for REL-03 (Phase 9), which masks every service with one pattern.

### Validation strictness (RCV-02)
- **D-05:** `Validate()` enforces exactly: the submit-receive-africa schema's `required` list, plus the explicit RCV-02 rules: amount **xor** localAmount, `source.accountType` present, momo requires `source.accountNumber` and `source.networkId`, `redirectUrl` must parse as an absolute `http` or `https` URL when set, plus the CD-32 `settlementInfo` rules when `directSettlement` is true. Rules stated only in field descriptions (the retail KYC set per `customerType`, the NG additional ID, institution email) are **not** checked locally.
- **D-06:** `sequenceId` is checked for non-empty only. No length or charset check unless the receive spec itself states one.
- **D-07:** The request enums `customerType`, `source.accountType` and `channelType` **reject values outside the submit spec's documented sets** (`retail` / `institution`, `bank` / `momo`, `bank` / `momo`), using the FND-06 constants (`CustomerTypeRetail`, `CustomerTypeInstitution`, `AccountTypeBank`, `AccountTypeMomo`, `ChannelTypeBank`, `ChannelTypeMomo`). This is a deliberate exception to CD-25's "no per-endpoint enum check" for the receive-submit request. RCV-02 records it as a new numbered CD entry that cites CD-25. Responses still decode unknown values (open-set types unchanged). — **Reversibility:** reversible — pre-v1, and removing a local check widens accepted input without breaking callers.
- **D-08:** `func (p ReceiveSubmitParams) Validate() error` is public. It returns `errors.Join` of `*ValidationError` with JSON dotted field paths (`source.accountNumber`, `settlementInfo.walletAddress`). `Submit` calls it first and sends no request on failure. ID-taking methods reject an empty or dot-segment ID with `*ValidationError` before building the path (AGENTS.md rule).

### Sandbox coverage
- **D-09:** Every endpoint requirement (RCV-02..RCV-06) has an opt-in sandbox test (`YC_SANDBOX=1`; mutating ones also `YC_SANDBOX_WRITE=1`), using `uniqueSequenceID(t)` and values from `github.com/ambulando/yellowcard-sdk/sandbox`. Submit, get, accept and deny are the success-criteria minimum.
- **D-10:** The sandbox tests also probe the open contract questions, and each result is written into `docs/CONTRACT-DECISIONS.md` (sandbox-verified column or error-code table):
  - **Bodyless POST (RCV-04):** accept with no body succeeds, so CD-2 is marked sandbox-verified.
  - **redirectUrl omitted (RCV-02):** a submit without `redirectUrl` for a non-ZA/CI country is accepted. Record the result.
  - **Not found (RCV-03):** `Get` of a random UUID returns 404 and `IsNotFound`. Record which code the API sends (`CollectionNotFoundError` or `NotFoundError`).
  - **Invalid state (RCV-05):** an action on a receive in the wrong state (e.g. refund a still-pending receive, or cancel an accepted one) asserts `IsInvalidState`, so CD-15 is marked sandbox-verified for receives.
  - **startAt base (RCV-06):** list with `startAt` 0 and 1 and compare, and record whether the base is 0 or 1 and whether the unit is items or pages in CD-13. EXT-03 still owns the iterators but consumes this result.
- **D-11:** The refund sandbox test runs the **full happy path**: submit with the `sandbox.RefundSuccessMarker` name marker, accept, poll `Get` until `complete` (about 2 minutes), then `Refund` and assert a refund status (`pending_refund`, `refund_processing` or `refunded`). If the receive is not `complete` within the timeout, the test calls `t.Skip` with a clear message rather than failing. The invalid-state probe (D-10) still covers the error path.
- **D-12:** Sandbox tests are run **by the user at a per-requirement `checkpoint:human-verify`**: the user runs `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run Sandbox<...> ./...` and reports the result. Agents never read `.env.test` or handle credentials (Phase 1 D-13). Each CD update in D-10 is written from the reported result.

### Plan shape and route
- **D-13:** **One plan per requirement** (7 plans: RCV-01..RCV-07), each mapping 1:1 to a factory job run through `/factory from-gsd 3`. Dependencies follow REQUIREMENTS.md: RCV-02..RCV-06 after RCV-01; RCV-04 and RCV-05 after RCV-02; RCV-07 after RCV-02, RCV-03 and RCV-04.
- **D-14:** **Per-operation files**, mirroring Phase 2: `receives.go` (the `ReceivesService` struct, path constants, and the `Collection` types, or a separate `collection.go` if `receives.go` would pass 300 lines), `receives_submit.go`, `receives_lookup.go`, `receives_actions.go`, `receives_list.go`, each with its own `_test.go`. This keeps parallel factory jobs from editing the same file. RCV-01 deletes `receive.go` and `receive_test.go`, removes `PaymentsService` and the `Client.Payments` field, and adds `Client.Receives`. (Phase 4 PAY-01 re-adds a `Payments` service for generic payments.)
- **D-15:** Method set on `ReceivesService`: `Submit(ctx, ReceiveSubmitParams)`, `Get(ctx, id)`, `GetBySequenceID(ctx, sequenceID)`, `Accept(ctx, id)`, `Deny(ctx, id)`, `Cancel(ctx, id)`, `Refund(ctx, id)`, `List(ctx, ReceiveListParams)`.
- **D-16:** Every method except `List` returns `(*Collection, error)`, including the four actions (the spec returns the full collection). `List` returns `([]Collection, error)`, decoded from the `collections` envelope.
- **D-17:** RCV-01 removes the receive calls from `examples/quickstart/main.go` (it keeps only reference-data calls, per the WIP verdict) and replaces the README "Payments" section with a "Receives" section for the new API, so the module builds and the README stays accurate. REL-04 does the final README rewrite. Each requirement job adds its own `CHANGELOG.md` `[Unreleased]` entry and README line (Phase 2 pattern).

### Plan-time amendments (after research, 2026-11-30)
- **D-18:** `Collection` **includes** a response `settlementInfo` field even though no receive response schema documents it (it appears only in the `directSettlement` description). It decodes by reusing the request-side `ReceiveSettlementInfo` type (no new type). The guide-only list fields `depositId`, `withdrawalId` and `refundSessionId` are **omitted** (not in any reference schema). The response `source` has 38 documented properties, not ~45 (corrects D-01's estimate).
- **D-19:** D-14's single `receives_actions.go` is **split** into `receives_accept_deny.go` (RCV-04) and `receives_cancel_refund.go` (RCV-05), each with its own `_test.go`. RCV-01 creates the shared bodyless-action helper in `receives.go`, so RCV-04 and RCV-05 run in parallel without touching the same file.

### Claude's Discretion
- Exact Go names of the nested receive types (D-02), within the AGENTS.md naming grammar and initialism rule.
- Whether the `Collection` types live in `receives.go` or a separate `collection.go` (D-14); decide by the 300-line limit.
- `ReceiveListParams` field types: dates as `time.Time` formatted for the query vs `string`; sort fields as typed open-set enums. Pick the simplest form consistent with CD-29 and CD-38's precedent, and record anything non-obvious.
- Type of `errorCode` (plain `string` or an open-set typed string with constants for the documented values).
- Poll interval and exact timeout for the refund happy path (D-11), within about 2 minutes.
- `testdata/spec/` fixture slugs for each receive operation, following the AGENTS.md slug rule.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Scope and requirements
- `.planning/ROADMAP.md` § "Phase 3: Receives (Africa)": goal, success criteria, research questions
- `.planning/REQUIREMENTS.md` § "Receives (Africa)" (RCV-01..RCV-07), the intra-phase dependency line for Phase 3, and Out of Scope (undocumented `channelId`)
- `.planning/PROJECT.md` "Key Decisions"

### Contract decisions and audit
- `docs/CONTRACT-DECISIONS.md`: CD-2, CD-8, CD-10, CD-13, CD-15, CD-17, CD-20, CD-25, CD-28, CD-29, CD-30, CD-31, CD-32, CD-33, and the "Error codes" table
- `docs/GAP-REPORT.md` § "Receives" (operation table and ambiguities) and § "WIP verdicts (wip/pre-planning)"
- Branch `wip/pre-planning` at `6398932`: source of the "keep" items (`git diff main wip/pre-planning -- receive.go receive_test.go examples/quickstart/main.go`)

### API spec (via the `yellowcard` MCP server, spec title "Yellowcard B2B Payments API (reference)")
- `POST /business/receive` (Submit Receive Request - Africa): request schema, `required` list, field descriptions
- `GET /business/receive/{id}`, `GET /business/receive/sequence-id/{id}`
- `POST /business/receive/{id}/accept`, `/deny`, `/cancel`, `/refund`
- `GET /business/receives/` (`collections` envelope, `startAt`, `perPage`, dates, sort)

### Conventions and harnesses
- `AGENTS.md`: architecture rules, naming grammar, code style, testing rules (fake server, fixtures, sandbox gating), Definition of Done
- `.planning/phases/01-audit-foundations/01-CONTEXT.md`: Phase 1 decisions D-01..D-19
- `.planning/research/FEATURES.md` (RCV rows), `.planning/research/PITFALLS.md` (sequenceId, receive pitfalls)
- `sandbox/sandbox.go`: success and failure momo/bank values, `RefundSuccessMarker`, `RefundFailureMarker`

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `enums.go`: `Status` (every documented receive status), `ChannelType` (`ChannelTypeBank`, `ChannelTypeMomo`), `CustomerType` (`CustomerTypeRetail`, `CustomerTypeInstitution`), `AccountType` (`AccountTypeBank`, `AccountTypeMomo`).
- `amount.go` (`Amount`), `timestamp.go` (`Timestamp`), `errors.go` (`*APIError`, `*ValidationError`, `IsNotFound`, `IsInvalidState`, `IsExpired`).
- `fakeserver_test.go`: `newFakeServer(t, routes)` with `fakeRoute` keyed `METHOD /escaped/path`, `recorded()` for request-body assertions, and `refSign` verifying every request.
- `sandbox_test.go`: `sandboxClient(t)`, `requireSandboxWrite(t)`, `uniqueSequenceID(t)`.
- `sandbox` package: magic values for sandbox tests and the example.
- `examples/referencedata/`: the pattern for `examples/receives` (loads `.env.test`, run from the repo root).

### Established Patterns
- Phase 2: one file per operation plus a service-struct file (`referencedata.go`, `rates.go`, `channels.go`, ...), `<Resource><Action>Params` params structs, `url.Values` queries, `const path... = "/business/..."` constants, verbatim spec fixtures in `testdata/spec/<slug>.json`.
- Each factory job updates `README.md` and `CHANGELOG.md` `[Unreleased]` for its own requirement.

### Integration Points
- `yellowcard.go`: `Client` struct field `Payments *PaymentsService` and its wiring in `New()` are replaced by `Receives *ReceivesService` (RCV-01).
- `receive.go` / `receive_test.go`: deleted by RCV-01. Note that `receive.go` currently holds `pathReceive*` constants with `%s` formats that the new code replaces.
- `examples/quickstart/main.go` and `README.md` § "Payments" reference `client.Payments`; RCV-01 updates both (D-17).

</code_context>

<specifics>
## Specific Ideas

- The user wants the sandbox runs to settle the remaining contract questions (bodyless POST, not-found code, invalid-state code, startAt base, redirectUrl optionality), not just exercise the happy path. Every observed result goes into `docs/CONTRACT-DECISIONS.md`.
- Enum strictness on the submit request is a conscious choice that favours catching typos locally over the open-set pass-through used elsewhere.

</specifics>

<deferred>
## Deferred Ideas

None. The discussion stayed within phase scope. Related items already owned elsewhere: corridor rules → EXT-05, list iterators → EXT-03 (consumes D-10's startAt result), PII masking → REL-03, LATAM receive shape → NXT-09.

</deferred>

---

*Phase: 03-receives-africa*
*Context gathered: 2026-11-30*
