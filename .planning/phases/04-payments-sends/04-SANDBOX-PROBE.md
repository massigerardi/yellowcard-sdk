# Phase 4: Sandbox Probe Results

**Run:** 2026-11-30, three runs between 16:19Z and 16:23Z, plus a lookup-only run at 16:51Z, by the user (D-12). Agents did not handle credentials.
**Probe:** a throwaway program using `Client.Do` (not committed). It printed only IDs, statuses, error codes, counts and timestamps.
**Status:** observed fact. The researcher and planner treat these as sandbox behaviour, which overrides the spec where they differ.

## Request used (final, successful run)

`POST /business/payments` and `POST /business/send`, identical bodies:

- `channelType: bank`, `country: NG`, `currency: NGN`, `localAmount: 16000`, `reason: bills`
- `customerType: retail`, `customerUID` set
- `sender`: `name`, `country`, `phone`, `email`, `address`, `dob` (`05/14/1990`), `idType` (`BVN`), `idNumber`, `additionalIdType` (`PASSPORT`), `additionalIdNumber`
- `destination`: `accountType: bank`, `accountName`, `accountNumber` = `sandbox.SuccessBankAccount` (`1111111111`), `accountBank`, `networkId` = an active NG bank network from `ReferenceData.ListNetworks(country NG)` with `accountNumberType` `bank` (Stanbic IBTC in this run)

## Findings

### Funding
- `GET /business/account`: the USD balance is about 70,874 (funded). Every local-currency balance (NGN, KES, ZAR, ...) is 0. NGN payouts still complete, so payouts draw on the USD balance.

### Fields the server requires that the spec's `required` lists do not
1. **`destination.networkId`**: without it, both routes return `400 InvalidRequestBody` with the message `object has missing required properties (["networkId"])`. This is the server's own schema validation. The spec's `destination` has no `required` list, and the Africa send example for NG bank omits `networkId`.
2. **Retail sender KYC**: with `networkId` added but `customerType` unset and only `name`, `country`, `phone` and `email` on `sender`, both routes return `400 PaymentValidationError` with the message `missing dob in sender`. The spec documents `dob`, `idType` and `idNumber` as "Required when `customerType` is `retail`" (description only). A request without `customerType` was treated as retail. The full retail set above, including the NG additional ID, was accepted.

### Status flow (both routes, identical)
- Submit returns `status=created`. About 1 second later, `GET` shows `pending_approval` (seen on the payment via get-by-sequence-id).
- **`Accept` succeeded while the send was still `created`** (before it reached `pending_approval`).
- `Accept` returns `status=process`. Polling `GET` then showed `processing`, then `complete`, within 5 to 15 seconds.
- The payouts **never parked** in `pending_liquidity` or `pending_provider`. With a funded sandbox and the success account, the D-10 success path (fail a parked payout) is not reachable, so that test will take its `t.Skip` branch.
- `Deny` on a fresh payout returns `status=denied`.

### Error codes
- **Not found:** `GET {base}/{random-uuid}` returns `404 PaymentNotFound` ("payment not found") on both `/business/payments/` and `/business/send/`. `IsNotFound` (status-based) covers it.
- **Invalid state:** `POST {base}/{id}/fail-pending-liquidity` on a `created` payout returns `400 PaymentInvalidState` ("payment is not in pending_liquidity or pending_provider state") on both routes. `IsInvalidState` covers it. This sandbox-verifies CD-15 for payouts.
- **Schema rejection:** `400 InvalidRequestBody` (a missing required property).
- **Business validation:** `400 PaymentValidationError` (missing KYC).

### Unknown sequenceId lookups (run 4, 16:51Z, lookup-only)
- `GET /business/payments/sequence-id/{unknown}` and `GET /business/send/sequence-id/{unknown}`: `404 PaymentNotFound`, message `invalid sequenceId provided`. Free-form and UUID-shaped IDs behave the same.
- `GET /business/receive/sequence-id/{unknown}`: `404 CollectionNotFoundError`, message `collection not found. invalid sequenceId provided.`
- The status-based `IsNotFound` covers every route, so callers don't need to match the message text.
- Not observed here: read-after-write lag. A production integration reports that a lookup straight after create can miss (see `support-confirmations.md`). The lookup right after create in run 3 succeeded.

### Lists (no dates sent)
- `GET /business/payments/` returned `count=2` (the two payments created seconds earlier), in a `payments` envelope.
- `GET /business/sends/` returned `count=4`: the two sends **and the two payments**, with the oldest `createdAt` equal to the first payment's. **The sends list and the payments list read the same underlying payout collection.** The probe ran the payments list before any send existed, so whether the payments list also includes sends was not observed directly.
- Payouts created minutes earlier appear without dates. This is consistent with the documented 24-hour default window, but the boundary itself was not probed.

## Not observed
- The `fail-pending-liquidity` success path (no payout parked).
- The 24-hour list boundary, and the effect of sending only one date.
- `PaymentExpired` and the 5 to 10 minute expiry window. The probe accepted within seconds.
