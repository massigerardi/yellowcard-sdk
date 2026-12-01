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
- `examples/sends`, a runnable sandbox example that submits an Africa send, looks it up by sequence ID and accepts it.
- `sends.Service.List` lists sends (`GET /business/sends/`, decoding the `payments` envelope) with the same `payments.ListParams` as `payments.Service.List`; it never calls the custody `GET /business/sends/{id}`.
- `shared.ShouldLookUpBeforeResubmit` reports whether a failed create (`Payments.Submit`, `Sends.Submit`, `Receives.Submit`) may have reached the server, with the `shared.UnreadableResponseError` marker for a 2xx or 5xx whose body could not be read or decoded, and the README "Recovering after a failed create" recipe: look the resource up by sequence ID before resubmitting with the same `sequenceId`. The SDK never retries.
- `Client.Fees` (`fees.Service`) for the Fees docs section, and `Fees.GetConfig` gets the transaction fee config (`POST /business/fees/get-config`) with `fees.ConfigGetParams` (`txType` as the open-set `fees.TransactionType` with `TransactionTypeSend` and `TransactionTypeReceive`, `country`, `currency`, `channelType` and `directSettlement`, all required and checked locally with `*ValidationError`), decoding `fees.Config` with its service-fee and partner-fee `fees.Schedule` and their `fees.Tier` bands as `Amount`; `directSettlement` is sent even when false.
- `Fees.GetQuote` gets an API quote (`POST /business/api/quote`) with `fees.QuoteGetParams` (`currency`, `coin`, `network`, `channelId` and `transactionType` required and checked locally with `*ValidationError`; optional `localAmount` and `cryptoAmount` sent only when set) and the open-set `fees.QuoteTransactionType` (`QuoteTransactionTypeBuy`, `QuoteTransactionTypeSell`), decoding `fees.Quote` with the quoted amounts, rate, fees and limits as `Amount`. The API needs `cryptoAmount` for a Sell and `localAmount` for a Buy (CD-50).
- `Fees.ResolveBankAccount` resolves a bank account to its account holder (`POST /business/details/bank`) with `fees.BankAccountResolveParams` (`accountNumber` and `networkId` required and checked locally with `*ValidationError`; optional `accountName` and `accountBank` sent only when set), decoding `fees.BankAccount` with `accountNumber`, `accountName` and `accountBank`.
- `examples/fees`, a runnable read-only sandbox example that gets the fee config, a quote and a bank account resolution.
- `webhooks.VerifyWebhookSignature` verifies an incoming webhook delivery: the standard-base64 HMAC-SHA256 of the raw body bytes, keyed with the API secret, compared in constant time with the `X-YC-Signature` header value (CD-12, pending a captured sandbox delivery). A mismatch, including an empty header, returns the sentinel `webhooks.ErrInvalidSignature`; an empty secret returns a different error.
- `webhooks.ParseWebhookEvent` parses a verified delivery body into a `webhooks.WebhookEvent` (`ID`, `SequenceID`, `Status`, `APIKey`, `Event`, `ErrorCode`, `ExecutedAt` and the full payload in `Raw`). Unknown fields and custody payloads decode without error, and `ExecutedAt` accepts an ISO-8601 string or Unix milliseconds.
- `shared.EventType` constants for webhook events: 11 `SEND.*`, 16 `RECEIVE.*` and 4 `CUSTODY.*` (`EventTypeSendComplete`, `EventTypeReceiveFailed`, `EventTypeCustodyComplete`, ...), deprecated `PAYMENT.*` and `COLLECTION.*` constants that mirror the SEND and RECEIVE ones (`EventTypePaymentComplete`, `EventTypeCollectionFailed`, ...), and the `IsSend`, `IsReceive` and `IsCustody` methods, which match the exact `SEND.`, `RECEIVE.` and `CUSTODY.` prefixes and not the legacy names (CD-52).
- `webhooks.WebhookHandler` returns an `http.Handler` for webhook deliveries: it reads at most 1 MiB, looks up the secret for the payload's `apiKey` with a `webhooks.SecretLookup` (so several API keys work; it gets the request context and can return an error), verifies the `X-YC-Signature` header over the exact body bytes, parses the event and calls the caller's function with the request context. It responds `200` on success, `401` when the body is not a JSON object, the key is unknown or the signature does not match, `413` for a body over 1 MiB, `400` when the body cannot be read or parsed, and `500` when the lookup or the function returns an error so that YellowCard can retry, or when either one is `nil`. `webhooks.StaticSecret` builds a `SecretLookup` for one key.
- `webhooks/webhooktest` package for testing your own webhook handlers: `webhooktest.Sign` returns the `X-YC-Signature` value for a body (CD-12), `webhooktest.Event` builds a delivery payload whose `Body` method encodes it, and `webhooktest.NewRequest` returns a signed `POST` request for it, failing the test when the body cannot be encoded.
- `Client.Webhooks` (`webhooks.Service`) and `Webhooks.List`, which lists registered webhooks (`GET /business/webhooks/`, decoding the `webhooks` envelope) as `webhooks.Registration` values with ISO `createdAt`/`updatedAt` as `Timestamp`.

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
- The SDK is split into one package per docs section (breaking). The root `yellowcard` package keeps only `Client`, `New`, `Client.Do`, the options and `DefaultBaseURL`/`SandboxBaseURL`; the `Client` field names are unchanged. The transport and payout core are internal. Behaviour, paths, signing and JSON shapes are unchanged.
- Shared types moved to `shared` (breaking): `yellowcard.APIError` → `shared.APIError`, `yellowcard.ValidationError` → `shared.ValidationError`, `yellowcard.IsUnauthorized` → `shared.IsUnauthorized`, `yellowcard.IsForbidden` → `shared.IsForbidden`, `yellowcard.IsNotFound` → `shared.IsNotFound`, `yellowcard.IsValidation` → `shared.IsValidation`, `yellowcard.IsInvalidState` → `shared.IsInvalidState`, `yellowcard.IsExpired` → `shared.IsExpired`, `yellowcard.Amount` → `shared.Amount`, `yellowcard.Timestamp` → `shared.Timestamp`, `yellowcard.Status` → `shared.Status`, `yellowcard.EventType` → `shared.EventType`, `yellowcard.ChannelType` → `shared.ChannelType`, `yellowcard.CustomerType` → `shared.CustomerType`, `yellowcard.AccountType` → `shared.AccountType`, `yellowcard.DateField` → `shared.DateField`, `yellowcard.SortOrder` → `shared.SortOrder` (each with its constants, such as `yellowcard.StatusComplete` → `shared.StatusComplete`), `yellowcard.CustomerDetails` → `shared.CustomerDetails`, `yellowcard.FiatAccount` → `shared.FiatAccount`, `yellowcard.FiatMetaData` → `shared.FiatMetaData`, `yellowcard.Payment` → `shared.Payment` and `yellowcard.PaymentSettlementInfo` → `shared.PaymentSettlementInfo`.
- Reference Data moved to `referencedata` (breaking): `yellowcard.ReferenceDataService` → `referencedata.Service`, and `Rate`, `RateListParams`, `Channel`, `ChannelListParams`, `RampType`, `ChannelStatus`, `SettlementType`, `CryptoChannel`, `CryptoChannelNetwork`, `CountryConfig`, `CountryConfigGetParams`, `CountryConfigStatus`, `Network`, `NetworkCode`, `NetworkListParams`, `AccountNumberType`, `NetworkStatus`, `AccountBalance` and `CurrencyType` (with their constants) keep their names, so `yellowcard.RateListParams` → `referencedata.RateListParams`.
- Receives moved to `receives` (breaking): `yellowcard.ReceivesService` → `receives.Service`, `yellowcard.ReceiveSubmitParams` → `receives.SubmitParams`, `yellowcard.ReceiveRecipient` → `receives.Recipient`, `yellowcard.ReceiveSource` → `receives.Source`, `yellowcard.ReceiveListParams` → `receives.ListParams`, `yellowcard.ReceiveSettlementInfo` → `receives.SettlementInfo`, `yellowcard.Collection` → `receives.Collection`, `yellowcard.CollectionBankInfo` → `receives.CollectionBankInfo` and `yellowcard.CollectionTravelRuleData` → `receives.CollectionTravelRuleData`.
- Payments moved to `payments` (breaking): `yellowcard.PaymentsService` → `payments.Service`, `yellowcard.PaymentSubmitParams` → `payments.SubmitParams`, `yellowcard.PaymentSender` → `payments.Sender`, `yellowcard.PaymentDestination` → `payments.Destination` and `yellowcard.PaymentListParams` → `payments.ListParams`.
- Sends moved to `sends` (breaking): `yellowcard.SendsService` → `sends.Service`, whose `Submit` takes `payments.SubmitParams`.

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
