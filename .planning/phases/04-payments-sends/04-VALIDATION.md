---
phase: "4"
slug: "payments-sends"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-11-30"
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go `testing` (stdlib); fake server `fakeserver_test.go` (`newFakeServer`, `recorded()`, `refSign`); sandbox gate `sandbox_test.go` |
| **Config file** | none |
| **Quick run command** | `go test -count=1 -run 'Payment|Payout|Send|Recovery|ShouldLookUp|Collection' ./... && go vet ./...` |
| **Full suite command** | `go build ./... && go vet ./... && go test ./... && go test -race ./... && test -z "$(gofmt -l .)"` |
| **Sandbox (human)** | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run 'TestSandbox.*(Payment|Send)' -v ./...` |
| **Estimated runtime** | ~30 seconds (offline suite) |

---

## Sampling Rate

- **After every task commit:** Run the quick run command
- **After every plan wave:** Run the full suite command
- **Before `/gsd-verify-work`:** Full suite must be green; each requirement's sandbox test reported by the user at its checkpoint (or a CD-recorded reason it cannot run)
- **Max feedback latency:** 60 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 4-PAY-01 | TBD | TBD | PAY-01 | — | No `apiKey` field on `Payment`; unsafe IDs rejected | unit (fixture + fake server) | `go test -count=1 -run '^Test(Payment|PaymentsService|SendsService|PayoutCore|Collection)_' ./...` | ❌ W0 | ⬜ pending |
| 4-PAY-02 | TBD | TBD | PAY-02 | — | Invalid params never reach the server | unit (fake server) | `go test -count=1 -run '^Test(PaymentSubmitParams_Validate|PaymentsService_Submit)' ./...` | ❌ W0 | ⬜ pending |
| 4-PAY-03 | TBD | TBD | PAY-03 | — | Path segments escaped; 404 → `IsNotFound` | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_Get' ./...` | ❌ W0 | ⬜ pending |
| 4-PAY-04 | TBD | TBD | PAY-04 | — | Bodyless signed POST | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_(Accept|Deny)' ./...` | ❌ W0 | ⬜ pending |
| 4-PAY-05 | TBD | TBD | PAY-05 | — | `PaymentInvalidState` → `IsInvalidState` | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_FailPendingLiquidity' ./...` | ❌ W0 | ⬜ pending |
| 4-PAY-06 | TBD | TBD | PAY-06 | — | Query values encoded via `url.Values` | unit (fake server) | `go test -count=1 -run '^TestPaymentsService_List' ./...` | ❌ W0 | ⬜ pending |
| 4-PAY-07 | TBD | TBD | PAY-07 | — | Credentials read from env, never printed | build | `go build -o /dev/null ./examples/payments && go vet ./examples/payments` | ❌ W0 | ⬜ pending |
| 4-SND-01..03 | TBD | TBD | SND-01, SND-02, SND-03 | — | Same as PAY twins on `/business/send...` paths | unit (fake server) | `go test -count=1 -run '^TestSendsService_' ./...` | ❌ W0 | ⬜ pending |
| 4-SND-04 | TBD | TBD | SND-04 | — | Exact `/business/sends/`; never `/business/sends/{id}` | unit (fake server) | `go test -count=1 -run '^TestSendsService_List' ./...` | ❌ W0 | ⬜ pending |
| 4-SND-05 | TBD | TBD | SND-05 | — | Credentials read from env, never printed | build | `go build -o /dev/null ./examples/sends && go vet ./examples/sends` | ❌ W0 | ⬜ pending |
| 4-EXT-04 | TBD | TBD | EXT-04 | — | SDK never retries on its own | unit | `go test -count=1 -race -run '^TestShouldLookUpBeforeResubmit' ./...` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

Task IDs and plan/wave columns are filled in once plans exist.

---

## Wave 0 Requirements

- [ ] `testdata/spec/get-send-properties.json`, `get-send.json` (PAY-01); `submit-send-africa.json` (PAY-02); `get-send-by-sequence-id.json`, `send-not-found.json` (PAY-03); `accept-send.json`, `deny-send.json` (PAY-04); `fail-pending-liquidity-send.json`, `send-invalid-state.json` (PAY-05); `list-sends.json` (PAY-06)
- [ ] Payout sandbox helpers in `payouts_test.go` (PAY-01): `sandboxPayoutNetwork`, `sandboxPayoutBody`
- [ ] Parameterised property walkers in `collection_walk_test.go` (PAY-01)
- No framework install needed.

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Sandbox accepts submit | PAY-02, SND-02 | Needs sandbox credentials in `.env.test` | `YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run 'TestSandboxSubmit(Payment|Send)' -v ./...` |
| Lookup by ID and sequence ID agree; random UUID → IsNotFound | PAY-03, SND-03 | Sandbox credentials | `... -run 'TestSandboxGet(Payment|Send)' ...` |
| Accept leaves approval (incl. `process`); deny → `denied` | PAY-04 | Sandbox credentials, write | `... -run 'TestSandboxAcceptDeny(Payment|Send)' ...` |
| Fail on fresh payout → invalid state; parked subtest skips on funded sandbox | PAY-05 | Sandbox credentials, write | `... -run 'TestSandboxFailPendingLiquidity(Payment|Send)' ...` |
| Created payout appears in list | PAY-06, SND-04 | Sandbox credentials, write | `... -run 'TestSandboxList(Payments|Sends)' ...` |
| Duplicate sequenceId behaviour | EXT-04 | Sandbox credentials, write | `... -run TestSandboxResubmitSameSequenceID ...` |
| Examples run end to end | PAY-07, SND-05 | Sandbox credentials | `go run ./examples/payments`, `go run ./examples/sends` |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 60s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
