# AGENTS.md

Guidance for agents (and humans) working in this repository, including the
software-factory agents (spec-writer, builder, reviewers, approver) that run in
job worktrees. `CLAUDE.md` is private and gitignored. This file is the
tracked source of truth.

## What this is

`github.com/ambulando/yellowcard-sdk` (`package yellowcard`) is an open-source
Go client library for the YellowCard B2B Payments API. It is a library, not an
application: there is no server, no dev server, no UI, and no ports to open.

- Plan: `.planning/PROJECT.md`, `.planning/REQUIREMENTS.md`, `.planning/ROADMAP.md`
- Codebase map: `.planning/codebase/` (architecture, conventions, concerns)
- Research: `.planning/research/` (SUMMARY.md first)
- API spec: https://docs.yellowcard.engineering/reference (also available via
  the `yellowcard` MCP server: `list-endpoints`, `get-endpoint`)
- Contract decisions: `docs/CONTRACT-DECISIONS.md` (spec ambiguities and the
  behaviour we chose; cite entries by ID in specs and code comments)
- Gap report: `docs/GAP-REPORT.md` (every in-scope operation with its gap status
  and target requirement, plus the `wip/pre-planning` verdicts; cite it in specs)

## Setup (fresh checkout or worktree)

```bash
go mod download
```

No other setup. Requires Go 1.26 or newer (the module declares `go 1.26`).

## Validation commands

```bash
go build ./...
go vet ./...
go test ./...                 # offline only, no credentials, no network
go test -race ./...
golangci-lint run             # if installed; CI runs it
```

Sandbox (opt-in, hits `https://sandbox.api.yellowcard.io`):

```bash
cp .env.test.example .env.test   # fill in YC_API_KEY / YC_SECRET_KEY (never commit .env.test)
YC_SANDBOX=1 go test -count=1 -run Sandbox ./...
YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run Sandbox ./...   # also state-changing tests
go run ./examples/referencedata   # human-run smoke check, from the repository root, uses .env.test
```

Always use `-count=1` for sandbox runs (the test cache would replay stale passes).
Variables already set in the environment take precedence over `.env.test`.

## Architecture rules

- Single flat package `yellowcard` in the repo root, plus `internal/` helpers
  and small public sub-packages only where a requirement says so (`sandbox`,
  `webhooktest`).
- One shared transport (`client.go`). Services hold `client *httpClient` and
  are the only layer that knows API paths.
- Every network method takes `ctx context.Context` first.
- Errors: return `*APIError` for HTTP >= 400 and `*ValidationError` for local
  validation. Never panic. Wrap other errors with a `yellowcard:` prefix and `%w`.
- Sign the request that is actually sent: marshal the body once, build the
  `*http.Request`, sign its escaped path and exact body bytes.
- Money is `Amount` (wraps `shopspring/decimal`). Never set
  `decimal.MarshalJSONWithoutQuotes` or any other decimal global. Optional
  amounts are `*Amount` with `omitempty`. Never put `omitzero` on `Amount`.
- Time fields use the SDK `Timestamp` type (accepts Unix ms and ISO-8601).
- Enums are open-set string types: unknown values must decode without error.
- Booleans that must be sendable as `false` are `*bool` with `omitempty`.
  Callers write `new(false)`, `nil` omits the field, and there is no `Bool()`
  helper (CD-14).
- Escape every user-supplied path segment with `url.PathEscape`. Build every
  query with `url.Values`. Paths are exact constants, including trailing slashes.
- `url.PathEscape` leaves an empty string, `.` and `..` unchanged, so service
  methods reject an empty or dot-segment ID with `*ValidationError` before they
  build the path.
- The SDK never retries requests, never auto-generates `sequenceId`, never
  caches, never logs.
- No new runtime dependencies beyond `shopspring/decimal` without a recorded
  decision in `.planning/PROJECT.md`.

## Naming grammar

- Services mirror the documentation sections: `Payments`, `Sends`, `Receives`,
  `Fees`, `Webhooks`, `Vaults`, `Transactions`, `ReferenceData`.
- Request params: `<Resource><Action>Params` (e.g. `SendSubmitParams`,
  `ReceiveListParams`). Responses: singular nouns (`Payment`, `Collection`).
- Wallets-as-a-Service types use the `Custody` prefix (`CustodySend`,
  `CustodyStatus`) so they never collide with fiat Sends.
- Enum constants are prefixed with their type (`StatusComplete`,
  `ChannelTypeBank`, `EventTypeSendComplete`), never bare words like `Retail`.
- Go initialisms: `ID`, `URL`, `API` (`SequenceID`, not `SequenceId`).

## Code style

- D-01: Write the minimum code, with no speculative abstractions. Make
  surgical edits.
- D-02: Keep functions and files small and cohesive. State the trade-offs
  before a non-obvious architecture change.
- D-03: A function does one thing. Names say what a variable contains or what
  a function does. No abbreviations except Go initialisms (`ID`, `URL`, `API`)
  and the existing receiver names.
- D-04: No commented-out code. Handle every error explicitly.
- D-05: Keep files under 300 lines. Group imports stdlib / external / internal.

Two exceptions to "handle every error" are accepted: ignoring the return of
`hash.Hash.Write` (documented never to fail), and `defer resp.Body.Close()`
after the body has been fully read.

## Testing rules (reviewers enforce these)

1. **No round-trip tests.** Fake servers return verbatim spec or
   sandbox-recorded JSON from `testdata/`, never JSON produced by encoding SDK
   structs. Request bodies are asserted by decoding into `map[string]any`, not
   into SDK types.
2. Assert the exact method and path (never a suffix match).
3. The offline fake server verifies every request signature with an
   independent reference signer.
4. Signing tests use known-answer vectors generated outside Go (openssl) and
   stored in `testdata/`.
5. Every endpoint requirement has an opt-in sandbox test, gated by
   `YC_SANDBOX=1` (mutating tests also need `YC_SANDBOX_WRITE=1`), that skips
   with a clear message otherwise. Use `uniqueSequenceID(t)`, and take bank
   and momo account numbers, crypto addresses and name markers from
   `github.com/ambulando/yellowcard-sdk/sandbox` rather than hard-coding them.
6. Mutation check: flipping one JSON tag or path segment must make a test fail.
7. Credentials and PII must not appear in `%v`, `%+v`, `%#v` or `slog` output.
   Test each formatter for types that carry them.

### Fake server and fixtures

- Spec fixtures live in `testdata/spec/<operation-slug>.json`, where the slug
  is the docs page slug, e.g. `get-account`.
- A fixture is copied verbatim from the spec's response example. When the spec
  has only per-property `example` values, the fixture is assembled from exactly
  those values, with nothing invented.
- Signing vectors live in `testdata/signing/`, with `generate.sh` as
  provenance.
- Routes are a `map[string]fakeRoute` keyed exactly `METHOD /escaped/path`,
  with no query and a significant trailing slash. Each route has a status and
  a fixture path relative to `testdata/`.
- `newFakeServer(t, routes)` returns a `*Client` built by `New` plus the
  `*fakeServer`.
- Request bodies are asserted by decoding `recorded()[i].Body` into
  `map[string]any`.
- `refSign` verifies every request, so an unknown route or a bad signature
  fails the test. Never add a bypass.
- New test helpers need names that are unique within package `yellowcard`,
  because parallel factory jobs share the package.

## Definition of Done (per requirement)

See `.planning/REQUIREMENTS.md`: godoc, a spec-fixture offline test, a passing
local sandbox test (or a recorded reason in `docs/CONTRACT-DECISIONS.md`),
build/vet/test green, and a `CHANGELOG.md` `[Unreleased]` entry.

## Review lenses for a library

There is no UI. `reviewer-ui` should check public API consistency (naming
grammar, godoc formatting, examples) and pass when nothing visual applies.
`reviewer-ux` reviews developer experience: API ergonomics, error messages,
godoc clarity, and whether the examples run as documented.

## Git rules

- Planning lives in `.planning/` on `main`. Factory job branches never edit
  `.planning/`.
- **Never add `Co-Authored-By` or any AI-attribution trailer to commit messages.**
- Never commit `.env.test` or any secret. `.env*` is gitignored except
  `.env.test.example`.
- Never push. Pushing and tagging remotes are human steps.
