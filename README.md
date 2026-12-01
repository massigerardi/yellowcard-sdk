# yellowcard-sdk

Go client for the [YellowCard](https://yellowcard.io) API — a crypto exchange and payment platform serving African markets.

## Installation

```bash
go get github.com/ambulando/yellowcard-sdk
```

Requires Go 1.26 or later.

## Quick start

```go
import yellowcard "github.com/ambulando/yellowcard-sdk"

client, err := yellowcard.New("your-api-key", "your-secret-key")
if err != nil {
    log.Fatal(err)
}
```

Use `WithSandbox()` during development to target the sandbox environment:

```go
client, err := yellowcard.New("your-api-key", "your-secret-key", yellowcard.WithSandbox())
if err != nil {
    log.Fatal(err)
}
```

## Services

### Rates

Look up exchange rates. Both filters, `Currency` and `Locale`, are optional; leave them empty to list every rate.

```go
ctx := context.Background()

rates, err := client.ReferenceData.ListRates(ctx, yellowcard.RateListParams{Currency: "NGN"})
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

The network filter `ChannelID` is also optional. Network uptime varies, so filter out networks whose `Status` is `NetworkStatusInactive`.

```go
// Supported networks
networks, err := client.ReferenceData.ListNetworks(ctx, yellowcard.NetworkListParams{Country: "GH"})

// Payment channels
channels, err := client.ReferenceData.ListChannels(ctx, yellowcard.ChannelListParams{Country: "GH"})
for _, ch := range channels {
    fmt.Printf("%s — %s (%s, %s)\n", ch.ID, ch.ChannelType, ch.Currency, ch.Status)
}
```

### Country config

Both `Country` and `Currency` are required, an empty value fails locally with a `*ValidationError` before any request is sent, and a `ReceiveMax`/`SendMax` of 0 means unlimited.

```go
config, err := client.ReferenceData.GetCountryConfig(ctx, yellowcard.CountryConfigGetParams{Country: "NG", Currency: "NGN"})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("send %s: %s to %s\n", config.Send, config.SendMin, config.SendMax)
```

### Receives

`client.Receives` covers the Receives docs section: collections (receives) in Africa. Every receive response decodes into `yellowcard.Collection`, one type that holds every documented receive field (CD-31). Money is `Amount`, times are `Timestamp` and the status is `Status`. Fields a response does not carry stay zero, and `SettlementInfo` is nil unless the response includes it.

Submit: `client.Receives.Submit` sends `POST /business/receive` with the Africa request shape and returns the created `Collection`. `ReceiveSubmitParams.Validate` runs before any request, and a failure returns joined `*ValidationError` values (one per field, inspect them with `errors.As`) without sending anything. Set exactly one of `Amount` (USD) and `LocalAmount` (local currency). `SequenceID` is your idempotency key: the SDK never generates it and never retries, so after a timeout or a 5xx, look the receive up by sequence ID before you resubmit.

```go
collection, err := client.Receives.Submit(ctx, yellowcard.ReceiveSubmitParams{
    SequenceID:   "order-1042", // your idempotency key
    ChannelType:  yellowcard.ChannelTypeBank,
    Country:      "NG",
    Currency:     "NGN",
    LocalAmount:  &yellowcard.Amount{Decimal: decimal.NewFromInt(80000)},
    CustomerType: yellowcard.CustomerTypeRetail,
    CustomerUID:  "cust_84726",
    Recipient: yellowcard.ReceiveRecipient{
        Name: "Adaeze Okafor", Country: "NG", Phone: "+2348031234567",
        Email: "adaeze.okafor@example.com", Address: "14 Awolowo Road, Ikoyi, Lagos",
        DateOfBirth: "05/14/1990", IDType: "BVN", IDNumber: "22212345678",
        AdditionalIDType: "PASSPORT", AdditionalIDNumber: "A01234567",
    },
    Source: yellowcard.ReceiveSource{AccountType: yellowcard.AccountTypeBank, AccountName: "Adaeze Okafor"},
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(collection.ID, collection.Status)
```

Look a receive up by its collection ID with `Get`, or by the `sequenceId` you submitted it with using `GetBySequenceID`. After a timeout or 5xx on submit, call `GetBySequenceID` before resubmitting, so you never create the receive twice. A receive that does not exist returns an error for which `yellowcard.IsNotFound` is true.

```go
collection, err := client.Receives.Get(ctx, id)
if err != nil {
    log.Fatal(err)
}
fmt.Println(collection.SequenceID, collection.Status)

collection, err = client.Receives.GetBySequenceID(ctx, "order-12345")
if yellowcard.IsNotFound(err) {
    // the submit never reached YellowCard: resubmit with the same sequenceId
}
```

Accept and deny: a receive submitted without `ForceAccept` waits in `pending_approval` until you accept it. `Accept` releases it for processing, and `Deny` moves it to `denied`. Both send a POST with no body and return the updated `Collection`. A receive in the wrong state returns an error for which `yellowcard.IsInvalidState` is true.

```go
collection, err := client.Receives.Accept(ctx, id)
if err != nil {
    log.Fatal(err)
}
fmt.Println(collection.Status)

collection, err = client.Receives.Deny(ctx, id)
if yellowcard.IsInvalidState(err) {
    // the receive is no longer awaiting approval
}
```

Cancel and refund: `Cancel` cancels a receive that is `pending` or `processing` (if the payment arrives after the cancel, YellowCard refunds it), and `Refund` refunds a `complete` receive to the payer. Both send a POST with no body and return the updated `Collection`. A receive in any other state returns an error for which `yellowcard.IsInvalidState` is true. That error is also a 400, so check `IsInvalidState` before `IsValidation`.

```go
collection, err := client.Receives.Cancel(ctx, id)
switch {
case yellowcard.IsInvalidState(err):
    // the receive is no longer pending or processing
case err != nil:
    log.Fatal(err)
default:
    fmt.Println(collection.Status)
}

collection, err = client.Receives.Refund(ctx, id)
switch {
case yellowcard.IsInvalidState(err):
    // the receive is not complete
case err != nil:
    log.Fatal(err)
default:
    fmt.Println(collection.Status)
}
```

List: `client.Receives.List` sends `GET /business/receives/` and returns the receives in the order the server sends them. The server lists the last 24 hours unless both `StartDate` and `EndDate` are set. Zero-value filters are not sent, so the server applies its own defaults (100 per page, sorted by `createdAt`, newest first).

```go
collections, err := client.Receives.List(ctx, yellowcard.ReceiveListParams{
    StartDate: time.Now().Add(-7 * 24 * time.Hour),
    EndDate:   time.Now(),
    PerPage:   20,
    SortBy:    yellowcard.DateFieldCreatedAt,
    OrderBy:   yellowcard.SortOrderDesc,
})
if err != nil {
    log.Fatal(err)
}
for _, collection := range collections {
    fmt.Println(collection.ID, collection.Status, collection.CreatedAt)
}
```

### Payments and sends

`client.Payments` covers payouts under `/business/payments`, and `client.Sends` covers the Africa payouts of the Sends docs section under `/business/send`, listed at `/business/sends/`. The spec documents both identically, so they share one implementation. Every payout response decodes into `yellowcard.Payment`, which holds every documented field, with money as `Amount`, times as `Timestamp` and status as `Status`. `Sender` is a `CustomerDetails` and `Destination` is a `FiatAccount`, the same types `Collection` uses. `Payment` never carries the partner API key that some raw payout responses include, so don't log raw payout responses.

Submit: `client.Payments.Submit` sends `POST /business/payments` with the Africa request shape `PaymentSubmitParams` and returns the created `Payment`. `PaymentSubmitParams.Validate` runs before any request, and a failure returns joined `*ValidationError` values (one per field, inspect them with `errors.As`) without sending anything. Besides the spec's required fields and the rule that exactly one of `Amount` (USD) and `LocalAmount` (local currency) is set, it also enforces YellowCard's confirmed destination and sender rules: the destination needs `AccountNumber`, `AccountName` and `NetworkID`, a retail (or unset) sender needs full KYC, and an institution needs `BusinessID`, `BusinessName` and `Email`. `SequenceID` is your idempotency key: the SDK never generates it and never retries, so after a timeout or a 5xx, look the payout up by sequence ID before you resubmit. Take `NetworkID` and `AccountBank` from a network returned by `ReferenceData.ListNetworks`.

```go
networks, err := client.ReferenceData.ListNetworks(ctx, yellowcard.NetworkListParams{Country: "NG"})
if err != nil {
    log.Fatal(err)
}
network := networks[0] // pick an active bank network

payment, err := client.Payments.Submit(ctx, yellowcard.PaymentSubmitParams{
    SequenceID:   "payout-2051", // your idempotency key
    ChannelType:  yellowcard.ChannelTypeBank,
    Country:      "NG",
    Currency:     "NGN",
    LocalAmount:  &yellowcard.Amount{Decimal: decimal.NewFromInt(16000)},
    Reason:       "bills",
    CustomerType: yellowcard.CustomerTypeRetail,
    Sender: yellowcard.PaymentSender{
        Name: "Adaeze Okafor", Country: "NG", Phone: "+2348031234567",
        Address: "14 Awolowo Road, Ikoyi, Lagos", DateOfBirth: "05/14/1990",
        Email: "adaeze.okafor@example.com", IDType: "PASSPORT", IDNumber: "A01234567",
        AdditionalIDType: "BVN", AdditionalIDNumber: "22212345678",
    },
    Destination: yellowcard.PaymentDestination{
        AccountType:   yellowcard.AccountTypeBank,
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

`client.Sends.Submit` takes the same `PaymentSubmitParams`, runs the same validation and sends `POST /business/send`, the Africa payout of the Sends docs section.

Accept and deny: a payout submitted without `ForceAccept` waits for approval until you accept it, and you must accept it before its `ExpiresAt` (minutes after creation). A new payout is `created` for a moment before it reaches `pending_approval`, and `Accept` or `Deny` before then returns `PaymentInvalidState`, so check with `Get` that it is `pending_approval` before you accept or deny it. `Accept` releases it for processing and returns the next status the server reports, which is not necessarily `complete`. `Deny` moves it to `denied`. Both send a POST with no body and return the updated `Payment`. A payout in the wrong state returns an error for which `yellowcard.IsInvalidState` is true. If you retry `Accept` after a lost response and get `PaymentInvalidState`, look the payout up before treating it as failed: the first call may have succeeded.

```go
payment, err := client.Payments.Accept(ctx, id)
if err != nil {
    log.Fatal(err)
}
fmt.Println(payment.Status)

payment, err = client.Payments.Deny(ctx, id)
if yellowcard.IsInvalidState(err) {
    // the payout is no longer awaiting approval
}
```

Look a payment up by its payment ID with `Get`, or by the `sequenceId` you submitted it with using `GetBySequenceID`. After a timeout or 5xx on submit, call `GetBySequenceID` before resubmitting. A payment that does not exist returns an error for which `yellowcard.IsNotFound` is true, but one miss straight after a create can be lag, so look again after a short delay before you resubmit.

```go
payment, err := client.Payments.Get(ctx, id)
if err != nil {
    log.Fatal(err)
}
fmt.Println(payment.SequenceID, payment.Status)

payment, err = client.Payments.GetBySequenceID(ctx, "order-1042")
if yellowcard.IsNotFound(err) {
    // not found yet: a lookup straight after a create can lag; look again before you resubmit
}
```

`client.Sends.Get` and `client.Sends.GetBySequenceID` look up a send on `/business/send/{id}` and `/business/send/sequence-id/{id}` the same way.

List: `client.Payments.List` sends `GET /business/payments/` and returns the payouts in the order the server sends them. The server lists the last 24 hours unless both `StartDate` and `EndDate` are set. Zero-value filters are not sent, so the server applies its own defaults (100 per page, sorted by `createdAt`, newest first). A payout list is not filtered by the service a payout was submitted through, so it can include payouts submitted through either `client.Payments` or `client.Sends`. In the sandbox the sends list included payments, but the payments list did not include sends.

```go
payments, err := client.Payments.List(ctx, yellowcard.PaymentListParams{
    StartDate: time.Now().Add(-7 * 24 * time.Hour),
    EndDate:   time.Now(),
    PerPage:   20,
    SortBy:    yellowcard.DateFieldCreatedAt,
    OrderBy:   yellowcard.SortOrderDesc,
})
if err != nil {
    log.Fatal(err)
}
for _, payment := range payments {
    fmt.Println(payment.ID, payment.Status, payment.CreatedAt)
}
```

Fail a stuck payout: `client.Payments.FailPendingLiquidity(ctx, id)` fails a payout waiting in `pending_liquidity` or `pending_provider` with a bodyless POST and returns it with status `failed`. A payout in any other state returns an error for which `IsInvalidState` is true. That error is also a 400, so check `IsInvalidState` before `IsValidation`.

```go
payment, err := client.Payments.FailPendingLiquidity(ctx, id)
switch {
case yellowcard.IsInvalidState(err):
    // the payout is not in pending_liquidity or pending_provider
case err != nil:
    log.Fatal(err)
default:
    fmt.Println(payment.Status)
}
```

`client.Sends.Accept`, `client.Sends.Deny` and `client.Sends.FailPendingLiquidity` act on a send at `/business/send/{id}/accept|deny|fail-pending-liquidity` exactly as the payment actions above do, with the same caveats.

### Account balances

`ListAccountBalances` returns the partner's available balances, and each `Available` is an exact decimal `Amount`.

```go
balances, err := client.ReferenceData.ListAccountBalances(ctx)
for _, b := range balances {
    fmt.Printf("%s: %s %s\n", b.CurrencyType, b.Available, b.Currency)
}
```

### Any endpoint

`Client.Do` sends a signed request to any endpoint, including ones the SDK does not wrap yet. The path must start with `/`, include the `/business` prefix and use already-escaped segments (`url.PathEscape`); a query string is allowed and is never signed. A non-2xx response returns `*APIError`, and `Do` never retries.

```go
var out map[string]any
err := client.Do(ctx, http.MethodGet, "/business/account", nil, &out)
```

## Error handling

Every non-2xx response is returned as `*yellowcard.APIError` with these fields:

| Field | Meaning |
|-------|---------|
| `StatusCode` | HTTP status, always taken from the response, never from the body |
| `Code` | API error code from the body (empty if the body is not JSON) |
| `Message` | API error message from the body |
| `RawBody` | Response body as received |
| `Method` | HTTP method of the request |
| `Path` | Escaped request path, without the query string |

`Error()` prints the method, path, status, code and message. It never prints `RawBody`.

Check errors with the predicates. They also work on wrapped errors (`fmt.Errorf("...: %w", err)`, `errors.Join`):

| Predicate | Matches |
|-----------|---------|
| `IsUnauthorized` | HTTP 401 |
| `IsForbidden` | HTTP 403 |
| `IsNotFound` | HTTP 404 |
| `IsValidation` | HTTP 400 or 422 |
| `IsInvalidState` | code `PaymentInvalidState` |
| `IsExpired` | code `PaymentExpired` |

`PaymentExpired` and `PaymentInvalidState` are 400 responses, so `IsValidation` is also true for them. Check `IsExpired` and `IsInvalidState` before `IsValidation`.

```go
collection, err := client.Receives.Get(ctx, id)
switch {
case err == nil:
    fmt.Println(collection.Status)
case yellowcard.IsExpired(err), yellowcard.IsInvalidState(err):
    // the receive can no longer be changed
case yellowcard.IsValidation(err):
    // 400 or 422: fix the request
case yellowcard.IsNotFound(err):
    // 404: receive does not exist
case yellowcard.IsUnauthorized(err), yellowcard.IsForbidden(err):
    // 401 or 403: check your API key, secret and permissions
default:
    log.Fatal(err)
}
```

Client-side validation failures are returned as `*yellowcard.ValidationError` before any request is sent. Match them with `errors.As`, not `IsValidation`:

```go
var validationErr *yellowcard.ValidationError
if errors.As(err, &validationErr) {
    fmt.Println(validationErr.Field, validationErr.Message)
}
```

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

## Running the example

```bash
cd examples/quickstart
go run main.go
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

The Receives example first shows local validation: it sets both `amount` and
`localAmount` and prints each `*ValidationError` without sending a request.
It then submits an NG bank receive funded from the sandbox success account,
gets it by ID and accepts it, printing only the `id`, `sequenceId` and
`status`. It only targets the sandbox, and each run creates a new sandbox
receive. Run it from the repository root, with `.env.test` filled in as above:

```bash
go run ./examples/receives
```

The Payments example first shows local validation: it leaves
`destination.networkId` empty and `sender.dob` missing and prints each
`*ValidationError` without sending a request. It then looks up an active NG
bank network and submits an NG bank payout to the sandbox success account. It
gets the payout by ID until it is `pending_approval`, because a new payout is
`created` for a moment and cannot be accepted yet, and then accepts it,
printing only the `id`, `sequenceId` and `status`. It only targets the
sandbox, and each run creates a new sandbox payout. Run it from the repository
root, with `.env.test` filled in as above:

```bash
go run ./examples/payments
```

### Sandbox test values

The `sandbox` package exports YellowCard's documented sandbox simulation values:
bank and momo account numbers, crypto addresses and name markers that make a
sandbox transaction succeed or fail. They are sandbox-only: never use them in
production, on mainnet or with real funds. See
[Sandbox Testing](https://docs.yellowcard.engineering/docs/sandbox-testing-api).

```go
import "github.com/ambulando/yellowcard-sdk/sandbox"

accountNumber := sandbox.SuccessMomoNumber("234") // "+2341111111111", completes in the sandbox
```

## License

See [LICENSE](LICENSE.md).
