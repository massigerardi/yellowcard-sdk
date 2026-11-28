# Feature Research

**Domain:** Go client SDK for the YellowCard B2B Payments API (fiat payouts/collections in Africa, crypto custody "Wallets as a Service", webhooks)
**Researched:** 2026-11-28
**Confidence:** MEDIUM overall. Endpoint shapes come straight from YellowCard's official OpenAPI spec and guides, served by their docs MCP server (`https://docs.yellowcard.engineering/mcp`, specs "Yellowcard B2B Payments API (reference)" and "... (Africa) (reference)"). The GSD seam tiers that source as MEDIUM. Nothing here has been run against the sandbox yet, and several points conflict between the spec and the guides (flagged inline as **VERIFY**).

---

## Part A: How each in-scope API section works (operation catalog)

Every SDK feature below comes from this catalog. Each field name is copied from the spec. "REQ" means the spec marks the field as required.

### Cross-cutting facts (apply to every section)

| Fact | Detail | SDK consequence |
|------|--------|-----------------|
| Hosts | Sandbox `https://sandbox.api.yellowcard.io`, prod `https://api.yellowcard.io`. Every path starts with `/business/...` | Fixes the wrong sandbox host already flagged in CONCERNS |
| Auth | `X-YC-Timestamp` (ISO-8601, within 5 min of server time) plus `Authorization: YcHmacV1 <apiKeyId>:<sig>`. `sig = base64(HMAC-SHA256(secret, timestamp + path + METHOD [+ base64(sha256(rawBody))]))`. The body hash is only added for POST/PUT that have a body | Every feature depends on this being right |
| Trailing slashes matter | List routes end in `/`: `GET /business/payments/`, `/business/sends/`, `/business/receives/`, `/business/webhooks/`. **`GET /business/sends/` (list fiat sends) and `GET /business/sends/{id}` (get custody send) are different products that differ only by the segment after the slash** | Path constants must be copied exactly, and the signed path must equal the sent path byte for byte |
| Error envelope | `{"code": "...", "message": "..."}`. Codes include `ValidationError`, `PaymentValidationError`, `InvalidPhoneNumberFormat` (400), `AuthenticationError` (401), `PermissionError` (403), `PaymentNotFound` / `CollectionNotFoundError` / `NotFoundError` (404), `PaymentInvalidState`, `PaymentExpired` (400), `InternalServerError` (500) | `*APIError{StatusCode, Code, Message}` plus helpers. Wrong-state and expired errors are 400s with distinct codes, so callers need code-based checks, not just status checks |
| Money | `amount` is always **USD**. `localAmount`, `convertedAmount` and `*Local` are local currency. `rate` is local units per 1 USD. Most amounts are JSON numbers, **but vault asset balances are JSON strings** (`"available": "15000.50"`) | The decimal type must unmarshal from both a JSON number and a JSON string |
| Timestamps are inconsistent | Payments, receives, webhooks and custody use ISO date-time strings (`createdAt`, `expiresAt`, `executedAt`). Channels, networks and rates use **Unix-ms numbers** (`createdAt: 1707818937000`, `updatedAt`). Virtual-account webhooks use ms `executedAt` | Choose the time type per resource. A "millisecond everywhere" fix would be as wrong as the current `time.Time`-everywhere |
| Date-of-birth formats | `sender.dob` / `recipient.dob` are `MM/DD/YYYY`. Custody `senderDetails.dob` is `YYYY-MM-DD` | Keep as `string` and document the format on each field |
| Idempotency | Payments, sends, receives and custody sends take a caller-supplied `sequenceId` ("idempotency key"). Each fiat resource has a `GET .../sequence-id/{id}` lookup. Custody `GET /business/sends/{id}` accepts either the ID or the sequenceId | The SDK requires `SequenceID` and offers lookup-by-sequence. It does not generate IDs silently (see anti-features) |
| Status casing | API responses use lowercase statuses (`pending_approval`). Event docs and webhook `event` use uppercase prefixed names (`SEND.COMPLETE`) | Use separate typed constants for `Status` and `EventType`, and never compare one against the other |

### 1. Payments API (payouts): tag `Payments`

| Op | Method and path | Request | Response |
|----|---------------|---------|----------|
| Submit | `POST /business/payments` | see fields below | `201` Payment |
| Get | `GET /business/payments/{id}` | path `id` | `200` Payment, `404 NotFoundError` |
| Get by sequence | `GET /business/payments/sequence-id/{id}` | path = sequenceId (**no `/v2` prefix**) | `200` Payment, `404` |
| Accept | `POST /business/payments/{id}/accept` | no body | `200` Payment |
| Deny | `POST /business/payments/{id}/deny` | no body | `200` Payment, which moves to `denied` |
| Fail pending liquidity | `POST /business/payments/{id}/fail-pending-liquidity` | no body | `200` Payment. Only valid from `pending_liquidity` or `pending_provider`, and moves it to `failed` |
| List | `GET /business/payments/` | query: `startDate`, `endDate` (ISO date-time), `startAt` (offset), `perPage`, `rangeBy` (`createdAt` or `updatedAt`), `sortBy` (same), `orderBy` (`asc` or `desc`) | `200 {"payments": [Payment]}` |

**Submit payment request (generic):**
- REQ: `sender{}`, `destination{}`, `channelType` (`bank` or `momo`), `sequenceId`, `reason` (enum `gift, bills, groceries, travel, health, entertainment, housing, school-fees, other`), `currency`, `country`.
- One of `amount` (USD) or `localAmount`, never both.
- Optional: `customerType` (`retail` default, or `institution`), `forceAccept` (bool), `customerUID`, plus regional fields `purposeOfRemittance`, `identificationType`, `identificationNumber`, `accountType` (`cc`/`ch`/`dp`, COP only), `cuit` (ARS).
- `sender`: `name, country, phone, address, dob, email, idNumber, idType` (required when retail). `additionalIdType`/`additionalIdNumber` are required for Nigerian senders. `businessName`/`businessId` are required when institution.
- `destination`: `accountName, accountNumber, accountType (bank or momo), accountBank, networkId` (networkId required for momo), plus Asia/USD/LatAm fields (`swiftCode, city, address, state, postalCode, idType, idNumber, occupation, businessName, businessId, businessAddress, documentReferenceNumber, taxId, bankAccountType, phoneNumber, pixKeyType`).
- **VERIFY:** the spec uses `channelType` + `country` + `currency`, and the guides call this the "new method". The older `channelId` field still appears in guide examples but is not in the spec.

**Payment response (shared by payments, sends and every action):** `id, channelId, channelType, partnerId, currency, country, amount, convertedAmount, rate, sender{}, destination{} (adds networkName, branch, routingNumber, sortCode, bank*...), sequenceId, reason, sessionId, createdAt, updatedAt, expiresAt, status, serviceFeeAmountUSD/Local, networkFeeAmountUSD/Local, partnerFeeAmountUSD/Local, forceAccept, directSettlement, fiatSettlement, settlementInfo{...}, fiatWallet, errorCode, metaData{isHighVolume, multisigEnabled}, customerUID, purposeOfRemittance, identificationType, identificationNumber, cuit, documentRequired, documentSource, generatedDocumentId, totalCryptoReceived, fiatReceived`.

**Status enum (30 values, shared with receives):** `pre_created, created, pending_approval, pending_kyc, process, processing, pending, pending_refund, pending_liquidity, pending_provider, pending_provider_liquidity, refund_processing, complete, expired, failed, denied, refunded, cancelled, rejected, refund_failed, pending_settlement, pending_confirmation, pending_hash_confirmation, hash_confirmation_received, settlement_pending, settlement_processing, settlement_complete, settlement_failed, pending_document, document_completed`.

**Send/payment lifecycle:** `created → pending_approval → (accept) process → processing → [pending_liquidity] → [pending_provider] → pending → complete | failed`. Branches:
- `pending_approval` that is not accepted or denied within **5 min (10 min in sandbox)** becomes `expired`.
- deny moves it to `denied`.
- `pending_liquidity` waits for a balance top-up and auto-fails after **2 h**. `fail-pending-liquidity` forces `failed` sooner.
- `forceAccept: true` skips `pending_approval`.

**errorCode enum:** `EXPIRED, INVALID_RECIPIENT, VALIDATION_FAILED, INVALID_NETWORK, INVALID_CURRENCY, INSUFFICIENT_BALANCE, REFUSED, GATEWAY_TIMEOUT, PROVIDER_ERROR, POSSIBLE_DUPLICATE, NEGATIVE_CRYPTO_AMOUNT, FRAUD_CHECK, NAME_MISMATCH, OTHER_ERROR, RECEIVE_AMOUNT_MISMATCH, REFUNDED, REFUND_FAILED, SERVICE_UNAVAILABLE`.

### 1b. Reference data (same docs section): tag `Reference Data`

| Op | Path | Query | Response envelope and key fields |
|----|------|-------|------------------------------|
| Channels | `GET /business/channels` | `country` (opt) | `{"channels": [{id, vendorId, rampType (deposit = collection, withdraw = payout), channelType (p2p, eft, momo, bank, card, yellowCardPin, p2pmomo, highvolumeotc), country, currency, countryCurrency, status (active or inactive), feeUSD, feeLocal, min, max (0 = unlimited), successThreshold, estimatedSettlementTime (s), settlementType (instant or manual), createdAt (ms), updatedAt (ms), widgetStatus, apiStatus, widgetMin, widgetMax, apiMin, apiMax, commercialStatus}]}` |
| Crypto channels | `GET /business/channels/crypto` | none | `{"channels": [{id, code, networks: map[network]{activities[], addressRegex, chainCurrencyId, explorerUrl, name, enabled, nativeAsset, network, requiresMemo, widgetEnabled, contractAddress}, description, zones[], defaultNetwork, isUTXOBased, enabled, buyMinLocal/buyMaxLocal/sellMinLocal/sellMaxLocal: map[currency]number}]}` |
| Networks | `GET /business/networks` | `country`, `channelId` (both opt) | `{"networks": [{id, name, country, channelIds[], tempDisabledFor[], code, accountNumberType (phone, bank or app), status, bankId, seerbitId, createdAt (ms), updatedAt (ms), countryAccountNumberType, featureFlagEnabled[], channelType (bank or momo)}]}` |
| Country config | `GET /business/country/config` | **`country` REQ, `currency` REQ** | flat object `{country, currency, receive, send (active or inactive), receiveMin, receiveMax, sendMin, sendMax (0 = unlimited), channelTypes[]}` |
| Rates | `GET /business/rates` | `currency`, `locale` (both **optional**; the current SDK wrongly requires `currency`) | `{"rates": [{buy, sell, locale, rateId, code, updatedAt (ms)}]}` |
| Account balances | `GET /business/account` | none | `{"accounts": [{available, currency, currencyType (fiat, crypto or stock)}]}` |

### 2. Sends (Africa): `/business/send` (singular)

Every send route is an **alias of the payments route** with an identical response (`Payment`). The Africa spec overrides **only** `POST /business/send`, and only the request.

| Op | Path |
|----|------|
| Submit | `POST /business/send` (201 Payment) |
| Get / by sequence | `GET /business/send/{id}`, `GET /business/send/sequence-id/{id}` |
| Accept / Deny / Fail pending liquidity | `POST /business/send/{id}/accept`, `/deny`, `/fail-pending-liquidity` |
| List | `GET /business/sends/` (**plural with trailing slash**), same query params as payments list. Response envelope is `{"payments": [...]}`, not `sends` |

**Africa send request** is the generic payment request without the Asia/LatAm/USD fields:
- REQ: `sender{}`, `destination{accountName, accountNumber, accountType, accountBank, networkId}`, `channelType`, `sequenceId`, `reason`, `currency`, `country`.
- Optional: `amount` xor `localAmount`, `customerType`, `forceAccept`, `customerUID`.

### 3. Receives (Africa): `/business/receive`, tag `Collections`

| Op | Path | Notes |
|----|------|-------|
| Submit | `POST /business/receive` | 201 Collection |
| Get / by sequence | `GET /business/receive/{id}`, `GET /business/receive/sequence-id/{id}` | 404 documented |
| Accept / Deny | `POST /business/receive/{id}/accept`, `/deny` | accept is only valid in `pending_approval` |
| Refund | `POST /business/receive/{id}/refund` | only valid from `complete` or `cancelled`. Lifecycle: `pending_refund → refund_processing → refunded | refund_failed`. YC retries 5 times in prod |
| Cancel | `POST /business/receive/{id}/cancel` | moves to `cancelled`. If the payer pays anyway, YC refunds automatically |
| List | `GET /business/receives/` | same query params as payments. Envelope is **`{"collections": [...]}`**. Defaults: window is the last 24 h, `perPage` 100. Both dates must be supplied, otherwise the defaults apply |

**Receive request (Africa)** differs from payments in more than field names:
- REQ: `recipient{}` (the **payer**), `source{accountType REQ, accountName, accountNumber, networkId}`, `channelType`, `sequenceId`, `currency`, `country`, **`customerType` REQ**, **`customerUID` REQ**.
- Optional: `amount` xor `localAmount`, `forceAccept`, `walletId` (sub-wallet), `directSettlement`, `settlementInfo{walletAddress, cryptoCurrency REQ, cryptoNetwork REQ, cryptoAmount, cryptoLocalRate, cryptoUSDRate, internalVault, destinationVaultId}`, `redirectUrl` (http/https, **required for ZA and CI hosted checkout**).
- `recipient`: `name, country, phone, email, address, dob, idType, idNumber` (retail). `additionalIdType`/`additionalIdNumber` (NG retail). `businessName`/`businessId` (institution). `verifiableCredentials`.
- Momo countries need `source.accountNumber` (international `+` format) and `source.networkId`.
- The generic spec adds `recipient.alias`, which is LatAm-only and out of scope.

**Collection response:** same core as Payment (`id, channelId, channelType, partnerId, currency, country, amount, convertedAmount, rate, recipient, source, sequenceId, createdAt, updatedAt, expiresAt, status, *Fee*, refundFeeAmountUSD/Local, forceAccept, directSettlement, fiatSettlement, settlementStatus, errorCode, redirectUrl (hosted checkout URL), travelRuleData, fiatWallet, customerUID`), plus deposit instructions `bankInfo{name, accountNumber, accountName, branchCode, paymentLink, pixCopyPasteCode, qrCodeImageSrc}`, `reference` (the payer must quote it), and `refundRetry`. The list guide also documents `depositId, withdrawalId, refundSessionId`.

**Receive lifecycle:** `created → pending_approval → (accept) → pending (awaiting payer deposit) → processing → complete`. Side paths: `expired` (no payment before `expiresAt`), `denied`, `cancelled`, refund chain.

### 4. Fees: tag `Quotes & Fees`

| Op | Path | Request | Response |
|----|------|---------|----------|
| Fee config | `POST /business/fees/get-config` | all REQ: `txType` (`collection` or `payment`), `country`, `currency`, `channelType` (`bank, momo, p2pmomo, eft, p2p, virtualbank`), **`directSettlement` (bool, REQ: must be sent even when `false`)** | `{serviceFee: Schedule, partnerFee: Schedule}`, where Schedule is `{minFeeLocal, feePercentage (1.5 = 1.5%), flatFeeLocal, maxFeeLocal, tieredFees[{minAmount, maxAmount, feeLocal, feePercentage}]}` |
| (related) Custody gas estimate | `POST /business/sends/fee` | `token` REQ (`USDT_TRC20`), `amount` | `{gasFee, gasToken}`. The spec tags it `Custody · Sends`, so it belongs to section 7 |
| (related, out of scope) Quote | `POST /business/api/quote` | `currency, coin, network, channelId, transactionType (Buy or Sell)` REQ, `localAmount` or `cryptoAmount` | indicative quote with fee breakdown, limits and `expireAt`. PROJECT.md lists "quotes" as out of scope for v0.x |

### 5. Webhooks

**Management** (tag `Webhooks`):

| Op | Path | Request | Response |
|----|------|---------|----------|
| List | `GET /business/webhooks/` | none | `{"webhooks": [{id, partnerId, url, state, active, createdAt, updatedAt}]}` |
| Create | `POST /business/webhooks/` | `url` REQ (uri), `state` (default `""` = all events), `active` (default true) | Webhook |
| Update | `PUT /business/webhooks/` (the ID goes **in the body**, not the path) | `id` REQ, `url`, `state`, `active` | Webhook |
| Delete | `DELETE /business/webhooks/{id}` | none | body not in the spec. Guide shows `{"success": true}`, so treat the body as opaque |

`state` values are prefixed events such as `RECEIVE.COMPLETE` and `SEND.FAILED`. Guides also show lowercase (`send.pending_approval`), so **VERIFY** whether casing matters. Legacy `PAYMENT.*`, `COLLECTION.*` and `SETTLEMENT.*` are deprecated in favour of `SEND.*`, `RECEIVE.*`, `CRYPTO_SEND.*`, `CRYPTO_RECEIVE.*` and `CONVERT.*`. Custody: `CUSTODY.CREATED`, `CUSTODY.PROCESSING`, `CUSTODY.COMPLETE`, `CUSTODY.FAILED`. The legacy/v2/both delivery mode is set on the dashboard only, not through the API.

**Incoming event verification:**
- Header `X-YC-Signature` = `base64(HMAC-SHA256(secretKey, rawBody))`. The guides say "signature over the **raw JSON body**". The Node sample re-stringifies parsed JSON, which only works by accident.
- No timestamp is signed, so the scheme has **no replay protection**.
- The signing key is the key that created the transaction. For internally triggered events (virtual-account receives, VIBAN), it is the **oldest active key with `api_write`** permission. The payload's `apiKey` field (key ID, not the secret) tells the receiver which secret to use.
- **Fiat payload:** `{id, sequenceId, status (lowercase), apiKey, event (e.g. RECEIVE.FAILED), errorCode?, sessionId, executedAt (ISO)}`.
- **Custody payload:** the full custody transaction record plus `event` and `apiKey`. Optional keys are omitted when empty.
- Custody webhooks are **delivered once with no retry**. YC recommends acknowledging with 2xx quickly and then re-fetching the authoritative record.
- Production webhooks come from a static IP (allow-listing is the operator's job, not the SDK's).

### 6. WaaS Vaults: tag `Custody · Vaults`

| Op | Path | Request | Response |
|----|------|---------|----------|
| Create vault | `POST /business/vaults` | `name` REQ | `201 {id, partnerId, name}` |
| List vaults | `GET /business/vaults` | none | `{"vaults": [{id, partnerId, name}]}` (no pagination) |
| Get vault | `GET /business/vaults/{vaultId}` | path | `{id, name, partnerId, assets: [{id (e.g. USDT_TRC20), available (string), pending (string), depositAddress}]}` |
| Crypto config | `GET /business/vaults/config` | none | **bare JSON array** of crypto-channel objects (same shape as `/channels/crypto` items) |
| Deposit address | `POST /business/addresses` | `vaultId` REQ, `token` REQ (`CURRENCY_NETWORK`) | `{address, token, vaultId}`. Idempotent: "generates or returns the existing" address |

Guidance: one vault per end user, because account-based chains share one address per vault. Vaults back `directSettlement` (`settlementInfo.sourceVaultId` on payouts, `destinationVaultId` + `internalVault` on receives).

### 7. WaaS Transactions: tags `Custody · Sends` / `Custody · Transactions`

| Op | Path | Request | Response |
|----|------|---------|----------|
| Create send | `POST /business/sends` (plural, **no** trailing slash) | REQ: `token`, `amount` (≥0), `destination{type REQ (INTERNAL, EXTERNAL or USD_BALANCE), address, destinationTag, vaultId}`, `vaultId`, `sequenceId`. Optional: `endUserId`, `countryCode` (REQ for EXTERNAL), `travelRuleData` (free-form object, keys from Travel Rule Config `payloadName`), `senderDetails{firstName REQ, lastName REQ, country REQ, dob, idNumber, idType}` (REQ for EXTERNAL and USD_BALANCE) | `201` CustodyTransaction |
| Get send | `GET /business/sends/{id}` | id **or sequenceId** | CustodyTransaction |
| Estimate fee | `POST /business/sends/fee` | `token` REQ, `amount` | `{gasFee, gasToken}` |
| List | `GET /business/transactions` | `vaultId, startDate, endDate` (ISO **date**, e.g. `2026-04-01`), `token, status, sourceVaultId, destinationVaultId, sourceAddress, destinationAddress, txHash, pageSize` (1-100, default 15), `cursor` | `{"transactions": [...], "pagination": {pageSize, nextCursor (null on last page), total}}` |

**CustodyTransaction:** `id, sequenceId, partnerId, endUserId, amount, networkFee (native asset), token, currency (USDT, USDC, PYUSD, RLUSD, EURC, ETH), network (TRC20, ERC20, BASE, POLYGON, SOL, XLM, BTC, TON, XRP, CELO, AVAX, ADA, APTOS), type (send or receive), destinationType, status (created, processing, complete, failed), createdAt, updatedAt, externalId, transactionHash, destinationAddress, destinationTag, destinationVaultId, sourceAddress, sourceVaultId, error, countryCode, travelRuleData`.

**Custody lifecycle:** send `created → processing → complete | failed` (a failed balance check goes `created → failed` directly). Receive emits a single `complete`. EXTERNAL and USD_BALANCE sends **fail unless a travel-rule callback endpoint is registered** (`/business/callback-config`, out of scope) and answers within 10 s. INTERNAL sends need neither.

### Sandbox simulation values (from the "Sandbox Testing" guide)

| Goal | Magic value |
|------|-------------|
| Bank send/receive reaches `complete` | account number `1111111111` |
| Bank send/receive reaches `failed` | account number `0000000000` |
| Momo success / failure | `+{countryCode}1111111111` / `+{countryCode}0000000000` (e.g. `+2341111111111`) |
| directSettlement crypto leg success | settlement wallet address: ERC20 `0xde0B295669a9FD93d5F28D9Ec85E40f4cb697BAe`, TRON `TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t`, BTC `bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq`, SOL `So11111111111111111111111111111111111111112`, POLYGON `0x1AF3F329e8BE154074D8769D1FFa4eE058B1DBc3` |
| directSettlement crypto leg failure | ERC20 `0x742d35Cc6634C0532925a3b844Bc454e4438f44e`, TRON `TFvde3D6NQrjXrjqUsdwLTCvVhdPDYEBRV`, BTC `bc1qf2kdgu2vlctqlnlxk4smkxd68grl5q2we8dzfd`, SOL `Vote111111111111111111111111111111111111111`, POLYGON `0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174` |
| Crypto receive success / failure (directSettlement) | include `Successful` / `Failure` in the sender name |
| Refund success / failure | include `RefundSuccess` / `RefundFailure` (case-sensitive) in `recipient.name` (receives) or `sender.name` (directSettlement sends). Failure takes precedence |
| Expiry | sandbox `pending_approval` expires after 10 min (prod: 5 min) |

**Not documented anywhere I found:** how to fund a sandbox custody vault so that `POST /business/sends` has a balance, and whether the sandbox fiat balance is pre-funded for payouts (otherwise sends sit in `pending_liquidity`).

---

## Part B: Feature landscape

Feature IDs are suggestions for the requirements author. Each row is sized to be **one factory job**: independently buildable, unit-testable offline with `httptest`, and checkable against the sandbox with an opt-in test.

### Table Stakes (Users Expect These)

A payments SDK without these is broken or unusable.

#### Foundations that every service feature needs (overlaps Phase 1)

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| F-SIGN | Spec-correct `YcHmacV1` signing over the raw request bytes, with the body hash only on POST/PUT that have a body, pinned by a known-vector test | Without it every call returns 401 | MEDIUM | Signed path = exact request path (VERIFY: whether the query string is included. Guides sign the path without the query) |
| F-HOST | Correct sandbox/prod hosts | Core Value: calls must hit the real sandbox | LOW | `https://sandbox.api.yellowcard.io` |
| F-MONEY | Decimal money type that unmarshals from both JSON number and JSON string | Precision. Vault balances are strings | MEDIUM | `shopspring/decimal` per PROJECT decision |
| F-TIME | Per-resource time types: ISO `time.Time` for transactions, ms-epoch type for channels/networks/rates | Decoding fails or silently gives wrong values otherwise | LOW | Write one `UnixMillis` type and reuse it |
| F-ERR | `*APIError{StatusCode, Code, Message, RawBody}` with `errors.As`-friendly helpers: `IsNotFound`, `IsUnauthorized`, `IsForbidden`, `IsValidation`, `IsInvalidState` (`PaymentInvalidState`), `IsExpired` (`PaymentExpired`) | Callers branch on wrong-state and expired errors from accept/deny | LOW | Must work on wrapped errors (CONCERNS bug) |
| F-PATH | Path-segment escaping and exact trailing-slash path constants | Security plus `/sends/` vs `/sends/{id}` collision | LOW | One helper used by every service |
| F-ENUMS | Typed string constants: `Status` (30 values), `ErrorCode` (18), `ChannelType`, `AccountType`, `CustomerType`, `Reason`, `CustodyStatus`, `DestinationType`, `EventType` | Discoverability and typo safety, with no closed-set validation that would break when YC adds values | LOW | Type is `string`-based, so unknown values pass through |

#### Payments API + Reference Data

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| REF-01 | `Rates.List(ctx, RatesQuery{Currency, Locale})`, both optional | Needed to show amounts before submitting | LOW | Fix the current required-`currency` bug |
| REF-02 | `Channels.List(ctx, country)` with full channel struct | Needed to pick active rails and read limits | LOW | `createdAt`/`updatedAt` are ms |
| REF-03 | `Channels.ListCrypto(ctx)` | Needed for directSettlement and address regex | LOW | `networks` is a map keyed by network name |
| REF-04 | `Networks.List(ctx, NetworksQuery{Country, ChannelID})` | `networkId` is required for momo destinations and sources | LOW | Envelope `{"networks": [...]}` (current SDK bug) |
| REF-05 | `CountryConfig.Get(ctx, country, currency)`, both required, validated locally | Limits and availability per corridor | LOW | Not implemented yet |
| REF-06 | `Accounts.Balances(ctx)` | Payouts fail with `pending_liquidity` without a balance check | LOW | `currencyType` is fiat, crypto or stock |
| PAY-01 | `Payments.Create(ctx, PaymentRequest)` with the generic request type (all optional regional fields), local validation of REQ fields and of the `amount` xor `localAmount` rule | The core payout call | MEDIUM | Returns `*Payment`. Validation is limited to spec-REQ fields plus the xor rule, with no per-corridor rules |
| PAY-02 | `Payments.Get(ctx, id)` | Polling and reconciliation | LOW | 404 maps to `IsNotFound` |
| PAY-03 | `Payments.GetBySequenceID(ctx, seq)` | Idempotent recovery after a timeout on Create | LOW | Path `/business/payments/sequence-id/{id}` |
| PAY-04 | `Payments.Accept(ctx, id)` / `Payments.Deny(ctx, id)` | Required unless `forceAccept`. Unaccepted payments expire | LOW | Both return `*Payment` |
| PAY-05 | `Payments.FailPendingLiquidity(ctx, id)` | Unsticks payouts without waiting 2 h | LOW | |
| PAY-06 | `Payments.List(ctx, ListQuery)` with `StartDate, EndDate, StartAt, PerPage, RangeBy, SortBy, OrderBy` | Reconciliation | LOW | Envelope `payments`. Document the 24 h default window and the both-dates rule |
| PAY-07 | `Payment` response type with every documented field, nested `SettlementInfo` and `MetaData` | Users need fees, rate, errorCode and expiresAt | MEDIUM | Shared by Sends (SND-*) |

#### Sends (Africa)

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| SND-01 | `Sends.Create(ctx, SendRequest)` with the **Africa** request type (no Asia/LatAm/USD fields) and the same validation as PAY-01 | Mirrors the "Sends (Africa)" docs section | LOW (after PAY-01) | Path `/business/send`. Returns `*Payment` |
| SND-02 | `Sends.Get` / `Sends.GetBySequenceID` | as PAY-02/03 | LOW | `/business/send/{id}`, `/business/send/sequence-id/{id}` |
| SND-03 | `Sends.Accept` / `Sends.Deny` / `Sends.FailPendingLiquidity` | as PAY-04/05 | LOW | |
| SND-04 | `Sends.List(ctx, ListQuery)` | as PAY-06 | LOW | Path **`/business/sends/`** with trailing slash. Envelope is `payments` |

#### Receives (Africa)

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| RCV-01 | `Receives.Create(ctx, ReceiveRequest)` (Africa shape: `recipient`, `source`, REQ `customerType` + `customerUID`, optional `settlementInfo`, `redirectUrl`, `walletId`), with local validation (REQ fields, amount xor localAmount, `source.accountType`, momo needs `accountNumber` + `networkId`, `redirectUrl` is a valid http(s) URL when set) | The core collection call | MEDIUM | Current `receive.go` work in progress must be audited against this |
| RCV-02 | `Collection` response type including `bankInfo`, `reference`, `redirectUrl`, refund fees, `settlementStatus` | Payer deposit instructions are the whole point of a receive | MEDIUM | `bankInfo.qrCodeImageSrc` can be large, so it matters for body size limits |
| RCV-03 | `Receives.Get` / `Receives.GetBySequenceID` | Polling and recovery | LOW | Fix the `/v2` prefix bug |
| RCV-04 | `Receives.Accept` / `Receives.Deny` | Required unless `forceAccept` | LOW | |
| RCV-05 | `Receives.Cancel` / `Receives.Refund` | Operational necessity (customer disputes) | LOW | Refund only from `complete`/`cancelled`, otherwise expect a 400 |
| RCV-06 | `Receives.List(ctx, ListQuery)` | Reconciliation | LOW | Path **`/business/receives/`**. Envelope **`collections`** |

#### Fees

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| FEE-01 | `Fees.GetConfig(ctx, FeeConfigRequest{TxType, Country, Currency, ChannelType, DirectSettlement})` returning `{ServiceFee, PartnerFee}` schedules with tiers | Partners must show total cost before submission | LOW | `directSettlement` must **not** be `omitempty`, because the API requires it even when false |

#### Webhooks

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| WHK-01 | `Webhooks.List(ctx)` | Management | LOW | `GET /business/webhooks/` |
| WHK-02 | `Webhooks.Create(ctx, CreateWebhookRequest{URL, State, Active})` | Management | LOW | `Active` needs `*bool` or a non-omitempty field so `false` can be sent. `State` empty = all events |
| WHK-03 | `Webhooks.Update(ctx, UpdateWebhookRequest{ID, URL?, State?, Active?})` | Management (pausing a hook) | LOW | ID goes in the body, `PUT /business/webhooks/`. Pointer fields for partial update |
| WHK-04 | `Webhooks.Delete(ctx, id)` | Management | LOW | Do not decode the body strictly |
| WHK-05 | `webhook.Verify(rawBody []byte, signatureHeader string, secret string) error`, which computes HMAC-SHA256 over the raw bytes, base64-encodes it and compares in constant time (`hmac.Equal`) | Integrators must authenticate events, and YC's security guide requires it | LOW | Raw bytes, never re-marshalled JSON |
| WHK-06 | `webhook.Parse(rawBody) (*Event, error)` returning a typed `Event{ID, SequenceID, Status, APIKey, Event EventType, ErrorCode, SessionID, ExecutedAt, Raw json.RawMessage}` that **tolerates** custody payloads (extra fields) and ms `executedAt` | Handlers need typed access. `Raw` keeps forward compatibility | MEDIUM | `executedAt` is ISO for fiat and ms for VIBAN, so it needs a flexible time decoder |
| WHK-07 | `EventType` constants for `SEND.*`, `RECEIVE.*`, `CUSTODY.*` plus helpers `Event.IsSend()`, `IsReceive()`, `IsCustody()` | Routing in handlers | LOW | Include the legacy `PAYMENT.*`/`COLLECTION.*` names as deprecated constants |

#### WaaS Vaults

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| VLT-01 | `Vaults.Create(ctx, name)` | Custody onboarding | LOW | 201 |
| VLT-02 | `Vaults.List(ctx)` | Custody management | LOW | `{"vaults": [...]}` |
| VLT-03 | `Vaults.Get(ctx, vaultID)` with `Assets[]{ID, Available, Pending, DepositAddress}` (decimal from string) | Balance display | LOW | Depends on F-MONEY string support |
| VLT-04 | `Vaults.CryptoConfig(ctx)` | Supported tokens, address regex, memo requirement | LOW | Bare array response. Reuse the REF-03 struct |
| VLT-05 | `Vaults.DepositAddress(ctx, vaultID, token)` | Accepting crypto deposits | LOW | Idempotent upstream. Document the one-vault-per-user rule in godoc |

#### WaaS Transactions

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| CTX-01 | `Transactions.CreateSend(ctx, CustodySendRequest)` with destination types INTERNAL, EXTERNAL and USD_BALANCE, plus local validation (`countryCode` + `senderDetails` for EXTERNAL, `senderDetails` for USD_BALANCE, `destination.vaultId` for INTERNAL, `destination.address` for EXTERNAL) | Core custody action | MEDIUM | `TravelRuleData map[string]any`. Sandbox test uses INTERNAL only (EXTERNAL needs callback-config, which is out of scope) |
| CTX-02 | `Transactions.GetSend(ctx, idOrSequenceID)` | Status polling, and the authoritative re-fetch after a custody webhook | LOW | `GET /business/sends/{id}` (no trailing slash). Must never collide with SND-04 |
| CTX-03 | `Transactions.EstimateFee(ctx, token, amount)` returning `{GasFee, GasToken}` | Shown before a send | LOW | Covers PROJECT's "send fee estimation". Lives here because the spec tags it Custody |
| CTX-04 | `Transactions.List(ctx, TransactionsQuery{...12 filters, PageSize, Cursor})` returning `{Transactions, Pagination{PageSize, NextCursor, Total}}` | Reconciliation. YC says to reconcile because custody webhooks are not retried | LOW | Dates are ISO **date** strings, not date-time |

#### Release-quality table stakes

| ID | Feature | Why Expected | Complexity | Notes |
|----|---------|--------------|------------|-------|
| QA-01 | Opt-in sandbox integration test per service (build tag or env var, `.env.test`), using the magic account numbers to force `complete`/`failed` | Core Value. Contract confidence | MEDIUM per service | Accept/deny tests must act within the 10-min sandbox expiry |
| QA-02 | Godoc on every exported symbol, a runnable example per service, a README coverage table | OSS adoption | LOW per service | |
| QA-03 | Credential/PII redaction: `Client`, request types (sender KYC) and `Event.APIKey` have `String()`/`GoString()`/`LogValue()` that mask secrets | PROJECT security constraint | LOW | Webhook payloads carry `apiKey` (an ID, but still sensitive) |

### Differentiators (Competitive Advantage)

There is no official YellowCard SDK in any language (web search found none). Being correct is the main differentiator. The items below are where this SDK can beat hand-rolled clients.

| ID | Feature | Value Proposition | Complexity | Notes |
|----|---------|-------------------|------------|-------|
| DIF-01 | `webhook.Handler(secrets SecretLookup, fn func(ctx, *Event) error) http.Handler` that reads the body under a size limit, looks up the secret by the payload's `apiKey` (supports multiple keys, as needed for internally triggered events), verifies, parses, responds 2xx or 401 | Removes the most error-prone integration step. Handles the "which key signed this?" rule | MEDIUM | `SecretLookup func(apiKeyID string) (secret string, ok bool)`. Also ship `StaticSecret(id, secret)` |
| DIF-02 | `Status.IsTerminal()` / `IsPendingAction()` and `CustodyStatus.IsTerminal()` | Polling loops and webhook handlers need "am I done?" logic, and the 30-value enum makes it error-prone | LOW | Terminal: complete, failed, denied, expired, cancelled, refunded, refund_failed, rejected, settlement_complete, settlement_failed. Needs careful definition plus tests |
| DIF-03 | Range-over-func list iterators: `Payments.All(ctx, q) iter.Seq2[Payment, error]` (offset paging) and `Transactions.All(ctx, q)` (cursor paging) | Go 1.23+ idiom. Hides the odd `startAt` semantics (doc says page 2 starts at `perPage+1`) and the cursor loop | MEDIUM | VERIFY offset semantics against the sandbox before shipping. Build on PAY-06/SND-04/RCV-06/CTX-04 |
| DIF-04 | `Payments.Submit`-style helper `CreateAndAccept(ctx, req)` that submits with `forceAccept=false`, returns the quote for inspection, then accepts | Shows the quote-then-confirm flow the docs encourage | LOW | Optional. Can be just an example instead of API |
| DIF-05 | `sandbox` subpackage with exported magic constants (`SuccessBankAccount = "1111111111"`, `FailureBankAccount`, `MomoSuccess(countryCode)`, crypto success/failure addresses per network, `RefundSuccessMarker`) | Makes integrators' own tests deterministic, and documents behaviour scattered across guides | LOW | Must be clearly sandbox-only in name and docs |
| DIF-06 | `webhooktest.Sign(body, secret)` / `NewEvent(...)` helpers to produce signed test payloads | Lets users unit-test their webhook handlers offline | LOW | Pairs with DIF-01 |
| DIF-07 | `IsRetryableCreate(err)` guidance plus a documented recovery recipe: on timeout or 5xx after Create, call `GetBySequenceID` before retrying | Payment duplication is the costliest bug in payouts. sequenceId exists for this | LOW | A doc/example, plus a tiny helper. The SDK does not retry itself (PROJECT constraint) |
| DIF-08 | Raw response access: `APIError.RawBody`, and `Raw json.RawMessage` on `Event` (optionally on main resources) | The API adds fields often (the 30-value status enum shows this). Users are not blocked waiting for an SDK release | LOW | Cheap insurance |
| DIF-09 | Validation that knows Africa corridor rules: NG retail requires `additionalIdType`/`additionalIdNumber`, ZA/CI receives require `redirectUrl`, momo requires `+` international format | Turns opaque 400 `PaymentValidationError` responses into precise local errors | MEDIUM | Keep strictly to rules the spec states, and test each rule. Risky if rules drift (see anti-features) |

### Anti-Features (Commonly Requested, Often Problematic)

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| Built-in retries / backoff on POST | "Resilience" | A retried `Create` after an ambiguous failure can double-pay. PROJECT rules it out | Document the `GetBySequenceID` recovery recipe (DIF-07). Callers wrap `http.Client` transport if they want GET retries |
| Auto-generating `sequenceId` when empty | Convenience | Hides the idempotency key from the caller, who then cannot recover after a crash. Defeats the purpose | Make `SequenceID` required and validated. Show `uuid` in examples |
| Closed-enum validation (reject unknown `status`, `channelType`, `reason`) | "Type safety" | YC adds values constantly (30 statuses, legacy-to-v2 event rename). Strict decoding breaks prod on an API change | String-based typed constants, unknown values pass through |
| Full per-corridor validation for every country (Asia, LatAm, USD rules) | Fewer 400s | Out of scope for v0.x, rules live server-side and drift, and the SDK would become a stale copy of YC's validator | Validate only spec-REQ fields plus explicitly documented Africa rules (DIF-09). Surface the server's `code`/`message` faithfully |
| Polling helper `WaitForStatus(ctx, id, ...)` with a built-in ticker | Convenience | Hides network behaviour and rate pressure. Custody and fiat lifecycles differ. Encourages polling over webhooks | Ship `IsTerminal()` (DIF-02) and an example loop. Recommend webhooks plus reconciliation |
| Webhook IP allow-listing inside the SDK | Security | IPs are environment-specific, provided out of band, and often behind proxies (`X-Forwarded-For` spoofing) | Document it as an operator responsibility |
| Webhook replay/timestamp window enforcement | Security parity with Stripe | YC signs no timestamp, so any window check would be fake security | Document that handlers must be idempotent on `(id, status)`, and re-fetch the resource as YC advises |
| Re-marshalling the parsed webhook JSON to verify | Mirrors YC's Node sample | Go's `encoding/json` reorders map keys and escapes `<>&`, so signatures fail intermittently | Verify over raw bytes only (WHK-05) |
| One merged `Payments`/`Sends` service, or exposing `/business/collections` aliases | DRY | Breaks the "mirror the docs sections" decision, and aliases double the API surface | Separate thin services over shared internal code. Collections aliases deferred (out of scope) |
| Caching rates/channels in the client | Fewer calls | Stale rates mean wrong quotes, and channels go inactive without notice (YC says to check status). PROJECT rules caching out | Caller caches if desired |
| Implementing travel-rule callback server or `/callback-config` now | EXTERNAL custody sends fail without it | Out of scope for v0.x. Separate product surface (reverse API) | Document the dependency on `CTX-01`. Test with INTERNAL destination. Add in the next milestone |
| Exposing the undocumented `channelId` request field "for compatibility" | Older guides use it | Not in the spec. Untestable contract | Spec fields only. Revisit if the sandbox rejects `channelType`-only requests |

---

## Feature Dependencies

```
F-SIGN ─┬─> every endpoint feature (REF-*, PAY-*, SND-*, RCV-*, FEE-01, WHK-01..04, VLT-*, CTX-*)
F-HOST ─┘
F-PATH ──> SND-04 vs CTX-02 (trailing-slash collision), every {id} route
F-MONEY ─> PAY-07, RCV-02, REF-*, FEE-01, VLT-03 (string decimals), CTX-*
F-TIME ──> REF-02, REF-04, REF-01 (ms) ; PAY-07, RCV-02, CTX-*, WHK-06 (ISO)
F-ERR ───> PAY-04/05, RCV-04/05 (IsInvalidState / IsExpired), PAY-02/03, RCV-03 (IsNotFound)
F-ENUMS ─> PAY-07, RCV-02, CTX-*, WHK-07 ──> DIF-02

PAY-07 (Payment type) ──> PAY-01..06 ──> SND-01..04 (reuse type + internal impl)
PAY-01 validation ──> SND-01 validation (subset)
RCV-02 (Collection type) ──> RCV-01, RCV-03..06
REF-04 (networks) ──> sandbox tests for momo PAY/SND/RCV (need a real networkId)
REF-02 (channels) ──> FEE-01 sandbox test (pick a valid channelType per country)
REF-05 (country config) ──enhances──> PAY-01 / RCV-01 (limits)

WHK-05 (verify) ──> WHK-06 (parse) ──> DIF-01 (http.Handler) ──> DIF-06 (test helpers)
WHK-07 (event constants) ──> WHK-02 (typed State on create)
CTX-02 (get custody send) ──enhances──> WHK-06 custody events (authoritative re-fetch)

VLT-01 (create vault) ──> VLT-03, VLT-05, CTX-01 (need a vaultId)
VLT-05 (deposit address) + [sandbox funding: UNKNOWN] ──> CTX-01 sandbox test
CTX-01 EXTERNAL/USD_BALANCE ──requires──> /business/callback-config (OUT OF SCOPE) → test INTERNAL only
VLT-04 ──shares struct──> REF-03

PAY-06, SND-04, RCV-06 ──> DIF-03 (offset iterators)
CTX-04 ──> DIF-03 (cursor iterator)
DIF-05 (sandbox constants) ──enhances──> QA-01 (all sandbox tests)

DIF-09 (corridor validation) ──conflicts──> anti-feature "full per-corridor validation" (keep to documented Africa rules)
```

### Dependency Notes

- **Every endpoint requires F-SIGN and F-HOST.** These are Phase 1. No service sandbox test can pass until signing is correct.
- **SND-* requires PAY-07:** sends and payments are server-side aliases with an identical `Payment` response. Build the Payment type and an internal "payout resource at base path X" implementation once, then expose `Payments` (generic request) and `Sends` (Africa request) as thin facades. SND jobs then become small.
- **The receives list (RCV-06) is not a copy of the payments list:** different path (`/receives/`) and different envelope key (`collections`). Separate tests prevent copy-paste bugs.
- **CTX-01 sandbox testing requires VLT-01 plus a funded vault.** Funding a sandbox vault is undocumented, so the CTX-01 sandbox test may only be able to assert `created → failed` (balance check) unless YC support funds it. Flag for phase research.
- **CTX-01 EXTERNAL conflicts with the scope boundary:** it needs the out-of-scope travel-rule callback config. Ship the request shape and validation, but run sandbox tests with INTERNAL.
- **WHK-05 must precede DIF-01:** the handler only wraps verify and parse. Keep `Verify` usable standalone for users with their own routers.
- **DIF-03 enhances the list features** but must wait until offset semantics (`startAt` 0- vs 1-based, see the list guide) are verified in the sandbox.
- **FEE-01 and WHK-02/03 depend on explicit-false serialization** (`directSettlement: false`, `active: false`). This is a design decision for request structs (pointer or non-omitempty bools) and should be settled in foundations.

---

## MVP Definition

### Launch With (v0.x, per PROJECT.md seven sections)

- [ ] F-SIGN, F-HOST, F-MONEY, F-TIME, F-ERR, F-PATH, F-ENUMS: nothing works without them
- [ ] REF-01..06: payouts and collections depend on rails, networks, rates and balances
- [ ] PAY-01..07: Payments section
- [ ] SND-01..04: Sends (Africa) section
- [ ] RCV-01..06: Receives (Africa) section
- [ ] FEE-01: Fees section
- [ ] WHK-01..07: webhook management plus verify/parse (PROJECT decision: both)
- [ ] VLT-01..05: Vaults section
- [ ] CTX-01..04: Transactions section (EXTERNAL tested offline only)
- [ ] QA-01..03: sandbox tests, docs, redaction
- [ ] DIF-01 (webhook http.Handler with multi-key lookup): small, and the multi-key rule makes it near table stakes
- [ ] DIF-02 (`IsTerminal`): small, prevents bugs in every consumer
- [ ] DIF-05 (sandbox constants): small, and the SDK's own QA-01 uses it

### Add After Validation (v0.x+1)

- [ ] DIF-03 iterators: once offset/cursor semantics are confirmed in the sandbox
- [ ] DIF-06 webhook test helpers: when users ask to test handlers
- [ ] DIF-07 recovery recipe helper: after observing real timeout behaviour
- [ ] DIF-08 `Raw` on resources: if users hit missing fields
- [ ] DIF-09 Africa corridor validation: after collecting real sandbox 400 messages for each rule
- [ ] `POST /business/api/quote`, `/business/details/bank` (account resolution): high value for payouts but out of scope

### Future Consideration (later milestones)

- [ ] Travel-rule `/business/callback-config` plus a travel-rule callback handler (unblocks EXTERNAL custody sends)
- [ ] `/business/collections` aliases, settlements, crypto conversions, sub-wallets, virtual accounts, RFQ, conversions, recon: already out of scope in PROJECT.md
- [ ] Asia / LatAm / USD request variants (`recipient.alias`, `purposeOfRemittance` rules, PIX, COP identification)

---

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| F-SIGN / F-HOST / F-PATH / F-ERR | HIGH | MEDIUM | P1 |
| F-MONEY / F-TIME / F-ENUMS | HIGH | MEDIUM | P1 |
| REF-01..06 | HIGH | LOW | P1 |
| PAY-01..07 | HIGH | MEDIUM | P1 |
| SND-01..04 | HIGH | LOW (after PAY) | P1 |
| RCV-01..06 | HIGH | MEDIUM | P1 |
| FEE-01 | MEDIUM | LOW | P1 |
| WHK-01..04 | MEDIUM | LOW | P1 |
| WHK-05..07 | HIGH | LOW-MEDIUM | P1 |
| VLT-01..05 | MEDIUM | LOW | P1 |
| CTX-01..04 | MEDIUM | LOW-MEDIUM | P1 |
| QA-01..03 | HIGH | MEDIUM | P1 |
| DIF-01 webhook handler | HIGH | MEDIUM | P1 |
| DIF-02 IsTerminal | MEDIUM | LOW | P1 |
| DIF-05 sandbox constants | MEDIUM | LOW | P1 |
| DIF-03 iterators | MEDIUM | MEDIUM | P2 |
| DIF-06 webhook test helpers | MEDIUM | LOW | P2 |
| DIF-07 recovery helper/recipe | HIGH | LOW | P2 |
| DIF-08 raw access | LOW | LOW | P2 |
| DIF-09 corridor validation | MEDIUM | MEDIUM | P3 |
| DIF-04 CreateAndAccept | LOW | LOW | P3 |

**Priority key:**
- P1: Must have for the v0.x release
- P2: Should have, add when possible
- P3: Nice to have, future consideration

---

## Competitor Feature Analysis

There is no official or community YellowCard SDK (web search found none, and YC's docs only have per-language snippets in recipes). The useful comparisons are YC's own recipe snippets, which are what integrators copy today, and mature Go payment SDKs.

| Feature | YC docs recipe snippets (Node/Python/Go) | stripe-go (reference Go payments SDK) | Our Approach |
|---------|------------------------------------------|---------------------------------------|--------------|
| Request signing | Hand-rolled per snippet. The Go snippet hashes `json.Marshal(body)` separately from the bytes sent, and the Python snippet skips the body hash for 1-key bodies and signs the wrong path on DELETE | N/A (bearer token) | Sign the exact bytes sent, pinned by a test vector (F-SIGN) |
| Webhook verification | Node sample re-stringifies parsed JSON and only logs on mismatch | `webhook.ConstructEvent(payload, header, secret)` over raw bytes, constant-time, with tolerance window | `webhook.Verify` over raw bytes plus `Handler` with multi-key lookup. No fake timestamp window, because YC signs none |
| Idempotency | `uuid()` per request, no recovery story | `Params.IdempotencyKey`, automatic retries | Required `SequenceID`, `GetBySequenceID` recovery recipe, no auto-retry |
| Pagination | None shown | `ListIter` / auto-paging | Plain list methods now, `iter.Seq2` iterators in P2 |
| Typed enums | Strings | String-typed constants, open set | String-typed constants, open set |
| Error typing | Prints status | `*stripe.Error` with `Code`, `Type` | `*APIError` with `Code` plus helpers for YC's wrong-state and expired codes |
| Test helpers | Sandbox magic numbers in a docs page | `stripe-mock`, test cards/tokens as constants | `sandbox` constants package plus `webhooktest` signing helpers |

---

## Open Questions to Verify in the Sandbox (phase research flags)

1. Is the query string part of the signed `path`? (The guides sign without it, while the current SDK includes it.)
2. Does `POST /business/send` / `/payments` accept `channelType`-only requests in the Africa sandbox, or does it still need `channelId`?
3. Is webhook `state` case-sensitive (`RECEIVE.COMPLETE` vs `receive.complete`)? What does `DELETE /business/webhooks/{id}` return?
4. Is `startAt` 0-based (spec: "offset, min 0") or does page 2 start at `perPage+1` (list guide)?
5. How is a sandbox custody vault funded? Is the sandbox fiat balance pre-funded, or will sandbox payouts park in `pending_liquidity`?
6. Do accept/deny on an already-expired resource return 400 `PaymentExpired` for receives too, or a different code?
7. Exact 404 code for receives (`CollectionNotFoundError` vs `NotFoundError`). Helpers should key on HTTP status to be safe.
8. Webhook `executedAt` type on SEND/RECEIVE events in the sandbox (ISO per the guide, but VIBAN uses ms).

## Sources

- YellowCard OpenAPI spec "Yellowcard B2B Payments API (reference)" and "(Africa) (reference)", retrieved via `https://docs.yellowcard.engineering/mcp` (`list-endpoints`, `get-endpoint`) for all 43 in-scope operations (MEDIUM, official vendor spec, not sandbox-verified)
- Guides via the same MCP `fetch`: [Webhooks](https://docs.yellowcard.engineering/docs/webhooks-api), [Working with webhooks recipe](https://docs.yellowcard.engineering/recipes/working-with-webhooks), [Virtual-account webhooks / signing key selection](https://docs.yellowcard.engineering/docs/webhooks), [Events](https://docs.yellowcard.engineering/docs/events-api), [Sandbox Testing](https://docs.yellowcard.engineering/docs/sandbox-testing-api), [Errors](https://docs.yellowcard.engineering/docs/errors-api), [Send and Receive Error Codes](https://docs.yellowcard.engineering/docs/error-codes), [Environments](https://docs.yellowcard.engineering/docs/environments-api), [Integration Security Guide](https://docs.yellowcard.engineering/docs/integration-security-guide), [Cancellation & Refunds](https://docs.yellowcard.engineering/docs/cancellation-refunds-collection-requests), [Making a Receive](https://docs.yellowcard.engineering/docs/making-a-collection), [List Receive](https://docs.yellowcard.engineering/docs/list-collections-guide-api), [Transaction Limits](https://docs.yellowcard.engineering/docs/api-transaction-limits), [Wallet Infrastructure Guide](https://docs.yellowcard.engineering/docs/wallet-infrastructure-guide), [Travel rule for custody sends](https://docs.yellowcard.engineering/docs/travel-rule-for-custody-sends), [The travel rule webhook](https://docs.yellowcard.engineering/docs/the-travel-rule-webhook), [Submit your first Send Request](https://docs.yellowcard.engineering/recipes/submit-your-first-payment-request), [Submit your first Custody Send](https://docs.yellowcard.engineering/recipes/submit-your-first-custody-send), [Initiate Sends](https://docs.yellowcard.engineering/docs/initiating-sends) (MEDIUM)
- Web search for existing YellowCard SDKs (none found): [docs.yellowcard.engineering](https://docs.yellowcard.engineering/docs), [YellowCard API suite](https://www.yellowcard.io/api-suite) (LOW)
- stripe-go conventions (webhook.ConstructEvent, list iterators, idempotency keys): from training knowledge, not re-fetched (LOW, used only for the competitor comparison)
- Project context: `.planning/PROJECT.md`, `.planning/codebase/INTEGRATIONS.md`, `.planning/codebase/CONCERNS.md` (headings)

---
*Feature research for: Go SDK for the YellowCard B2B Payments API*
*Researched: 2026-11-28*
