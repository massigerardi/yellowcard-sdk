# API Coverage — YellowCard B2B Payments API, Payments and Sends sections (Phase 4: Payments & Sends)

> Full coverage by default. Opt-outs are explicit, reasoned decisions.
> Phase 4 covers the payout endpoints under `/business/payments...` (documented only in the OpenAPI spec) and the Sends docs section's fiat Africa sends under `/business/send...` (list at `/business/sends/`), per `.planning/research/spec/README.md`. Every opt-out names the requirement or decision that owns it; each opted-out endpoint or field stays reachable through `Client.Do` (CD-22).

| capability | decision | reason |
|---|---|---|
| Payment response type (every documented payout field, shared by both services) | INTEGRATE | PAY-01 (04-01) |
| Shared detail types for receives and payouts (CustomerDetails, FiatAccount, FiatMetaData) | INTEGRATE | PAY-01 (04-01), D-03 |
| POST /business/payments (submit, Africa request shape) | INTEGRATE | PAY-02 (04-02) |
| GET /business/payments/{id} | INTEGRATE | PAY-03 (04-03) |
| GET /business/payments/sequence-id/{id} | INTEGRATE | PAY-03 (04-03) |
| POST /business/payments/{id}/accept | INTEGRATE | PAY-04 (04-04) |
| POST /business/payments/{id}/deny | INTEGRATE | PAY-04 (04-04) |
| POST /business/payments/{id}/fail-pending-liquidity | INTEGRATE | PAY-05 (04-05) |
| GET /business/payments/ (payments envelope, date/paging/sort filters) | INTEGRATE | PAY-06 (04-06) |
| Runnable sandbox example for payments (submit, get, accept) | INTEGRATE | PAY-07 (04-07) |
| POST /business/send (Submit Send Request - Africa) | INTEGRATE | SND-01 (04-08) |
| GET /business/send/{id} | INTEGRATE | SND-02 (04-09) |
| GET /business/send/sequence-id/{id} | INTEGRATE | SND-02 (04-09) |
| POST /business/send/{id}/accept | INTEGRATE | SND-03 (04-10) |
| POST /business/send/{id}/deny | INTEGRATE | SND-03 (04-10) |
| POST /business/send/{id}/fail-pending-liquidity | INTEGRATE | SND-03 (04-10) |
| GET /business/sends/ (payments envelope, never the custody route) | INTEGRATE | SND-04 (04-11) |
| Runnable sandbox example for sends (submit, get by sequence ID, accept) | INTEGRATE | SND-05 (04-12) |
| Create-call recovery (look-up-before-resubmit predicate and lag-aware recipe for every create call) | INTEGRATE | EXT-04 (04-13), D-06, D-08, D-16 |
| Generic-region submit fields (top-level accountType, cuit, identificationNumber, identificationType, purposeOfRemittance) | OPT-OUT | explicitly out of scope for v0.x: Africa shape only, NXT-09 (D-01, CD-28) |
| POST /business/send (Submit Send Request - LatAm, Asia, USD variants) | OPT-OUT | explicitly out of scope for v0.x: NXT-09 (CD-28) |
| Undocumented channelId request field | OPT-OUT | explicitly out of scope: REQUIREMENTS Out of Scope (channelType resolves the channel) |
| GET /business/sends/{id} (custody send lookup) | OPT-OUT | not needed yet: CTX-02 in Phase 7 (CD-37); a different resource from the fiat send list |
| POST /business/sends (custody send create) | OPT-OUT | not needed yet: CTX-01 in Phase 7 |
| Nigeria corridor rules (additionalIdType required, retail additionalIdType BVN) | OPT-OUT | not needed yet: EXT-05 in Phase 8 (D-15) |
| Payout list iterators (iter.Seq2 over every page) | OPT-OUT | not needed yet: EXT-03 in Phase 8 |
| Status classification helpers (IsTerminal, IsPendingAction) | OPT-OUT | not needed yet: EXT-01 in Phase 8 |
| PII masking of Payment and request types | OPT-OUT | not needed yet: REL-03 in Phase 9 (Phase 3 D-04 carried forward) |
| Built-in retries or automatic resubmit after an ambiguous failure | OPT-OUT | explicitly out of scope: REQUIREMENTS Out of Scope (a retried create can pay twice), D-06 |
| Undocumented apiKey response field | OPT-OUT | explicitly out of scope: never modelled or logged (support-confirmations.md, carried-forward decision) |
