# YellowCard Support Confirmations

Rules confirmed by YellowCard engineering in the sandbox support channel (12 and 13 October 2026), where the published spec is silent or only describes them in field descriptions. Sanitized summary: technical rules only. The original exchange is held in the maintainer's private notes.

Confidence: vendor-confirmed. Where a rule was also observed in the sandbox, the evidence is `.planning/phases/04-payments-sends/04-SANDBOX-PROBE.md`.

## Send (payout) — `destination`

- **Base required fields:** `accountNumber`, `accountType`, `accountName`, `networkId`.
  - Sandbox: omitting `networkId` returns `400 InvalidRequestBody` (`missing required properties (["networkId"])`).
- **Africa bank payouts** also carry `country` and `accountBank`. For Africa, Nigeria included, there are **no further required destination fields**.
- The confirmed Africa shape derives values from a network returned by `GET /business/networks`:
  - `accountType` = the network's `accountNumberType`
  - `country` = the network's `country`
  - `networkId` = the network's `id`
  - `accountBank` = the network's `code`
- Other regions have their own extras (for example USD/EUR sends need `businessName` and `documentReferenceNumber`). Those regions are out of scope (CD-28 / NXT-09).

## Send — `sender` (KYC by `customerType`)

- **`retail`:** full KYC: `name`, `country`, `phone`, `address`, `dob`, `email`, `idType`, `idNumber`.
  - Sandbox: a request without `dob` returns `400 PaymentValidationError` (`missing dob in sender`).
  - A request with `customerType` unset was treated as retail.
- **`institution`:** only `businessId`, `businessName`, `email`. `businessId` and `businessName` are not required for retail.
- **Nigeria:** `idType` and `additionalIdType` are mandatory. For a retail Nigerian sender, `additionalIdType` can only be `BVN` (passport is not valid). The sandbox accepted `PASSPORT`, so this rule is enforced in production only, or later.
- The sender country must not be on YellowCard's unsupported-countries list.

## Receive (collection)

- **`source`:** same four base fields for every country: `accountName`, `accountNumber`, `accountType` (`bank` | `momo`), `networkId`. There are no corridor extras.
  - Note: the RCV-02 sandbox run accepted an NG **bank** receive without `networkId`. Current SDK validation requires it only for momo (Phase 3).
- **`recipient`:** same KYC rules as the send `sender` (retail full KYC, institution `businessId` / `businessName` / `email`). For Nigeria, `idType` and `additionalIdType` are required.
- The recipient is the person initiating the receive. Their KYC must match the rail's country.

## General

- Supply either `amount` (USD) or `localAmount`. When `channelId` is omitted, the channel is resolved from `country` + `currency` + `channelType`.
- Without `forceAccept`, a payout starts in `pending_approval` and must be accepted.
- Amount limits: most corridors reject amounts above about 10,000 USD. Above 50,000 USD goes through the OTC desk.
- **Custody sends** (`POST /business/sends`, a later phase):
  - An undocumented `endUserId` (UUID) is mandatory.
  - A crypto deposit to the returned `settlementInfo.walletAddress` must arrive within 3 hours or the transaction expires.
  - A newer `senderDetails` object (`firstName`, `lastName` and `country` required; `dob`, `idNumber` and `idType` optional) is required for `EXTERNAL` and `USD_BALANCE` destinations and not for `INTERNAL`. It replaces the travel-rule callback for originator details. `travelRuleData` describes the beneficiary.

## Production integration observations

These come from an existing production TypeScript integration by the same maintainer. They are field experience, not vendor statements. Rank them below the vendor confirmations above when the two disagree.

- **Lookup lag:** a `GET .../sequence-id/{id}` straight after a create can miss (read-after-write lag), so one miss does not prove the payout doesn't exist. Not reproduced in the sandbox probe.
- **`expiresAt`:** on create, `expiresAt` is a 600-second window to accept. After accept it extends to about 2 hours. `settlementInfo.expiresAt` is the authoritative one for direct-settlement flows.
- **Statuses arrive out of order** around settlement. A direct-settlement receive moves to `settlement_pending` / `settlement_processing` after `complete`. On sends, `pending_settlement` comes before `complete`. Statuses seen in practice include `pending_confirmation`. Treat status as an open set and don't assume monotonic order.
- **`apiKey`:** payout responses include an `apiKey` field that the spec doesn't document. Never model it, and never log raw responses.
- **Non-YellowCard error bodies:** an unknown route returns an AWS-style 403 whose body isn't YellowCard's `{code, message}`.
- **Amounts:** crypto amounts come back as JSON floats with float artifacts (for example `3.9016285699999997`). Decode with a decimal type, never `float64`.
- **List paths:** `/business/sends` and `/business/receives` also work without the trailing slash. The SDK keeps the documented form (CD-17).
- **Retail sender:** the production integration checks only `name`, `country`, `address`, `dob`, `idNumber` and `idType` on a retail sender, and `businessId` and `businessName` on an institution. The vendor-confirmed set above also lists `phone` and `email`. That integration's checks are its own; the vendor statement takes precedence.
- **Nigeria:** a retail Nigerian sender needs `additionalIdNumber` together with `additionalIdType` (EXT-05).
- **Direct-settlement sends:** YellowCard replaces the request's `settlementInfo.walletAddress` with its own per-send deposit address, so pay the returned address and amount. Without `refundAddress` there is no automatic refund. These sends are outside the Phase 4 Africa request shape.
