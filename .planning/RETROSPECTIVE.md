# Project Retrospective

*A living document updated after each milestone. Lessons feed forward into future planning.*

## Milestone: v0.1.0 — First Release

**Shipped:** 2026-12-04 (planning artifacts closed; publishing the tag is a human step in `docs/RELEASING.md`)
**Phases:** 9 | **Plans:** 33 GSD plans (phases 1, 3, 4) plus 87 factory jobs | **Sessions:** not tracked

### What Was Built
- Rebuilt the brownfield client on correct foundations: YcHmacV1 signing, the right sandbox host, a decimal `Amount`, a tolerant `Timestamp`, typed errors, and escaped paths. Every request is checked by a signature-verifying fake server.
- Eight services mirroring the docs sections. Each endpoint has spec-fixture tests and an opt-in sandbox test.
- Webhooks end to end (verify, parse, route, handler, test helpers), Wallets as a Service, and cross-service helpers (status classification, iterators, corridor rules, recovery helper).
- Release tooling: CI, a nightly sandbox workflow, PII masking, a README coverage table with lint-enforced godoc, CONTRIBUTING, Dependabot with SHA-pinned actions, and a release guide.

### What Worked
- **One requirement per factory job.** Each one had a spec, four review lenses and an approver gate. 60 of 86 jobs passed review in round 1, 22 needed a second round, and 4 needed three or more.
- **Approver escalation.** 27 jobs went to a human for money-moving calls, CI changes and product decisions. This caught real issues: the double-send risk on custody resubmits (CD-37), corridor rules the sandbox rejected (CD-58), and the already-published `v1.0.0`.
- **The contract decisions log.** Recording each spec ambiguity as a CD-n entry with a sandbox-verified flag turned vague doc conflicts into checkable claims.
- **Offline rehearsals** for things that can't be undone. Retraction semantics were checked against a local `file://` proxy before the release guide relied on them.

### What Was Inefficient
- **GSD and the factory ran side by side without wiring.** No SUMMARY.md or VERIFICATION.md was written, so `/gsd-audit-milestone` and `/gsd-complete-milestone` needed manual cross-referencing and an override close. GSD plans were written for only 3 of 9 phases, and STATE.md, HANDOFF.json and `.continue-here.md` went stale.
- **Credentials handling.**
  - Builders repeatedly loaded the main checkout's `.env.test` until the prompt said explicitly to use only the worktree's copy.
  - Copying `.env.test` into each worktree was a manual human step.
- **Reviewers sometimes skipped writing their review file** (UX/UI/code lenses on doc-only jobs). Each case needed a nudge.
- **Release facts were discovered late.** The stray `v1.0.0` tag and the wrong module path (`ambulando`, corrected to `massigerardi` after close) only surfaced during REL-06 and the README review. They should have been checked at roadmap time.

### Patterns Established
- Sandbox tests gated by `YC_SANDBOX=1` / `YC_SANDBOX_WRITE=1` (not build tags), credentials only from the worktree's `.env.test`.
- Strict decoding by default, with documented, sandbox-justified exceptions (CD-54, CD-55).
- PII masking through hand-listed `LogValue` fields: a forgotten field is hidden, not leaked.
- Agents and factory jobs never create, delete or push tags.
- Examples import only the public API, so each example directory can be copied out of the module.

### Key Lessons
1. **Pick one way to track completion.** If the factory builds the work, have it write the GSD verification artifacts, or skip GSD's audit and close tooling. Don't maintain both by hand.
2. **Check publishing state at project start.** Confirm the module path resolves, the repo is public, the default branch, and any existing tags on the Go proxy.
3. **Put credential and tag rules in the builder prompt template**, not in ad-hoc reminders.
4. **Doc-only jobs don't need UX/UI lenses.** Skip them or auto-pass to cut noise.

### Cost Observations
- Model mix: not tracked
- Sessions: not tracked
- Notable: about 4 to 6 agent runs per job (spec, build, four reviewers, approver, plus resumes). Doc-only follow-ups cost almost as much as code jobs.

---

## Cross-Milestone Trends

### Process Evolution

| Milestone | Sessions | Phases | Key Change |
|-----------|----------|--------|------------|
| v0.1.0 | n/a | 9 | Software factory (spec → build → 4-lens review → approve) as the execution engine under a GSD roadmap |

### Cumulative Quality

| Milestone | Tests | Coverage | Zero-Dep Additions |
|-----------|-------|----------|-------------------|
| v0.1.0 | about 14,500 lines of tests, 29 packages, plus a sandbox test per endpoint | not measured | 1 runtime dependency (`shopspring/decimal`, recorded decision) |

### Top Lessons (Verified Across Milestones)

1. *(needs a second milestone to cross-validate)*
