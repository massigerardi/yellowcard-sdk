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

### Per-task map (filled by the planner)

Each `<automated>` command in the plans runs the named tests with `-count=1 -race -v .`, checks every expected `--- PASS: <Test> (` line (and the `--- SKIP:` line of each sandbox test offline), then runs `go test -count=1 -race ./... && go vet ./... && test -z "$(gofmt -l .)"`. Checkpoint tasks are run by the user (D-12); record tasks are gated by an awk check over `docs/CONTRACT-DECISIONS.md`.

| Task ID | Plan | Wave | Requirement | Threat Ref | Test Type | Automated Command (core) | File Exists | Status |
|---------|------|------|-------------|------------|-----------|--------------------------|-------------|--------|
| 03-01-T1 | 01 | 1 | RCV-01 | T-03-01 | unit (fake server) | `go test -count=1 -race -run '^TestReceivesService_\|^TestPathSegment_' -v .` + `! test -e receive.go` | ❌ created by task | ⬜ pending |
| 03-01-T2 | 01 | 1 | RCV-01 | T-03-02 | unit (fixture) | `go test -count=1 -race -run '^TestCollection_' -v .` + README/CHANGELOG greps | ❌ created by task | ⬜ pending |
| 03-02-T1 | 02 | 2 | RCV-02 | T-03-05, T-03-06 | unit (fake server) | `go test -count=1 -race -run '^TestReceivesService_Submit\|^TestSandboxSubmitReceive$' -v .` | ❌ created by task | ⬜ pending |
| 03-02-T2 | 02 | 2 | RCV-02 | T-03-04 | unit | `go test -count=1 -race -run '^TestReceiveSubmitParams_Validate\|^TestReceivesService_Submit' -v .` + strict-enum CD row awk | ❌ created by task | ⬜ pending |
| 03-02-T3 | 02 | 2 | RCV-02 | T-03-07 | sandbox (write, human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxSubmitReceive -v ./...` | ❌ created by T1 | ⬜ pending |
| 03-02-T4 | 02 | 2 | RCV-02 | — | doc gate | awk: CD-6, CD-30, CD-31 `yes (…, RCV-02)` + redirectUrl row | ✅ | ⬜ pending |
| 03-03-T1 | 03 | 2 | RCV-03 | T-03-08, T-03-09 | unit (fake server) | `go test -count=1 -race -run '^TestReceivesService_Get\|^TestSandboxGetReceive$' -v .` | ❌ created by task | ⬜ pending |
| 03-03-T2 | 03 | 2 | RCV-03 | T-03-10 | sandbox (human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxGetReceive -v ./...` | ❌ created by T1 | ⬜ pending |
| 03-03-T3 | 03 | 2 | RCV-03 | — | doc gate | awk: CD-10, CD-20 `yes (…, RCV-03)` + 404 error-code row | ✅ | ⬜ pending |
| 03-04-T1 | 04 | 3 | RCV-04 | T-03-11, T-03-12 | unit (fake server) | `go test -count=1 -race -run '^TestReceivesService_(Accept\|Deny)\|^TestSandboxAcceptDenyReceive$' -v .` | ❌ created by task | ⬜ pending |
| 03-04-T2 | 04 | 3 | RCV-04 | T-03-13 | sandbox (write, human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxAcceptDenyReceive -v ./...` | ❌ created by T1 | ⬜ pending |
| 03-04-T3 | 04 | 3 | RCV-04 | — | doc gate | awk: CD-2 `yes (…, RCV-04)` | ✅ | ⬜ pending |
| 03-05-T1 | 05 | 3 | RCV-05 | T-03-14, T-03-15 | unit (fake server) | `go test -count=1 -race -run '^TestReceivesService_(Cancel\|Refund)\|^TestSandbox(ReceiveInvalidState\|RefundReceive)$' -v .` | ❌ created by task | ⬜ pending |
| 03-05-T2 | 05 | 3 | RCV-05 | T-03-16 | sandbox (write, human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run 'TestSandbox(ReceiveInvalidState\|RefundReceive)' -v ./...` | ❌ created by T1 | ⬜ pending |
| 03-05-T3 | 05 | 3 | RCV-05 | — | doc gate | awk: CD-15 `yes (…, RCV-05)` + receive note | ✅ | ⬜ pending |
| 03-06-T1 | 06 | 2 | RCV-06 | T-03-17, T-03-18 | unit (fake server) | `go test -count=1 -race -run '^TestReceivesService_List\|^TestReceiveStartAtVerdict$\|^TestSandboxListReceives$' -v .` | ❌ created by task | ⬜ pending |
| 03-06-T2 | 06 | 2 | RCV-06 | T-03-19 | sandbox (human) | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxListReceives -v ./...` | ❌ created by T1 | ⬜ pending |
| 03-06-T3 | 06 | 2 | RCV-06 | — | doc gate | awk: CD-13 verdict + CD-29 `yes (…, RCV-06)`; dated StartAt godoc grep | ✅ | ⬜ pending |
| 03-07-T1 | 07 | 4 | RCV-07 | T-03-20, T-03-21 | build | `go build -o /dev/null ./examples/receives && go vet ./examples/receives` + sandbox-only greps | ❌ created by task | ⬜ pending |
| 03-07-T2 | 07 | 4 | RCV-07 | T-03-21 | manual (human, sandbox) | `go run ./examples/receives` | ❌ created by T1 | ⬜ pending |

Sampling continuity: no plan has more than one non-automated task in a row (each checkpoint follows an automated task and is followed by an awk-gated record task or the plan's end).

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
