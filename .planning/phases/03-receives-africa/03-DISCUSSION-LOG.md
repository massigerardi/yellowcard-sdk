# Phase 3: Receives (Africa) - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-11-30
**Phase:** 3-Receives (Africa)
**Areas discussed:** Collection type breadth, Validation strictness, Sandbox coverage, Plan shape and route

---

## Collection type breadth

| Option | Description | Selected |
|--------|-------------|----------|
| Every documented field | Literal RCV-01; large, mostly empty `source` struct | ✓ |
| Africa-relevant subset | Smaller; breaks "every documented field" | |
| You decide | Claude picks during research | |

**User's choice:** Every documented field

| Option | Description | Selected |
|--------|-------------|----------|
| Receive-only types now | Collection-named types; Phase 4 decides reuse | ✓ |
| Generic shared types now | Neutral names for Phase 4 reuse | |
| You decide | | |

**User's choice:** Receive-only types now

| Option | Description | Selected |
|--------|-------------|----------|
| Typed documented fields only | `isHighVolume`, `multisigEnabled` | ✓ |
| map[string]any | Keeps every key, no typed access | |
| Both | Typed fields plus `Extra` map | |

**User's choice:** Typed documented fields only

| Option | Description | Selected |
|--------|-------------|----------|
| Leave to REL-03 | One masking pattern across services in Phase 9 | ✓ |
| Mask now | Mask receive PII types in RCV-01 | |

**User's choice:** Leave to REL-03

---

## Validation strictness

| Option | Description | Selected |
|--------|-------------|----------|
| Schema-required + RCV-02 rules | Only spec-required fields and explicit RCV-02 rules | ✓ |
| Also description-stated KYC rules | Enforce retail KYC set per customerType | |
| You decide | Per-rule decision with citations | |

**User's choice:** Schema-required + RCV-02 rules

| Option | Description | Selected |
|--------|-------------|----------|
| Non-empty only | Required check only | ✓ |
| Length 3–64 too | Custody limit as precaution | |
| Whatever the receive spec states | Enforce stated limit or nothing | |

**User's choice:** Non-empty only

| Option | Description | Selected |
|--------|-------------|----------|
| Required only, no value check | Consistent with CD-25 open-set policy | |
| Reject undocumented values | Catch typos locally | ✓ |

**User's choice:** Reject undocumented values
**Notes:** Flagged as an exception to CD-25. Follow-up on scope:

| Option | Description | Selected |
|--------|-------------|----------|
| customerType + accountType + channelType | All three submit request enums | ✓ |
| customerType + accountType only | channelType stays pass-through | |
| accountType only | Only the field RCV-02 names | |

| Option | Description | Selected |
|--------|-------------|----------|
| Public Validate() | WIP pattern; callers can pre-check | ✓ |
| Internal only | Smaller API surface | |

**User's choice:** Public Validate()

---

## Sandbox coverage

| Option | Description | Selected |
|--------|-------------|----------|
| Invalid-state probe | Assert IsInvalidState; verify CD-15 | ✓ |
| Not-found probe | Record 404 code | ✓ |
| startAt base probe | Pull CD-13 verification forward from EXT-03 | ✓ |
| Bodyless POST + redirectUrl probe | Confirm CD-2 and redirectUrl optionality | ✓ |

**User's choice:** All four probes

| Option | Description | Selected |
|--------|-------------|----------|
| Full happy path | Submit with RefundSuccess marker, accept, poll, refund | ✓ |
| Invalid-state only | Fast, deterministic | |
| Both | | |

**User's choice:** Full happy path

| Option | Description | Selected |
|--------|-------------|----------|
| Poll with timeout, then t.Skip | Avoid red runs from sandbox timing | ✓ |
| Poll with timeout, then fail | Strict | |
| You decide | | |

**User's choice:** Poll with timeout, then t.Skip

| Option | Description | Selected |
|--------|-------------|----------|
| You, at a per-requirement checkpoint | Human-verify per factory job | ✓ |
| You, once at the end of the phase | Single run after RCV-07 | |

**User's choice:** Per-requirement checkpoint

---

## Plan shape and route

| Option | Description | Selected |
|--------|-------------|----------|
| One plan per requirement → factory | 7 plans, Phase 1 D-14 pattern | ✓ |
| Fewer, larger plans via gsd-execute-phase | No factory review | |
| Skip plans, factory from REQUIREMENTS | Phase 2 pattern | |

**User's choice:** One plan per requirement → factory

| Option | Description | Selected |
|--------|-------------|----------|
| Per-operation files | Mirrors Phase 2; avoids job conflicts | ✓ |
| Single receives.go | Likely over 300 lines | |
| You decide | | |

**User's choice:** Per-operation files

| Option | Description | Selected |
|--------|-------------|----------|
| Submit/Get/GetBySequenceID/Accept/Deny/Cancel/Refund/List | Matches docs wording and `ReceiveSubmitParams` | ✓ |
| Create instead of Submit | Common Go verb, WIP naming | |

**User's choice:** Submit/Get/GetBySequenceID/Accept/Deny/Cancel/Refund/List

| Option | Description | Selected |
|--------|-------------|----------|
| (*Collection, error) | Return the updated collection | ✓ |
| error only | Simpler signatures | |

**User's choice:** (*Collection, error)

**Notes:** Claude flagged that removing PaymentsService breaks `examples/quickstart` and README § Payments; recorded as D-17 (RCV-01 updates both).

---

## Claude's Discretion

- Nested receive type names; whether Collection types get their own file
- `ReceiveListParams` field types (dates, sort enums)
- `errorCode` type
- Refund poll interval and exact timeout
- `testdata/spec/` fixture slugs

## Deferred Ideas

None — discussion stayed within phase scope.
