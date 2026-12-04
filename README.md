# yellowcard-sdk

Go client for the [YellowCard](https://yellowcard.io) API — a crypto exchange and payment platform serving African markets.

## Installation

```bash
go get github.com/massigerardi/yellowcard-sdk@v0.1.0
```

Requires Go 1.26 or later; see the [Go version policy](#go-version-policy).

Pin the version. The repository has an old `v1.0.0` tag from before this rewrite; if it ever reaches the Go module proxy, `go get` without a version would install it instead (see `docs/RELEASING.md`).

## Packages

The root package builds the client, and each docs section has its own package:

| Package | Holds |
|---------|-------|
| `github.com/massigerardi/yellowcard-sdk` (`yellowcard`) | `Client`, `New`, `Client.Do` and the options `WithSandbox`, `WithBaseURL` and `WithHTTPClient` |
| `.../referencedata` | Reference Data: rates, channels, crypto channels, networks, country config and account balances (`client.ReferenceData`) |
| `.../receives` | Receives: Africa collections (`client.Receives`), `SubmitParams`, `ListParams` and `Collection` |
| `.../payments` | Payouts under `/business/payments` (`client.Payments`), `SubmitParams` and `ListParams` |
| `.../sends` | Fiat sends under `/business/send` (`client.Sends`), which take `payments.SubmitParams` |
| `.../fees` | Fees: the transaction fee config, quotes and bank account resolution (`client.Fees`), `ConfigGetParams`, `TransactionType`, `Config`, `Schedule`, `Tier`, `QuoteGetParams`, `QuoteTransactionType`, `Quote`, `BankAccountResolveParams` and `BankAccount` |
| `.../webhooks` | Webhooks: webhook registrations (`client.Webhooks`), `Service.List`, `Service.Create`, `CreateParams`, `Service.Update`, `UpdateParams`, `Service.Delete` and `Registration`, plus `WebhookHandler`, `SecretLookup`, `StaticSecret`, `VerifyWebhookSignature`, `ErrInvalidSignature`, `ParseWebhookEvent`, `WebhookEvent` and `WebhookEvent.CustodyTransaction` for incoming deliveries (deliveries need no `Client`) |
| `.../vaults` | Wallets as a Service - Vaults: custody vaults (`client.Vaults`), `Service.Create`, `Service.List`, `Service.Get`, `Service.GetConfig`, `Service.GenerateAddress`, `CreateParams`, `AddressGenerateParams`, `Vault`, `Asset` and `Address` |
| `.../transactions` | Wallets as a Service - Transactions: custody sends, their fee estimates and custody transaction listing (`client.Transactions`), `Service.CreateSend`, `Service.GetSend`, `Service.EstimateSendFee`, `Service.List`, `Service.All`, `CustodySendCreateParams`, `CustodyDestination`, `CustodySenderDetails`, `CustodySendFeeEstimateParams`, `CustodySendFee`, `CustodyTransactionListParams`, `CustodyTransactionPage` and `CustodyPagination` |
| `.../webhooks/webhooktest` | `Sign`, `Event` and `NewRequest` for testing your own webhook handlers |
| `.../shared` | Types every service uses: `APIError`, `ValidationError` and the `Is*` predicates, `ShouldLookUpBeforeResubmit` with its `UnreadableResponseError` marker, `Amount`, `Timestamp`, the enums (`Status`, `ChannelType`, `CustomerType`, `AccountType`, `DateField`, `SortOrder`, `EventType`, `CustodyStatus`, `CustodyDestinationType`), `CustomerDetails`, `FiatAccount`, `FiatMetaData`, `Payment`, `CryptoChannel`, `CryptoChannelNetwork` and `CustodyTransaction` |
| `.../sandbox` | YellowCard's documented sandbox test values |

You reach every service through the `Client` fields; import a service package
only for its request and response types, and `shared` for errors, amounts and
enums.

## Coverage

Every endpoint the SDK wraps, grouped by the section of the
[YellowCard API reference](https://docs.yellowcard.engineering/reference) that
documents it. Paths are exact, trailing slashes included.

| Docs section | Operation | Method | Path | SDK method |
|---|---|---|---|---|
| Payments API | List rates | GET | `/business/rates` | `client.ReferenceData.ListRates` |
| Payments API | List channels | GET | `/business/channels` | `client.ReferenceData.ListChannels` |
| Payments API | List crypto channels | GET | `/business/channels/crypto` | `client.ReferenceData.ListCryptoChannels` |
| Payments API | List networks | GET | `/business/networks` | `client.ReferenceData.ListNetworks` |
| Payments API | Get country config | GET | `/business/country/config` | `client.ReferenceData.GetCountryConfig` |
| Payments API | List account balances | GET | `/business/account` | `client.ReferenceData.ListAccountBalances` |
| Payments API | Get a quote | POST | `/business/api/quote` | `client.Fees.GetQuote` |
| Payments API | Resolve a bank account | POST | `/business/details/bank` | `client.Fees.ResolveBankAccount` |
| Payments API | Submit a payout | POST | `/business/payments` | `client.Payments.Submit` |
| Payments API | Get a payout | GET | `/business/payments/{id}` | `client.Payments.Get` |
| Payments API | Get a payout by sequence ID | GET | `/business/payments/sequence-id/{id}` | `client.Payments.GetBySequenceID` |
| Payments API | Accept a payout | POST | `/business/payments/{id}/accept` | `client.Payments.Accept` |
| Payments API | Deny a payout | POST | `/business/payments/{id}/deny` | `client.Payments.Deny` |
| Payments API | Fail a payout pending liquidity | POST | `/business/payments/{id}/fail-pending-liquidity` | `client.Payments.FailPendingLiquidity` |
| Payments API | List payouts | GET | `/business/payments/` | `client.Payments.List`, `client.Payments.All` |
| Sends | Submit a send (Africa) | POST | `/business/send` | `client.Sends.Submit` |
| Sends | Get a send | GET | `/business/send/{id}` | `client.Sends.Get` |
| Sends | Get a send by sequence ID | GET | `/business/send/sequence-id/{id}` | `client.Sends.GetBySequenceID` |
| Sends | Accept a send | POST | `/business/send/{id}/accept` | `client.Sends.Accept` |
| Sends | Deny a send | POST | `/business/send/{id}/deny` | `client.Sends.Deny` |
| Sends | Fail a send pending liquidity | POST | `/business/send/{id}/fail-pending-liquidity` | `client.Sends.FailPendingLiquidity` |
| Sends | List sends | GET | `/business/sends/` | `client.Sends.List`, `client.Sends.All` |
| Receives | Submit a receive (Africa) | POST | `/business/receive` | `client.Receives.Submit` |
| Receives | Get a receive | GET | `/business/receive/{id}` | `client.Receives.Get` |
| Receives | Get a receive by sequence ID | GET | `/business/receive/sequence-id/{id}` | `client.Receives.GetBySequenceID` |
| Receives | Accept a receive | POST | `/business/receive/{id}/accept` | `client.Receives.Accept` |
| Receives | Deny a receive | POST | `/business/receive/{id}/deny` | `client.Receives.Deny` |
| Receives | Cancel a receive | POST | `/business/receive/{id}/cancel` | `client.Receives.Cancel` |
| Receives | Refund a receive | POST | `/business/receive/{id}/refund` | `client.Receives.Refund` |
| Receives | List receives | GET | `/business/receives/` | `client.Receives.List`, `client.Receives.All` |
| Fees | Get the transaction fee config | POST | `/business/fees/get-config` | `client.Fees.GetConfig` |
| Webhooks | List webhooks | GET | `/business/webhooks/` | `client.Webhooks.List` |
| Webhooks | Create a webhook | POST | `/business/webhooks/` | `client.Webhooks.Create` |
| Webhooks | Update a webhook | PUT | `/business/webhooks/` | `client.Webhooks.Update` |
| Webhooks | Delete a webhook | DELETE | `/business/webhooks/{id}` | `client.Webhooks.Delete` |
| Webhooks | Receive, verify and parse a delivery | incoming | your endpoint | `webhooks.WebhookHandler`, `webhooks.VerifyWebhookSignature`, `webhooks.ParseWebhookEvent` |
| Wallets as a Service - Vaults | Create a vault | POST | `/business/vaults` | `client.Vaults.Create` |
| Wallets as a Service - Vaults | List vaults | GET | `/business/vaults` | `client.Vaults.List` |
| Wallets as a Service - Vaults | Get a vault | GET | `/business/vaults/{vaultId}` | `client.Vaults.Get` |
| Wallets as a Service - Vaults | Get the asset config | GET | `/business/vaults/config` | `client.Vaults.GetConfig` |
| Wallets as a Service - Vaults | Generate a deposit address | POST | `/business/addresses` | `client.Vaults.GenerateAddress` |
| Wallets as a Service - Transactions | Create a custody send | POST | `/business/sends` | `client.Transactions.CreateSend` |
| Wallets as a Service - Transactions | Get a custody send | GET | `/business/sends/{id}` | `client.Transactions.GetSend` |
| Wallets as a Service - Transactions | Estimate a custody send fee | POST | `/business/sends/fee` | `client.Transactions.EstimateSendFee` |
| Wallets as a Service - Transactions | List custody transactions | GET | `/business/transactions` | `client.Transactions.List`, `client.Transactions.All` |

Payouts under `/business/payments` have no page of their own in the reference;
they are documented identically to the Sends section.

Not covered in v0.x:

- Sends: the LATAM, Asia and USD submit variants.
- Receives: the Latin America submit variant.
- Wallets as a Service - Transactions: the reconciliation report, the travel
  rule config, and the callback config (both get and create or update).

[`docs/GAP-REPORT.md`](docs/GAP-REPORT.md) lists every operation with its
status. For anything not covered, `client.Do` sends a signed request to any
endpoint (see [Any endpoint](#any-endpoint)).

## Quick start

In a Go module (run `go mod init` first if you have none), add the SDK:

```bash
go get github.com/massigerardi/yellowcard-sdk@v0.1.0
```

Export your YellowCard sandbox credentials:

```bash
export YC_API_KEY='<your sandbox API key>'
export YC_SECRET_KEY='<your sandbox secret key>'
```

Save this program as `main.go`. It lists the NGN exchange rates and the active
payment channels for Ghana from the sandbox:

```go
// Command quickstart reads sandbox credentials from YC_API_KEY and
// YC_SECRET_KEY, then lists the NGN exchange rates and the active payment
// channels for Ghana from the YellowCard sandbox.
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    yellowcard "github.com/massigerardi/yellowcard-sdk"
    "github.com/massigerardi/yellowcard-sdk/referencedata"
)

func main() {
    apiKey := os.Getenv("YC_API_KEY")
    secretKey := os.Getenv("YC_SECRET_KEY")
    if apiKey == "" || secretKey == "" {
        log.Fatal("set YC_API_KEY and YC_SECRET_KEY to your sandbox credentials")
    }

    client, err := yellowcard.New(apiKey, secretKey, yellowcard.WithSandbox())
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // List exchange rates for NGN
    rates, err := client.ReferenceData.ListRates(ctx, referencedata.RateListParams{Currency: "NGN"})
    if err != nil {
        log.Fatal(err)
    }
    for _, r := range rates {
        fmt.Printf("%s: buy=%s sell=%s\n", r.Code, r.Buy, r.Sell)
    }

    // List payment channels for Ghana
    channels, err := client.ReferenceData.ListChannels(ctx, referencedata.ChannelListParams{Country: "GH"})
    if err != nil {
        log.Fatal(err)
    }
    for _, ch := range channels {
        if ch.Status != referencedata.ChannelStatusActive {
            continue
        }
        fmt.Printf("channel: %s — %s (%s)\n", ch.ID, ch.ChannelType, ch.Currency)
    }
}
```

Run it:

```bash
go run .
```

It prints one `<code>: buy=... sell=...` line per NGN rate and one line per
active Ghana channel. If either variable is empty, it exits with a message
naming both.

For production, drop `yellowcard.WithSandbox()` and use your production API
key and secret.

## Services

### Rates

Look up exchange rates. Both filters, `Currency` and `Locale`, are optional; leave them empty to list every rate.

```go
ctx := context.Background()

rates, err := client.ReferenceData.ListRates(ctx, referencedata.RateListParams{Currency: "NGN"})
for _, r := range rates {
    fmt.Printf("%s: buy=%s sell=%s\n", r.Code, r.Buy, r.Sell)
}
```

### Crypto channels

List the supported crypto assets; each channel's `Networks` map is keyed by network name, such as `TRC20`.

```go
cryptoChannels, err := client.ReferenceData.ListCryptoChannels(ctx)
for _, ch := range cryptoChannels {
    for name, network := range ch.Networks {
        fmt.Printf("%s on %s: address must match %s\n", ch.Code, name, network.AddressRegex)
    }
}
```

### Networks and channels

Discover supported networks and payment channels (mobile money, bank transfer, etc.), optionally filtered by ISO country code. The channel filter, `Country`, is optional; leave it empty to list every channel.

The network filter `ChannelID` is also optional. Network uptime varies, so filter out networks whose `Status` is `referencedata.NetworkStatusInactive`.

```go
// Supported networks
networks, err := client.ReferenceData.ListNetworks(ctx, referencedata.NetworkListParams{Country: "GH"})

// Payment channels
channels, err := client.ReferenceData.ListChannels(ctx, referencedata.ChannelListParams{Country: "GH"})
for _, ch := range channels {
    fmt.Printf("%s — %s (%s, %s)\n", ch.ID, ch.ChannelType, ch.Currency, ch.Status)
}
```

### Country config

Both `Country` and `Currency` are required, an empty value fails locally with a `*shared.ValidationError` before any request is sent, and a `ReceiveMax`/`SendMax` of 0 means unlimited.

```go
config, err := client.ReferenceData.GetCountryConfig(ctx, referencedata.CountryConfigGetParams{Country: "NG", Currency: "NGN"})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("send %s: %s to %s\n", config.Send, config.SendMin, config.SendMax)
```

### Receives

`client.Receives` covers the Receives docs section: collections (receives) in Africa. Every receive response decodes into `receives.Collection`, one type that holds every documented receive field (CD-31). Money is `shared.Amount`, times are `shared.Timestamp` and the status is `shared.Status`. Fields a response does not carry stay zero, and `SettlementInfo` is nil unless the response includes it.

Submit: `client.Receives.Submit` sends `POST /business/receive` with the Africa request shape and returns the created `receives.Collection`. `receives.SubmitParams.Validate` runs before any request, and a failure returns joined `*shared.ValidationError` values (one per field, inspect them with `errors.As`) without sending anything. Set exactly one of `Amount` (USD) and `LocalAmount` (local currency). `Validate` also enforces the Africa corridor rules the spec states (CD-58): a retail payer with `Recipient.Country` NG on a receive with `Country` NG needs `AdditionalIDType` and `AdditionalIDNumber`, a receive with `Country` ZA, or CI with `ChannelType` momo, needs `RedirectURL`, and a momo `Source.AccountNumber` needs a leading `+`. `SequenceID` is your idempotency key: the SDK never generates it and never retries, so after a timeout or a 5xx, look the receive up by sequence ID before you resubmit.

```go
collection, err := client.Receives.Submit(ctx, receives.SubmitParams{
    SequenceID:   "order-1042", // your idempotency key
    ChannelType:  shared.ChannelTypeBank,
    Country:      "NG",
    Currency:     "NGN",
    LocalAmount:  &shared.Amount{Decimal: decimal.NewFromInt(80000)},
    CustomerType: shared.CustomerTypeRetail,
    CustomerUID:  "cust_84726",
    Recipient: receives.Recipient{
        Name: "Adaeze Okafor", Country: "NG", Phone: "+2348031234567",
        Email: "adaeze.okafor@example.com", Address: "14 Awolowo Road, Ikoyi, Lagos",
        DateOfBirth: "05/14/1990", IDType: "BVN", IDNumber: "22212345678",
        AdditionalIDType: "PASSPORT", AdditionalIDNumber: "A01234567",
    },
    Source: receives.Source{AccountType: shared.AccountTypeBank, AccountName: "Adaeze Okafor"},
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(collection.ID, collection.Status)
```

Look a receive up by its collection ID with `Get`, or by the `sequenceId` you submitted it with using `GetBySequenceID`. After a timeout or 5xx on submit, call `GetBySequenceID` before resubmitting, so you never create the receive twice (see Recovering after a failed create). A receive that does not exist returns an error for which `shared.IsNotFound` is true.

```go
collection, err := client.Receives.Get(ctx, id)
if err != nil {
    log.Fatal(err)
}
fmt.Println(collection.SequenceID, collection.Status)

collection, err = client.Receives.GetBySequenceID(ctx, "order-12345")
if shared.IsNotFound(err) {
    // not found yet: follow Recovering after a failed create before you resubmit
}
```

Accept and deny: a receive submitted without `ForceAccept` waits in `pending_approval` until you accept it. `Accept` releases it for processing, and `Deny` moves it to `denied`. Both send a POST with no body and return the updated `receives.Collection`. A receive in the wrong state returns an error for which `shared.IsInvalidState` is true.

```go
collection, err := client.Receives.Accept(ctx, id)
if err != nil {
    log.Fatal(err)
}
fmt.Println(collection.Status)

collection, err = client.Receives.Deny(ctx, id)
if shared.IsInvalidState(err) {
    // the receive is no longer awaiting approval
}
```

Cancel and refund: `Cancel` cancels a receive that is `pending` or `processing` (if the payment arrives after the cancel, YellowCard refunds it), and `Refund` refunds a `complete` receive to the payer. Both send a POST with no body and return the updated `receives.Collection`. A receive in any other state returns an error for which `shared.IsInvalidState` is true. That error is also a 400, so check `shared.IsInvalidState` before `shared.IsValidation`.

```go
collection, err := client.Receives.Cancel(ctx, id)
switch {
case shared.IsInvalidState(err):
    // the receive is no longer pending or processing
case err != nil:
    log.Fatal(err)
default:
    fmt.Println(collection.Status)
}

collection, err = client.Receives.Refund(ctx, id)
switch {
case shared.IsInvalidState(err):
    // the receive is not complete
case err != nil:
    log.Fatal(err)
default:
    fmt.Println(collection.Status)
}
```

List: `client.Receives.List` sends `GET /business/receives/` and returns the receives in the order the server sends them. The server lists the last 24 hours unless both `StartDate` and `EndDate` are set. Zero-value filters are not sent, so the server applies its own defaults (100 per page, sorted by `createdAt`, newest first).

```go
collections, err := client.Receives.List(ctx, receives.ListParams{
    StartDate: time.Now().Add(-7 * 24 * time.Hour),
    EndDate:   time.Now(),
    PerPage:   20,
    SortBy:    shared.DateFieldCreatedAt,
    OrderBy:   shared.SortOrderDesc,
})
if err != nil {
    log.Fatal(err)
}
for _, collection := range collections {
    fmt.Println(collection.ID, collection.Status, collection.CreatedAt)
}
```

`client.Receives.All` ranges over every page of the same list. It fetches each page as you range, starts at `StartAt` (a 0-based item offset), advances it by the number of receives each page returned, and stops at the first empty page or the first error, which it yields once without retrying. Receives created during a walk can shift the offsets, so set both dates to a fixed window in the past for a stable walk:

```go
end := time.Now().Add(-time.Hour)
for collection, err := range client.Receives.All(ctx, receives.ListParams{
    StartDate: end.AddDate(0, 0, -30),
    EndDate:   end,
    SortBy:    shared.DateFieldCreatedAt,
    OrderBy:   shared.SortOrderAsc,
}) {
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(collection.ID, collection.Status)
}
```

### Payments and sends

`client.Payments` covers payouts under `/business/payments`, and `client.Sends` covers the Africa payouts of the Sends docs section under `/business/send`, listed at `/business/sends/`. The spec documents both identically, so they share one implementation. Every payout response decodes into `shared.Payment`, which holds every documented field, with money as `shared.Amount`, times as `shared.Timestamp` and status as `shared.Status`. `Sender` is a `shared.CustomerDetails` and `Destination` is a `shared.FiatAccount`, the same types `receives.Collection` uses. `Payment` never carries the partner API key that some raw payout responses include, so don't log raw payout responses.

Submit: `client.Payments.Submit` sends `POST /business/payments` with the Africa request shape `payments.SubmitParams` and returns the created `shared.Payment`. `payments.SubmitParams.Validate` runs before any request, and a failure returns joined `*shared.ValidationError` values (one per field, inspect them with `errors.As`) without sending anything. Besides the spec's required fields and the rule that exactly one of `Amount` (USD) and `LocalAmount` (local currency) is set, it also enforces YellowCard's confirmed destination and sender rules: the destination needs `AccountNumber`, `AccountName` and `NetworkID`, a retail (or unset) sender needs full KYC, and an institution needs `BusinessID`, `BusinessName` and `Email`. It also enforces the Nigerian corridor rule the spec states (CD-58): a retail (or unset) sender with `Sender.Country` NG on a payout with `Country` NG needs `AdditionalIDType` and `AdditionalIDNumber`. `SequenceID` is your idempotency key: the SDK never generates it and never retries, so after a timeout or a 5xx, look the payout up by sequence ID before you resubmit. Take `NetworkID` and `AccountBank` from a network returned by `client.ReferenceData.ListNetworks`.

```go
networks, err := client.ReferenceData.ListNetworks(ctx, referencedata.NetworkListParams{Country: "NG"})
if err != nil {
    log.Fatal(err)
}
network := networks[0] // pick an active bank network

payment, err := client.Payments.Submit(ctx, payments.SubmitParams{
    SequenceID:   "payout-2051", // your idempotency key
    ChannelType:  shared.ChannelTypeBank,
    Country:      "NG",
    Currency:     "NGN",
    LocalAmount:  &shared.Amount{Decimal: decimal.NewFromInt(16000)},
    Reason:       "bills",
    CustomerType: shared.CustomerTypeRetail,
    Sender: payments.Sender{
        Name: "Adaeze Okafor", Country: "NG", Phone: "+2348031234567",
        Address: "14 Awolowo Road, Ikoyi, Lagos", DateOfBirth: "05/14/1990",
        Email: "adaeze.okafor@example.com", IDType: "PASSPORT", IDNumber: "A01234567",
        AdditionalIDType: "BVN", AdditionalIDNumber: "22212345678",
    },
    Destination: payments.Destination{
        AccountType:   shared.AccountTypeBank,
        AccountName:   "Chidi Okonkwo",
        AccountNumber: "0123456789",
        AccountBank:   network.Code.Value,
        NetworkID:     network.ID,
    },
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(payment.ID, payment.Status)
```

`client.Sends.Submit` takes the same `payments.SubmitParams`, runs the same validation and sends `POST /business/send`, the Africa payout of the Sends docs section.

Accept and deny: a payout submitted without `ForceAccept` waits for approval until you accept it, and you must accept it before its `ExpiresAt` (minutes after creation). A new payout is `created` for a moment before it reaches `pending_approval`, and `Accept` or `Deny` before then returns `PaymentInvalidState`, so check with `Get` that it is `pending_approval` before you accept or deny it. `Accept` releases it for processing and returns the next status the server reports, which is not necessarily `complete`. `Deny` moves it to `denied`. Both send a POST with no body and return the updated `shared.Payment`. A payout in the wrong state returns an error for which `shared.IsInvalidState` is true. If you retry `Accept` after a lost response and get `PaymentInvalidState`, look the payout up before treating it as failed: the first call may have succeeded.

```go
payment, err := client.Payments.Accept(ctx, id)
if err != nil {
    log.Fatal(err)
}
fmt.Println(payment.Status)

payment, err = client.Payments.Deny(ctx, id)
if shared.IsInvalidState(err) {
    // the payout is no longer awaiting approval
}
```

Look a payment up by its payment ID with `Get`, or by the `sequenceId` you submitted it with using `GetBySequenceID`. After a timeout or 5xx on submit, call `GetBySequenceID` before resubmitting. A payment that does not exist returns an error for which `shared.IsNotFound` is true, but one miss straight after a create can be lag, so look again after a short delay before you resubmit.

```go
payment, err := client.Payments.Get(ctx, id)
if err != nil {
    log.Fatal(err)
}
fmt.Println(payment.SequenceID, payment.Status)

payment, err = client.Payments.GetBySequenceID(ctx, "order-1042")
if shared.IsNotFound(err) {
    // not found yet: a lookup straight after a create can lag; look again before you resubmit
}
```

`client.Sends.Get` and `client.Sends.GetBySequenceID` look up a send on `/business/send/{id}` and `/business/send/sequence-id/{id}` the same way.

List: `client.Payments.List` sends `GET /business/payments/` and returns the payouts in the order the server sends them. The server lists the last 24 hours unless both `StartDate` and `EndDate` are set. Zero-value filters are not sent, so the server applies its own defaults (100 per page, sorted by `createdAt`, newest first). A payout list is not filtered by the service a payout was submitted through, so it can include payouts submitted through either `client.Payments` or `client.Sends`. In the sandbox the sends list included payments, but the payments list did not include sends.

```go
payouts, err := client.Payments.List(ctx, payments.ListParams{
    StartDate: time.Now().Add(-7 * 24 * time.Hour),
    EndDate:   time.Now(),
    PerPage:   20,
    SortBy:    shared.DateFieldCreatedAt,
    OrderBy:   shared.SortOrderDesc,
})
if err != nil {
    log.Fatal(err)
}
for _, payment := range payouts {
    fmt.Println(payment.ID, payment.Status, payment.CreatedAt)
}
```

`client.Payments.All` ranges over every page of the same list. It fetches each page as you range, starts at `StartAt` (a 0-based item offset), advances it by the number of payouts each page returned, and stops at the first empty page or the first error, which it yields once without retrying. Payouts created during a walk can shift the offsets, so set both dates to a fixed window in the past for a stable walk. `client.Sends.All` walks `GET /business/sends/` the same way, with the same `payments.ListParams`:

```go
end := time.Now().Add(-time.Hour)
for payment, err := range client.Payments.All(ctx, payments.ListParams{
    StartDate: end.AddDate(0, 0, -30),
    EndDate:   end,
    SortBy:    shared.DateFieldCreatedAt,
    OrderBy:   shared.SortOrderAsc,
}) {
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(payment.ID, payment.Status)
}
```

`client.Sends.List` lists sends at `GET /business/sends/` (trailing slash; the custody send lookup at `/business/sends/{id}` is a different resource) with the same `payments.ListParams`, and can also return payouts submitted through `client.Payments`.

Fail a stuck payout: `client.Payments.FailPendingLiquidity(ctx, id)` fails a payout waiting in `pending_liquidity` or `pending_provider` with a bodyless POST and returns it with status `failed`. A payout in any other state returns an error for which `shared.IsInvalidState` is true. That error is also a 400, so check `shared.IsInvalidState` before `shared.IsValidation`.

```go
payment, err := client.Payments.FailPendingLiquidity(ctx, id)
switch {
case shared.IsInvalidState(err):
    // the payout is not in pending_liquidity or pending_provider
case err != nil:
    log.Fatal(err)
default:
    fmt.Println(payment.Status)
}
```

`client.Sends.Accept`, `client.Sends.Deny` and `client.Sends.FailPendingLiquidity` act on a send at `/business/send/{id}/accept|deny|fail-pending-liquidity` exactly as the payment actions above do, with the same caveats.

### Fee config

`client.Fees.GetConfig` returns the service-fee and partner-fee schedules for one transaction type, country, currency, channel type and `directSettlement` (`POST /business/fees/get-config`). All five fields are required and checked locally: a missing one, or a nil `DirectSettlement`, fails with a `*shared.ValidationError` before any request is sent. `DirectSettlement` takes `new(false)` or `new(true)` and is sent even when false. Every fee is a `shared.Amount`; the `*Local` fields are in the local currency, and a `FeePercentage` of 1.5 means 1.5%. `TransactionType` is `fees.TransactionTypeSend` or `fees.TransactionTypeReceive`: the API rejects the `payment` and `collection` the docs page lists, and fields it leaves out decode as zero (CD-49).

```go
config, err := client.Fees.GetConfig(ctx, fees.ConfigGetParams{
    TransactionType:  fees.TransactionTypeSend,
    Country:          "NG",
    Currency:         "NGN",
    ChannelType:      shared.ChannelTypeBank,
    DirectSettlement: new(false),
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("service fee: %s%% (min %s, max %s), %d tiers\n",
    config.ServiceFee.FeePercentage, config.ServiceFee.MinFeeLocal, config.ServiceFee.MaxFeeLocal, len(config.ServiceFee.TieredFees))
```

### Quote

`client.Fees.GetQuote` quotes buying or selling a coin through one channel (`POST /business/api/quote`). `Currency`, `Coin`, `Network`, `ChannelID` (a channel ID from `client.ReferenceData.ListChannels`) and `TransactionType` are required and checked locally: a missing one fails with a `*shared.ValidationError` before any request is sent. `LocalAmount` (in the local currency) and `CryptoAmount` (in the coin) are sent only when set. `TransactionType` is `fees.QuoteTransactionTypeBuy` or `fees.QuoteTransactionTypeSell`, sent as given (CD-26). The API needs `CryptoAmount` and a withdraw channel for a Sell, and `LocalAmount` and a deposit channel for a Buy; the SDK does not check this, and the API answers with a 400 that matches `shared.IsValidation`. Fields the API leaves out for the quote's side decode as zero (CD-50). Every amount, rate and fee in the `fees.Quote` is a `shared.Amount`. The quote is indicative until `ExpireAt`; the SDK never caches it.

```go
quote, err := client.Fees.GetQuote(ctx, fees.QuoteGetParams{
    Currency:        "NGN",
    CryptoAmount:    &shared.Amount{Decimal: decimal.NewFromInt(100)},
    Coin:            "USDT",
    Network:         "TRC20",
    ChannelID:       channelID,
    TransactionType: fees.QuoteTransactionTypeSell,
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("rate %s NGN per USDT, %s NGN received, service fee %s NGN, expires %s\n",
    quote.RateLocal, quote.FiatReceived, quote.ServiceFeeLocal, quote.ExpireAt)
```

### Bank account resolution

`client.Fees.ResolveBankAccount` resolves a bank account to its account holder (`POST /business/details/bank`), so you can confirm the recipient before submitting a payout or send. The endpoint is available only in select countries and is currently required only for Nigeria. `AccountNumber` and `NetworkID` (a network ID from `client.ReferenceData.ListNetworks`) are required and checked locally: a missing one fails with a `*shared.ValidationError` before any request is sent. `AccountName` and `AccountBank` are optional and sent only when set. An account that cannot be resolved returns a `*shared.APIError` with code `ResolveAccountError` (HTTP 400), which `shared.IsValidation` matches. The SDK never caches resolutions.

```go
account, err := client.Fees.ResolveBankAccount(ctx, fees.BankAccountResolveParams{
    AccountNumber: "0123456789",
    NetworkID:     networkID,
})
if shared.IsValidation(err) {
    log.Fatalf("bank account not resolved: %v", err)
}
if err != nil {
    log.Fatal(err)
}
if account.AccountName != expectedHolder {
    log.Fatalf("account holder does not match, bank %s", account.AccountBank)
}
```

In the sandbox, `sandbox.SuccessBankAccount` resolves to an account holder. The sandbox does not simulate a failed resolution: `sandbox.FailureBankAccount`, like any other number, also resolves with HTTP 200, so the `ResolveAccountError` path is documented from the API's error list and not verified in the sandbox (CD-51).

### Account balances

`ListAccountBalances` returns the partner's available balances, and each `Available` is an exact decimal `shared.Amount`.

```go
balances, err := client.ReferenceData.ListAccountBalances(ctx)
for _, b := range balances {
    fmt.Printf("%s: %s %s\n", b.CurrencyType, b.Available, b.Currency)
}
```

### Webhook registrations

`client.Webhooks.List` returns the webhooks registered for your account as `webhooks.Registration` values. An empty `State` fires on all events, and `State` is returned exactly as the API sends it.

```go
registrations, err := client.Webhooks.List(ctx)
for _, r := range registrations {
    fmt.Printf("%s: state=%q active=%t\n", r.ID, r.State, r.Active)
}
```

`client.Webhooks.Create` registers a webhook and returns the created `webhooks.Registration`. `URL` is required. An empty `State` fires on all events, and a `nil` `Active` uses the API default, `true`.

```go
registration, err := client.Webhooks.Create(ctx, webhooks.CreateParams{
    URL:    "https://partner.example.com/hooks/yellowcard",
    State:  "complete",
    Active: new(false),
})
```

`client.Webhooks.Update` changes only the fields that are not `nil` and returns the updated `webhooks.Registration`. The ID goes in the body. To pause a webhook and keep its URL and `State`:

```go
registration, err = client.Webhooks.Update(ctx, webhooks.UpdateParams{
    ID:     registration.ID,
    Active: new(false),
})
```

`client.Webhooks.Delete` removes a webhook by ID and returns only an error, and any response body is ignored:

```go
err = client.Webhooks.Delete(ctx, registration.ID)
```

### Vaults

`client.Vaults.Create` creates a custody vault and returns the created `vaults.Vault`. `Name` is required, and the API accepts 2 to 255 characters. Dedicate each vault to one end user and keep the vault ID to user mapping on your side: on account-based and memo-based chains every asset and deposit address in a vault shares one owner.

```go
vault, err := client.Vaults.Create(ctx, vaults.CreateParams{Name: "Treasury Vault"})
```

`client.Vaults.List` returns every vault of the partner account as `[]vaults.Vault`:

```go
list, err := client.Vaults.List(ctx)
```

`client.Vaults.Get` returns one vault by ID with its `Assets`. Each `vaults.Asset` carries its `Available` and `Pending` balances as `shared.Amount` (the API sends them as strings) and its `DepositAddress`. An unknown vault ID returns an error that matches `shared.IsNotFound`:

```go
vault, err = client.Vaults.Get(ctx, vaultID)
if shared.IsNotFound(err) {
    log.Fatal("vault not found")
}
if err != nil {
    log.Fatal(err)
}
for _, asset := range vault.Assets {
    fmt.Printf("%s: available %s, pending %s, deposit to %s\n", asset.ID, asset.Available, asset.Pending, asset.DepositAddress)
}
```

`client.Vaults.GetConfig` returns the cryptocurrencies custody supports as `[]shared.CryptoChannel`. Each token's `Networks` map is keyed by network name; check a destination address against the network's `AddressRegex`, and send a memo or tag when `RequiresMemo` is true:

```go
tokens, err := client.Vaults.GetConfig(ctx)
if err != nil {
    log.Fatal(err)
}
for _, token := range tokens {
    for name, network := range token.Networks {
        fmt.Printf("%s on %s: address must match %s, memo required %t\n", token.Code, name, network.AddressRegex, network.RequiresMemo)
    }
}
```

`client.Vaults.GenerateAddress` returns the deposit address for a token in a vault as `vaults.Address`. `VaultID` and `Token` are required, and the token is `CURRENCY_NETWORK`, such as `USDT_TRC20`. It generates the address on the first call and returns the existing one on repeat calls, so calling it again is safe:

```go
address, err := client.Vaults.GenerateAddress(ctx, vaults.AddressGenerateParams{VaultID: vaultID, Token: "USDT_TRC20"})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("deposit %s to %s\n", address.Token, address.Address)
```

### Custody sends

`client.Transactions.CreateSend` sends crypto out of a vault (`POST /business/sends`) and returns the created `shared.CustodyTransaction`. `Token` is `CURRENCY_NETWORK`, `Amount` is in token units (not USD), `VaultID` is the source vault, and `Token`, `Amount`, `Destination.Type`, `VaultID` and `SequenceID` are required. An INTERNAL send moves crypto to another vault and needs `Destination.VaultID`:

```go
transaction, err := client.Transactions.CreateSend(ctx, transactions.CustodySendCreateParams{
    Token:       "USDT_TRC20",
    Amount:      shared.Amount{Decimal: decimal.RequireFromString("25.5")},
    Destination: transactions.CustodyDestination{Type: shared.CustodyDestinationTypeInternal, VaultID: destinationVaultID},
    VaultID:     sourceVaultID,
    SequenceID:  "send-2026-000123",
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("send %s is %s\n", transaction.ID, transaction.Status)
```

An EXTERNAL send needs `Destination.Address` (plus `Destination.DestinationTag` on memo networks), `CountryCode`, `TravelRuleData` and `SenderDetails`, and a USD_BALANCE send needs `SenderDetails`; a set `SenderDetails` needs `FirstName`, `LastName` and `Country`. A missing field returns joined `*shared.ValidationError` values before any request is sent. EXTERNAL and USD_BALANCE sends also need YellowCard's travel-rule setup on your account to succeed. `SequenceID` is your idempotency key: the SDK never generates it and never retries, so after a timeout or a 5xx, look the send up with `GetSend` and its sequence ID before you resubmit. The sandbox answered that lookup with 404 for a send that existed, so a 404 does not prove the send was never created. Resubmit only with the same `SequenceID`: the sandbox rejected a repeated `sequenceId` with HTTP 400 `CustodyValidationError` (`shared.IsValidation`) instead of sending twice, so a 400 on the resubmit can mean the first send went through (CD-37).

`client.Transactions.GetSend` gets a custody send (`GET /business/sends/{id}`, no trailing slash) and returns its `shared.CustodyTransaction`. It takes the transaction ID or the sequence ID on the same path; this is the custody send, not the fiat `client.Sends.Get`. An unknown ID returns an error for which `shared.IsNotFound` is true. A lookup straight after `CreateSend` can lag, so look again after a short delay before you resubmit. The sandbox found a send by its transaction ID but answered its sequence ID with 404 (CD-37):

```go
transaction, err := client.Transactions.GetSend(ctx, idOrSequenceID)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("send %s is %s\n", transaction.ID, transaction.Status)
```

`client.Transactions.EstimateSendFee` estimates the network fee of a custody send (`POST /business/sends/fee`) and returns a `transactions.CustodySendFee`. `Token` is required; `Amount` is optional, in token units, and omitted when nil. `GasFee` is an estimate in the network's native asset named by `GasToken` (for example `TRX`), and the fee charged at send time can differ, so keep a buffer of the gas token in the vault:

```go
sendAmount := shared.Amount{Decimal: decimal.RequireFromString("25.5")}
fee, err := client.Transactions.EstimateSendFee(ctx, transactions.CustodySendFeeEstimateParams{
    Token:  "USDT_TRC20",
    Amount: &sendAmount,
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("estimated fee %s %s\n", fee.GasFee, fee.GasToken)
```

### Custody transactions

`client.Transactions.List` lists custody sends and receives (`GET /business/transactions`, no trailing slash) with `transactions.CustodyTransactionListParams` and returns one `transactions.CustodyTransactionPage`. Only the filters you set are sent. `StartDate` and `EndDate` go out as ISO dates (`2006-01-02`) in the time's own location, so the time of day is dropped (CD-38). The server pages by cursor (15 per page by default, at most 100).

The simple way to walk every page is `client.Transactions.All`. It sends your `Cursor` first, then each page's `NextCursor` with the same filters, fetches each page as you range, and stops after the page with an empty `NextCursor` or at the first error, which it yields once without retrying. When the server sends back the cursor it was just given, it stops with `transactions.ErrRepeatedCursor` instead of requesting the same page again:

```go
for transaction, err := range client.Transactions.All(ctx, transactions.CustodyTransactionListParams{
    VaultID:   vaultID,
    StartDate: time.Now().AddDate(0, 0, -30),
    EndDate:   time.Now(),
}) {
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(transaction.ID, transaction.Status, transaction.Token)
}
```

When you need the page metadata (`PageSize`, `Total`), page by hand: pass `page.Pagination.NextCursor` back as `Cursor` with the same filters, and an empty `NextCursor` means the last page:

```go
params := transactions.CustodyTransactionListParams{
    VaultID:   vaultID,
    StartDate: time.Now().AddDate(0, 0, -30),
    EndDate:   time.Now(),
}
for {
    page, err := client.Transactions.List(ctx, params)
    if err != nil {
        log.Fatal(err)
    }
    for _, transaction := range page.Transactions {
        fmt.Printf("%s %s %s %s\n", transaction.ID, transaction.Type, transaction.Status, transaction.Token)
    }
    if page.Pagination.NextCursor == "" {
        break
    }
    params.Cursor = page.Pagination.NextCursor
}
```

### Any endpoint

`Client.Do` sends a signed request to any endpoint, including ones the SDK does not wrap yet. The path must start with `/`, include the `/business` prefix and use already-escaped segments (`url.PathEscape`); a query string is allowed and is never signed. A non-2xx response returns `*shared.APIError`, and `Do` never retries.

```go
var out map[string]any
err := client.Do(ctx, http.MethodGet, "/business/account", nil, &out)
```

## Verifying webhooks

YellowCard signs each webhook delivery in the `X-YC-Signature` header with the API secret key of the key named in the payload's `apiKey` field. Mount `webhooks.WebhookHandler` to verify, parse and pass on each delivery:

```go
http.Handle("/webhooks/yellowcard", webhooks.WebhookHandler(
    webhooks.StaticSecret(apiKeyID, secret),
    func(ctx context.Context, event *webhooks.WebhookEvent) error {
        log.Printf("%s %s %s", event.Event, event.ID, event.Status)
        return nil
    },
))
```

The handler reads at most 1 MiB, looks up the secret for the payload's `apiKey`, verifies the signature over the exact body bytes, parses the event and calls your function with the request context. It responds:

| Status | When |
|--------|------|
| `200` | Your function returned `nil` |
| `401` | The body is not a JSON object, the `apiKey` is unknown, or the signature does not match |
| `413` | The body is larger than 1 MiB |
| `400` | The body could not be read, or a verified body could not be parsed |
| `500` | The lookup or your function returned an error, so YellowCard can retry, or either one is `nil` |

Internally triggered events are signed by the account's oldest `api_write` key, so a receiver may need several secrets. A `webhooks.SecretLookup` serves them all. It gets the request context, returns `ok == false` for an unknown key and an error when the lookup itself fails. `apiKeyID` comes from the body before it is verified, so treat it as untrusted input:

```go
secrets := map[string]string{firstKeyID: firstSecret, secondKeyID: secondSecret}
lookup := func(ctx context.Context, apiKeyID string) (string, bool, error) {
    secret, ok := secrets[apiKeyID]
    return secret, ok, nil
}
http.Handle("/webhooks/yellowcard", webhooks.WebhookHandler(lookup, handle))
```

For your own handler, verify with `webhooks.VerifyWebhookSignature` over the body bytes exactly as received, before any JSON decoding, then parse with `webhooks.ParseWebhookEvent`:

```go
http.HandleFunc("/webhooks/yellowcard", func(w http.ResponseWriter, r *http.Request) {
    body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
    if err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    if err := webhooks.VerifyWebhookSignature(body, r.Header.Get("X-YC-Signature"), secret); err != nil {
        http.Error(w, "unauthorized", http.StatusUnauthorized)
        return
    }
    event, err := webhooks.ParseWebhookEvent(body)
    if err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    log.Printf("%s %s %s", event.Event, event.ID, event.Status)
    w.WriteHeader(http.StatusOK)
})
```

`event.CustodyTransaction()` decodes the custody transaction of a `CUSTODY.*` event into a `*shared.CustodyTransaction` (its `Status` is a `shared.CustodyStatus`) and returns an error for any other event (CD-59). `event.Raw` keeps the full payload as received, for other fields `WebhookEvent` does not model.

Route an event on its family with `IsSend()`, `IsReceive()` and `IsCustody()`, or on one event with the `shared.EventType` constants:

```go
switch {
case event.Event == shared.EventTypeReceiveComplete:
    // A receive completed.
case event.Event.IsReceive():
    // Any other RECEIVE.* event.
case event.Event.IsSend():
    // Any SEND.* event.
case event.Event.IsCustody():
    // Any CUSTODY.* event.
    transaction, err := event.CustodyTransaction()
    if err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    log.Printf("custody %s %s", transaction.ID, transaction.Status)
}
```

The legacy `PAYMENT.*` and `COLLECTION.*` names are deprecated constants (`shared.EventTypePaymentComplete`, `shared.EventTypeCollectionFailed`, ...) that the helpers do not match, because an account set to receive both formats gets each event twice.

YellowCard signs no timestamp, so a valid delivery can be replayed: make handlers idempotent and re-fetch the payment, send or receive before acting on it.

### Testing your webhook handler

`webhooktest.NewRequest` builds a signed delivery from a `webhooktest.Event`, ready to serve to your handler in a test:

```go
func TestWebhook(t *testing.T) {
    request := webhooktest.NewRequest(t, webhooktest.Event{
        ID:         "pay-1",
        SequenceID: "seq-1",
        Status:     shared.StatusComplete,
        APIKey:     apiKeyID,
        Event:      shared.EventTypeSendComplete,
        ExecutedAt: time.Now(),
    }, secret)
    recorder := httptest.NewRecorder()
    handler.ServeHTTP(recorder, request)
    if recorder.Code != http.StatusOK {
        t.Fatalf("status = %d, want 200", recorder.Code)
    }
}
```

For a payload `Event` does not model, such as a custody event, set the `X-YC-Signature` header to `webhooktest.Sign(body, secret)` over your raw body bytes.

## Error handling

Every non-2xx response is returned as `*shared.APIError` with these fields:

| Field | Meaning |
|-------|---------|
| `StatusCode` | HTTP status, always taken from the response, never from the body |
| `Code` | API error code from the body (empty if the body is not JSON) |
| `Message` | API error message from the body |
| `RawBody` | Response body as received |
| `Method` | HTTP method of the request |
| `Path` | Escaped request path, without the query string |

`Error()` prints the method, path, status, code and message. It never prints `RawBody`.

Check errors with the `shared` predicates. They also work on wrapped errors (`fmt.Errorf("...: %w", err)`, `errors.Join`):

| Predicate | Matches |
|-----------|---------|
| `shared.IsUnauthorized` | HTTP 401 |
| `shared.IsForbidden` | HTTP 403 |
| `shared.IsNotFound` | HTTP 404 |
| `shared.IsValidation` | HTTP 400 or 422 |
| `shared.IsInvalidState` | code `PaymentInvalidState` |
| `shared.IsExpired` | code `PaymentExpired` |

`PaymentExpired` and `PaymentInvalidState` are 400 responses, so `shared.IsValidation` is also true for them. Check `shared.IsExpired` and `shared.IsInvalidState` before `shared.IsValidation`.

```go
collection, err := client.Receives.Get(ctx, id)
switch {
case err == nil:
    fmt.Println(collection.Status)
case shared.IsExpired(err), shared.IsInvalidState(err):
    // the receive can no longer be changed
case shared.IsValidation(err):
    // 400 or 422: fix the request
case shared.IsNotFound(err):
    // 404: receive does not exist
case shared.IsUnauthorized(err), shared.IsForbidden(err):
    // 401 or 403: check your API key, secret and permissions
default:
    log.Fatal(err)
}
```

Client-side validation failures are returned as `*shared.ValidationError` before any request is sent. Match them with `errors.As`, not `shared.IsValidation`:

```go
var validationErr *shared.ValidationError
if errors.As(err, &validationErr) {
    fmt.Println(validationErr.Field, validationErr.Message)
}
```

### Recovering after a failed create

The SDK never retries a request and never sends an idempotency header, so one call sends one request. When `client.Payments.Submit`, `client.Sends.Submit` or `client.Receives.Submit` returns an error, call `shared.ShouldLookUpBeforeResubmit(err)`:

- `false`: the request was rejected (a 4xx, 429 included, or a local `*shared.ValidationError`) or never sent (a dial or DNS failure). Fix the request or give up.
- `true`: a timeout, a cancellation, a connection lost after it was established, a 5xx, or a 2xx or 5xx response whose body could not be read or decoded. The server may have created the resource. Look it up with the matching `GetBySequenceID` (`client.Payments.GetBySequenceID`, `client.Sends.GetBySequenceID` or `client.Receives.GetBySequenceID`), up to 5 times 2 seconds apart on a fresh context, because a lookup straight after a create can miss and the original context may be the one that just expired.
  - A found resource is the one you created: adopt it. For a payout, check that its amount and destination match your params, then accept it if it is still `pending_approval` and its `ExpiresAt` has not passed.
  - Any other lookup error means the outcome is still unknown: try the lookup again later.
  - Only when every attempt returns `shared.IsNotFound`, resubmit with the same `sequenceId`, never a new one. The API rejects a second payout submit that reuses a `sequenceId` with a 400 `PaymentValidationError` and keeps the first payout (CD-48), so this resubmit cannot pay twice. A 400 on it can mean the first submit did create the payout: look it up again before you treat the payout as failed.

```go
payment, err := client.Payments.Submit(ctx, params)
if shared.ShouldLookUpBeforeResubmit(err) {
    // ctx may be the one that just expired: look up on a fresh context
    lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
    defer cancel()
    payment, err = findPayoutBySequenceID(lookupCtx, client, params.SequenceID)
    if shared.IsNotFound(err) {
        payment, err = client.Payments.Submit(lookupCtx, params) // same sequenceId, never a new one
    }
}

// findPayoutBySequenceID looks the payout up to 5 times, 2 seconds apart, and
// returns on the first answer other than not-found.
func findPayoutBySequenceID(ctx context.Context, client *yellowcard.Client, sequenceID string) (*shared.Payment, error) {
    const attempts = 5
    var err error
    for attempt := range attempts {
        if attempt > 0 {
            select {
            case <-ctx.Done():
                return nil, ctx.Err()
            case <-time.After(2 * time.Second):
            }
        }
        var payment *shared.Payment
        payment, err = client.Payments.GetBySequenceID(ctx, sequenceID)
        if !shared.IsNotFound(err) {
            return payment, err // found, or still unknown: never resubmit on it
        }
    }
    return nil, err
}
```

The same loop works with `client.Sends.GetBySequenceID` and `client.Receives.GetBySequenceID`. The sandbox rejected a repeated `sequenceId` on a payments submit, and sends share the same payout core. What a receives submit does with a repeated `sequenceId` has not been probed (CD-48).

Custody sends (`client.Transactions.CreateSend`) work differently. They have no `GetBySequenceID`, and the sandbox answers a `GetSend` lookup by sequence ID with 404 even for a send that exists, so a not-found lookup does not prove the send failed. See [Custody sends](#custody-sends) for the resubmit rule (CD-37).

## Configuration options

| Option | Description |
|--------|-------------|
| `WithSandbox()` | Target `https://sandbox.api.yellowcard.io` |
| `WithBaseURL(url)` | Override the base URL (e.g. for a local mock). Must be https (http is allowed for localhost) and origin only: no path, query or fragment |
| `WithHTTPClient(hc)` | Supply a custom `*http.Client` (timeouts, tracing, etc.) |

```go
hc := &http.Client{Timeout: 10 * time.Second}
client, err := yellowcard.New(apiKey, secretKey, yellowcard.WithHTTPClient(hc))
if err != nil {
    log.Fatal(err)
}
```

## Authentication

The client handles authentication automatically. Each request is signed with HMAC-SHA256 and sent via the `X-YC-Timestamp` and `Authorization` headers. You only need to supply your API key and secret to `New()`.

## Security

- The SDK masks the personal fields of its request, response and event types:
  sender and recipient KYC data and `apiKey`. Each set field prints as
  `[REDACTED]` in `%v`, `%+v`, `%#v` and `slog` output. A `Client` never
  prints its API key or secret.
- `json.Marshal` output is not masked, and neither is `slog` output of a slice
  or map of SDK types, such as a `List` result. Log items one at a time, and
  never log marshalled request or response JSON.
- `shared.APIError.RawBody` is the raw response body and is not masked.
  `APIError.Error()` never includes it, so log the error rather than
  `RawBody`.
- `APIError.Error()` does include the server's `Message`, which the SDK
  cannot mask. If an error message could echo personal data back, log
  `StatusCode` and `Code` instead of the full error.

## Running the example

The quickstart example is the [Quick start](#quick-start) program. Unlike the
other examples, it does not read `.env.test`: export the two variables, then
run it from the repository root:

```bash
export YC_API_KEY='<your sandbox API key>'
export YC_SECRET_KEY='<your sandbox secret key>'
go run ./examples/quickstart
```

The Reference Data example calls every `ReferenceData` method against the
sandbox and prints NGN rates, active NG channels and networks, crypto channels,
the NG/NGN country config and your account balances. It only targets the
sandbox. Run it from the repository root:

```bash
cp .env.test.example .env.test   # fill in your sandbox YC_API_KEY and YC_SECRET_KEY
go run ./examples/referencedata
```

Variables already exported in the shell win over `.env.test`.

The sandbox examples import only public packages of the SDK. Each loads
`.env.test` with its own `envfile.go`, so to reuse one in your own module, copy
its whole directory (`main.go` and `envfile.go`).

The Receives example first shows local validation: it sets both `amount` and
`localAmount` and prints each `*shared.ValidationError` without sending a request.
It then submits an NG bank receive funded from the sandbox success account,
gets it by ID and accepts it, printing only the `id`, `sequenceId` and
`status`. It only targets the sandbox, and each run creates a new sandbox
receive. Run it from the repository root, with `.env.test` filled in as above:

```bash
go run ./examples/receives
```

The Payments example first shows local validation: it leaves
`destination.networkId` empty and `sender.dob` missing and prints each
`*shared.ValidationError` without sending a request. It then looks up an active NG
bank network and submits an NG bank payout to the sandbox success account. It
gets the payout by ID until it is `pending_approval`, because a new payout is
`created` for a moment and cannot be accepted yet, and then accepts it,
printing only the `id`, `sequenceId` and `status`. It only targets the
sandbox, and each run creates a new sandbox payout. Run it from the repository
root, with `.env.test` filled in as above:

```bash
go run ./examples/payments
```

The Sends example looks up an active NG bank network and submits an NG bank
Africa send to the sandbox success account through `Client.Sends`. It looks
the send up by its sequence ID, the lookup you use to recover after a timeout,
until it is `pending_approval`, and then accepts it, printing only the `id`,
`sequenceId` and `status`. It only targets the sandbox, and each run creates a
new sandbox send. Run it from the repository root, with `.env.test` filled in
as above:

```bash
go run ./examples/sends
```

The Fees example gets the send fee config for NG/NGN bank, quotes a Sell of
100 USDT on TRC20 for NGN through the first active NG withdraw channel, and
resolves the sandbox success bank account on the first active NG bank network.
For the resolution it prints the bank and only whether the account holder was
resolved, never the name. It only targets the sandbox, is read-only and
creates nothing. Run it from the repository root, with `.env.test` filled in
as above:

```bash
go run ./examples/fees
```

The Webhooks example has two modes. By default it creates a webhook on an
example.com URL, lists the registrations, pauses the new webhook with a
partial update and deletes it, printing only IDs, states and active flags. It
only targets the sandbox, and each run creates and deletes one registration.
With `serve` it listens on `http://localhost:8080/webhooks/yellowcard`,
verifies each delivery with the secret key from `.env.test`, and logs the
event type, ID, sequence ID and status of each verified delivery. To receive
real sandbox deliveries, expose port 8080 through a tunnel and register its
public HTTPS URL with `client.Webhooks.Create` (see
[Webhook registrations](#webhook-registrations)). Run it from the repository
root, with `.env.test` filled in as above:

```bash
go run ./examples/webhooks
```

```bash
go run ./examples/webhooks serve
```

The Vaults example prints the custody crypto config (each token's networks
with their memo flag and address regex), tries to create a vault, lists the
vaults, and prints the chosen vault's assets and its `USDT_TRC20` deposit
address. The sandbox currently answers vault creation with HTTP 500
`InternalServerError`, so the example prints that and falls back to the first
listed vault. A repeat run returns the same deposit address. It only targets
the sandbox, and each run tries to create one vault, which cannot be deleted.
Run it from the repository root, with `.env.test` filled in as above:

```bash
go run ./examples/vaults
```

The Transactions example prints the `USDT_TRC20` fee estimate, the vault pair,
the created send, the lookup and up to two pages of the source vault's custody
transactions. The sandbox answers the fee estimate with HTTP 500
`InternalServerError`, so the example prints that and continues (CD-61). The
send moves 1 `USDT_TRC20` from the first listed vault to the
second, and the example looks it up by its transaction ID, because the sandbox
answers sequence-ID lookups with 404 (CD-37). It only targets the sandbox, and
each run creates one INTERNAL custody send. Run it from the repository root,
with `.env.test` filled in as above:

```bash
go run ./examples/transactions
```

## Sandbox testing

`go test ./...` is offline: it needs no credentials and no network, and every
sandbox test skips unless `YC_SANDBOX=1` is set. To run them against
`https://sandbox.api.yellowcard.io`, copy the template and fill in
`YC_API_KEY` and `YC_SECRET_KEY` with your sandbox credentials. Never commit
`.env.test`.

```bash
cp .env.test.example .env.test
```

The tests load `.env.test` from the repository root. Variables already set in
the environment win over `.env.test`. A sandbox test skips with a clear
message when either key is empty.

Run the read-only sandbox tests:

```bash
YC_SANDBOX=1 go test -count=1 -run Sandbox ./...
```

Add `YC_SANDBOX_WRITE=1` to also run the state-changing tests, which create
real sandbox resources such as payouts, receives, webhooks and custody sends:

```bash
YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run Sandbox ./...
```

Always pass `-count=1`: without it the test cache replays stale passes
instead of calling the sandbox.

The `.github/workflows/sandbox.yml` workflow runs the read-only sandbox tests
nightly and on manual dispatch, never on pull requests. It needs the
repository secrets `YC_API_KEY` and `YC_SECRET_KEY`, and it fails when no
sandbox test passed, so missing secrets cannot give a green run.

### Known sandbox behaviour

- Every valid vault create returns HTTP 500 `InternalServerError`, and
  `TestSandboxCreateVault` skips with that reason (CD-53 in
  [`docs/CONTRACT-DECISIONS.md`](docs/CONTRACT-DECISIONS.md)).
- Looking up a custody send by its sequence ID returns 404 even though the
  send exists. If you resubmit with the same `SequenceID` and get HTTP 400
  `CustodyValidationError` saying it "already exists", the first send went
  through (CD-37).
- Offset list paging returns HTTP 500 `InternalServerError` at a `startAt` of
  about 10000 (CD-57).
- The custody transactions list leaves out transactions created on `EndDate`,
  so end the window a day later, as `examples/transactions` does (CD-38).
- The custody send fee estimate (`POST /business/sends/fee`) returns HTTP 500
  `InternalServerError`, because the sandbox has no real network. It works in
  production, and `TestSandboxEstimateSendFee` skips with that reason (CD-61).

### Sandbox test values

The `sandbox` package exports YellowCard's documented sandbox simulation values:
bank and momo account numbers, crypto addresses and name markers that make a
sandbox transaction succeed or fail. They are sandbox-only: never use them in
production, on mainnet or with real funds. See
[Sandbox Testing](https://docs.yellowcard.engineering/docs/sandbox-testing-api).

```go
import "github.com/massigerardi/yellowcard-sdk/sandbox"

accountNumber := sandbox.SuccessMomoNumber("234") // "+2341111111111", completes in the sandbox
```

## Go version policy

- The minimum Go version is the `go` line in `go.mod`, today `go 1.26`.
- CI tests every change on Go 1.26 and 1.27 (`.github/workflows/ci.yml`).
- The SDK supports the Go releases the Go team supports: the two most recent
  major releases.
- After a Go release leaves support, a later v0.x release may raise the
  minimum. `CHANGELOG.md` records each raise.
- With an older toolchain, the default `GOTOOLCHAIN=auto` downloads the
  required Go version, and `GOTOOLCHAIN=local` fails the build.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for setup, the checks to run before a pull request, sandbox tests and the commit rules.

## License

See [LICENSE](LICENSE.md).
