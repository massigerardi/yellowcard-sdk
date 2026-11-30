# YellowCard API docs snapshot (Phase 4: Payments & Sends)

Fetched 2026-11-30. Content is verbatim. The `openapi/*.json` files are the JSON text returned by the
`yellowcard` MCP server's `get-endpoint` tool (https://docs.yellowcard.engineering/mcp), pretty-printed with
2-space indent. Markdown and `llms.txt` were saved byte-for-byte with `curl -fsS -o`.

Spec titles: **G** = "Yellowcard B2B Payments API (reference)", **AF** = "Yellowcard B2B Payments API (Africa) (reference)".
Docs base URL: `https://docs.yellowcard.engineering`.

| File | Source |
|---|---|
| `llms.txt` | `/llms.txt` |
| `openapi/payments-submit.json` | get-endpoint G `POST /business/payments` |
| `openapi/payments-get.json` | get-endpoint G `GET /business/payments/{id}` |
| `openapi/payments-get-by-sequence-id.json` | get-endpoint G `GET /business/payments/sequence-id/{id}` |
| `openapi/payments-accept.json` | get-endpoint G `POST /business/payments/{id}/accept` |
| `openapi/payments-deny.json` | get-endpoint G `POST /business/payments/{id}/deny` |
| `openapi/payments-fail-pending-liquidity.json` | get-endpoint G `POST /business/payments/{id}/fail-pending-liquidity` |
| `openapi/payments-list.json` | get-endpoint G `GET /business/payments/` |
| `openapi/sends-submit-africa.json` | get-endpoint AF `POST /business/send` |
| `openapi/sends-submit.json` | get-endpoint G `POST /business/send` |
| `openapi/sends-get.json` | get-endpoint G `GET /business/send/{id}` |
| `openapi/sends-get-by-sequence-id.json` | get-endpoint G `GET /business/send/sequence-id/{id}` |
| `openapi/sends-accept.json` | get-endpoint G `POST /business/send/{id}/accept` |
| `openapi/sends-deny.json` | get-endpoint G `POST /business/send/{id}/deny` |
| `openapi/sends-fail-pending-liquidity.json` | get-endpoint G `POST /business/send/{id}/fail-pending-liquidity` |
| `openapi/sends-list.json` | get-endpoint G `GET /business/sends/` |
| `openapi/sends-custody-get.json` | get-endpoint G `GET /business/sends/{id}` |
| `reference/submit-send-africa.md` | `/reference/submit-send-africa.md` |
| `reference/get-send.md` | `/reference/get-send.md` |
| `reference/get-send-by-sequence-id.md` | `/reference/get-send-by-sequence-id.md` |
| `reference/accept-send.md` | `/reference/accept-send.md` |
| `reference/deny-send.md` | `/reference/deny-send.md` |
| `reference/fail-pending-liquidity-send.md` | `/reference/fail-pending-liquidity-send.md` |
| `reference/list-sends.md` | `/reference/list-sends.md` |
| `reference/get-custody-send.md` | `/reference/get-custody-send.md` |
| `docs/sandbox-testing-api.md` | `/docs/sandbox-testing-api.md` |
| `docs/errors-api.md` | `/docs/errors-api.md` |
| `docs/error-codes.md` | `/docs/error-codes.md` |
| `docs/events-api.md` | `/docs/events-api.md` |
| `docs/disbursement-user-journey.md` | `/docs/disbursement-user-journey.md` |
| `docs/payment-reasons-api.md` | `/docs/payment-reasons-api.md` |
| `docs/kyc-metadata.md` | `/docs/kyc-metadata.md` |
| `docs/environments-api.md` | `/docs/environments-api.md` |
| `support-confirmations.md` | Sanitized summary of rules YellowCard engineering confirmed in the sandbox support channel (12–13 Oct 2026); not fetched from the docs site |

## Notes

- The AF spec lists only two operations: `POST /business/send` and `POST /business/receive`. All other
  send operations (get, sequence-id, accept, deny, fail-pending-liquidity, list, custody get) exist only in G,
  so they were fetched from G. `GET /business/send/{id}` on AF returns "Method GET not found".
- G documents every payments operation twice: under `/business/payments...` and under `/business/send...`
  (list: `/business/payments/` vs `/business/sends/`). Ignoring operationId, summary and the `id` parameter
  description ("Payment ID" vs "Send ID"), each pair is identical, including request and response schemas.
- Both list paths have a trailing slash: `GET /business/payments/` and `GET /business/sends/`.
  The forms without a slash return "Method GET not found" from get-endpoint.
- The sequence-id paths are `/business/payments/sequence-id/{id}` and `/business/send/sequence-id/{id}`
  (singular `send`). Every path matched the one given in the task brief.
- `GET /business/sends/{id}` (operationId `getCustodySend`, tag "Custody · Sends") is a different resource:
  a custody crypto transaction with statuses created/processing/complete/failed, looked up by transaction ID
  or sequence ID. It shares the `/business/sends/` prefix with the fiat send list. G also has
  `POST /business/sends` (custody "Create a send transaction").
- The list response is `{"payments": [...]}` for both `/business/payments/` and `/business/sends/`. Query
  params: startDate, endDate, startAt, perPage, rangeBy, sortBy, orderBy.
- Accept, deny and fail-pending-liquidity take no request body and return 200 with the payment object.
  Get-by-ID and get-by-sequence-id add a 404 response; the other operations (custody get included) list
  only 200/201, 400, 401, 500.
- Submit returns 201. G's submit schema carries region annotations (`x-regions`, `x-region-overrides`,
  `x-one-of: [amount, localAmount]`) and Asia/LatAm/USD fields (purposeOfRemittance, identificationType/Number,
  cuit, top-level accountType). AF's submit is the Africa-only subset without `x-regions` annotations.
  Both carry an `x-contract-note` that `channelId` is still accepted at runtime instead of `channelType`.
- The Markdown reference pages embed the same OpenAPI operations. The send pages use spec title
  "Yellowcard B2B Payments API" (submit-send-africa: "... (Africa)") and document the `/business/send...`
  paths. No `/reference/*.md` page exists for the `/business/payments...` paths: none is listed in llms.txt
  or MCP search, and `/reference/{submit,get,list,accept}-payment(s).md` return 404.
- `docs/environments-api.md` gives base URLs with a `/business` suffix (`https://sandbox.api.yellowcard.io/business`);
  spec `servers` lists `https://sandbox.api.yellowcard.io` and paths start with `/business`.
- Nothing listed in the task brief failed to download. All Markdown was served as `text/markdown` with HTTP 200.
