# API Coverage — YellowCard B2B Payments API (Phase 1: Audit & Foundations)

> Full coverage by default. Opt-outs are explicit, reasoned decisions.
> Phase 1 builds the signed transport and the generic `Client.Do`, so every endpoint below is callable once Phase 1 merges. The opt-outs record that the typed SDK method is built in a later phase (or is v2 scope), never that the endpoint is unreachable. The authoritative per-operation inventory is `docs/GAP-REPORT.md` (AUD-01).

| capability | decision | reason |
|---|---|---|
| YcHmacV1 request signing for every endpoint | INTEGRATE | FND-02 |
| Signed transport (base URL, redirects, size cap, errors) | INTEGRATE | FND-03, FND-04 |
| Client.Do generic signed call to any endpoint | INTEGRATE | FND-10 |
| GET /business/account | INTEGRATE | called through Client.Do as the FND-10 sandbox gate; typed method is REF-06 (Phase 2) |
| GET /business/channels | INTEGRATE | called through Client.Do in the FND-10 query-string subtest (D-17); typed method is REF-02 (Phase 2) |
| GET /business/rates | OPT-OUT | not needed yet: typed method REF-01 in Phase 2; reachable via Client.Do |
| GET /business/channels/crypto | OPT-OUT | not needed yet: typed method REF-03 in Phase 2; reachable via Client.Do |
| GET /business/networks | OPT-OUT | not needed yet: typed method REF-04 in Phase 2; reachable via Client.Do |
| GET /business/country/config | OPT-OUT | not needed yet: typed method REF-05 in Phase 2; reachable via Client.Do |
| POST /business/receive | OPT-OUT | not needed yet: RCV-02 in Phase 3 |
| GET /business/receive/{id} | OPT-OUT | not needed yet: RCV-03 in Phase 3 |
| GET /business/receive/sequence-id/{id} | OPT-OUT | not needed yet: RCV-03 in Phase 3 |
| POST /business/receive/{id}/accept | OPT-OUT | not needed yet: RCV-04 in Phase 3 |
| POST /business/receive/{id}/deny | OPT-OUT | not needed yet: RCV-04 in Phase 3 |
| POST /business/receive/{id}/cancel | OPT-OUT | not needed yet: RCV-05 in Phase 3 |
| POST /business/receive/{id}/refund | OPT-OUT | not needed yet: RCV-05 in Phase 3 |
| GET /business/receives/ | OPT-OUT | not needed yet: RCV-06 in Phase 3 |
| POST /business/payments | OPT-OUT | not needed yet: PAY-02 in Phase 4 |
| GET /business/payments/{id} | OPT-OUT | not needed yet: PAY-03 in Phase 4 |
| GET /business/payments/sequence-id/{id} | OPT-OUT | not needed yet: PAY-03 in Phase 4 |
| POST /business/payments/{id}/accept | OPT-OUT | not needed yet: PAY-04 in Phase 4 |
| POST /business/payments/{id}/deny | OPT-OUT | not needed yet: PAY-04 in Phase 4 |
| POST /business/payments/{id}/fail-pending-liquidity | OPT-OUT | not needed yet: PAY-05 in Phase 4 |
| GET /business/payments/ | OPT-OUT | not needed yet: PAY-06 in Phase 4 |
| POST /business/send | OPT-OUT | not needed yet: SND-01 in Phase 4 |
| GET /business/send/{id} | OPT-OUT | not needed yet: SND-02 in Phase 4 |
| GET /business/send/sequence-id/{id} | OPT-OUT | not needed yet: SND-02 in Phase 4 |
| POST /business/send/{id}/accept | OPT-OUT | not needed yet: SND-03 in Phase 4 |
| POST /business/send/{id}/deny | OPT-OUT | not needed yet: SND-03 in Phase 4 |
| POST /business/send/{id}/fail-pending-liquidity | OPT-OUT | not needed yet: SND-03 in Phase 4 |
| GET /business/sends/ | OPT-OUT | not needed yet: SND-04 in Phase 4 |
| POST /business/fees/get-config | OPT-OUT | not needed yet: FEE-01 in Phase 5 |
| POST /business/api/quote | OPT-OUT | not needed yet: FEE-02 in Phase 5 |
| POST /business/details/bank | OPT-OUT | not needed yet: FEE-03 in Phase 5 |
| Webhook signature verification | OPT-OUT | not needed yet: WHK-01 in Phase 6 |
| Webhook event parsing and routing | OPT-OUT | not needed yet: WHK-02, WHK-03 in Phase 6 |
| GET /business/webhooks/ | OPT-OUT | not needed yet: WHK-06 in Phase 6 |
| POST /business/webhooks/ | OPT-OUT | not needed yet: WHK-07 in Phase 6 |
| PUT /business/webhooks/ | OPT-OUT | not needed yet: WHK-08 in Phase 6 |
| DELETE /business/webhooks/{id} | OPT-OUT | not needed yet: WHK-09 in Phase 6 |
| POST /business/vaults | OPT-OUT | not needed yet: VLT-01 in Phase 7 |
| GET /business/vaults | OPT-OUT | not needed yet: VLT-02 in Phase 7 |
| GET /business/vaults/{vaultId} | OPT-OUT | not needed yet: VLT-03 in Phase 7 |
| GET /business/vaults/config | OPT-OUT | not needed yet: VLT-04 in Phase 7 |
| POST /business/addresses | OPT-OUT | not needed yet: VLT-05 in Phase 7 |
| POST /business/sends (custody send) | OPT-OUT | not needed yet: CTX-01 in Phase 7 |
| GET /business/sends/{id} (custody send) | OPT-OUT | not needed yet: CTX-02 in Phase 7 |
| POST /business/sends/fee | OPT-OUT | not needed yet: CTX-03 in Phase 7 |
| GET /business/transactions | OPT-OUT | not needed yet: CTX-04 in Phase 7 |
| Travel-rule callback config and handler | OPT-OUT | explicitly out of scope for v0.x: NXT-01 |
| /business/collections aliases | OPT-OUT | explicitly out of scope for v0.x: NXT-02 |
| Settlements and fiat settlement | OPT-OUT | explicitly out of scope for v0.x: NXT-03 |
| Crypto conversions and currency conversion | OPT-OUT | explicitly out of scope for v0.x: NXT-04 |
| RFQ and auto-conversions | OPT-OUT | explicitly out of scope for v0.x: NXT-05 |
| Sub-wallets | OPT-OUT | explicitly out of scope for v0.x: NXT-06 |
| Virtual accounts and virtual bank onboarding | OPT-OUT | explicitly out of scope for v0.x: NXT-07 |
| Reconciliation report and travel-rule configuration | OPT-OUT | explicitly out of scope for v0.x: NXT-08 |
| Asia, LatAm and USD regional request variants | OPT-OUT | explicitly out of scope for v0.x: NXT-09 |
