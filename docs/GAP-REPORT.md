# YellowCard API Gap Report

Audited commit: main @ cfa9832. The Current SDK method and Gap status columns were refreshed against `main` @ d7f141e on 2026-12-11. The WIP verdicts section stays as audited.

Spec source: the docs Markdown, read on 2026-11-28 from the index `https://docs.yellowcard.engineering/llms.txt` and each page's `https://docs.yellowcard.engineering/reference/<slug>.md` (its embedded OpenAPI JSON). The `yellowcard` MCP server was not available to this build. The live index lists the expected page counts per in-scope section: Payments API 8, Sends 10, Receives 9, Fees 1, Webhooks 4, Wallets as a Service - Vaults 5, Wallets as a Service - Transactions 8.

Every reference page inlines its request and response schemas. No page defines `components` or uses a `$ref`, so the Component schema column reads `inline` throughout. Where a response wraps a list, the envelope key is given next to it.

Gap status legend (statuses may be combined with commas):

- `ok`: the SDK method matches the spec path, envelope and types.
- `missing`: no SDK method exists for the operation.
- `wrong path`: an SDK method exists but calls a different path.
- `wrong types`: an SDK method exists, but its types disagree with the spec: `int`, `float64` or `time.Time` where the spec has decimals or ms/ISO timestamps, or wrong and missing fields.
- `wrong envelope`: an SDK method exists but decodes a different response envelope.
- `out of scope (v2: NXT-xx)`: the page is outside v1 and is tracked by the named v2 requirement.

## Payments

| Operation | Method | Spec path | Component schema | Current SDK method | Gap status | Target req |
|---|---|---|---|---|---|---|
| Get Channels | GET | `/business/channels` | inline, `channels` envelope | `referencedata/channels.go:Service.ListChannels` | ok | REF-02 |
| Get Networks | GET | `/business/networks` | inline, `networks` envelope | `referencedata/networks.go:Service.ListNetworks` | ok | REF-04 |
| Get Rates | GET | `/business/rates` | inline, `rates` envelope | `referencedata/rates.go:Service.ListRates` | ok | REF-01 |
| Get Account Balances | GET | `/business/account` | inline, `accounts` envelope | `referencedata/accounts.go:Service.ListAccountBalances` | ok | REF-06 |
| Resolve Bank Account | POST | `/business/details/bank` | inline | `fees/bank_account.go:Service.ResolveBankAccount` | ok | FEE-03 |
| Get API Quote | POST | `/business/api/quote` | inline | `fees/quote.go:Service.GetQuote` | ok | FEE-02 |
| Get Crypto Channels | GET | `/business/channels/crypto` | inline, `channels` envelope | `referencedata/cryptochannels.go:Service.ListCryptoChannels` | ok | REF-03 |
| Get Country Config | GET | `/business/country/config` | inline | `referencedata/countryconfig.go:Service.GetCountryConfig` | ok | REF-05 |
| Submit payment | POST | `/business/payments` | not documented | `payments/submit.go:Service.Submit` | ok | PAY-02 |
| Lookup payment | GET | `/business/payments/{id}` | not documented | `payments/lookup.go:Service.Get` | ok | PAY-03 |
| Lookup payment by sequenceId | GET | `/business/payments/sequence-id/{id}` | not documented | `payments/lookup.go:Service.GetBySequenceID` | ok | PAY-03 |
| Accept payment | POST | `/business/payments/{id}/accept` | not documented | `payments/accept_deny.go:Service.Accept` | ok | PAY-04 |
| Deny payment | POST | `/business/payments/{id}/deny` | not documented | `payments/accept_deny.go:Service.Deny` | ok | PAY-04 |
| Fail payment pending liquidity | POST | `/business/payments/{id}/fail-pending-liquidity` | not documented | `payments/fail.go:Service.FailPendingLiquidity` | ok | PAY-05 |
| List payments | GET | `/business/payments/` | not documented | `payments/list.go:Service.List` | ok | PAY-06 |

Schema sharing: payout and send operations do not reference the same component `$ref`. The payout endpoints have no reference page, and the Sends pages inline their schemas, so there is no shared component to compare.

- Ambiguity: the "Payments API" docs section documents no `/business/payments*` endpoint. Neither the reference pages nor llms.txt mention any `/business/payments` path. The 7 payout rows use the paths from REQUIREMENTS.md (PAY-01..PAY-06). The Sends pages carry the OpenAPI tag `Payments`, and `GET /business/sends/` returns a `payments` envelope, so the documented payout surface may be `/business/send` alone. Whether PAY-* still applies is a product decision.
- Ambiguity: `createdAt` and `updatedAt` on channels, networks and rates are typed `number` with no unit. Sends, receives, webhooks and custody transactions use ISO `date-time` strings.
- Ambiguity: `channelType` on channels has the values `p2p`, `eft`, `momo`, `bank`, `card`, `yellowCardPin`, `p2pmomo` and `highvolumeotc`, but submit requests accept only `bank` and `momo`. The fee config request adds `virtualbank`, which channels does not list.
- Ambiguity: Get API Quote takes `transactionType` as a free string ("Buy or Sell"), but the response declares it as the enum `Buy`, `Sell`.
- Ambiguity: Get Country Config marks `country` and `currency` as required query parameters. Get Rates makes `currency` optional. The SDK follows the spec: `referencedata.Service.ListRates` sends `currency` only when set.

## Sends

| Operation | Method | Spec path | Component schema | Current SDK method | Gap status | Target req |
|---|---|---|---|---|---|---|
| Submit Send Request - Africa | POST | `/business/send` | inline | `sends/submit.go:Service.Submit` | ok | SND-01 |
| Submit Send Request - LATAM | POST | `/business/send` | inline | — | out of scope (v2: NXT-09) | NXT-09 |
| Submit Send Request - Asia | POST | `/business/send` | inline | — | out of scope (v2: NXT-09) | NXT-09 |
| Submit Send Request - USD | POST | `/business/send` | inline | — | out of scope (v2: NXT-09) | NXT-09 |
| Accept Send Request | POST | `/business/send/{id}/accept` | inline | `sends/actions.go:Service.Accept` | ok | SND-03 |
| Deny Send Request | POST | `/business/send/{id}/deny` | inline | `sends/actions.go:Service.Deny` | ok | SND-03 |
| Fail Send Pending Liquidity | POST | `/business/send/{id}/fail-pending-liquidity` | inline | `sends/actions.go:Service.FailPendingLiquidity` | ok | SND-03 |
| Lookup Send | GET | `/business/send/{id}` | inline | `sends/lookup.go:Service.Get` | ok | SND-02 |
| Lookup Send by sequenceId | GET | `/business/send/sequence-id/{id}` | inline | `sends/lookup.go:Service.GetBySequenceID` | ok | SND-02 |
| List Sends | GET | `/business/sends/` | inline, `payments` envelope | `sends/list.go:Service.List` | ok | SND-04 |

Schema sharing: send operations do not reference a component `$ref`, so they share none with payouts. All 10 Sends pages inline the same 41-field response object, byte-for-byte identical across submit, accept, deny, fail, lookup and the `payments` list items.

- Ambiguity: the four regional submit variants share one path and one `operationId` (`submitSend`) with different request bodies. The region is chosen by the body, not the path.
- Ambiguity: `GET /business/sends/` (list fiat sends) and the custody `GET /business/sends/{id}` and `POST /business/sends` differ only by a trailing slash or a segment.
- Ambiguity: the response `status` enum is lowercase (`pending_liquidity`, `pending_provider`), while REQUIREMENTS.md PAY-05 and the events guide use uppercase (`PENDING_LIQUIDITY`).
- Ambiguity: accept, deny and fail-pending-liquidity are POSTs with no `requestBody`. The security text appends a body hash only "for `POST`/`PUT` requests with a body", which leaves the signing of bodyless POSTs unverified.
- Ambiguity: list paging documents `startAt` only as "Pagination offset" (minimum 0), without saying whether it counts items or pages or is 0- or 1-based. The pages also do not document the default date window or a both-dates rule (PAY-06).

## Receives

| Operation | Method | Spec path | Component schema | Current SDK method | Gap status | Target req |
|---|---|---|---|---|---|---|
| Submit Receive Request - Africa | POST | `/business/receive` | inline | `receives/submit.go:Service.Submit` | ok | RCV-02 |
| Submit Receive Request - Latin America | POST | `/business/receive` | inline | — | out of scope (v2: NXT-09) | NXT-09 |
| Accept Receive Request | POST | `/business/receive/{id}/accept` | inline | `receives/accept_deny.go:Service.Accept` | ok | RCV-04 |
| Deny Receive Request | POST | `/business/receive/{id}/deny` | inline | `receives/accept_deny.go:Service.Deny` | ok | RCV-04 |
| Cancel Receive Request | POST | `/business/receive/{id}/cancel` | inline | `receives/cancel_refund.go:Service.Cancel` | ok | RCV-05 |
| Refund Receive Request | POST | `/business/receive/{id}/refund` | inline | `receives/cancel_refund.go:Service.Refund` | ok | RCV-05 |
| Lookup Receive | GET | `/business/receive/{id}` | inline | `receives/lookup.go:Service.Get` | ok | RCV-03 |
| Lookup Receive by sequenceId | GET | `/business/receive/sequence-id/{id}` | inline | `receives/lookup.go:Service.GetBySequenceID` | ok | RCV-03 |
| List Receives | GET | `/business/receives/` | inline, `collections` envelope | `receives/list.go:Service.List` | ok | RCV-06 |

- Ambiguity: the Africa receive request has no `channelId` field, but `ReceivePaymentRequest` sends one (REQUIREMENTS.md Out of Scope: "Undocumented `channelId` request field"). The response does carry `channelId`.
- Ambiguity: the submit response (201) has a different inline object from the lookup, accept, deny, cancel, refund and list responses. It lacks `reason` and `metaData`, and its `recipient`, `source` and `bankInfo` differ.
- Ambiguity: `settlementInfo` requires only `cryptoCurrency` and `cryptoNetwork`. `walletAddress` is "required unless `internalVault` is true", and the receive request has no `walletTag` field.
- Ambiguity: the Nigerian additional-ID rule (`additionalIdType` and `additionalIdNumber` for retail payers with `country` NG) appears only in field descriptions, not in the schema `required` list. Email is "recommended" for institutions but not required.
- Ambiguity: accept, deny, cancel and refund are POSTs with no `requestBody`. Bodyless POST signing is the same open question as for Sends.
- Ambiguity: error codes conflict. The reference pages give `ValidationError` (400) and `NotFoundError` (404). The Errors guide (`docs/errors-api.md`) gives `PaymentValidationError`, `PaymentNotFound` (404), `PaymentInvalidState` (400), `PaymentExpired` (400) and `CollectionNotFoundError` (404). Neither source says which codes receives return for invalid-state cancel or refund.
- Ambiguity: `startAt` paging is documented only as "Pagination offset" (minimum 0), the same as List Sends.

## Fees

| Operation | Method | Spec path | Component schema | Current SDK method | Gap status | Target req |
|---|---|---|---|---|---|---|
| Get Fee Config | POST | `/business/fees/get-config` | inline | `fees/config.go:Service.GetConfig` | ok | FEE-01 |

- Ambiguity: `directSettlement` is a required boolean, so it must be sent even when `false`. `channelType` includes `virtualbank`, which no other page lists.

## Webhooks

| Operation | Method | Spec path | Component schema | Current SDK method | Gap status | Target req |
|---|---|---|---|---|---|---|
| Create Webhook | POST | `/business/webhooks/` | inline | `webhooks/create.go:Service.Create` | ok | WHK-07 |
| Update Webhook | PUT | `/business/webhooks/` | inline | `webhooks/update.go:Service.Update` | ok | WHK-08 |
| Delete Webhook | DELETE | `/business/webhooks/{id}` | inline | `webhooks/delete.go:Service.Delete` | ok | WHK-09 |
| List Webhooks | GET | `/business/webhooks/` | inline, `webhooks` envelope | `webhooks/list.go:Service.List` | ok | WHK-06 |

- Ambiguity: `state` is a free string with no enum ("empty string fires on all events"). Its casing relative to the uppercase event names is undocumented.
- Ambiguity: Update Webhook puts the `id` in the body on the collection path. Delete Webhook documents a `204` "Deleted" with no response schema.
- Ambiguity: none of the four pages documents the webhook signature digest (HMAC-SHA256 or a plain hash). WHK-10 settles it against a real delivery.

## Vaults

| Operation | Method | Spec path | Component schema | Current SDK method | Gap status | Target req |
|---|---|---|---|---|---|---|
| Create Vault | POST | `/business/vaults` | inline | `vaults/create.go:Service.Create` | ok | VLT-01 |
| Get Vaults | GET | `/business/vaults` | inline, `vaults` envelope | `vaults/list.go:Service.List` | ok | VLT-02 |
| Get Vault by ID | GET | `/business/vaults/{vaultId}` | inline | `vaults/get.go:Service.Get` | ok | VLT-03 |
| Get Asset Config | GET | `/business/vaults/config` | inline, bare array | `vaults/config.go:Service.GetConfig` | ok | VLT-04 |
| Generate Address | POST | `/business/addresses` | inline | `vaults/address.go:Service.GenerateAddress` | ok | VLT-05 |

- Ambiguity: vault asset `available` and `pending` are strings, while every other amount in the API is a JSON number.
- Ambiguity: `GET /business/vaults/config` and `GET /business/vaults/{vaultId}` overlap, since `config` is a syntactically valid vault ID. Get Asset Config returns a bare array where the other lists use an envelope.
- Ambiguity: Get Vault by ID documents no 404 response.

## Transactions

| Operation | Method | Spec path | Component schema | Current SDK method | Gap status | Target req |
|---|---|---|---|---|---|---|
| Create Send Transaction | POST | `/business/sends` | inline | `transactions/send.go:Service.CreateSend` | ok | CTX-01 |
| Get Transaction by ID | GET | `/business/sends/{id}` | inline | `transactions/lookup.go:Service.GetSend` | ok | CTX-02 |
| Get Fee | POST | `/business/sends/fee` | inline | `transactions/fee.go:Service.EstimateSendFee` | ok | CTX-03 |
| Get Transactions | GET | `/business/transactions` | inline, `transactions` envelope | `transactions/list.go:Service.List` | ok | CTX-04 |
| Get Reconciliation Report | GET | `/business/recon` | inline | — | out of scope (v2: NXT-08) | NXT-08 |
| Get Travel Rule Config | GET | `/business/travel-rule/config` | inline | — | out of scope (v2: NXT-08) | NXT-08 |
| Create or Update Callback Config | POST | `/business/callback-config` | inline | — | out of scope (v2: NXT-01) | NXT-01 |
| Get Callback Config | GET | `/business/callback-config` | inline | — | out of scope (v2: NXT-01) | NXT-01 |

- Ambiguity: Get Transaction by ID takes one `id` path parameter described as "Transaction ID or sequence ID". There is no separate sequence-ID path.
- Ambiguity: Get Transactions filters `startDate` and `endDate` by ISO date (`2026-04-01`), while the fiat lists use ISO date-time. `pagination.nextCursor` is "null/absent on the last page".
- Ambiguity: EXTERNAL and USD_BALANCE custody sends require `senderDetails` and travel-rule data, and EXTERNAL needs the out-of-scope callback config (NXT-01) before it works in the sandbox.

## Other in-scope operations

None: every in-scope operation, including Reference Data, quote and bank resolution, sits in one of the seven docs sections above.

## WIP verdicts (wip/pre-planning)

This section audits branch `wip/pre-planning` at commit `6398932`, scoped to `git diff main wip/pre-planning -- receive.go receive_test.go errors.go README.md examples/quickstart/main.go` (5 files, 500 insertions, 61 deletions). Nothing from the branch is merged in Phase 1 (D-07): the Phase 3 Receives jobs pick up the `keep` items and cite these verdicts.

| File | Change | Verdict | Reason | Picked up by |
|---|---|---|---|---|
| `errors.go` | `ValidationError{Field, Message}` and its `Error()` method | keep, superseded by FND-04 | Matches the AGENTS.md rule "return `*ValidationError` for local validation". FND-04 writes the type fresh on main (D-15) | FND-04 |
| `receive.go` | `Validate()` collects `*ValidationError` values with `errors.Join`, and `Create` calls `Validate()` before the network call (new imports, godoc) | keep (pattern) | RCV-02: "validation runs locally before any network call". Every violation is aggregated, per the conventions | RCV-02 |
| `receive.go` | `Validate()` rules for required fields, `customerType`, amount, `source.accountType` and `channelType` | rework | RCV-02 and the spec request schema: `channelId` is required unconditionally, though it is not in the spec. The check is amount-or-localAmount instead of xor. The momo `accountNumber`/`networkId` rule is missing. The `redirectUrl` http(s) check is missing. Enums are checked against bare strings (`"bank"`, `"momo"`, `Retail`) instead of FND-06 constants. `country`, `currency` and `channelType` are spec-required but only checked when `channelType` is set | RCV-02 |
| `receive.go` | Recipient KYC rules per `customerType` (full retail KYC; institution `businessId`, `businessName`, `email`) | rework | RCV-02: the retail set matches the spec, but the spec only recommends `email` for institutions | RCV-02 |
| `receive.go` | `isNigeria` and the Nigerian retail additional-ID rule | discard | Corridor rules leave receive validation and become table-driven, spec-cited checks in EXT-05 | EXT-05 |
| `receive.go` | `directSettlement` rules: `settlementInfo` wallet address, currency, network, and `walletTag` for USDC on XLM | rework | RCV-02 and the spec: `walletAddress` is required unless `internalVault`, and the receive request has no `walletTag`. `directSettlement` becomes `*bool` (D-09) | RCV-02 |
| `receive.go` | New `BankInfo` and `SettlementInfo` types, and the expanded `Recipient` (`additionalId*`, `business*`) | rework | RCV-01: the types are incomplete (`bankInfo.branchCode`, `paymentLink`, `pixCopyPasteCode`, `qrCodeImageSrc`; `settlementInfo.internalVault`, `destinationVaultId`, crypto amounts; `recipient.alias`). `Id` spellings break the AGENTS.md initialism rule. PII needs masking (REL-03) | RCV-01 |
| `receive.go` | `Payment` fields reordered, with `SettlementInfo` and `BankInfo` added | rework | RCV-01: becomes `Collection`. `int` amounts become `Amount` and `time.Time` becomes `Timestamp` (FND-05). `reference`, refund fees, `settlementStatus` and `errorCode` are missing. The spec strips `apiKey` from responses | RCV-01 |
| `receive.go` | `ReceivePaymentRequest` gains `localAmount`, `redirectUrl`, `customerUID`, `directSettlement` and `settlementInfo`, drops `reason`, and retypes `customerType`/`channelType` to plain `string` | rework | RCV-02: becomes `ReceiveSubmitParams`, with `*Amount` and `omitempty` for the xor, `DirectSettlement *bool` (D-09) and open-set typed enums (FND-06). It drops the undocumented `channelId` (REQUIREMENTS.md Out of Scope). Dropping `reason` is correct | RCV-02 |
| `receive.go` | `Momo` constant retyped from `CustomerType` to `ChannelType` | discard | Superseded by the FND-06 `ChannelTypeMomo` constant, which follows the AGENTS.md type-prefixed enum rule | FND-06 |
| `receive_test.go` | `validReceiveRequest()` fixture builder, also used by `TestPaymentsService_Create_Error` so the API error path still reaches the server | keep (pattern) | RCV-02: once validation runs first, HTTP-layer tests need a valid request. Values follow the reworked rules and the EXT-02 sandbox values | RCV-02 |
| `receive_test.go` | `TestPaymentsService_Create` switched to `validReceiveRequest()`. It still encodes the `samplePayment` SDK struct as the fake server's response and decodes the request into `ReceivePaymentRequest` | discard | Breaks AGENTS.md testing rule 1 (no round-trip tests; request bodies asserted via `map[string]any`). RCV-02 replaces it with a `testdata/` fixture test | RCV-02 |
| `receive_test.go` | `hasValidationError` and `flattenErrors` helpers | keep | Field-level assertions on joined errors need them, because `errors.As` stops at the first match (RCV-02 Validate tests) | RCV-02 |
| `receive_test.go` | Validate rule tests (`_Valid`, `_MissingRequired`, `_BadCustomerType`, `_BadAccountType`, `_RetailRecipient`, `_Institution`, `_ChannelTypeRequiresCountryCurrency`, `_DirectSettlement`) | rework | They assert the rules reworked above (unconditional `channelId`, amount-or, institution `email`, `walletTag`). RCV-02 rewrites them against the spec rules | RCV-02 |
| `receive_test.go` | `TestReceivePaymentRequest_Validate_NigeriaAdditionalID` | discard | Follows the Nigerian rule out of receives into EXT-05 | EXT-05 |
| `receive_test.go` | `TestPaymentsService_Create_ValidationError` (an invalid request must never reach the server) | keep | Directly proves RCV-02 "validation runs locally before any network call" | RCV-02 |
| `README.md` | Payments example rewritten with a full KYC payload and a validation comment | discard | The service is renamed to Receives (RCV-01), and the example moves to `examples/receives` (RCV-07). REL-04 rewrites the README | RCV-07 |
| `README.md` | New "Request validation" section listing the rules and the `errors.As` snippet | rework | The rules it documents change in RCV-02. REL-04 rewrites the README with the final rules | REL-04 |
| `README.md` | New "Releasing a new version" section | rework | Moves to `docs/RELEASING.md` (REL-06). It uses v1.x examples and runs `git push origin`, but the project is v0.x with an annotated tag, and pushing is a human step (AGENTS.md git rules) | REL-06 |
| `examples/quickstart/main.go` | `errors.As` `*yellowcard.ValidationError` demo (and the `errors` import) | keep (idea) | Shows callers how to inspect validation failures. Reuse it in `examples/receives` | RCV-07 |
| `examples/quickstart/main.go` | Receive payload: `CustomerUID`, full KYC `Recipient`, momo `AccountType`, `string(yellowcard.Retail)`, `Reason` removed | discard | The receive demo moves to `examples/receives` with sandbox magic values (RCV-07, EXT-02). The quickstart keeps reference-data calls | RCV-07 |

## Summary

| Section | Rows | In scope | Out of scope |
|---|---|---|---|
| Payments | 15 | 15 | 0 |
| Sends | 10 | 7 | 3 |
| Receives | 9 | 8 | 1 |
| Fees | 1 | 1 | 0 |
| Webhooks | 4 | 4 | 0 |
| Vaults | 5 | 5 | 0 |
| Transactions | 8 | 4 | 4 |
| Other in-scope operations | 0 | 0 | 0 |
| Total | 52 | 44 | 8 |

| Gap status (in-scope rows) | Rows |
|---|---|
| ok | 44 |
| Total | 44 |

WIP verdicts: 21 changes. 2 keep, 2 keep (pattern), 1 keep (idea), 1 keep superseded by FND-04, 9 rework and 6 discard.
