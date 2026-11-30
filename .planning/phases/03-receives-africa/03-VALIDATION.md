---
phase: "3"
slug: "receives-africa"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-11-30"
---

# Phase 3 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (stdlib `testing`), fake server `fakeserver_test.go`, sandbox gate `sandbox_test.go` |
| **Config file** | none |
| **Quick run command** | `go test -count=1 -run 'Receive|Collection' ./... && go vet ./...` |
| **Full suite command** | `go build ./... && go vet ./... && go test ./... && go test -race ./...` |
| **Sandbox (human, D-12)** | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run 'TestSandbox.*Receive' ./...` |
| **Estimated runtime** | ~20 seconds offline; sandbox refund happy path ~2–3 minutes |

---

## Sampling Rate

- **After every task commit:** Run `go test -count=1 -run 'Receive|Collection' ./... && go vet ./...`
- **After every plan wave:** Run `go build ./... && go vet ./... && go test ./... && go test -race ./...`
- **Before `/gsd-verify-work`:** Full suite must be green, and each requirement's sandbox test reported passing (or a recorded CD reason) at its `checkpoint:human-verify`
- **Max feedback latency:** 30 seconds (offline suite)

---

## Per-Task Verification Map

Filled in by the planner per task. Requirement-level map from RESEARCH.md:

| Requirement | Behavior | Test Type | Automated Command | File Exists | Status |
|-------------|----------|-----------|-------------------|-------------|--------|
| RCV-01 | Every documented property decodes; typed values; unknown enum values decode | unit (fixture) | `go test -count=1 -run 'TestCollection_' ./...` | ❌ W0 | ⬜ pending |
| RCV-01 | `Client.Receives` wired; `Payments` gone; ID guard; escaped segment | unit (fake server) | `go test -count=1 -run 'TestReceivesService_' ./...` | ❌ W0 | ⬜ pending |
| RCV-02 | Validate rule table; D-07 enum rejection; joined dotted-field errors | unit | `go test -count=1 -run 'TestReceiveSubmitParams_Validate' ./...` | ❌ W0 | ⬜ pending |
| RCV-02 | Invalid params never reach the server | unit (fake server) | `go test -count=1 -run 'TestReceivesService_Submit' ./...` | ❌ W0 | ⬜ pending |
| RCV-02 | Submit accepted by the real sandbox | sandbox (write, human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxSubmitReceive ./...` | ❌ W0 | ⬜ pending |
| RCV-03 | GET exact paths; escaped IDs; 404 → `IsNotFound` | unit (fake server) | `go test -count=1 -run 'TestReceivesService_Get' ./...` | ❌ W0 | ⬜ pending |
| RCV-03 | Lookup by ID / sequence ID agree; random UUID → `IsNotFound` | sandbox (human) | `YC_SANDBOX=1 go test -count=1 -run TestSandboxGetReceive ./...` | ❌ W0 | ⬜ pending |
| RCV-04 | Accept/Deny: exact path, empty body, no Content-Type | unit (fake server) | `go test -count=1 -run 'TestReceivesService_(Accept|Deny)' ./...` | ❌ W0 | ⬜ pending |
| RCV-04 | Bodyless POST accepted by sandbox | sandbox (write, human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxAcceptDenyReceive ./...` | ❌ W0 | ⬜ pending |
| RCV-05 | Cancel/Refund exact paths; `PaymentInvalidState` → `IsInvalidState` | unit (fake server) | `go test -count=1 -run 'TestReceivesService_(Cancel|Refund)' ./...` | ❌ W0 | ⬜ pending |
| RCV-05 | Invalid-state probe; refund happy path | sandbox (write, human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run 'TestSandbox(ReceiveInvalidState|RefundReceive)' ./...` | ❌ W0 | ⬜ pending |
| RCV-06 | Query encoding; exact `/business/receives/`; envelope decodes | unit (fake server) | `go test -count=1 -run 'TestReceivesService_List' ./...` | ❌ W0 | ⬜ pending |
| RCV-06 | startAt base/unit probe | sandbox (human) | `YC_SANDBOX=1 go test -count=1 -run TestSandboxListReceives ./...` | ❌ W0 | ⬜ pending |
| RCV-07 | Example builds | build | `go build ./examples/...` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `testdata/spec/*.json` — verbatim receive fixtures, list envelope, properties fixture, error fixtures (each owned by its requirement's plan)
- [ ] RCV-01 deletes `TestServicePaths_Receives` in `paths_test.go` in the same commit that deletes `receive.go`
- [ ] Test-only UUID helper for the not-found probe (unique name)

*No framework install needed.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Sandbox tests for RCV-02..RCV-06 | RCV-02..RCV-06 | Credentials live in `.env.test`; agents never read them (Phase 1 D-13, D-12) | User runs the requirement's `YC_SANDBOX=1 [YC_SANDBOX_WRITE=1] go test -count=1 -run TestSandbox<...> ./...` and reports the result at the `checkpoint:human-verify` |
| Example runs submit → get → accept | RCV-07 | Needs sandbox credentials | User runs `go run ./examples/receives` from the repo root |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
