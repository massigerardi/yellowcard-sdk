# Phase 1: Audit & Foundations - Research

**Researched:** 2026-11-28
**Domain:** Go SDK transport for an HMAC-signed REST API (YcHmacV1): signing, URL/path handling, error typing, money/time JSON types, offline + sandbox test harness, plus a spec gap audit
**Confidence:** HIGH for Go mechanics (verified by running code on go1.26.10 and go1.27.3 this session); MEDIUM for YellowCard behaviour (cited from vendor docs, not yet observed in the sandbox)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Simplicity and code style (user rule, applies to every plan)
- **D-01:** Write the minimum code the requirement needs. No speculative abstractions, no premature frameworks or patterns. Edits are surgical: touch only code relevant to the requirement.
- **D-02:** Prefer small, cohesive functions and files over copy-pasted blocks or sprawling files. State assumptions and trade-offs before any non-obvious architectural change.
- **D-03:** Functions do one thing (if describing it needs "and", split it). Name variables after what they contain and functions after what they do. No abbreviations (clarity beats brevity), except standard Go initialisms (`ID`, `URL`, `API`) and the receiver-name conventions already in the repo.
- **D-04:** No commented-out code. Handle every error explicitly; never ignore an error return or swallow an error.
- **D-05:** Keep every file under 300 lines; extract a file when one grows past that. Imports are grouped: stdlib, external packages, internal modules.
- **D-06:** Phase 1 adds a short "Code style" section with D-01..D-05 to the tracked `AGENTS.md`, so factory builders and `reviewer-code` enforce it on every job. This is part of the phase's work (smallest fit: alongside FND-08, which already documents patterns for later requirements, or as its own task in whichever plan the planner judges cleanest).

#### WIP audit and gap report (AUD-01)
- **D-07:** Phase 1 records verdicts only for the `wip/pre-planning` changes (`receive.go`, `receive_test.go`, `errors.go`, `README.md`, `examples/quickstart/main.go`; diff against `main`). Nothing from the WIP branch is merged in Phase 1. The Phase 3 Receives jobs pick up the "keep" parts, citing the verdicts.
- **D-08:** `docs/GAP-REPORT.md` is hand-written once by reading the spec through the `yellowcard` MCP server (`list-endpoints`, `get-endpoint`). One Markdown table per documentation section. No generator script.

#### Explicit-false booleans (FND-06)
- **D-09:** Request fields that must sometimes be sent as `false` and sometimes omitted (`directSettlement`, `active`) are `*bool` with `json:",omitempty"`. Callers write `new(false)` / `new(true)` (Go 1.26 `new(expr)`, verified to compile under a `go 1.26` directive and to fail on 1.25). The SDK exports no `Bool()` helper. `nil` means omit, so the server default applies. This one pattern is documented in godoc and in `docs/CONTRACT-DECISIONS.md`.

#### Errors (FND-04)
- **D-10:** Predicates decide by HTTP status where status is unambiguous: `IsUnauthorized` = 401, `IsForbidden` = 403, `IsNotFound` = 404, `IsValidation` = 400 or 422. `IsInvalidState` and `IsExpired` match the API error-code strings that research confirms and that `docs/CONTRACT-DECISIONS.md` records. All predicates unwrap (`errors.AsType`, verified available in Go 1.26).
- **D-11:** `APIError` has exactly the FND-04 fields: `StatusCode`, `Code`, `Message`, `RawBody`, `Method`, `Path`. No `RequestID` or other extras; `RawBody` already carries anything else the API returns.

#### Sandbox gate and execution
- **D-12:** The user has sandbox keys and will create `.env.test` locally (`YC_API_KEY`, `YC_SECRET_KEY`, matching `AGENTS.md`).
- **D-13:** The FND-10 gate is run by the user at a `checkpoint:human-verify`: the user runs `YC_SANDBOX=1 go test -count=1 -run Sandbox ./...` locally and reports the result. Credentials never enter an agent's context, and agents never read `.env.test`. All other work is verifiable offline.
- **D-14:** Phase 1 runs through `/factory from-gsd 1`, one job per requirement. The planner writes **one plan per requirement** (13 plans: AUD-01, AUD-02, FND-01..FND-11), each mapping 1:1 to a factory job, with cross-requirement dependencies declared (for example FND-08's reference signer after FND-02, FND-10 after FND-02/03/04/09). The factory spec-writer reuses these plans.

### Claude's Discretion
- The `Client.Do` signature details within FND-10 (`body` as `any` marshalled once, `out` decoded when non-nil), the exact `User-Agent` format, and the error returned when a redirect is refused. Pick the simplest form that satisfies FND-03/FND-10 and record anything non-obvious in `docs/CONTRACT-DECISIONS.md`.
- Which plan carries the `AGENTS.md` code-style section (D-06).
- `testdata/` layout for KAT vectors and spec fixtures, as long as FND-08 documents it.

### Deferred Ideas (OUT OF SCOPE)
- Salvaging the `wip/pre-planning` "keep" changes: Phase 3 (Receives), per D-07.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| AUD-01 | `docs/GAP-REPORT.md`: every in-scope operation → spec path, method, component schema, current SDK method, gap status; keep/rework/discard verdict per `wip/pre-planning` change | §Gap Report Scope (operation inventory, docs nav counts, MCP fallback), §WIP Audit Pre-Assessment (draft verdicts per hunk) |
| AUD-02 | `docs/CONTRACT-DECISIONS.md`: every spec ambiguity, chosen behaviour, sandbox-verified column | §Contract Decision Seed List (18 entries with evidence and verification phase) |
| FND-01 | `go 1.26` + `shopspring/decimal` v1.6.0 only; build/vet/test on 1.26 and 1.27 | §Standard Stack, Pitfall 1 (`go mod tidy` drops an unused require), §Environment (go1.26.10 toolchain cached) |
| FND-02 | YcHmacV1 over exact path + body bytes sent; body hash only POST/PUT with body; one timestamp; openssl KATs | §Resolved Research Questions Q1/Q2/Q5, Pattern 1, §KAT Vectors (generated this session) |
| FND-03 | `New(...) (*Client, error)`, https-only except loopback, strip trailing `/`, sandbox host, 30s timeout, User-Agent, no redirects, size cap | Q3 (redirects), Pattern 2, Pitfalls 4/5/9 |
| FND-04 | `*APIError{StatusCode, Code, Message, RawBody, Method, Path}`, status from HTTP only, 6 predicates that unwrap | Pattern 3, Q4 (error codes), Pitfall 6 (`IsValidation` overlap) |
| FND-05 | `Amount` (number/string in, number out, no decimal globals); `Timestamp` (Unix ms + ISO-8601) | Pattern 4 (behaviour verified with decimal v1.6.0) |
| FND-06 | Open-set enums with type-prefixed constants; one explicit-false pattern | Pattern 5, D-09 verified, Pitfall 7 (name collision with `receive.go`) |
| FND-07 | `url.PathEscape` segments, `url.Values` queries, exact path constants incl. trailing slashes; migrate existing services | Pattern 6, Pitfall 8 (dot segments, empty IDs) |
| FND-08 | Route-based fake server, verbatim spec JSON from `testdata/`, independent reference signer; documented | Pattern 7 (exact-match map, NOT `http.ServeMux`, verified), `testdata/` layout |
| FND-09 | `internal/dotenv` (env wins), `YC_SANDBOX`/`YC_SANDBOX_WRITE` gating, `uniqueSequenceID(t)`, `.env.test.example` | Pattern 8 (`crypto/rand.Text`, verified in 1.26) |
| FND-10 | Exported `Client.Do(ctx, method, path, body, out)`; sandbox GET `/business/account` gate | Pattern 9, Pitfall 3 (host confusion via unvalidated path, verified) |
| FND-11 | No secret through `%v`, `%+v`, `%#v`, `slog` for `Client` and credential-bearing types | Pattern 10 (verified: `*httpClient` printed directly leaks today) |
</phase_requirements>

## Project Constraints (from CLAUDE.md)

Directives from `./CLAUDE.md`, `./.claude/CLAUDE.md`, `AGENTS.md` and the user's global rules that plans must honour:

- **Commands:** `go build ./...`, `go vet ./...`, `go test ./...` (offline), `go test -race ./...`. Sandbox: `YC_SANDBOX=1 go test -count=1 -run Sandbox ./...`, always `-count=1`.
- **Stack:** Go floor `go 1.26` (CI 1.26 + 1.27). Stdlib plus `shopspring/decimal` only. No other runtime dependency without a recorded decision in PROJECT.md. No `toolchain` line.
- **Layout:** single flat `package yellowcard` in repo root, `internal/` helpers allowed; services hold `client *httpClient` and are the only layer that knows paths; `ctx` first.
- **Errors:** `*APIError` for HTTP errors (not wrapped by services), `*ValidationError` for local validation, other errors wrapped with `yellowcard:` prefix and `%w`. Never panic.
- **Signing:** marshal body once, build the `*http.Request`, sign its escaped path and exact body bytes.
- **Money:** `Amount` wraps `shopspring/decimal`; never set `decimal.MarshalJSONWithoutQuotes` or any decimal global; optional amounts `*Amount` + `omitempty`; never `omitzero` on `Amount`.
- **Time:** SDK `Timestamp` type. **Enums:** open-set string types, unknown values decode.
- **Paths:** `url.PathEscape` every user segment, `url.Values` every query, exact constants incl. trailing slashes.
- **Never:** retry, auto-generate `sequenceId`, cache, log.
- **Naming:** `<Resource><Action>Params`, singular responses, `Custody` prefix, enum constants prefixed with their type (`ChannelTypeBank`, not `Bank`), initialisms `ID`/`URL`/`API`.
- **Testing rules 1-7 (AGENTS.md):** no round-trip tests (fixtures from `testdata/`, request bodies asserted via `map[string]any`); exact method+path; fake server verifies every signature with an independent reference signer; signing KATs generated outside Go (openssl) in `testdata/`; opt-in sandbox test per endpoint; mutation check (flip one tag/segment ⇒ a test fails); credentials/PII absent from `%v`/`%+v`/`%#v`/`slog`.
- **Security:** secrets never logged/echoed; credential/PII types do not leak via `%v`; path segments escaped; response bodies size-limited.
- **Git:** never push; never add `Co-Authored-By` or AI-attribution trailers; never commit `.env.test`; factory job branches never edit `.planning/`.
- **User style (D-01..D-05):** minimum code, functions do one thing, no abbreviations, no commented-out code, every error handled explicitly, files < 300 lines, grouped imports.
- **GSD workflow:** file changes go through a GSD command (`/gsd-execute-phase` / factory).

## Summary

The current transport is wrong in four independent ways, all confirmed by reading the code this session: the signer hashes `json.Marshal` of an already-encoded string and always appends a body hash, even on GET (`auth.go:19-23`); the signed path includes the query string because `do()` passes `path` (built as `path + "?" + q.Encode()`) to `authHeaders` (`client.go:50`, `rates.go:30-32`); the sandbox host is `https://sandbox.yellowcard.io` (`yellowcard.go:12`); and the HTTP error body is unmarshalled straight into `APIError`, so a body key can overwrite the status code and the unmarshal error is ignored (`client.go:65-68`). The fix is the same pattern for all of them: build the `*http.Request` first, then sign `req.URL.EscapedPath()` and the exact marshalled bytes, with one timestamp string used for both the header and the signature.

The four research flags are settled as far as documentation allows. (1) **The query string is NOT signed.** The vendor's authentication page says so explicitly in its 401 troubleshooting list [CITED]. (2) **Bodyless POSTs get no body hash.** The OpenAPI security text says the hash is appended "for POST/PUT requests with a body", and the vendor's own JS and Go recipes check whether a body exists, not the method [CITED]. The auth guide's "For POST and PUT requests" wording is silent on the empty case, so this stays sandbox-unverified until Phase 3 (RCV-04). (3) **Redirects must be refused.** Go follows 3xx by default and re-sends the old signature to a new path. A copied `http.Client` with `CheckRedirect` returning `http.ErrUseLastResponse` surfaces the 3xx without following it, and leaves the caller's client untouched [VERIFIED: go1.26.10 probe]. (4) **The explicit-false policy** is the locked D-09 (`*bool` + `omitempty` + `new(false)`), confirmed to serialize `{"active":false}` vs `{}` [VERIFIED: go1.26.10 probe].

The biggest planning risk is not technical. It is the **factory merge model**. Thirteen jobs branch from `main` and merge with `git merge --no-ff`, and a conflict sends a job to `needs-human`. FND-02, FND-03 and FND-04 all rewrite the same `do()` function. FND-03, FND-06 and FND-09 all touch the `New` call or `receive.go`/quickstart. AUD-02 and several FND jobs would all edit `docs/CONTRACT-DECISIONS.md`. The planner should add the extra `--after` edges in §Job Ordering, so file owners are serialized. Two further findings affect plan content: `go mod tidy` silently removes the decimal requirement until some package imports it (so FND-01 alone cannot satisfy its acceptance text), and `Client.Do` must reject a path that does not start with `/`. Without that check, `"https://api.yellowcard.io" + ".evil.com/..."` sends the signed `Authorization` header to another host [VERIFIED: probe].

**Primary recommendation:** Rewrite `do()` as "marshal once → `http.NewRequestWithContext` → sign `req.URL.EscapedPath()` + exact bytes with one `.000Z` UTC timestamp → refuse redirects → cap body → non-2xx ⇒ `*APIError`". Serialize the transport jobs as FND-01 → FND-02 → FND-03 → FND-04 → FND-10, and have AUD-02 pre-write every contract decision listed here, so the FND jobs cite IDs instead of editing the file.

## Architectural Responsibility Map

This is a library, so the "tiers" are SDK layers, not browser/server tiers.

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Request signing (YcHmacV1) | Signer (`auth.go`, pure func) | Transport (`client.go`) supplies path/bytes/timestamp | A pure function over `[]byte` is KAT-testable. Only the transport knows the bytes actually sent |
| URL building, escaping, path constants | Services (`rates.go`, `receive.go`, ...) | Transport parses the final URL | AGENTS.md: services are the only layer that knows paths |
| Base URL validation, timeout, UA, redirects, size cap | Constructor + transport (`yellowcard.go`, `options.go`, `client.go`) | — | One place configures the shared `http.Client` |
| Error typing and predicates | `errors.go` | Transport builds `*APIError` | Callers depend on stable types, not the transport |
| Money/time/enum JSON | Shared types (`amount.go`, `timestamp.go`, `enums.go`) | Services embed them | Shared before any service, so factory jobs don't each invent their own |
| Credential redaction | `httpClient`/`Client` methods (`String`, `GoString`) | Tests per formatter | The secret lives only in `httpClient` |
| Offline contract tests | Test harness (`*_test.go`, `testdata/`) | — | Same package, so unexported types are reachable |
| Sandbox gating and credentials | `internal/dotenv` + sandbox test helpers | Human at the checkpoint | D-13: agents never read `.env.test` |
| Spec audit and decision log | `docs/` (Markdown) | yellowcard MCP / docs `.md` pages | Hand-written (D-08) |

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go toolchain | directive `go 1.26`; tested with go1.26.10 and go1.27.3 | Language floor | PROJECT.md Key Decision. `new(expr)` needs 1.26 [VERIFIED: go1.26.10 compiles it; `-lang=go1.25` errors "new(false) requires go1.26 or later"]. `errors.AsType` exists in 1.26 [VERIFIED: go1.26.10 probe] |
| `github.com/shopspring/decimal` | v1.6.0 (published 2026-10-18; latest per `go list -m -versions`) | `Amount` backing type | [VERIFIED: proxy.golang.org via `go list -m -json`; origin `https://github.com/shopspring/decimal`, tag `refs/tags/v1.6.0`, go.mod `go 1.10`, zero deps]. Locked by PROJECT.md |
| `crypto/hmac`, `crypto/sha256`, `encoding/base64` | stdlib | Signing | Never hand-roll HMAC |
| `net/http`, `net/url` | stdlib | Transport, `url.PathEscape`, `url.Values`, `URL.EscapedPath()` | — |
| `net/http/httptest` | stdlib | Fake server | — |
| `crypto/rand.Text()` | stdlib (Go 1.24+) | `uniqueSequenceID(t)` (26-char base32) | [VERIFIED: go1.26.10, `len(rand.Text()) == 26`]. Stdlib `uuid` is 1.27-only, so it is unavailable under a 1.26 floor |
| `log/slog`, `fmt` (`Stringer`, `GoStringer`) | stdlib | Redaction tests | — |

### Supporting (test/dev only, never in go.mod)
| Tool | Version | Purpose | When to Use |
|------|---------|---------|-------------|
| `openssl` | 3.6.4 (local) | Generate signing KATs outside Go | FND-02 |
| `GOTOOLCHAIN=go1.26.10` | cached locally | Run the 1.26 leg of FND-01's check | FND-01 verification |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Exact-match route map in the fake server | Go 1.22 `http.ServeMux` method patterns | **Rejected.** `GET /business/sends/` also matches `/business/sends/abc`, and `/business/sends` gets a 307 redirect [VERIFIED: probe]. That would hide trailing-slash bugs, the exact class FND-07 must catch |
| `testing/synctest` for deterministic timestamps | injectable `now func()` | Neither needed. KATs test the pure `sign()` with a fixed timestamp. The fake server's reference signer reads the received `X-YC-Timestamp` header. No clock seam is required (D-01) |
| godotenv | `internal/dotenv` (~30 lines) | Runtime-dependency rule forbids it |
| `google/uuid` | `crypto/rand.Text()` | Dependency rule |

**Installation (FND-01, only once some package imports decimal, see Pitfall 1):**
```bash
go mod edit -go=1.26
go get github.com/shopspring/decimal@v1.6.0   # verified: adds no toolchain line under go1.27.3
go mod tidy -diff                              # must print nothing
```

## Package Legitimacy Audit

The GSD legitimacy seam supports only npm/pypi/crates (`Usage: ... --ecosystem <npm|pypi|crates>`), so the check was done by hand against the Go module proxy.

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| `github.com/shopspring/decimal` | proxy.golang.org | v1.0.0 → v1.6.0 (9 tags); v1.6.0 published 2026-10-18 | not reported by the Go proxy | github.com/shopspring/decimal (VCS origin in proxy metadata, commit `447b833d1eea`) | OK (manual) | Approved. Already a recorded PROJECT.md decision |

**Packages removed due to [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none. Go modules have no install scripts (no postinstall equivalent).

## Resolved Research Questions (ROADMAP research flags)

### Q1: Is the query string part of the signed path? **No.**
- The auth guide's 401 troubleshooting lists: "The query string was included in the signed message. It must not be — sign only timestamp + path + method (+ body hash for `POST`/`PUT`)." [CITED: docs.yellowcard.engineering/docs/authentication-api.md]
- Today's code signs it: `client.go:50` passes `path` to `authHeaders`, and `rates.go:30-32` builds `path += "?" + q.Encode()` [VERIFIED: client.go:44-69 read this session].
- **Implementation:** sign `req.URL.EscapedPath()`. That value never contains the query, so the rule holds by construction.
- **Sandbox-verified:** not yet. The FND-10 gate (`GET /business/account`) has no query. Recommend adding a read-only `GET /business/channels?country=NG` subtest to the same FND-10 human run (see Open Question 3). Otherwise Phase 2 (REF-02/REF-04) verifies it.

### Q2: How are bodyless POSTs signed? **No body hash appended.**
- OpenAPI security description on every reference page: "The signature is a base64 HMAC-SHA256 over the message `timestamp + path + method`" and "for `POST`/`PUT` requests with a body, `+ base64(sha256(rawBody))` is appended." [CITED: docs.yellowcard.engineering/reference/get-account.md, reference/accept-receive.md]
- `POST /business/receive/{id}/accept` defines no `requestBody` [CITED: reference/accept-receive.md].
- Vendor recipe: JS `if(body) {`, Go `if body != nil {`. The check is body presence, not method [CITED: docs.yellowcard.engineering/recipes/authentication-javascript-python-go.md].
- Auth guide: "For POST and PUT requests a base64 encoded sha256 hash of the request body". Silent on empty bodies [CITED: authentication-api.md].
- **Rule for `sign`:** append `base64(sha256(body))` iff `(method == POST || method == PUT) && len(body) > 0`. Keep it as one branch, so a sandbox contradiction is a one-line change.
- **SDK sends no body at all** for bodyless POSTs (`body == nil` ⇒ no `Content-Type`, `Content-Length: 0`). Never send `{}`.
- **Sandbox-verified:** Phase 3 RCV-04 (first bodyless POST). Record it as "no" in CONTRACT-DECISIONS until then.

### Q3: How do redirects behave? **Go follows them; the SDK must refuse.**
- Go's `http.Client` follows 301/302/303/307/308 by default. The redirected request carries the old signature for a new path (⇒ 401). 301/302 turn POST into GET and drop the body. Cross-host redirects strip `Authorization` [ASSUMED: well-known net/http behaviour; not re-probed beyond the 301 case].
- Verified pattern: copy the configured client (`hc := *cfg.httpClient`) and set `hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }`. The 301 comes back as the response with `err == nil`, the server is hit exactly once, and the caller's original `*http.Client` keeps `CheckRedirect == nil`. `go vet` is clean on the struct copy [VERIFIED: go1.26.10 probe].
- **Recommended surfaced error (Claude's discretion):** treat any status outside 2xx (`< 200 || >= 300`) as `*APIError` with `StatusCode` = the 3xx. All six predicates are false for 3xx. This is a superset of FND-04's ">= 400" and needs no new error type (D-01). Record it as a contract decision.
- The docs do not mention redirects at all [CITED: environments-api.md, "doesn't mention redirects"].

### Q4: Which error codes mean "invalid state" and "expired"?
- Errors guide: `PaymentExpired` 400 "Approve or deny was attempted after the payment request expired"; `PaymentInvalidState` 400 "The payment's current state doesn't allow the requested operation"; `PaymentNotFound` 404; `CollectionNotFoundError` 404; `PaymentValidationError` 400; `AuthenticationError` 401; `PermissionError` 403 [CITED: docs.yellowcard.engineering/docs/errors-api.md].
- Reference pages show different codes for the same statuses: `ValidationError` (400), `AuthenticationError` (401), `NotFoundError` (404, e.g. `GET /business/receive/sequence-id/{id}`), `InternalServerError` (500) [CITED: reference/get-account.md, reference/get-receive-by-sequence-id.md].
- **Therefore:** `IsInvalidState` ⇔ `Code == "PaymentInvalidState"`, `IsExpired` ⇔ `Code == "PaymentExpired"` (exact match). Status-based predicates (D-10) sidestep the 404/400 code inconsistency. Whether receives use the same two codes is unverified (Phase 3 RCV-05).
- Error envelope: `{"code": "...", "message": "..."}` [CITED: errors-api.md].

### Q5: Timestamp header format
- Header `X-YC-Timestamp`, "ISO8601", "must be within 5 minutes of server time"; the guide's example message starts `2022-01-11T15:48:37.424Z` [CITED: authentication-api.md, reference/get-account.md]. The JS recipe uses `toISOString()` (ms precision), the Go recipe uses `time.RFC3339` (second precision) [CITED: recipe].
- **Recommend** `time.Now().UTC().Format("2006-01-02T15:04:05.000Z")`, which matches the doc example and `toISOString()` [VERIFIED: produces `2026-01-02T03:04:05.678Z`]. Always call `.UTC()` first, because the layout's `Z` is a literal. Compute it once per request and use the same string for the header and the signature. The FND-10 gate verifies it.

### Q6: Base URL shape
- The Environments page lists `https://sandbox.api.yellowcard.io/business` and `https://api.yellowcard.io/business` [CITED: environments-api.md]. Reference pages list the server as `https://sandbox.api.yellowcard.io` with paths starting `/business/...` [CITED: reference/get-account.md].
- The SDK keeps the base URL as **origin only**. Endpoint constants carry `/business`. A user who copies the docs' `.../business` base would produce `/business/business/...`, and since `EscapedPath()` would then include any base path, the signature covers a path the server never routes. **Recommend** `New` reject a base URL with any path after trimming trailing `/` (one check, an ASSUMED design choice; see Open Question 2). "Signed path omits the `/business` prefix" is a documented 401 cause [CITED: authentication-api.md].

## Job Ordering (factory merge-conflict avoidance)

REQUIREMENTS.md's intra-phase edges are: FND-02..07 after FND-01, FND-08 after FND-02, FND-09 after FND-01, FND-10 after FND-02/03/09, FND-11 after FND-03, AUD-02 after AUD-01. Factory jobs branch from `main` and merge with `git merge --no-ff`. A failed merge sets the job to `needs-human` [VERIFIED: .claude/skills/factory/SKILL.md "Merge" section]. The file-ownership map shows where those edges are not enough:

| Req | Files created/edited (recommended) | Overlaps with |
|-----|-------------------------------------|---------------|
| AUD-01 | `docs/GAP-REPORT.md` | — |
| AUD-02 | `docs/CONTRACT-DECISIONS.md` | FND jobs, if they edit it (avoid: they cite IDs) |
| FND-01 | `go.mod`, `go.sum`, `amount.go` (type declaration only, see Pitfall 1) | FND-05 (`amount.go`) |
| FND-02 | `auth.go`, `auth_test.go`, `testdata/signing/*`, `client.go` (signing hunk of `do()`) | FND-03, FND-04, FND-10 (`client.go`) |
| FND-03 | `yellowcard.go` (`New`, sandbox const), `options.go`, `client.go` (`http.Client` copy, UA, size cap, non-2xx), `client_test.go`, `examples/quickstart/main.go` | FND-02, FND-04, FND-06, FND-09, FND-10, FND-11 |
| FND-04 | `errors.go`, `errors_test.go`, `client.go` (error branch) | FND-03 |
| FND-05 | `amount.go`, `amount_test.go`, `timestamp.go`, `timestamp_test.go` | FND-01 |
| FND-06 | `enums.go`, `enums_test.go`, `receive.go` (delete the duplicate types and bare constants), `receive_test.go`, `examples/quickstart/main.go` | FND-03, FND-07 |
| FND-07 | `rates.go`, `networks.go`, `accounts.go`, `receive.go`, their tests | FND-06 |
| FND-08 | `fakeserver_test.go` (+ `refsign_test.go`), `testdata/spec/...`, `AGENTS.md` (testing pattern + D-06 code style) | — |
| FND-09 | `internal/dotenv/*`, `sandbox_test.go`, `.env.test.example` | FND-03 (calls `New`) |
| FND-10 | `yellowcard.go` (`Client.Do`), `client_do_test.go`, sandbox test, `docs/CONTRACT-DECISIONS.md` (sandbox-verified column after the checkpoint), `CHANGELOG.md` | many |
| FND-11 | `client.go` or `redact.go` (`String`/`GoString`), `redact_test.go` | FND-03 |

**Recommended `--after` edges (written out in full, per the REQUIREMENTS.md bridge note):**
- `FND-02=FND-01` · `FND-03=FND-02` (new) · `FND-04=FND-03` (new) · `FND-05=FND-01` · `FND-06=FND-01` · `FND-07=FND-06` (new)
- `FND-08=FND-02,FND-03` (FND-03 new: the fake server builds the client via `New` and asserts the UA)
- `FND-09=FND-03` (replaces FND-01: the helper calls `New`, whose signature FND-03 changes)
- `FND-10=FND-02,FND-03,FND-04,FND-08,FND-09,AUD-02` (FND-04, FND-08, AUD-02 new: the offline `Do` test uses the fake server, error assertions use the new `APIError`, the gate result goes into CONTRACT-DECISIONS)
- `FND-11=FND-03` · `AUD-02=AUD-01`

Critical path: FND-01 → 02 → 03 → 04 → 10. Parallel lanes: AUD-01 → AUD-02; FND-05; FND-06 → FND-07; FND-08, FND-09 and FND-11 once FND-03 merges.

## Gap Report Scope (AUD-01)

- **In-scope sections:** Payments (incl. Reference Data), Sends, Receives, Fees, Webhooks, Vaults, Transactions, plus quote and bank resolution (REQUIREMENTS AUD-01). The docs navigation shows 73 reference pages in 13 sections. The in-scope ones are listed as Payments (8), Sends (10), Receives (9), Fees (1), Webhooks (4), Vaults (5), Transactions (8) [CITED: docs.yellowcard.engineering/llms.txt]. These counts exceed the research catalog (e.g. Sends 10 vs 7 researched; Transactions 8 vs 4). AUD-01 must enumerate every page in those sections and mark the extras (regional variants, travel-rule, crypto sends) explicitly "out of scope (v2: NXT-xx)", not silently drop them.
- **Expected in-scope operations (~44) from prior research** [CITED: .planning/research/FEATURES.md, MEDIUM]: Payments 7 (`POST /business/payments`, `GET /business/payments/{id}`, `GET /business/payments/sequence-id/{id}`, `POST .../{id}/accept|deny|fail-pending-liquidity`, `GET /business/payments/`); Reference Data 6 (`/business/rates`, `/business/channels`, `/business/channels/crypto`, `/business/networks`, `/business/country/config`, `/business/account`); Sends 7 (`/business/send`, `/business/send/{id}`, `/business/send/sequence-id/{id}`, accept/deny/fail-pending-liquidity, `GET /business/sends/`); Receives 8 (`/business/receive`, `/{id}`, `/sequence-id/{id}`, accept/deny/cancel/refund, `GET /business/receives/`); Fees/quote/bank 3 (`POST /business/fees/get-config`, `POST /business/api/quote`, `POST /business/details/bank`); Webhooks 4 (`GET|POST|PUT /business/webhooks/`, `DELETE /business/webhooks/{id}`); Vaults 5; Transactions 4 (`POST /business/sends`, `GET /business/sends/{id}`, `POST /business/sends/fee`, `GET /business/transactions`).
- Spot-verified this session: `GET /business/receives/` (trailing slash, envelope `collections`, `startAt` "Pagination offset", min 0) [CITED: reference/list-receives.md]; `GET /business/receive/sequence-id/{id}` (no `/v2`, 404 `NotFoundError`) [CITED: reference/get-receive-by-sequence-id.md]; `POST /business/details/bank` (tag "Account Resolution", required `networkId`, `accountNumber`) [CITED: reference/resolve-bank-account.md]; `GET /business/account` (`{"accounts":[{available:number, currency, currencyType: fiat|crypto|stock}]}`) [CITED: reference/get-account.md].
- **Columns per row:** operation, method, exact spec path (trailing slash preserved), component schema (request/response `$ref` name, or "inline"), current SDK method (`file:func` or "—"), gap status (`missing` / `wrong path` / `wrong types` / `ok`), target requirement ID. Add a schema-sharing note: Payments and Sends share a Go type only if both `$ref` the same component (ARCHITECTURE research rule).
- **Current SDK methods to map** (main): `RatesService.List`, `NetworksService.List`, `NetworksService.Channels`, `AccountsService.List`, `PaymentsService.Create/Get/Accept/Deny/Cancel/Refund/GetBySequenceID/List` (actually receives). Known gaps to record: sequence-id path has `/v2` (`receive.go:165`); list path is `/business/receive` instead of `/business/receives/` (`receive.go:195`); networks decodes a bare array; query built by concatenation (`networks.go:41,53`).
- **Tooling note:** the `yellowcard` MCP server was not exposed in this research session. If it is also unavailable to the factory builder, the per-page Markdown is reachable at `https://docs.yellowcard.engineering/reference/<slug>.md`, indexed by `https://docs.yellowcard.engineering/llms.txt` [VERIFIED: fetched this session]. The plan should name this fallback.

## WIP Audit Pre-Assessment (draft verdicts for AUD-01)

Diff scope: `git diff main wip/pre-planning` touches `README.md`, `errors.go`, `examples/quickstart/main.go`, `receive.go`, `receive_test.go`. The `.planning/` and `AGENTS.md` entries in the same diff are only because the WIP branch forked before those commits, and they are not part of the audit [VERIFIED: `git diff --stat` this session]. WIP commit: `6398932`.

| File / hunk | Draft verdict | Reason (against REQUIREMENTS/AGENTS) |
|---|---|---|
| `errors.go`: `ValidationError{Field, Message}` + `Error()` | **keep** | Matches AGENTS "return `*ValidationError` for local validation". See Open Question 1: Phase 2 REF-05 needs this type before Phase 3 runs |
| `receive.go`: `Validate()` aggregating with `errors.Join` of `*ValidationError`; `Create` validates before network | **keep (pattern)** | Matches the conventions and RCV-02's "validation runs locally before any network call" |
| `receive.go`: `Validate()` rules | **rework** | `channelId` required unconditionally (not in spec per CONCERNS); `country`/`currency` only when `channelType` is set; "either amount or localAmount" instead of xor; missing momo ⇒ `accountNumber` + `networkId`; missing `redirectUrl` http(s) check; enum checks against bare strings |
| `receive.go`: `isNigeria` + NG additional-ID rule | **discard from RCV** (move to EXT-05) | Corridor rules belong to EXT-05 (Phase 8), table-driven with spec citations |
| `receive.go`: `BankInfo`, `SettlementInfo`, expanded `Recipient` (`additionalId*`, `business*`) | **rework** | Fields needed by RCV-01, but incomplete (`bankInfo.branchCode`, `paymentLink`, `pixCopyPasteCode`, `qrCodeImageSrc`; settlementInfo crypto fields), `Id`→`ID` naming, PII redaction (REL-03) |
| `receive.go`: `Payment` reorder + new fields | **rework** | Becomes `Collection` (RCV-01). `int` amounts → `Amount`, `time.Time` → `Timestamp`, `ApiKey` handling |
| `receive.go`: `ReceivePaymentRequest` new fields (`localAmount`, `redirectUrl`, `customerUID`, `directSettlement`, `settlementInfo`), `Reason` removed | **rework** | Becomes `ReceiveSubmitParams`: `*Amount` + `omitempty` for amount xor localAmount, `DirectSettlement *bool` (D-09), typed enums |
| `receive.go`: `Momo ChannelType` type fix | **discard** | Superseded by FND-06 `ChannelTypeMomo` |
| `receive_test.go`: `validReceiveRequest()` fixture builder, `TestPaymentsService_Create_ValidationError` (server must not be called) | **keep** | Good patterns |
| `receive_test.go`: `hasValidationError` / `flattenErrors` | **keep** | Needed for field-level assertions on joined errors (`errors.As` returns only the first match) |
| `receive_test.go`: Validate rule tests | **rework** | Follow the reworked rules |
| `receive_test.go`: tests encoding `samplePayment` (SDK struct) as the server response | **discard** | Violates AGENTS testing rule 1 (round-trip) |
| `README.md`: "Request validation" section | **rework** | Rules change; README is rewritten in REL-04 |
| `README.md`: "Releasing a new version" | **rework → `docs/RELEASING.md` (REL-06)** | Uses v1.x examples and pushes the tag. Project rules: v0.x, annotated tag, push is a human step |
| `README.md`: Payments example with full KYC | **discard** | Service renamed to Receives (RCV-01); example moves to `examples/receives` (RCV-07) |
| `examples/quickstart/main.go`: `errors.As(*ValidationError)` demo | **keep (idea)** | Reuse in `examples/receives` |
| `examples/quickstart/main.go`: receive payload | **discard** | Moves to RCV-07 |

## Contract Decision Seed List (AUD-02)

AUD-02 should write all of these, so later FND jobs cite IDs (`CD-xx`) and do not edit the file. Suggested columns: ID · Topic · Sources (conflicting) · Chosen SDK behaviour · Sandbox-verified (no / yes + date) · Verified by (req).

| # | Topic | Evidence | Chosen behaviour | Verified by |
|---|-------|----------|------------------|-------------|
| 1 | Query string in signed path | Auth guide: must not be signed [CITED] | Sign `req.URL.EscapedPath()` only | FND-10 extra subtest or REF-02 |
| 2 | Bodyless POST signing | "with a body" (OpenAPI) + recipe `if body != nil` vs guide "For POST and PUT" [CITED] | No body hash when `len(body)==0`; send no body | RCV-04 |
| 3 | DELETE / GET body hash | Guide: POST/PUT only [CITED] | Never hashed | WHK-09 |
| 4 | `X-YC-Timestamp` format | ISO8601, example `...37.424Z` [CITED] | UTC `2006-01-02T15:04:05.000Z`, one value for header + signature | FND-10 |
| 5 | Base URL shape | Environments page includes `/business`; reference servers don't [CITED] | Origin only; `/business` lives in path constants; reject base paths (pending OQ2) | FND-10 |
| 6 | Body bytes | "byte-for-byte identical to what is sent" [CITED] | `json.Marshal` once; sign and send the same slice (HTML escaping of `<>&` is fine because the server hashes the raw bytes) | RCV-02 |
| 7 | Redirects | Not documented [CITED: absent] | Refused; any non-2xx ⇒ `*APIError` (3xx included) | offline test |
| 8 | Response timestamp formats per field | Networks/rates/channels: Unix ms numbers; sends/receives/custody: ISO `date-time` strings [CITED: reference/accept-receive.md `createdAt` string date-time; FEATURES.md] | One tolerant `Timestamp` (ms number, numeric string, RFC 3339, `null`); encodes RFC 3339 | REF-01, RCV-03 |
| 9 | Amounts number vs string | Most amounts JSON numbers (`available: 5230.75`); vault balances strings [CITED/FEATURES] | `Amount` accepts both, emits a number; `""` is a decode error (see Pitfall 10) | REF-06, VLT-03 |
| 10 | Status casing | OpenAPI lowercase `pending_approval`; events guide UPPER [CITED: PITFALLS research] | `Status` lowercase constants, open set | RCV-03 |
| 11 | Event type casing / webhook `state` | `RECEIVE.COMPLETE` vs `"state":"complete"` | `EventType` uppercase dotted; `state` casing open | WHK-07 |
| 12 | Webhook digest | HMAC-SHA256 vs plain hash, ambiguous [LOW] | HMAC-SHA256 over raw body, pending capture | WHK-10 |
| 13 | `startAt` 0/1-based, offset vs page | "Pagination offset", min 0 [CITED: list-receives] | Pass-through int; document as unverified | EXT-03 |
| 14 | Explicit-false booleans | `directSettlement` required in fee config; `active` defaults true | D-09: `*bool` + `omitempty` + `new(false)`; where the spec marks the bool required (fees), `Validate()` rejects `nil` | FEE-01, WHK-07 |
| 15 | Error codes | Guide `PaymentNotFound`/`PaymentValidationError` vs reference `NotFoundError`/`ValidationError` [CITED] | Status-based predicates; `IsInvalidState`=`PaymentInvalidState`, `IsExpired`=`PaymentExpired` (exact) | RCV-05 |
| 16 | `APIError.StatusCode` source | Body could carry a `StatusCode` key (today it overwrites the status) | Status from HTTP only; body decoded into a private DTO | offline test |
| 17 | Trailing slashes | `GET /business/sends/` (list fiat sends) vs `GET /business/sends/{id}` (custody) [CITED: FEATURES] | Exact constants, never normalized | SND-04, CTX-02 |
| 18 | Response size cap | Large `bankInfo.qrCodeImageSrc` [FEATURES] | 10 MiB cap; exceeding it is an error, not silent truncation | offline test |

Also record: the sandbox host is `https://sandbox.api.yellowcard.io` (not `sandbox.yellowcard.io`, `yellowcard.go:12`); there is no `/v2` prefix; webhook `PUT` carries the ID in the body.

## Architecture Patterns

### System Architecture Diagram

```
caller code
   │  client.Rates.List(ctx, ...)  /  client.Do(ctx, "GET", "/business/account", nil, &out)
   ▼
Service method ── builds path: const + url.PathEscape(segment) [+ "?" + url.Values.Encode()]
   │
   ▼
httpClient.do(ctx, method, path, body, out)
   │ 1. body != nil ? json.Marshal once → bodyBytes : nil
   │ 2. http.NewRequestWithContext(ctx, method, baseURL+path, bytes.NewReader(bodyBytes))
   │ 3. timestamp := now.UTC().Format("2006-01-02T15:04:05.000Z")       (once)
   │ 4. signature := sign(secret, timestamp, req.Method, req.URL.EscapedPath(), bodyBytes)
   │       └─ hash appended only if (POST|PUT) && len(body) > 0; query never signed
   │ 5. headers: X-YC-Timestamp, Authorization "YcHmacV1 key:sig", User-Agent, Accept,
   │             Content-Type (only when body)
   ▼
http.Client (copy; Timeout 30s default; CheckRedirect → ErrUseLastResponse)
   │                                   ──► sandbox.api.yellowcard.io / api.yellowcard.io
   ▼                                        (or httptest fake server in tests)
response
   │ 6. read io.LimitReader(body, max+1) → > max ? error
   │ 7. status not 2xx ? → *APIError{StatusCode: resp.StatusCode, Code, Message (DTO), RawBody, Method, Path}
   │ 8. out != nil && len > 0 ? json.Unmarshal(raw, out) : nil
   ▼
typed result (Amount / Timestamp / open enums)  or  error (predicates unwrap via errors.AsType)

Test side: fake server ── exact map["METHOD escapedPath"] → testdata/spec/*.json
                     └── refSign(header timestamp, method, RequestURI-before-'?', body) ≠ header ⇒ 401 + t.Errorf
```

### Recommended Project Structure (end of Phase 1)
```
yellowcard.go        # Client, New (error return), Client.Do, base URL consts
options.go           # config, WithBaseURL, WithSandbox, WithHTTPClient
client.go            # httpClient, do(), get/post/put/delete wrappers
auth.go              # sign() pure function
errors.go            # APIError, ValidationError (see OQ1), Is* predicates
amount.go            # Amount
timestamp.go         # Timestamp
enums.go             # Status, EventType, ChannelType, CustomerType, AccountType (+ explicit-false godoc)
redact.go            # String/GoString for httpClient (or inside client.go if it stays < 300 lines)
rates.go networks.go accounts.go receive.go   # migrated to FND-07 pattern only
internal/dotenv/     # Load(path) error
fakeserver_test.go   # route map + refSign (independent)
sandbox_test.go      # sandboxClient(t), requireSandboxWrite(t), uniqueSequenceID(t), gate test
testdata/
  signing/vectors.json   # openssl KATs
  signing/generate.sh    # the openssl commands that produced them (provenance)
  spec/<operation>.json  # verbatim spec examples, e.g. spec/get-account.json
docs/GAP-REPORT.md  docs/CONTRACT-DECISIONS.md
.env.test.example    # YC_API_KEY= / YC_SECRET_KEY=
```

### Pattern 1: Pure signer over bytes (FND-02)
**What:** `sign(secretKey, timestamp, method, path string, body []byte) string`. No `any`, no JSON inside.
```go
// Source: docs.yellowcard.engineering/docs/authentication-api.md (message = timestamp + path + METHOD [+ base64(sha256(body))])
func sign(secretKey, timestamp, method, path string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(timestamp + path + method))
	if hasSignedBody(method, body) {
		bodyHash := sha256.Sum256(body)
		mac.Write([]byte(base64.StdEncoding.EncodeToString(bodyHash[:])))
	}
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// hasSignedBody reports whether the body hash is part of the message (CD-2, CD-3).
func hasSignedBody(method string, body []byte) bool {
	return (method == http.MethodPost || method == http.MethodPut) && len(body) > 0
}
```
`hash.Hash.Write` never returns an error (documented), so ignoring its return does not break D-04. Say so in a one-line comment if the reviewer flags it.

### Pattern 2: `New` with validation, copied client, refused redirects (FND-03)
```go
const (
	DefaultBaseURL = "https://api.yellowcard.io"
	SandboxBaseURL = "https://sandbox.api.yellowcard.io" // CITED: reference servers
	defaultTimeout = 30 * time.Second
	maxResponseBytes = 10 << 20
	userAgent = "yellowcard-sdk-go/" + sdkVersion // sdkVersion: unexported const, bumped by REL-06
)

func New(apiKey, secretKey string, opts ...Option) (*Client, error) {
	cfg := defaultConfig() // httpClient: &http.Client{Timeout: defaultTimeout}
	for _, opt := range opts { opt(cfg) }
	baseURL, err := validateBaseURL(cfg.baseURL) // https, or http on localhost/127.0.0.1/::1; trims "/"
	if err != nil { return nil, err }
	if cfg.httpClient == nil { return nil, errors.New("yellowcard: nil HTTP client") }
	transport := *cfg.httpClient                    // copy: never mutate the caller's client
	transport.CheckRedirect = refuseRedirect
	...
}

func refuseRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
```
Loopback must include `127.0.0.1` (and `::1`), not only the literal `localhost`, because `httptest.NewServer` URLs are `http://127.0.0.1:<port>`.

### Pattern 3: `APIError` from a private DTO; predicates via `errors.AsType` (FND-04)
```go
type APIError struct {
	StatusCode int    // always from the HTTP response
	Code       string // API "code"
	Message    string // API "message"
	RawBody    []byte // capped by maxResponseBytes
	Method     string
	Path       string // signed path, no query
}

func (e *APIError) Error() string { // never includes RawBody (may carry PII)
	return fmt.Sprintf("yellowcard: %s %s: HTTP %d %s: %s", e.Method, e.Path, e.StatusCode, e.Code, e.Message)
}

func newAPIError(method, path string, status int, raw []byte) *APIError {
	apiErr := &APIError{StatusCode: status, RawBody: raw, Method: method, Path: path}
	var envelope struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return apiErr // non-JSON body (gateway HTML): RawBody keeps the evidence
	}
	apiErr.Code, apiErr.Message = envelope.Code, envelope.Message
	return apiErr
}

func IsNotFound(err error) bool { return hasStatus(err, http.StatusNotFound) }
func IsExpired(err error) bool  { return hasCode(err, "PaymentExpired") }      // CITED errors-api.md
func IsInvalidState(err error) bool { return hasCode(err, "PaymentInvalidState") } // CITED errors-api.md

func hasStatus(err error, statuses ...int) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && slices.Contains(statuses, apiErr.StatusCode)
}
```
The explicit `if err != nil { return apiErr }` branch replaces today's `_ = json.Unmarshal` (`client.go:67`), which D-04 forbids.

### Pattern 4: `Amount` and `Timestamp` (FND-05)
Verified with decimal v1.6.0 on go1.26.10: the embedded `decimal.Decimal`'s `UnmarshalJSON` already accepts `100.50`, `"100.50"`, `1e3`, `0.000000000000000001` and `null` (⇒ zero, no error). `"abc"` and `""` error. Plain `decimal.Decimal` marshals as a quoted string (`{"D":"1.1"}`), so `Amount` must override `MarshalJSON` only. `omitzero` on `Amount` drops a real zero [VERIFIED: probe].
```go
// Amount is a decimal money value. It decodes JSON numbers and strings and encodes as a JSON number.
type Amount struct{ decimal.Decimal }

// MarshalJSON encodes the amount as a JSON number (never a string).
func (a Amount) MarshalJSON() ([]byte, error) { return []byte(a.Decimal.String()), nil }

// Timestamp is a point in time that decodes Unix milliseconds or ISO-8601 strings.
type Timestamp struct{ time.Time }

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	// null → zero; JSON number → time.UnixMilli; quoted digits → UnixMilli;
	// other quoted string → time.Parse(time.RFC3339Nano, ...); anything else → error.
}
```
`Timestamp` inherits `time.Time.MarshalJSON` (RFC 3339) by embedding. No request body in scope needs ms output (list date filters are query strings), so nothing more is needed (D-01). Note that `decimal.String()` normalizes `100.50` to `100.5`. Precision is preserved; only trailing zeros go.

### Pattern 5: Open-set enums + explicit false (FND-06)
```go
// Status is a payment, send or receive status. Unknown values decode without error.
type Status string

const (
	StatusPendingApproval Status = "pending_approval" // values copied verbatim from the spec enum
	StatusComplete        Status = "complete"
	// ...
)
```
- Types: `Status`, `EventType`, `ChannelType`, `CustomerType`, `AccountType`. Recommend the `EventType` *type* in FND-06 and its `SEND.*`/`RECEIVE.*`/`CUSTODY.*` constants in WHK-03, which owns them. Otherwise two jobs write the same constants.
- Constant values must be copied from the spec enum (MCP/`.md`), not from this research. FEATURES.md lists 30 `Status` values (MEDIUM).
- Explicit false: `DirectSettlement *bool \`json:"directSettlement,omitempty"\`` → `new(false)` ⇒ `{"directSettlement":false}`, `nil` ⇒ omitted [VERIFIED: probe]. Godoc the pattern once (e.g. in `enums.go` or the package doc) and cite CD-14.

### Pattern 6: Paths and queries (FND-07)
```go
const (
	pathAccount             = "/business/account"
	pathReceiveBySequenceID = "/business/receive/sequence-id/%s" // no /v2 (CITED)
	pathReceives            = "/business/receives/"               // trailing slash (CITED)
)

path := fmt.Sprintf(pathReceiveBySequenceID, url.PathEscape(sequenceID))

query := url.Values{}
if country != "" { query.Set("country", country) }
path := pathNetworks
if len(query) > 0 { path += "?" + query.Encode() } // do() parses it; the signer never sees the query
```
`url.PathEscape("a/b c?d#e%")` ⇒ `a%2Fb%20c%3Fd%23e%25`, and `req.URL.EscapedPath()` keeps `%2F` intact (`RawPath` set) [VERIFIED: probe]. FND-07 should also correct the two wrong receive paths (`receive.go:165` `/v2/...`, `receive.go:195` `/business/receive`), because an "exact constant" has to equal the spec path. Their envelope/type fixes stay in Phase 2/3.

### Pattern 7: Fake server with an independent reference signer (FND-08)
```go
type fakeRoute struct {
	status  int
	fixture string // path under testdata/, served verbatim
}

// newFakeServer serves routes keyed "METHOD /escaped/path" (exact match, no ServeMux)
// and rejects any request whose signature refSign cannot reproduce.
func newFakeServer(t *testing.T, routes map[string]fakeRoute) (*httptest.Server, *[]recordedRequest)

// refSign is written from the docs text, not by calling sign(). Inputs come from the wire:
// timestamp = r.Header.Get("X-YC-Timestamp"), path = strings.Cut(r.RequestURI, "?") before-part,
// body = io.ReadAll(r.Body), message = ts + path + r.Method [+ base64(sha256(body)) if POST/PUT and body non-empty].
```
- Use `r.RequestURI` (the literal request-target bytes) for the path, so the reference does not share `EscapedPath()` logic with the client.
- Unknown route ⇒ 404 + `t.Errorf`. Bad signature ⇒ 401 + `t.Errorf`. Also assert the `Authorization` prefix `YcHmacV1 <key>:`, the UA, and the absence of `Content-Type` on bodyless requests.
- Recorded requests let tests assert bodies as `map[string]any` (rule 1).
- Build the client with `New("kat-api-key", "kat-secret", WithBaseURL(srv.URL))` so the real constructor is exercised.
- FND-08's own test fixture: the verbatim `GET /business/account` 200 example from the spec (fields `available` number, `currency`, `currencyType`) copied byte-for-byte via MCP/`.md` into `testdata/spec/get-account.json`.

### Pattern 8: dotenv + sandbox gating (FND-09)
```go
// internal/dotenv
// Load sets KEY=VALUE pairs from path for keys not already in the environment.
func Load(path string) error // blank lines and '#' comments skipped; os.LookupEnv wins; missing file → wrapped fs.ErrNotExist

// sandbox_test.go (package yellowcard)
func sandboxClient(t *testing.T) *Client {
	t.Helper()
	if os.Getenv("YC_SANDBOX") != "1" {
		t.Skip("sandbox test skipped: set YC_SANDBOX=1 (credentials from .env.test or the environment)")
	}
	if err := dotenv.Load(".env.test"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("load .env.test: %v", err)
	}
	apiKey, secretKey := os.Getenv("YC_API_KEY"), os.Getenv("YC_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		t.Skip("sandbox test skipped: YC_API_KEY and YC_SECRET_KEY not set (copy .env.test.example to .env.test)")
	}
	client, err := New(apiKey, secretKey, WithSandbox())
	if err != nil { t.Fatalf("New: %v", err) }
	return client
}

func requireSandboxWrite(t *testing.T) { /* t.Skip unless YC_SANDBOX_WRITE=1 */ }
func uniqueSequenceID(t *testing.T) string { return "sdk-test-" + rand.Text() } // 35 chars, custody limit 3–64
```
Env var names come from AGENTS.md: "fill in YC_API_KEY / YC_SECRET_KEY", "YC_SANDBOX=1", "YC_SANDBOX_WRITE=1" [VERIFIED: AGENTS.md:43-45]. `.gitignore` already has `.env*` and `!.env.test.example` [VERIFIED: .gitignore:6-7]. The dotenv tests use `t.TempDir()` + `t.Setenv`, never the real `.env.test` (D-13). Test names must contain `Sandbox` to match `-run Sandbox`.

### Pattern 9: `Client.Do` (FND-10)
```go
// Do sends a signed request to an endpoint the SDK does not wrap yet. path must start
// with "/" and contain already-escaped segments; a query string is allowed and is not signed.
// body (if non-nil) is JSON-encoded once; out (if non-nil) receives the decoded JSON.
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	if !strings.HasPrefix(path, "/") {
		return fmt.Errorf("yellowcard: path %q must start with /", path)
	}
	return c.http.do(ctx, method, path, body, out)
}
```
The prefix check is load-bearing: the transport concatenates `baseURL + path`, and `"https://api.yellowcard.io" + ".evil.com/business/account"` resolves to host `api.yellowcard.io.evil.com`. `"...io" + "@evil.com/..."` resolves to host `evil.com`. Both would receive a valid `Authorization` header replayable for 5 minutes [VERIFIED: probe]. Put the check in `do()` itself if services could ever pass a computed path (cheap, covers both). Gate test: `TestSandboxClientDoGetAccount` decodes into `map[string]any` and asserts an `accounts` key.

### Pattern 10: Redaction (FND-11)
Verified on go1.26.10 today: `*Client` printed with `%v`/`%+v`/`%#v`/slog shows only pointer addresses, because nested pointers at depth > 0 print as hex. But `*httpClient` printed directly prints `&{apiKey:key secretKey:SECRET}` with `%+v` and with `slog.TextHandler`. `slog.JSONHandler` prints `{}` (unexported fields). Value-receiver `String()` + `GoString()` on `httpClient` cover `%v`, `%+v`, `%#v`, `%s`, and slog text, for both value and pointer [VERIFIED: probe]. `LogValue` is not needed (D-01). Tests: for `Client` and `httpClient`, assert the secret string is absent from all four `fmt` verbs and both slog handlers. Optionally also assert the API key is absent (the key ID is not a secret, but REL-03 later treats `apiKey` as sensitive).

### Anti-Patterns to Avoid
- **Signing a hand-built string** (`authHeaders(..., path, ...)` with the query attached, as `client.go:50` does today). Always sign the built request's `EscapedPath()`.
- **`http.ServeMux` patterns in the fake server.** Subtree matching and auto-redirects hide trailing-slash bugs.
- **Round-trip tests** (encoding SDK structs as server responses). `networks_test.go`, `rates_test.go` and others do this today. Leave them until Phases 2/3 replace them, but never imitate them in Phase 1 tests.
- **Mutating the caller's `*http.Client`** to set `CheckRedirect`/`Timeout`. Copy the struct.
- **`errors.As` with direct type assertion** (`asAPIError`, `errors.go:28-37`). Use `errors.AsType`.
- **`decimal.MarshalJSONWithoutQuotes = true`.** This is a process-global; never touch it.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| HMAC / hashing / base64 | custom crypto | `crypto/hmac`, `crypto/sha256`, `encoding/base64.StdEncoding` | Docs: base64url is a documented 401 cause |
| Path escaping | `strings.ReplaceAll` | `url.PathEscape` | Handles `/ ? # %` and space [VERIFIED] |
| Query strings | concatenation (`networks.go:41`) | `url.Values.Encode()` | Escaping + deterministic order |
| Decimal money | float64 / int / own parser | `shopspring/decimal` via `Amount` | 18-decimal token amounts |
| Unwrapping errors | type assertion | `errors.AsType[*APIError]` | Works on `%w` chains and `errors.Join` |
| Redirect refusal | custom RoundTripper | `CheckRedirect` + `http.ErrUseLastResponse` | Stdlib sentinel for exactly this |
| Unique IDs | time-based strings | `crypto/rand.Text()` | Collision-free across parallel runs |
| Body size limit | manual counting | `io.LimitReader(body, max+1)` | Detects overflow without unbounded reads |

**Key insight:** every piece of this phase has a stdlib primitive. The bugs in the current code come from composing them in the wrong order (sign → build instead of build → sign), not from missing libraries.

## Common Pitfalls

### Pitfall 1: `go mod tidy` silently drops the decimal requirement
**What goes wrong:** FND-01 adds `require github.com/shopspring/decimal v1.6.0`, but no package imports it until FND-05. Any builder running `go mod tidy` (or REL-01's `go mod tidy -diff`) removes it.
**Evidence:** on go1.27.3, `go mod tidy -diff` printed the removal and exited 1. `go mod tidy` deleted the line and the go.sum entries [VERIFIED: probe].
**How to avoid:** FND-01 also creates `amount.go` with just `type Amount struct{ decimal.Decimal }` + godoc (FND-05 adds `MarshalJSON` and tests). The alternative is to move the `go get` into FND-05 and have FND-01 only bump the directive. Either way, FND-01's acceptance check is `go mod tidy -diff` clean and `go list -m all` showing only the module and decimal.

### Pitfall 2: Parallel factory jobs conflict on shared files
**What goes wrong:** FND-02/03/04 all rewrite `do()`. AUD-02 and FND jobs edit CONTRACT-DECISIONS. Every job adding a `CHANGELOG.md` line at the same spot. A failed `git merge --no-ff` puts the job in `needs-human`.
**How to avoid:** use the §Job Ordering edges. AUD-02 pre-writes every decision. FND jobs cite `CD-xx` only. FND-10 alone updates the sandbox-verified column. **CHANGELOG:** the DoD's CHANGELOG item applies to *endpoint* requirements. Recommend no Phase 1 job touches `CHANGELOG.md` except FND-10, which creates it (Keep a Changelog 1.1.0 skeleton) with one consolidated "Foundations" entry (see Open Question 4).

### Pitfall 3: Host confusion through `Client.Do`
See Pattern 9. Without a leading-`/` check, a path like `.evil.com/x` or `@evil.com/x` changes the request host and leaks a replayable signature [VERIFIED: probe].

### Pitfall 4: Loopback check too narrow
**What goes wrong:** "https only, except localhost" implemented as `host == "localhost"` rejects `httptest` URLs (`http://127.0.0.1:port`), so every offline test that calls `New` fails.
**How to avoid:** allow `http` when `u.Hostname()` is `localhost`, `127.0.0.1` or `::1`.

### Pitfall 5: 3xx falls through as success
**What goes wrong:** with `ErrUseLastResponse`, a 301 returns `err == nil`. Today's `>= 400` check would then decode the redirect body into `out` and report success.
**How to avoid:** the error branch is `status < 200 || status >= 300` (CD-7). Add a test with a fake 301.

### Pitfall 6: `IsValidation` is true for expired / invalid-state errors
**What goes wrong:** D-10 defines `IsValidation` as 400 or 422. The errors guide returns `PaymentExpired` and `PaymentInvalidState` as **400** [CITED]. So `IsValidation(err) && IsExpired(err)` are both true for one error, and a caller checking `IsValidation` first misroutes it.
**How to avoid:** keep D-10 as locked, and state the overlap in godoc ("check `IsExpired`/`IsInvalidState` before `IsValidation`") and in CD-15. Excluding those two codes from `IsValidation` would change a locked decision, so it needs user confirmation (Open Question 5).

### Pitfall 7: Enum type names collide with `receive.go`
**What goes wrong:** `receive.go:56-58` already declares `type ChannelType string` and `type CustomerType string`, with bare constants `Retail`, `Institution`, `Bank`, `Momo` (wrongly typed `CustomerType`), `CreatedAt`, `UpdatedAt`, `Desc`, `Asc` (`receive.go:64-73`) [VERIFIED: receive.go:56-73]. A new `enums.go` declaring the same types fails to compile.
**How to avoid:** FND-06 deletes those two type declarations and renames their constants (`CustomerTypeRetail`, `CustomerTypeInstitution`, `ChannelTypeBank`, `ChannelTypeMomo`). It updates `examples/quickstart/main.go:45` (`yellowcard.Retail`) and any test use. `SortRangeBy`/`OrderBy` (`CreatedAt`, `Desc`, ...) are not FND-06 enums. Leave them for RCV-06 (Phase 3), which replaces `receive.go`. Quickstart `yellowcard.Desc` (`:65`) keeps compiling. README snippets are not compiled; leave them for REL-04.

### Pitfall 8: `url.PathEscape` does not stop `..` or empty segments
**What goes wrong:** `url.PathEscape("..") == ".."` and `PathEscape("") == ""` [VERIFIED: probe], so `Get(ctx, "")` hits `/business/receive/` and `".."` produces `/business/receive/../accept`, which a proxy may normalize.
**How to avoid:** low risk for Phase 1. Note it in FND-07's documented pattern so service phases reject empty IDs with `*ValidationError`. Not required by FND-07's acceptance text (D-01).

### Pitfall 9: Overriding a user-supplied `http.Client`
**What goes wrong:** FND-03 says "never follows redirects", but `WithHTTPClient(hc)` callers pass a client that does follow them.
**How to avoid:** always copy and set `CheckRedirect` (Pattern 2), and keep the caller's `Timeout`. Document this on `WithHTTPClient`. Reject `nil`.

### Pitfall 10: Amount edge inputs
`""` and non-numeric strings fail the whole response decode [VERIFIED: probe]. The spec does not say whether any amount can be `""`. Keep strict and record it in CD-9. Phase 2 fixtures and sandbox responses will show it.

### Pitfall 11: Existing tests must keep compiling across jobs
`client_test.go:14-19` builds `newHTTPClient("test-api-key", "test-secret", &config{...})`. Every job that changes `newHTTPClient`, `config` or `New` must update it and the quickstart in the same commit. `TestSign` (`auth_test.go`) encodes the wrong behaviour and is replaced, not adapted, in FND-02.

### Pitfall 12: D-04 versus idiomatic ignores
Reviewers enforcing "never ignore an error return" will flag `_ = json.Unmarshal` (fix: explicit branch, Pattern 3) and may flag `mac.Write`/`defer resp.Body.Close()`. `hash.Hash.Write` is documented never to fail. `Body.Close` after a full read is the standard idiom. Recommend the D-06 AGENTS.md style section names these two as accepted exceptions, so reviewers don't loop.

## Code Examples

### KAT vectors (generated with openssl 3.6.4 this session; one cross-checked in Go)
Secret `kat-secret-0123456789`, timestamp `2026-01-02T03:04:05.678Z`:

| # | Method | Signed path | Body | Expected signature |
|---|--------|-------------|------|--------------------|
| 1 | GET | `/business/account` | — | `pis7cp5zkVc43fYyW4PBQ6GZo3FB/nWfma0mADBarhM=` |
| 2 | POST (bodyless) | `/business/receive/r-1/accept` | — | `UYNYO161pVwkZoHY38qDhgbA59wv11ym5aIHv8fD40M=` |
| 3 | POST | `/business/payments` | `{"amount":100.5,"sequenceId":"seq-1"}` (hash `4Tz+nby3xs2PuUSbWKH7Vg9OEB24UluBhaY1gNYGFAs=`) | `zCpMxiG5hHO7qW3/glsLS472zFDZ6OmvwqjBf6v1DXA=` |
| 4 | PUT | `/business/webhooks/` | `{"active":false,"id":"wh-1"}` (hash `CPWfxKSxNHEpf6RVljVfi0s0BrsNMD6cOs7xZaQzGQA=`) | `Sfncqqs+Ec1QKcU56vKcz8OiWxjUEhE86HIJSz+3mYk=` |
| 5 | GET | `/business/receive/a%2Fb` (escaped segment) | — | `hu1KqZmD6lFj3jJdvdL2ZNUdCSnzvrO9AVe+tRtlRc4=` |
| 6 | DELETE | `/business/webhooks/wh-1` | — | `XSExumZ4Qm4WOxCPTksnHyEvRbXVPlZx7c6HM3mK11k=` |

[VERIFIED: openssl output; vector 3 reproduced independently with Go `crypto/hmac`]. FND-02 should regenerate these with a committed `testdata/signing/generate.sh` (provenance) rather than copy them from here:
```bash
# testdata/signing/generate.sh — regenerate KATs outside Go
hmac()     { printf '%s' "$1" | openssl dgst -sha256 -hmac "$SECRET" -binary | openssl base64 -A; }
bodyhash() { printf '%s' "$1" | openssl dgst -sha256 -binary | openssl base64 -A; }
# GET:              hmac "${TS}${PATH}GET"
# POST with body:   hmac "${TS}${PATH}POST$(bodyhash "$BODY")"
# bodyless POST:    hmac "${TS}${PATH}POST"
```
Use `printf '%s'`, never `echo`. A trailing newline changes every hash.

### Transport core (FND-02 + FND-03 + FND-04 combined end state)
```go
func (c *httpClient) do(ctx context.Context, method, path string, body, out any) error {
	bodyBytes, err := marshalBody(body) // nil when body == nil
	if err != nil { return err }
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(bodyBytes))
	if err != nil { return fmt.Errorf("yellowcard: build request: %w", err) }
	c.setHeaders(req, bodyBytes) // timestamp once; sign(req.Method, req.URL.EscapedPath(), bodyBytes)
	resp, err := c.http.Do(req)
	if err != nil { return fmt.Errorf("yellowcard: %s %s: %w", method, req.URL.EscapedPath(), err) }
	defer resp.Body.Close()
	raw, err := readLimited(resp.Body, maxResponseBytes)
	if err != nil { return err }
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return newAPIError(method, req.URL.EscapedPath(), resp.StatusCode, raw)
	}
	return decodeBody(raw, out) // no-op when out == nil or raw empty
}
```
`bytes.NewReader(nil)` is fine for bodyless requests. `http.NewRequest` sets `ContentLength = 0` for an empty `*bytes.Reader` [ASSUMED: net/http behaviour; FND-02/03 tests should assert `r.ContentLength == 0` and no `Content-Type` on the fake server].

## State of the Art

| Old Approach (current code) | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `sign(..., body interface{})` re-marshalling | `sign(..., body []byte)` over wire bytes | Phase 1 | Fixes every 401 |
| `time.RFC3339` header | `.000Z` UTC ms | Phase 1 | Matches doc example |
| `err.(*APIError)` | `errors.AsType[*APIError]` (Go 1.26) | Go 1.26 | Wrapped errors match |
| `http.DefaultClient` (no timeout, follows redirects) | own client, 30s, redirects refused | Phase 1 | — |
| `go 1.22`, no deps | `go 1.26` + decimal v1.6.0 | Phase 1 | `new(expr)`, `errors.AsType` |
| Build tag for integration tests | env-var gating (`YC_SANDBOX`) | PROJECT decision | Tests stay vetted/linted |

**Superseded research guidance:** ARCHITECTURE.md's examples use `Decimal` (now `Amount`), `omitzero` on money (AGENTS forbids), Timestamp encoding as Unix-ms (recommend RFC 3339 default), `RequestID` on `APIError` (D-11 excludes), `time.RFC3339` header (use `.000Z`), and an injectable `now` (not needed). SUMMARY.md's Go 1.27 floor is superseded by 1.26.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Bodyless POST is signed without a body hash | Q2, CD-2 | All accept/deny/cancel/refund calls 401 until a one-line change in `hasSignedBody`. Verified in RCV-04 |
| A2 | `.000Z` ms timestamp is accepted (docs only say "ISO8601") | Q5 | Gate 401. Fallback is `time.RFC3339`. FND-10 settles it |
| A3 | Server hashes raw body bytes, not re-serialized JSON (so Go's `&` HTML escaping is harmless) | CD-6 | POSTs with `<>&` in strings 401. Fix: `json.Encoder.SetEscapeHTML(false)` + trim newline. Verified in Phase 3 |
| A4 | Rejecting base URLs that carry a path is acceptable to the user | Q6 | A user with a path-prefix proxy can't use the SDK (they'd 401 anyway) |
| A5 | Go strips `Authorization` on cross-host redirects and turns POST into GET on 301/302 | Q3 | None for the design. Redirects are refused regardless |
| A6 | `http.NewRequest` with an empty `*bytes.Reader` sends `Content-Length: 0` | Code Examples | Bodyless POST might be chunked. Test asserts it |
| A7 | 10 MiB response cap is enough (`qrCodeImageSrc` can be large) | CD-18 | Large receive responses error. Raise the constant |
| A8 | Receives use the same `PaymentInvalidState`/`PaymentExpired` codes | Q4 | `IsInvalidState` false on receives. Verified in RCV-05 |
| A9 | `EventType` constants belong in WHK-03, not FND-06 | Pattern 5 | Duplicate constants across two jobs |

## Open Questions (RESOLVED)

All six were answered by the user on 2026-11-28 and recorded as D-15..D-19 in 01-CONTEXT.md.

1. **Who owns `ValidationError` before Phase 3?** RESOLVED by D-15: FND-04 writes it fresh.
   - Known: AGENTS mandates `*ValidationError`. REF-05 (Phase 2) validates locally. Phase 2 depends only on Phase 1. D-07 keeps the WIP version out of Phase 1, and main's `errors.go` has no `ValidationError` [VERIFIED: errors.go read this session].
   - Recommendation: FND-04 (owner of `errors.go`) writes `ValidationError{Field, Message}` fresh. It is 10 lines, the same shape the WIP verdict says to "keep". The AUD-01 verdict then reads "keep, superseded by FND-04". Needs planner/user confirmation, since it slightly widens FND-04.
2. **Reject base URLs with a path?** (A4) RESOLVED by D-16: yes, recorded as CD-5. Recommendation: yes, one check in `validateBaseURL`, recorded as CD-5.
3. **Verify the query-string rule in the FND-10 human run?** RESOLVED by D-17: add the `GET /business/channels?country=NG` subtest. Recommendation: add a read-only `GET /business/channels?country=NG` subtest via `Client.Do` to the same sandbox command. It settles the STATE.md blocker in Phase 1 instead of Phase 2, at the cost of one extra test.
4. **CHANGELOG in Phase 1.** RESOLVED by D-19: only FND-10 writes it. Recommendation: only FND-10 creates `CHANGELOG.md`, with one consolidated entry (Pitfall 2). Alternative: every job adds a line and accepts trivial merge conflicts.
5. **`IsValidation` overlap with 400 `PaymentExpired`/`PaymentInvalidState`.** RESOLVED by D-18: keep D-10, document the check order. Recommendation: keep D-10 literally and document the check order. Only change it with user approval.
6. **Should `IsValidation` also match a local `*ValidationError`?** RESOLVED by D-18: no, godoc points to `errors.As`. D-10 is status-only, so it returns false for local errors. A developer may expect true. Recommendation: keep status-only and point to `errors.As(err, &*ValidationError)` in godoc. Confirm with the user.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | all | ✓ | go1.27.3 darwin/arm64 | — |
| Go 1.26 toolchain | FND-01 (1.26 leg) | ✓ (module cache) | go1.26.10 via `GOTOOLCHAIN=go1.26.10` | `go1.26.0` also cached |
| openssl | FND-02 KATs | ✓ | 3.6.4 | — |
| proxy.golang.org | FND-01 `go get` | ✓ | decimal v1.6.0 fetched | — |
| yellowcard MCP server | AUD-01/02, FND-08 fixtures | ✗ in this research session | — | `https://docs.yellowcard.engineering/reference/<slug>.md` + `llms.txt` (verified reachable) |
| `.env.test` (sandbox keys) | FND-10 gate | ✗ (not created yet; D-12 user creates it) | — | none: human checkpoint (D-13) |
| Sandbox network access | FND-10 | human only | — | — |
| golangci-lint, govulncheck | REL-01 (Phase 9) | ✗ | — | `go vet` for Phase 1 |

**Missing dependencies with no fallback:** `.env.test` + sandbox run. This is by design: the FND-10 `checkpoint:human-verify`.
**Missing dependencies with fallback:** the yellowcard MCP (docs `.md` pages).

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | stdlib `testing` + `net/http/httptest` (no assertion library) |
| Config file | none |
| Quick run command | `go test ./...` |
| Full suite command | `go build ./... && go vet ./... && go test -race ./... && GOTOOLCHAIN=go1.26.10 go test ./... && go mod tidy -diff` |
| Sandbox (human only) | `YC_SANDBOX=1 go test -count=1 -run Sandbox ./...` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| AUD-01 | Gap report covers every in-scope page; every WIP hunk has a verdict | manual review (doc) | `grep -c '^|' docs/GAP-REPORT.md` (row count sanity) | ❌ Wave 0 |
| AUD-02 | Every seed decision present with a sandbox-verified column | manual review (doc) | `grep -E 'CD-[0-9]+' docs/CONTRACT-DECISIONS.md` | ❌ |
| FND-01 | go 1.26 + decimal only; green on 1.26 and 1.27 | build | `go list -m all && go mod tidy -diff && GOTOOLCHAIN=go1.26.10 go test ./... && go test ./...` | n/a |
| FND-02 | KATs (GET, bodyless POST, POST, PUT, escaped, DELETE); query not signed; header ts == signed ts | unit | `go test -run 'TestSign' ./...` | ❌ (`auth_test.go` replaced) |
| FND-03 | `New` validation (http rejected, loopback ok, trailing `/` stripped, path rejected), sandbox const, 30s default, UA, redirect refused (fake 301), size cap | unit | `go test -run 'TestNew|TestClient' ./...` | partial (`client_test.go`) |
| FND-04 | Status from HTTP not body; RawBody/Method/Path; 6 predicates true on `fmt.Errorf("%w")` and `errors.Join`; non-JSON body | unit | `go test -run 'TestAPIError|TestIs' ./...` | partial (`errors_test.go`) |
| FND-05 | Amount: number, string, null in; number out; `.Equal` comparisons; Timestamp: ms number, numeric string, ISO, null | unit | `go test -run 'TestAmount|TestTimestamp' ./...` | ❌ |
| FND-06 | Unknown enum decodes; `new(false)` ⇒ `false` sent; `nil` ⇒ omitted | unit | `go test -run 'TestEnum|TestExplicitFalse' ./...` | ❌ |
| FND-07 | Exact path incl. trailing slash; `a/b` arrives as `a%2Fb`; query via `url.Values`; mutation check | unit (fake server) | `go test -run 'TestRates|TestNetworks|TestAccounts|TestPayments' ./...` | partial (exact-path asserts needed) |
| FND-08 | Fake server rejects a tampered signature, an unknown route, a suffix path | unit | `go test -run 'TestFakeServer' ./...` | ❌ |
| FND-09 | dotenv: env wins, comments/blank lines, missing file; sandbox skip message without `YC_SANDBOX` | unit | `go test ./internal/dotenv/ && go test -v -run Sandbox ./... \| grep -c SKIP` | ❌ |
| FND-10 | `Client.Do` offline via fake server; path without leading `/` rejected; **sandbox GET `/business/account`** | unit + sandbox (human) | `go test -run 'TestClientDo' ./...`; human: `YC_SANDBOX=1 go test -count=1 -run Sandbox ./...` | ❌ |
| FND-11 | Secret absent in `%v`/`%+v`/`%#v`/`%s`/slog text/slog JSON for `Client` and `httpClient` | unit | `go test -run 'TestRedact' ./...` | ❌ |

### Sampling Rate
- **Per task commit:** `go test ./...` (< 5 s offline)
- **Per wave merge:** full suite command above
- **Phase gate:** full suite green on both toolchains + the human sandbox run (FND-10) reported before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] `testdata/signing/generate.sh` + `vectors.json` (FND-02)
- [ ] `fakeserver_test.go` with `refSign` (FND-08). Later FND-07/FND-10 tests depend on it, so FND-07 tests use plain `httptest` with exact-path asserts if they land before FND-08 (they do under §Job Ordering)
- [ ] `testdata/spec/get-account.json` verbatim (FND-08)
- [ ] `internal/dotenv/dotenv_test.go`, `sandbox_test.go` (FND-09)
- [ ] No framework install needed

## Security Domain

`security_enforcement: true`, ASVS level 1.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes (client side of HMAC auth) | stdlib HMAC-SHA256, std base64, one timestamp; secret only in `httpClient` |
| V3 Session Management | no | stateless signed requests |
| V4 Access Control | no | server-side |
| V5 Input Validation | yes | `url.PathEscape`, `url.Values`, base URL validation, `Do` leading-`/` check |
| V6 Cryptography | yes | `crypto/hmac`, `crypto/sha256`, `crypto/rand`; never hand-rolled |
| V7 Error Handling & Logging | yes | `APIError.Error()` omits `RawBody` and headers; SDK never logs; redaction via `String`/`GoString` |
| V8 Data Protection | yes | `.env*` gitignored (`!.env.test.example` only); agents never read `.env.test` |
| V9 Communications | yes | https only (loopback http for tests); redirects refused |
| V12/V13 Resource limits | yes | 10 MiB response cap; 30s default timeout |
| V14 Configuration | yes | single dependency, no toolchain line, `go mod tidy -diff` clean |

### Known Threat Patterns for this stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Path injection via IDs (`/`, `?`, `#`) | Tampering | `url.PathEscape` per segment (FND-07) |
| Host confusion via `Client.Do` path (`.evil.com`, `@evil.com`) | Spoofing / Info disclosure | Reject paths not starting with `/` (FND-10) [VERIFIED probe] |
| Signed header forwarded on redirect | Info disclosure | `CheckRedirect` → `ErrUseLastResponse` (FND-03) |
| Cleartext credentials via `http://` base URL | Info disclosure | https-only validation (FND-03) |
| Secret printed via fmt/slog | Info disclosure | `String`/`GoString` on `httpClient`; formatter tests (FND-11) |
| Status code spoofing via error body | Tampering | private DTO; `StatusCode` from HTTP only (FND-04) |
| Memory exhaustion from huge response | DoS | `io.LimitReader` cap (FND-03) |
| Replay of a captured signature (5-min window) | Repudiation/Replay | server-side; SDK signs per attempt, never retries |
| `.env.test` committed | Info disclosure | `.gitignore` `.env*` + `!.env.test.example` [VERIFIED .gitignore:6-7] |
| PII in `APIError.Error()` | Info disclosure | `Error()` prints method, path (no query), status, code, message only |

## Sources

### Primary (HIGH confidence)
- Local probes on go1.26.10 / go1.27.3 (run this session in a temporary scratch module): `errors.AsType`, `new(false)` under `go 1.26` vs `go 1.25`, `crypto/rand.Text`, fmt/slog redaction behaviour, `url.PathEscape`/`EscapedPath`, host-confusion concatenation, `CheckRedirect` + `ErrUseLastResponse`, `http.ServeMux` trailing-slash behaviour, decimal v1.6.0 JSON behaviour, `go mod tidy` dropping an unused require, `go get` adding no toolchain line
- `go list -m -json github.com/shopspring/decimal@v1.6.0` (proxy.golang.org)
- Repo files read this session: `yellowcard.go`, `options.go`, `client.go`, `auth.go`, `errors.go`, `rates.go`, `networks.go`, `accounts.go`, `receive.go`, `client_test.go`, `auth_test.go`, `go.mod`, `.gitignore`, `AGENTS.md`, `.claude/skills/factory/SKILL.md`, `git diff main wip/pre-planning`

### Secondary (MEDIUM confidence)
- docs.yellowcard.engineering/docs/authentication-api.md: signature message, query-string rule, 401 causes
- docs.yellowcard.engineering/docs/errors-api.md: error envelope and codes
- docs.yellowcard.engineering/docs/environments-api.md: base URLs
- docs.yellowcard.engineering/recipes/authentication-javascript-python-go.md: body-presence check, timestamp formats
- docs.yellowcard.engineering/reference/{get-account, accept-receive, list-receives, get-receive-by-sequence-id, resolve-bank-account}.md
- docs.yellowcard.engineering/llms.txt: page index and section counts
- `.planning/research/{SUMMARY,FEATURES,PITFALLS,ARCHITECTURE,STACK}.md`, `.planning/codebase/CONCERNS.md`

### Tertiary (LOW confidence)
- Webhook digest algorithm (CD-12): unresolved until WHK-10

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH. Versions and language features executed on both toolchains.
- Architecture/patterns: HIGH for Go mechanics. MEDIUM for YellowCard specifics (docs-cited, not sandbox-observed).
- Pitfalls: HIGH for Go/factory mechanics (probed or read). MEDIUM for API-behaviour pitfalls.
- Research questions: Q1 HIGH (explicit doc statement); Q2 MEDIUM (2 of 3 sources agree, 1 silent); Q3 HIGH; Q4 MEDIUM (docs inconsistent); Q5 MEDIUM.

**Research date:** 2026-11-28
**Valid until:** 2026-12-28 (vendor docs updated Sep 2026; re-check auth/errors pages if the gate fails)
