# Phase 1: Audit & Foundations - Context

**Gathered:** 2026-11-28
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 1 delivers a correct shared transport and an audit record before any service work starts:

- **Audit (AUD-01, AUD-02):** `docs/GAP-REPORT.md` (every in-scope operation mapped to spec path, method, component schema, current SDK method, gap status, plus keep/rework/discard verdicts for the `wip/pre-planning` changes) and `docs/CONTRACT-DECISIONS.md` (every known spec ambiguity, the chosen SDK behaviour, a sandbox-verified column).
- **Foundations (FND-01..11):** `go 1.26` + `shopspring/decimal`, `YcHmacV1` signing pinned by openssl vectors, `New(...) (*Client, error)` with URL validation, `*APIError` and predicates, `Amount` / `Timestamp`, open-set enums and the explicit-false pattern, path escaping and exact path constants, offline fake server with an independent reference signer, sandbox harness (`internal/dotenv`, `YC_SANDBOX` gating), exported `Client.Do`, credential redaction.
- **Gate (FND-10):** one signed `GET /business/account` through `Client.Do` succeeds against `https://sandbox.api.yellowcard.io`.

No service endpoints (Reference Data, Payments, Sends, Receives, ...) are built here. Existing services are only migrated to the new path/escaping pattern (FND-07).

</domain>

<decisions>
## Implementation Decisions

### Simplicity and code style (user rule, applies to every plan)
- **D-01:** Write the minimum code the requirement needs. No speculative abstractions, no premature frameworks or patterns. Edits are surgical: touch only code relevant to the requirement.
- **D-02:** Prefer small, cohesive functions and files over copy-pasted blocks or sprawling files. State assumptions and trade-offs before any non-obvious architectural change.
- **D-03:** Functions do one thing (if describing it needs "and", split it). Name variables after what they contain and functions after what they do. No abbreviations (clarity beats brevity), except standard Go initialisms (`ID`, `URL`, `API`) and the receiver-name conventions already in the repo.
- **D-04:** No commented-out code. Handle every error explicitly; never ignore an error return or swallow an error.
- **D-05:** Keep every file under 300 lines; extract a file when one grows past that. Imports are grouped: stdlib, external packages, internal modules.
- **D-06:** Phase 1 adds a short "Code style" section with D-01..D-05 to the tracked `AGENTS.md`, so factory builders and `reviewer-code` enforce it on every job. This is part of the phase's work (smallest fit: alongside FND-08, which already documents patterns for later requirements, or as its own task in whichever plan the planner judges cleanest).

### WIP audit and gap report (AUD-01)
- **D-07:** Phase 1 records verdicts only for the `wip/pre-planning` changes (`receive.go`, `receive_test.go`, `errors.go`, `README.md`, `examples/quickstart/main.go`; diff against `main`). Nothing from the WIP branch is merged in Phase 1. The Phase 3 Receives jobs pick up the "keep" parts, citing the verdicts.
- **D-08:** `docs/GAP-REPORT.md` is hand-written once by reading the spec through the `yellowcard` MCP server (`list-endpoints`, `get-endpoint`). One Markdown table per documentation section. No generator script.

### Explicit-false booleans (FND-06)
- **D-09:** Request fields that must sometimes be sent as `false` and sometimes omitted (`directSettlement`, `active`) are `*bool` with `json:",omitempty"`. Callers write `new(false)` / `new(true)` (Go 1.26 `new(expr)`, verified to compile under a `go 1.26` directive and to fail on 1.25). The SDK exports no `Bool()` helper. `nil` means omit, so the server default applies. This one pattern is documented in godoc and in `docs/CONTRACT-DECISIONS.md`.

### Errors (FND-04)
- **D-10:** Predicates decide by HTTP status where status is unambiguous: `IsUnauthorized` = 401, `IsForbidden` = 403, `IsNotFound` = 404, `IsValidation` = 400 or 422. `IsInvalidState` and `IsExpired` match the API error-code strings that research confirms and that `docs/CONTRACT-DECISIONS.md` records. All predicates unwrap (`errors.AsType`, verified available in Go 1.26).
- **D-11:** `APIError` has exactly the FND-04 fields: `StatusCode`, `Code`, `Message`, `RawBody`, `Method`, `Path`. No `RequestID` or other extras; `RawBody` already carries anything else the API returns.

### Sandbox gate and execution
- **D-12:** The user has sandbox keys and will create `.env.test` locally (`YC_API_KEY`, `YC_SECRET_KEY`, matching `AGENTS.md`).
- **D-13:** The FND-10 gate is run by the user at a `checkpoint:human-verify`: the user runs `YC_SANDBOX=1 go test -count=1 -run Sandbox ./...` locally and reports the result. Credentials never enter an agent's context, and agents never read `.env.test`. All other work is verifiable offline.
- **D-14:** Phase 1 runs through `/factory from-gsd 1`, one job per requirement. The planner writes **one plan per requirement** (13 plans: AUD-01, AUD-02, FND-01..FND-11), each mapping 1:1 to a factory job, with cross-requirement dependencies declared (for example FND-08's reference signer after FND-02, FND-10 after FND-02/03/04/09). The factory spec-writer reuses these plans.

### Post-research decisions (2026-11-28, from RESEARCH.md open questions)
- **D-15:** FND-04 (owner of `errors.go`) writes `ValidationError{Field, Message}` fresh, so Phase 2 (REF-05) can use it before Phase 3 brings in the WIP version. The AUD-01 verdict for the WIP `ValidationError` reads "keep, superseded by FND-04".
- **D-16:** `New` rejects a base URL that has a non-empty path (other than a single trailing `/`, which is stripped). Recorded in `docs/CONTRACT-DECISIONS.md` as CD-5.
- **D-17:** The FND-10 human sandbox run also includes a read-only `GET /business/channels?country=NG` subtest through `Client.Do`, run by the same `YC_SANDBOX=1 go test -count=1 -run Sandbox ./...` command, to confirm that the query string is not signed.
- **D-18:** `IsValidation` stays status-only per D-10 (400 or 422). Its godoc documents that it is also true for the 400 codes `PaymentExpired` and `PaymentInvalidState` (so callers check `IsExpired`/`IsInvalidState` first), and points to `errors.As` with `*ValidationError` for local validation errors.
- **D-19:** Only FND-10 creates `CHANGELOG.md`, with one consolidated Phase 1 entry, to avoid merge conflicts between factory jobs.

### Claude's Discretion
- The `Client.Do` signature details within FND-10 (`body` as `any` marshalled once, `out` decoded when non-nil), the exact `User-Agent` format, and the error returned when a redirect is refused. Pick the simplest form that satisfies FND-03/FND-10 and record anything non-obvious in `docs/CONTRACT-DECISIONS.md`.
- Which plan carries the `AGENTS.md` code-style section (D-06).
- `testdata/` layout for KAT vectors and spec fixtures, as long as FND-08 documents it.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project scope and requirements
- `.planning/PROJECT.md`: constraints (Go 1.26, one runtime dependency, security), Key Decisions table
- `.planning/REQUIREMENTS.md` §Audit, §Foundations: AUD-01..02, FND-01..11 acceptance text
- `.planning/ROADMAP.md` §Phase 1: goal, success criteria, research flags (signed query string, bodyless POST, redirects, explicit-false)

### Agent and code rules
- `AGENTS.md`: architecture rules, naming grammar, testing rules 1-7, Definition of Done, git rules (tracked; factory agents read it)

### Research
- `.planning/research/SUMMARY.md`: recommended stack, critical type rules (`Amount`, `Timestamp`), pitfalls, open questions (note: its Go 1.27 floor is superseded by PROJECT.md's 1.26)
- `.planning/research/STACK.md`, `.planning/research/ARCHITECTURE.md`, `.planning/research/PITFALLS.md`: detail behind SUMMARY.md

### Existing code defects
- `.planning/codebase/CONCERNS.md`: signing bugs, wrong sandbox host, wrong paths, `int`/`time.Time` types, unescaped segments, `IsNotFound` missing wrapped errors, round-trip tests
- `.planning/codebase/ARCHITECTURE.md`, `.planning/codebase/CONVENTIONS.md`: current structure and conventions

### API spec
- YellowCard OpenAPI reference via the `yellowcard` MCP server (`list-specs`, `list-endpoints`, `get-endpoint`, `search`); also https://docs.yellowcard.engineering/reference. Auth: `X-YC-Timestamp` (ISO-8601) and `Authorization: YcHmacV1 <apiKeyId>:<sig>`, signature = base64 HMAC-SHA256 of `timestamp + path + method` (+ base64(sha256(rawBody)) for POST/PUT).

### WIP under audit
- Branch `wip/pre-planning` (diff against `main`): `receive.go`, `receive_test.go`, `errors.go`, `README.md`, `examples/quickstart/main.go`

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `client.go` `httpClient.do()`: the single transport choke point; rewrite in place (marshal once, sign the built request's escaped path and body bytes).
- `auth.go`: replaced by a pure signer over `[]byte` body; existing `TestSign` encodes the wrong behaviour and is replaced by openssl KATs.
- `errors.go` `APIError` / `ValidationError` / `IsNotFound` / `IsUnauthorized`: extended to the FND-04 shape; `asAPIError`'s direct type assertion is replaced by unwrapping.
- `options.go` functional options (`WithBaseURL`, `WithSandbox`, `WithHTTPClient`): kept; `New` gains an error return.

### Established Patterns
- Single flat `package yellowcard`, services hold `client *httpClient`, `ctx` first, `yellowcard:` error prefix with `%w`.
- Same-package tests with `httptest`. Current tests round-trip SDK structs and must not be imitated (AGENTS.md rule 1).

### Integration Points
- Existing services (`rates.go`, `networks.go`, `accounts.go`, `receive.go`) are migrated to `url.PathEscape` / `url.Values` / exact path constants in FND-07 only; their endpoint coverage is Phase 2+ work.
- `examples/quickstart/main.go` must keep compiling after `New` returns `(*Client, error)`.
- `go.mod` currently declares `go 1.22` with no requires; FND-01 moves it to `go 1.26` + `shopspring/decimal` v1.6.0.

</code_context>

<specifics>
## Specific Ideas

- The user's simplicity and code-style rules (D-01..D-05) are a hard constraint on plan actions: plans must not introduce helpers, interfaces, generics or packages a requirement does not need.
- Open research questions for this phase (from ROADMAP and STATE): is the query string part of the signed path; how are bodyless POSTs signed; redirect behaviour; which error-code strings mean invalid state and expired.

</specifics>

<deferred>
## Deferred Ideas

- Salvaging the `wip/pre-planning` "keep" changes: Phase 3 (Receives), per D-07.

</deferred>

---

*Phase: 01-audit-foundations*
*Context gathered: 2026-11-28*
