# AGENTS.md

Guidance for agents (and humans) working in this repository, including the
software-factory agents (spec-writer, builder, reviewers, approver) that run in
job worktrees. `CLAUDE.md` is private and gitignored. This file is the
tracked source of truth.

## What this is

`github.com/massigerardi/yellowcard-sdk` (`package yellowcard`) is an open-source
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
- Contributor guide: `CONTRIBUTING.md` (the human-facing guide to setup, checks,
  sandbox tests and commit rules; it links here for the rules)
- Release guide: `docs/RELEASING.md` (the maintainer's steps to cut an
  annotated release tag on `main` and warm the Go module proxy)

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
go mod tidy -diff
go build ./examples/...
golangci-lint run             # v2.15, installed as a binary, never as a go.mod tool
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

`.github/workflows/ci.yml` runs `go mod tidy -diff`, `go vet`, `go test -race`, the example build, golangci-lint and govulncheck on every pull request and every push to `main`, on Go 1.26 and 1.27.

Every `uses:` in the workflows is pinned to a full commit SHA with a `# vX.Y.Z` comment (`uses: actions/checkout@<sha> # v7.0.1`). Pin a new action the same way, with the peeled commit SHA for an annotated tag. `.github/dependabot.yml` updates `gomod` and `github-actions` weekly, SHA and comment together.

`.github/workflows/sandbox.yml` runs `YC_SANDBOX=1 go test -count=1 -json -run Sandbox ./...` on manual dispatch and nightly, never on pull requests, on Go 1.27, with credentials from the `YC_API_KEY` and `YC_SECRET_KEY` repository secrets. It runs read-only (no `YC_SANDBOX_WRITE`) and fails when no sandbox test ran, so missing secrets cannot give a green run.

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

- One package per documentation section, plus shared and internal packages:

  | Package | Holds |
  |---|---|
  | root `yellowcard` | `Client`, `New`, `Client.Do`, the options and the base URL constants. Wiring only. |
  | `shared` | `APIError`, `ValidationError` and the `Is*` predicates, `ShouldLookUpBeforeResubmit` and its `UnreadableResponseError` marker, `Amount`, `Timestamp`, the shared enums, `CustomerDetails`, `FiatAccount`, `FiatMetaData`, `Payment`, `CryptoChannel`, `CryptoChannelNetwork`, `CustodyTransaction`, `CustodyStatus`, `CustodyDestinationType` |
  | `referencedata`, `receives`, `payments`, `sends`, `fees` | One `Service` each, with its own request and response types and API paths |
  | `webhooks` | A `Service` for webhook registration management (`List`, `Create`, `CreateParams`, `Update`, `UpdateParams`, `Delete`, `Registration`), plus `WebhookHandler`, `SecretLookup`, `StaticSecret`, `VerifyWebhookSignature`, `ErrInvalidSignature`, `ParseWebhookEvent`, `WebhookEvent` and `WebhookEvent.CustodyTransaction` for incoming deliveries, which send no request |
  | `vaults` | A `Service` for the Wallets as a Service - Vaults section: `Create`, `CreateParams`, `List`, `Get`, `GetConfig`, `GenerateAddress`, `AddressGenerateParams`, `Vault`, `Asset`, `Address` |
  | `transactions` | A `Service` for the Wallets as a Service - Transactions section: `CreateSend`, `GetSend`, `EstimateSendFee`, `List`, `All`, `ErrRepeatedCursor`, `CustodySendCreateParams`, `CustodyDestination`, `CustodySenderDetails`, `CustodySendFeeEstimateParams`, `CustodySendFee`, `CustodyTransactionListParams`, `CustodyTransactionPage`, `CustodyPagination` |
  | `webhooks/webhooktest` | `Sign`, `Event` and `NewRequest` for callers' webhook handler tests; imports only `shared` |
  | `internal/transport` | The signed HTTP client (`transport.Client`): signing, redirect refusal, the response size cap, `*shared.APIError` building and its redaction |
  | `internal/payout` | The payout core (`payout.Core`) behind `payments.Service` and `sends.Service`, set up only by the path roots those packages own |
  | `internal/request` | `PathSegment`, `EnumViolations`, the shared list query encoder and `AllByOffset`, the one offset-paging iterator behind the payout and receive `All` methods |
  | `internal/testkit`, `internal/fakeserver`, `internal/sandboxtest`, `internal/payouttest` | Test helpers more than one package needs |
  | `sandbox`, `internal/dotenv` | Sandbox test values, and the sandbox tests' `.env.test` loader |

- Imports go one way. `shared` imports no package of this module.
  `internal/transport` imports only `shared`. `internal/payout` imports only
  `shared`, `internal/transport` and internal helpers. Service packages,
  `webhooks` included, import only `shared` and `internal/...`, except that
  `sends` imports `payments` for `payments.SubmitParams`.
  `webhooks/webhooktest` imports only `shared` (not `webhooks`, the root
  package or `internal/...`). Only `examples/...` and external `_test`
  packages import the root package.
- `examples/...` import only public packages of the module, never
  `internal/...`. Each sandbox example carries its own copy of `envfile.go`
  for `.env.test`. The eight copies are kept byte-identical, so an example can
  be copied out of the module.
- One shared transport (`internal/transport`). `yellowcard.New` builds one
  `*transport.Client` and passes it to each service's
  `NewService(client *transport.Client) *Service`. Services are the only layer
  that knows API paths; `internal/payout` holds no `/business/...` literal.
- A new docs section (Fees, Webhooks, Vaults, Transactions) gets its own
  package with a `Service`, a `NewService` and a `Client` field. Types more
  than one service uses go in `shared`.
- Every network method takes `ctx context.Context` first.
- Errors: return `*shared.APIError` for HTTP >= 400 and `*shared.ValidationError` for local
  validation. Never panic. Wrap other errors with a `yellowcard:` prefix and `%w`.
- Sign the request that is actually sent: marshal the body once, build the
  `*http.Request`, sign its escaped path and exact body bytes.
- Money is `shared.Amount` (wraps `shopspring/decimal`). Never set
  `decimal.MarshalJSONWithoutQuotes` or any other decimal global. Optional
  amounts are `*Amount` with `omitempty`. Never put `omitzero` on `Amount`.
- Time fields use the SDK `shared.Timestamp` type (accepts Unix ms and ISO-8601).
- Enums are open-set string types: unknown values must decode without error.
- Booleans that must be sendable as `false` are `*bool` with `omitempty`.
  Callers write `new(false)`, `nil` omits the field, and there is no `Bool()`
  helper (CD-14).
- Escape every user-supplied path segment with `url.PathEscape`. Build every
  query with `url.Values`. Paths are exact constants, including trailing slashes.
- `url.PathEscape` leaves an empty string, `.` and `..` unchanged, so service
  methods reject an empty or dot-segment ID with `*shared.ValidationError`
  (`request.PathSegment`) before they build the path.
- The SDK never retries requests, never auto-generates `sequenceId`, never
  caches, never logs.
- No new runtime dependencies beyond `shopspring/decimal` without a recorded
  decision in `.planning/PROJECT.md`.

## Naming grammar

- Services mirror the documentation sections: `Payments`, `Sends`, `Receives`,
  `Fees`, `Webhooks`, `Vaults`, `Transactions`, `ReferenceData`.
- Each service type is `Service` in its own package (`payments.Service`,
  `referencedata.Service`), built by `NewService`.
- Within a service package, the service's own request params are
  `<Action>Params` (`payments.SubmitParams`, `receives.ListParams`). Other
  resources keep `<Resource><Action>Params` (`referencedata.RateListParams`).
  Responses: singular nouns (`shared.Payment`, `receives.Collection`).
- Don't repeat the package name in a type name (`receives.Recipient`,
  `payments.Sender`).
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
- Every exported identifier and every package has a doc comment that starts
  with its name. A `const (...)` block may share one doc comment. golangci-lint
  enforces this with godoclint (`require-doc`, `require-pkg-doc`) and revive
  (`exported`, `package-comments`). `_test.go` files are exempt from godoclint.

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
   with a clear message otherwise. Gate it with `sandboxtest.Client(t)` (or
   `sandboxtest.Credentials(t)` in the root package) and
   `sandboxtest.RequireWrite(t)`. Use `sandboxtest.UniqueSequenceID(t)`, and take bank
   and momo account numbers, crypto addresses and name markers from
   `github.com/massigerardi/yellowcard-sdk/sandbox` rather than hard-coding them.
6. Mutation check: flipping one JSON tag or path segment must make a test fail.
7. Credentials and PII must not appear in `%v`, `%+v`, `%#v` or `slog` output.
   Test each formatter for types that carry them. Every request, response and
   event type that carries KYC data or an `apiKey`, containers that nest one
   included, has value-receiver `String`, `GoString` (same text as `String`)
   and `LogValue` methods in its package's `redact.go`. They print each set
   personal field as `[REDACTED]`, an empty one as empty, and every other field
   as is. Test them with `testkit.AssertMasked` in a `TestRedact_<Type>Formatters`
   test. `json.Marshal`, and `slog` JSON of a slice or map of these types (such
   as a `List` result), bypass the masking.

### Fake server and fixtures

- Fixtures stay in the module-root `testdata/`. `go test` runs each package in
  its own directory, so tests resolve fixtures, signing vectors and `.env.test`
  with `testkit.Path(t, "testdata", ...)` against the directory that holds
  `go.mod`, never with a relative path.
- Spec fixtures live in `testdata/spec/<operation-slug>.json`, where the slug
  is the docs page slug, e.g. `get-account`.
- A fixture is copied verbatim from the spec's response example. When the spec
  has only per-property `example` values, the fixture is assembled from exactly
  those values, with nothing invented.
- Signing vectors live in `testdata/signing/`, with `generate.sh` as
  provenance. `webhook-sandbox-delivery.json` is a delivery captured from the
  sandbox, holds no secret (its `apiKey` is a `{{YC_API_KEY}}` placeholder the
  test replaces from `.env.test`), is verified only by the sandbox-gated
  `TestSandboxVerifyWebhookSignature`, and has its provenance recorded in CD-12.
- Routes are a `map[string]fakeserver.Route` keyed exactly `METHOD /escaped/path`,
  with no query and a significant trailing slash. Each route has a status and
  a fixture path relative to `testdata/`.
- `fakeserver.New(t, routes)` returns a `*transport.Client` with the fake
  credentials plus the `*fakeserver.Server`; a service test builds its service
  with `NewService(client)`. Root tests build a `*Client` with `New`,
  `fakeserver.APIKey`, `fakeserver.SecretKey` and `server.URL`.
  `fakeserver.NewCaptureServer(t)` records only the request line.
- Request bodies are asserted by decoding `Recorded()[i].Body` into
  `map[string]any`.
- `fakeserver.RefSign` verifies every request, so an unknown route or a bad
  signature fails the test. Never add a bypass.
- A helper that more than one package needs goes in an `internal/` helper
  package as a non-test file. A helper package that a package's internal tests
  import must not import that package or the root package (that is an import
  cycle), which is why `internal/payouttest` does not import `payments`. No
  package but `sends` imports `payments`, helpers included.
- Test helper names only need to be unique within their own package.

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

- Planning lives in `.planning/` on `development`. Factory job branches never edit
  `.planning/`.
- **Never add `Co-Authored-By` or any AI-attribution trailer to commit messages.**
- Never commit `.env.test` or any secret. `.env*` is gitignored except
  `.env.test.example`.
- Never push. Pushing and tagging remotes are human steps.
- `main` and `development` on GitHub are protected: every change lands
  through a pull request, and the CI checks `test (1.26.x)` and
  `test (1.27.x)` must pass. Direct pushes and force pushes are rejected,
  also for admins. Changes flow feature branch → `development` → `main`:
  feature pull requests target `development` and are squash-merged; a
  release merges `development` into `main` with a merge commit, never a
  squash. Repository rulesets enforce it: `main` accepts only merge commits,
  `development` squash merges and merge commits, and rebase merges are off.
  `development` is the default branch. Only an urgent fix to a release targets `main` directly, after
  which a pull request from `main` into `development` (merge commit) brings
  `development` up to date. Factory jobs branch from and merge into the local
  `development`; `/factory publish` then sends them to `origin/development`
  as one squash-merged pull request and moves the local `development` onto
  the squash commit. `CONTRIBUTING.md` ("Pull requests") has the commands.
- Agents and factory jobs never create tags, because tags are shared by every
  worktree. The maintainer creates release tags on `main` by following
  `docs/RELEASING.md`.
