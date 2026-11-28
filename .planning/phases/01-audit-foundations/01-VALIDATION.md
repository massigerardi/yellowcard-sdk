---
phase: "01"
slug: "audit-foundations"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-11-28"
---

# Phase 01 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (stdlib `testing` + `net/http/httptest`, no assertion library) |
| **Config file** | none |
| **Quick run command** | `go test ./...` |
| **Full suite command** | `go build ./... && go vet ./... && go test -race ./... && GOTOOLCHAIN=go1.26.10 go test ./... && go mod tidy -diff` |
| **Sandbox (human only)** | `YC_SANDBOX=1 go test -count=1 -run Sandbox ./...` |
| **Estimated runtime** | ~5 seconds offline (quick), ~60 seconds full suite |

---

## Sampling Rate

- **After every task commit:** Run `go test ./...`
- **After every plan wave:** Run the full suite command
- **Before `/gsd-verify-work`:** Full suite must be green on both toolchains, plus the human sandbox run (FND-10) reported
- **Max feedback latency:** 5 seconds (quick), 60 seconds (full)

---

## Per-Task Verification Map

Seeded from RESEARCH.md § Validation Architecture. Task IDs are filled in once plans exist.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| TBD | TBD | TBD | AUD-01 | — | N/A | manual review (doc) | `grep -c '^|' docs/GAP-REPORT.md` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | AUD-02 | — | N/A | manual review (doc) | `grep -E 'CD-[0-9]+' docs/CONTRACT-DECISIONS.md` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-01 | — | Only `shopspring/decimal` as runtime dep | build | `go list -m all && go mod tidy -diff && GOTOOLCHAIN=go1.26.10 go test ./... && go test ./...` | n/a | ⬜ pending |
| TBD | TBD | TBD | FND-02 | — | Query string not signed; header ts == signed ts | unit | `go test -run 'TestSign' ./...` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-03 | — | http base URL rejected (loopback ok); redirects refused; body size cap | unit | `go test -run 'TestNew|TestClient' ./...` | partial | ⬜ pending |
| TBD | TBD | TBD | FND-04 | — | Status from HTTP, not body | unit | `go test -run 'TestAPIError|TestIs' ./...` | partial | ⬜ pending |
| TBD | TBD | TBD | FND-05 | — | N/A | unit | `go test -run 'TestAmount|TestTimestamp' ./...` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-06 | — | N/A | unit | `go test -run 'TestEnum|TestExplicitFalse' ./...` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-07 | — | Path segments escaped | unit (fake server) | `go test -run 'TestRates|TestNetworks|TestAccounts|TestPayments' ./...` | partial | ⬜ pending |
| TBD | TBD | TBD | FND-08 | — | Fake server rejects tampered signature | unit | `go test -run 'TestFakeServer' ./...` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-09 | — | `.env.test` never committed; env wins | unit | `go test ./internal/dotenv/ && go test -v -run Sandbox ./... \| grep -c SKIP` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-10 | — | Path without leading `/` rejected (host-swap) | unit + sandbox (human) | `go test -run 'TestClientDo' ./...` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-11 | — | Secret absent from `%v`/`%+v`/`%#v`/`%s`/slog | unit | `go test -run 'TestRedact' ./...` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `testdata/signing/generate.sh` + `vectors.json` (FND-02)
- [ ] `fakeserver_test.go` with `refSign` (FND-08)
- [ ] `testdata/spec/get-account.json` verbatim (FND-08)
- [ ] `internal/dotenv/dotenv_test.go`, `sandbox_test.go` (FND-09)
- [ ] No framework install needed

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Gap report completeness and WIP verdicts | AUD-01 | Document review against the live docs | Open `docs/GAP-REPORT.md`; confirm every in-scope operation and every `wip/pre-planning` change has a row |
| Contract decisions list | AUD-02 | Document review | Open `docs/CONTRACT-DECISIONS.md`; confirm every seed decision has chosen behaviour and a sandbox-verified column |
| Signed GET against the real sandbox | FND-10 | Needs `.env.test` credentials, which are never available to agents | `YC_SANDBOX=1 go test -count=1 -run Sandbox ./...` and report pass/fail |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 60s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
