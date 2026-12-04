# Milestones

## v0.1.0 First Release (Shipped: 2026-12-04)

**Phases completed:** 9 phases (1-9), 77/77 requirements, 87 factory jobs (33 GSD plans written for phases 1, 3 and 4)
**Timeline:** 2026-06-08 → 2026-12-04 (482 commits)
**Code:** about 8,400 lines of Go library code and 14,500 lines of tests in 29 packages, with one runtime dependency (`shopspring/decimal`)
**Closeout type:** override_closeout. No phase has a GSD VERIFICATION.md, because the software factory built the milestone. Each requirement was verified through its factory job instead (spec acceptance criteria, four review lenses, approver or human sign-off, merge commit); see `milestones/v0.1.0-MILESTONE-AUDIT.md`.
**Known verification overrides:** 9 phases newly overridden (no VERIFICATION.md), 0 carried forward
**Known deferred items at close:** 22 tech-debt items, none blocking (listed in the audit)

**Key accomplishments:**
- **Foundations:** rebuilt on correct YcHmacV1 signing, the right sandbox host, a decimal `Amount`, a tolerant `Timestamp`, typed errors and escaped paths. Every request is checked by an offline fake server that verifies its signature.
- **Coverage:** eight services mirror the documentation sections (Reference Data, Receives, Payments, Sends, Fees, Webhooks, Vaults, Transactions), and each endpoint has an opt-in sandbox test.
- **Webhooks:** verification, parsing and routing, an `http.Handler`, and `webhooktest` helpers for integrators.
- **Cross-service helpers:** status classification, `iter.Seq2` list iterators with a repeated-cursor guard, Africa corridor validation, and a create-recovery helper.
- **Safety:** PII and credentials are masked in `fmt` and `slog` output.
- **Spec decisions:** `docs/CONTRACT-DECISIONS.md` records 60 contract decisions, saying which ones the sandbox confirmed.
- **Release tooling:** CI on Go 1.26/1.27 with golangci-lint and govulncheck, a nightly read-only sandbox workflow, Dependabot with SHA-pinned actions, CONTRIBUTING, and a release guide. The guide covers checking for and retracting the stray `v1.0.0`.

**Not yet done (human release steps, `docs/RELEASING.md`):** make `massigerardi/yellowcard-sdk` public with `main` as default branch, check whether the stray `v1.0.0` is on the proxy, then tag and push `v0.1.0`. (The module path moved from `ambulando` to `massigerardi` after close.) No git tag was created at milestone close.

---
