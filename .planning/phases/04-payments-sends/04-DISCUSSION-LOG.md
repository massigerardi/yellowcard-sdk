# Phase 4: Payments & Sends - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-11-30
**Phase:** 4-Payments & Sends
**Areas discussed:** Payment vs Send types, Retry-recovery helper, Sandbox & funding, Job split & order

---

## Payment vs Send types

| Option | Description | Selected |
|--------|-------------|----------|
| One Africa type | Single PaymentSubmitParams with the Africa send shape, shared by both services (CD-28) | ✓ |
| Generic for Payments | Payments gets the generic superset, Sends the Africa shape | |
| Generic for both | One superset type for both services | |

**User's choice:** One Africa type

| Option | Description | Selected |
|--------|-------------|----------|
| Share, rename neutral | PAY-01 renames shared nested structs to neutral names, used by Collection and Payment | ✓ |
| Payment-specific copies | New PaymentDestination / PaymentSender etc., duplicating ~50 fields | |
| Reuse as-is | Payment.Destination is a CollectionSource | |

**User's choice:** Share, rename neutral

| Option | Description | Selected |
|--------|-------------|----------|
| Yes, same as receives | channelType and destination.accountType must be bank or momo; new CD entry citing CD-40 | ✓ |
| No, pass through | Only required-field and amount checks | |

**User's choice:** Yes, same as receives
**Notes:** Request-side near-matches (send destination/sender vs receive source/recipient) left to the planner: share only exact matches.

---

## Retry-recovery helper

| Option | Description | Selected |
|--------|-------------|----------|
| Predicate + recipe | One exported predicate plus a README recipe calling GetBySequenceID | ✓ |
| Predicate + lookup helper | Also a generic helper returning the found resource or "safe to resubmit" | |
| Per-service Recover method | e.g. Payments.Recover(ctx, sequenceID) | |

| Option | Description | Selected |
|--------|-------------|----------|
| Network/timeout + 5xx | Timeouts, context deadline/cancel, reset/EOF after sending, any 5xx; 4xx incl. 429 not ambiguous | ✓ |
| Timeouts + 5xx only | Plain connection errors count as not-sent | |
| Also 429 | Rate-limit responses treated as ambiguous | |

| Option | Description | Selected |
|--------|-------------|----------|
| Yes, all creates | Predicate and recipe also cover Receives.Submit | ✓ |
| Payments & Sends only | Document only for payouts | |

---

## Sandbox & funding

| Option | Description | Selected |
|--------|-------------|----------|
| Probe before planning | Throwaway probe via Client.Do, run once by the user | ✓ |
| Per job, like Phase 3 | Each job's sandbox test discovers its piece | |

| Option | Description | Selected |
|--------|-------------|----------|
| Accept leaves approval | Pass when accept returns a status past pending_approval; record observed state | ✓ |
| Poll to complete or skip | Poll Get until complete, t.Skip on timeout | |

| Option | Description | Selected |
|--------|-------------|----------|
| Use parked payout, else skip | Submit + accept, wait for pending_liquidity/pending_provider, fail, assert failed; skip if never parks; plus IsInvalidState on a fresh payout | ✓ |
| Invalid-state only | Only prove the error path | |

---

## Job split & order

| Option | Description | Selected |
|--------|-------------|----------|
| Types + skeleton | PAY-01: Payment type, rename, internal core skeleton, services wired with no public methods | ✓ |
| Types + full core | PAY-01 also implements every internal operation | |

| Option | Description | Selected |
|--------|-------------|----------|
| SND-x after PAY-x | Each Sends job follows its Payments twin; PAY-02..06 parallel after PAY-01 | ✓ |
| Sends first | Build SND-x first, PAY-x after | |
| Fully parallel | PAY-x and SND-x both after PAY-01 only | |

**Notes:** Claude filled the remaining order: EXT-04 after PAY-02 and PAY-03; PAY-07 after PAY-02..04; SND-05 after SND-01..03.

## Claude's Discretion

- Exact Go names (shared nested types, payment settlementInfo type, EXT-04 predicate, payout core type), method names, list-param enum reuse, file layout, EXT-04 example placement, D-10 poll timing, probe calls, fixture slugs.

## Deferred Ideas

None.
