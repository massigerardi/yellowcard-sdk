# YellowCard Go SDK

## What This Is

An open-source Go client library (`github.com/massigerardi/yellowcard-sdk`) for the YellowCard B2B Payments API, the crypto/fiat payments platform described at https://docs.yellowcard.engineering/reference. It is for Go developers who integrate YellowCard payouts, collections, fees, webhooks and wallet custody into their own services. Milestone v0.1.0 covers eight services end to end: Reference Data, Receives, Payments, Sends, Fees, Webhooks, Vaults and Transactions. Each service has typed requests and responses, local validation, an offline test suite and an opt-in sandbox test for every endpoint. Later releases add the rest of the API.

## Core Value

Every SDK call works against the real YellowCard sandbox (`https://sandbox.api.yellowcard.io`). That means signing is correct, paths are correct, and the request and response shapes match the spec. Wide coverage is worth nothing if the calls don't work.

This held through v0.1.0. Every endpoint has a sandbox test, and the contract decisions log (`docs/CONTRACT-DECISIONS.md`) records which spec ambiguities the sandbox confirmed and which it could not.

## Requirements

### Validated

- ✓ Gap audit of every in-scope endpoint against the spec (`docs/GAP-REPORT.md`), plus the contract decisions log: v0.1.0 (AUD-01..02)
- ✓ Foundations: `YcHmacV1` signing, sandbox URL, tolerant `Timestamp`, decimal `Amount`, path/query escaping, typed errors with `Is*` predicates, open-set enums, an offline fake server that verifies every signature, the sandbox test harness, the `Client.Do` escape hatch, secret redaction: v0.1.0 (FND-01..11)
- ✓ **Reference Data**: rates, channels, crypto channels, networks, country config, account balances, plus the `sandbox` package of test values: v0.1.0 (REF-01..07, EXT-02)
- ✓ **Receives (Africa)**: submit, get, get by sequence ID, accept, deny, cancel, refund, list: v0.1.0 (RCV-01..07)
- ✓ **Payments and Sends (Africa)**: submit, get, get by sequence ID, accept, deny, fail-pending-liquidity, list, on a shared payout core, plus the retry-recovery helper: v0.1.0 (PAY-01..07, SND-01..05, EXT-04)
- ✓ **Fees, Quotes & Bank Resolution**: v0.1.0 (FEE-01..04)
- ✓ **Webhooks**: signature verification, event parsing and routing, `http.Handler`, `webhooktest` helpers, registration management (list, create, update, delete): v0.1.0 (WHK-01..11)
- ✓ **Wallets as a Service**: vaults (create, list, get, crypto config, deposit address) and custody transactions (create send, get, fee estimate, list): v0.1.0 (VLT-01..06, CTX-01..04, CTX-06)
- ✓ **Cross-service helpers**: `Status.IsTerminal`/`IsPendingAction`, `iter.Seq2` `All` iterators, Africa corridor validation, the custody webhook accessor: v0.1.0 (EXT-01, EXT-03, EXT-05, CTX-05)
- ✓ **Release quality**: CI and nightly sandbox workflows, PII masking in `fmt` and `slog`, README with coverage table and godoc linting, CHANGELOG/CONTRIBUTING/Dependabot, the release guide: v0.1.0 (REL-01..06)

### Active

<!-- Candidates for the next milestone. Define them with /gsd-new-milestone. -->

- [ ] Publish v0.1.0 (human steps in `docs/RELEASING.md`): make `github.com/massigerardi/yellowcard-sdk` public with `main` as the default branch, check whether the stray `v1.0.0` reached the proxy (retract it if so), tag and warm the proxy
- [ ] Resolve the sandbox questions open with YellowCard: vault create returns 500 (CD-53), custody send lookup by sequence ID returns 404 (CD-37)
- [ ] Sandbox-verify the remaining contract decisions: CD-11, CD-32, CD-33, CD-59
- [ ] Next API sections: settlements, crypto conversions, fiat settlement/convert, RFQ, sub-wallets, virtual accounts, travel rule, recon, callback config
- [ ] Decide whether `CustomerUID`, `EndUserID` and crypto addresses are masked in logs

### Out of Scope

- Remaining API areas in v0.x (settlements, crypto conversions, fiat settlement/convert, collections alias, RFQ, conversions, sub-wallets, virtual accounts, travel rule, recon, callback config): deferred past the first release, and now listed under Active as next-milestone candidates
- Asia, LatAm and USD regional request variants: v0.x follows the generic reference plus the Africa send/receive shapes
- Retries, rate limiting and caching inside the SDK: callers control them through `ctx` and `WithHTTPClient`. A thin SDK does not hide network behavior.
- A v1.0.0 stability promise: the first release is v0.x, while the remaining sections are still to come. Note that a stray local `v1.0.0` tag from the old codebase exists; it must never be pushed, and if it ever reached the proxy it must be retracted (see `docs/RELEASING.md`).

## Context

- **State at v0.1.0 (2026-12-04).**
  - **Code:** about 8,400 lines of Go library code and 14,500 lines of tests in 29 packages.
  - **Dependencies:** one runtime dependency, `shopspring/decimal`.
  - **Checks:** the offline suite, race tests, golangci-lint (0 issues) and govulncheck run in CI on Go 1.26 and 1.27. A nightly read-only workflow runs the sandbox tests.
- **How it was built.** 87 factory jobs, each one requirement or follow-up, went through spec → build → 4-lens review → approve → merge. There are no GSD `SUMMARY.md` or `VERIFICATION.md` files. Evidence for each requirement is in `factory/jobs/<job-id>/`, and the milestone audit is `.planning/milestones/v0.1.0-MILESTONE-AUDIT.md`.
- **Known issues and tech debt** (full list in the audit):
  - CD-37, CD-53: sandbox questions open with YellowCard.
  - Offset paging returns 500 at `startAt` ≥ about 9999.
  - The cursor guard catches only an immediate repeat.
  - Fiat webhook events have no typed accessor.
  - There is no custody-send recovery recipe.
  - The sandbox workflow and quickstart have never run with real repository secrets.
- **Release state:** the module path is `github.com/massigerardi/yellowcard-sdk` (`origin`), changed from `ambulando` after v0.1.0 closed. The repository is public with `development` as its default branch (changed 2026-12-11), and `v0.1.0` was tagged and pushed on 2026-12-04. Warming the Go proxy waits for a successful internal use case.
- **Spec source.** The YellowCard OpenAPI reference, available through the `yellowcard` MCP server. Ambiguities are resolved and recorded as CD-n entries in `docs/CONTRACT-DECISIONS.md`.
- **Execution model.** Work is built by the software factory (`.claude/skills/factory/SKILL.md`), queued from GSD with `/factory from-gsd <phase>`. Requirements must be atomic, independently buildable and reviewable, with explicit cross-requirement dependencies.
- **Agent guidance.** Factory agents read the tracked `AGENTS.md`. `CLAUDE.md` stays gitignored and private.

## Constraints

- **Tech stack**: Go, minimum version `go 1.26` (CI tests on 1.26 and 1.27). Standard library plus `shopspring/decimal` for money. No other runtime dependencies without a recorded decision.
- **Testability**: Every in-scope endpoint must be testable against `https://sandbox.api.yellowcard.io`. Sandbox tests are opt-in (`YC_SANDBOX=1`, plus `YC_SANDBOX_WRITE=1` for state changes) and skip cleanly without `.env.test`, so `go test ./...` stays offline. `.env.test` is never committed.
- **API shape**: Services mirror the documentation sections (Payments, Sends, Receives, Fees, Webhooks, Vaults, Transactions, Reference Data), even where endpoints overlap.
- **Breaking changes**: Allowed freely before v1.0.0.
- **Git**: Planning lives in `.planning/` on `development`. Factory jobs branch from the local `development` and merge into it; `/factory publish` sends them to `origin/development` as one squash-merged PR. Never push without being asked. Feature PRs target `development` and are squash-merged; a release merges `development` into `main` with a merge commit, never a squash (see `CONTRIBUTING.md`). Agents and factory jobs never create tags. **Never add `Co-Authored-By` or AI-attribution trailers to commits.**
- **Security**: Secrets are never logged or echoed. Types that carry credentials or PII must not leak them through `%v`, `%+v`, `%#v` or `slog`. Path segments are escaped. Response bodies are size-limited.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Mirror documentation sections as services (Payments, Sends, Receives, ...) | Matches what integrators read in the YellowCard docs | ✓ Good: 8 services plus `shared`; payments and sends share an internal payout core |
| Group rates, networks, channels, country config and accounts as "Reference Data" (part of the Payments API docs section) | They are lookup data that payments and sends depend on, not a separate product | ✓ Good |
| Decimal library for money amounts | Exact precision matters in a payments SDK. Ends the zero-dependency policy, deliberately | ✓ Good: `shared.Amount`, strict decoding (CD-9) with documented exceptions (CD-54, CD-55) |
| Break the public API freely before v1 | Nobody depends on it yet. Fixing the `PaymentsService`-is-receives naming now is cheap | ✓ Good |
| Webhooks = management plus incoming signature verification | Event-driven integrators need both. Polling is a poor substitute | ✓ Good; ⚠️ Revisit: typed accessors exist only for custody events |
| Generic reference plus Africa variants for v0.x | The in-scope Sends/Receives sections are the Africa ones. Other regions come later | ✓ Good |
| Go 1.26 minimum (changed from 1.27 after research) | 1.26 is supported until Feb 2027, so more projects can adopt the SDK. Only stdlib `uuid` is lost | ✓ Good |
| Bank resolution and quotes pulled into v0.x | High value for payouts: confirm the account holder and lock amounts before sending | ✓ Good |
| All researched extras in v0.x (iterators, webhook test helpers, retry helper, corridor validation) | User chose a fuller first release. Iterators and corridor rules must first be checked in the sandbox | ✓ Good: corridor rules narrowed after sandbox probes (CD-58) |
| Sandbox tests gated by `YC_SANDBOX=1` (plus `YC_SANDBOX_WRITE=1`), not a build tag | Tagged tests aren't checked by vet, lint or gopls and rot | ✓ Good |
| `Amount` (decimal wrapper) and a tolerant `Timestamp` as SDK-owned types | The global decimal JSON switch would affect integrators. The spec mixes ms and ISO timestamps | ✓ Good |
| Opt-in sandbox tests, `.env.test` credentials | Keeps `go test ./...` offline and fast. Contract confidence comes from the real sandbox | ✓ Good |
| Phase 1 = gap report plus foundation fixes | Shared transport bugs (signing, URL, types) would make every later service fail | ✓ Good |
| Release as a v0.x GitHub tag | Signals that the API may still change while the remaining sections land | ⚠️ Revisit: a stray local `v1.0.0` tag exists; check the proxy before tagging, and retract with a self-retracting `v1.0.1` only if it was published (`docs/RELEASING.md` section 2) |
| Execute through the software factory, one requirement per job | Each change gets spec, a 4-lens review and an approval gate | ✓ Good: 87 jobs; human sign-off on CI, money-moving and product calls. No GSD VERIFICATION files, so the milestone closed as an override |
| Mask PII in `fmt`/`slog` by hand-listed fields (REL-03) | Reflection is ruled out; a forgotten field is hidden rather than leaked | ✓ Good; — Pending: whether to mask `CustomerUID`, `EndUserID`, crypto addresses |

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
*Last updated: 2026-12-04 after v0.1.0 milestone*
