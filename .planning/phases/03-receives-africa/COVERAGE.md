# API Coverage — YellowCard B2B Payments API, Receives section (Phase 3: Receives (Africa))

> Full coverage by default. Opt-outs are explicit, reasoned decisions.
> Phase 3 covers the Receives docs section (9 reference pages per `docs/GAP-REPORT.md`). Every opt-out names the requirement or decision that owns it; each opted-out endpoint stays reachable through `Client.Do` (CD-22).

| capability | decision | reason |
|---|---|---|
| POST /business/receive (Submit Receive Request - Africa) | INTEGRATE | RCV-02 (03-02) |
| GET /business/receive/{id} | INTEGRATE | RCV-03 (03-03) |
| GET /business/receive/sequence-id/{id} | INTEGRATE | RCV-03 (03-03) |
| POST /business/receive/{id}/accept | INTEGRATE | RCV-04 (03-04) |
| POST /business/receive/{id}/deny | INTEGRATE | RCV-04 (03-04) |
| POST /business/receive/{id}/cancel | INTEGRATE | RCV-05 (03-05) |
| POST /business/receive/{id}/refund | INTEGRATE | RCV-05 (03-05) |
| GET /business/receives/ (collections envelope, date/paging/sort filters) | INTEGRATE | RCV-06 (03-06) |
| Collection response type (every documented receive field) | INTEGRATE | RCV-01 (03-01) |
| Runnable sandbox example (submit, get, accept) | INTEGRATE | RCV-07 (03-07) |
| POST /business/receive (Submit Receive Request - Latin America) | OPT-OUT | explicitly out of scope for v0.x: NXT-09 (CD-28) |
| Africa corridor rules (Nigerian additional ID, ZA/CI redirectUrl) | OPT-OUT | not needed yet: EXT-05 in Phase 8 (CD-33) |
| Receive list iterators (iter.Seq2 over every page) | OPT-OUT | not needed yet: EXT-03 in Phase 8, which consumes the RCV-06 startAt result |
| PII masking of Collection and request types | OPT-OUT | not needed yet: REL-03 in Phase 9 (D-04) |
| /business/collections aliases | OPT-OUT | explicitly out of scope for v0.x: NXT-02 |
