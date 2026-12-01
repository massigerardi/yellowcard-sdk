# Changelog

All notable changes to this project are documented in this file. The format is based on [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `Client.Do` sends a signed request to any endpoint, with the path checked before any request is built.
- `Amount` and `Timestamp` types for money and time fields.
- `Status`, `EventType`, `ChannelType`, `CustomerType` and `AccountType` open-set enums with type-prefixed constants.
- `IsForbidden`, `IsValidation`, `IsInvalidState` and `IsExpired` predicates and the `ValidationError` type.
- `RawBody`, `Method` and `Path` fields on `APIError`.
- Credential redaction in `fmt` and `slog` output of `Client`.
- `docs/GAP-REPORT.md` and `docs/CONTRACT-DECISIONS.md`.
- `ReferenceData` service with `ListRates` and `RateListParams` (optional `currency` and `locale`).
- `ReferenceData.ListChannels` and `ChannelListParams` (optional `country`).
- `RampType`, `ChannelStatus` and `SettlementType` open-set enums for payment channels.
- `ReferenceData.ListCryptoChannels` lists crypto channels (`GET /business/channels/crypto`) as `CryptoChannel` values, with `Networks` keyed by network name and buy/sell limits per local currency as `Amount`.
- `ReferenceData.GetCountryConfig` gets the per-country payment config (`GET /business/country/config`) as a `CountryConfig` with `Amount` limits and the `CountryConfigStatus` enum; both `country` and `currency` in `CountryConfigGetParams` are required and checked locally with `*ValidationError`.
- `examples/referencedata`, a runnable sandbox example of every Reference Data method that loads credentials from `.env.test`.
- `sandbox` package (`github.com/ambulando/yellowcard-sdk/sandbox`) with YellowCard's documented sandbox-only magic values: success and failure bank accounts, momo numbers per country calling code, crypto addresses per network, and crypto-receive and refund name markers.
- `Client.Receives` (`ReceivesService`) for the Receives docs section, and the `Collection` response type with every documented receive field (`CustomerDetails`, `FiatAccount`, `CollectionBankInfo`, `CollectionTravelRuleData`, `FiatMetaData`, `ReceiveSettlementInfo`).
- `ReceivesService.Submit` submits a receive (`POST /business/receive`) with the Africa request shape `ReceiveSubmitParams` (with `ReceiveRecipient` and `ReceiveSource`); the public `ReceiveSubmitParams.Validate` checks required fields, the request enums, amount xor localAmount, the momo source, `redirectUrl` and `settlementInfo` locally, and Submit sends nothing when it fails.
- `ReceivesService.Get` and `ReceivesService.GetBySequenceID` get a receive by ID (`GET /business/receive/{id}`) or by sequence ID (`GET /business/receive/sequence-id/{id}`), with no `/v2` prefix; a 404 matches `IsNotFound`.
- `ReceivesService.Accept` and `ReceivesService.Deny` accept or deny a receive awaiting approval (`POST /business/receive/{id}/accept|deny`) with a bodyless POST, returning the updated `Collection`.
- `ReceivesService.Cancel` and `ReceivesService.Refund` cancel or refund a receive (`POST /business/receive/{id}/cancel|refund`) with a bodyless POST and return the updated `Collection`; a receive in the wrong state gives an error for which `IsInvalidState` is true.
- `ReceivesService.List` lists receives (`GET /business/receives/`, decoding the `collections` envelope) with `ReceiveListParams` date, paging and sort filters and the `DateField` and `SortOrder` open-set enums; only the filters the caller sets are sent.
- `examples/receives`, a runnable sandbox example that validates, submits, gets and accepts a receive.
- `Client.Payments` (`PaymentsService`) and `Client.Sends` (`SendsService`) for payouts under `/business/payments` and `/business/send`, sharing one implementation, and the `Payment` response type with every documented payout field (`PaymentSettlementInfo`; `Sender`, `Destination` and `MetaData` use the `CustomerDetails`, `FiatAccount` and `FiatMetaData` types that `Collection` also uses).
- `PaymentsService.Submit` submits a payout (`POST /business/payments`) with the Africa request shape `PaymentSubmitParams` (with `PaymentSender` and `PaymentDestination`); the public `PaymentSubmitParams.Validate` checks the spec's required fields, amount xor localAmount, the `channelType`, `destination.accountType` and `customerType` request enums and YellowCard's confirmed destination and sender rules locally, and Submit sends nothing when it fails.
- `PaymentsService.Get` and `PaymentsService.GetBySequenceID` get a payment by ID (`GET /business/payments/{id}`) or by sequence ID (`GET /business/payments/sequence-id/{id}`), with no `/v2` prefix; a 404 matches `IsNotFound`.
- `PaymentsService.List` lists payments (`GET /business/payments/`, decoding the `payments` envelope) with `PaymentListParams` date, paging and sort filters, reusing the `DateField` and `SortOrder` enums; only the filters the caller sets are sent.
- `PaymentsService.FailPendingLiquidity` fails a payout stuck in `pending_liquidity` or `pending_provider` (`POST /business/payments/{id}/fail-pending-liquidity`) with a bodyless POST and returns the updated `Payment`; a payout in another state gives an error for which `IsInvalidState` is true.
- `PaymentsService.Accept` and `PaymentsService.Deny` accept or deny a payout awaiting approval (`POST /business/payments/{id}/accept|deny`) with a bodyless POST, returning the updated `Payment`.
- `SendsService.Submit` submits an Africa send (`POST /business/send`) with the same `PaymentSubmitParams` and validation as `PaymentsService.Submit`, returning the created `Payment`; nothing is sent when validation fails.
- `SendsService.Accept`, `SendsService.Deny` and `SendsService.FailPendingLiquidity` accept, deny or fail a send (`POST /business/send/{id}/accept|deny|fail-pending-liquidity`) with a bodyless POST, returning the updated `Payment`. A send in the wrong state gives an error for which `IsInvalidState` is true.
- `SendsService.Get` and `SendsService.GetBySequenceID` get a send by ID (`GET /business/send/{id}`) or by sequence ID (`GET /business/send/sequence-id/{id}`), with no `/v2` prefix; a 404 matches `IsNotFound`.
- `examples/payments`, a runnable sandbox example that validates, submits, gets and accepts a payment.

### Changed

- `New` now returns `(*Client, error)` and validates the base URL (breaking).
- The module requires Go 1.26 and depends on `shopspring/decimal` v1.6.0.
- Requests send a `User-Agent`, never follow redirects, cap response bodies at 10 MiB and time out after 30s by default.
- `IsNotFound` and the other predicates now match wrapped errors.
- `Client.Rates`/`RatesService.List` replaced by `Client.ReferenceData.ListRates` (breaking). `Rate.Buy`/`Sell` are `Amount`, `Rate.UpdatedAt` is `Timestamp` (Unix ms), `RateId` is renamed `RateID`, and `currency` is no longer required.
- `Client.Networks.Channels` replaced by `Client.ReferenceData.ListChannels` (breaking).
- `Channel` now decodes every documented field of `GET /business/channels` (vendor, ramp type, channel type, fees and limits as `Amount`, settlement, statuses, Unix-ms timestamps); `Name` and `Type` were removed (breaking).
- `Client.Networks`/`NetworksService.List` replaced by `Client.ReferenceData.ListNetworks` and `NetworkListParams` (optional `country` and `channelId`); it decodes the `networks` envelope, and `Network` now carries every documented field with `Timestamp` times, `ID`/`ChannelIDs` naming and the new `NetworkStatus` and `AccountNumberType` enums (breaking).
- `Client.Accounts`/`AccountsService.List` replaced by `Client.ReferenceData.ListAccountBalances` (breaking); `Account` is renamed `AccountBalance`, `Available` is `Amount` instead of `float64`, and `CurrencyType` is the new open-set `CurrencyType` enum (`fiat`, `crypto`, `stock`).
- Receives moved from `Client.Payments` to `Client.Receives` (`ReceivesService`) and decode into `Collection`; `Client.Payments` now covers payouts and returns `Payment` (breaking).

### Fixed

- Request signing covers the exact path and body sent: the query is excluded, the body hash is added only for POST or PUT with a body, and the timestamp is millisecond UTC.
- The sandbox host is `sandbox.api.yellowcard.io`.
- The receive sequence-id and list paths match the spec.
- Path segments and queries are escaped.
- `APIError.StatusCode` always comes from the HTTP response.
- `%s` and `%q` output of the services no longer prints the API key or secret key.

### Removed

- The bare constants `Retail`, `Institution`, `Bank` and `Momo` (use `CustomerTypeRetail`, `CustomerTypeInstitution`, `ChannelTypeBank` and `ChannelTypeMomo`).
- `Payment`, `Recipient`, `Source`, `ReceivePaymentRequest`, `ReceiveQuery`, `SortRangeBy`, `OrderBy` and the bare constants `CreatedAt`, `UpdatedAt`, `Desc` and `Asc` (breaking).
