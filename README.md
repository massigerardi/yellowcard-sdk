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

### Payments

```go
// Create a receive payment
payment, err := client.Payments.Create(ctx, yellowcard.ReceivePaymentRequest{
    SequenceId:   "order-12345", // idempotency key you assign
    Amount:       100,
    Currency:     "USD",
    Country:      "GH",
    ChannelId:    "channel-id",
    CustomerType: yellowcard.CustomerTypeRetail,
    Reason:       "salary",
    Recipient: yellowcard.Recipient{
        Name:  "Jane Doe",
        Phone: "0241234567",
        Email: "jane@example.com",
    },
    Source: yellowcard.Source{
        AccountNumber: "0241234567",
        NetworkId:     "network-id",
    },
})

// Fetch by ID
payment, err = client.Payments.Get(ctx, payment.Id)

// Fetch by your own sequence ID
payment, err = client.Payments.GetBySequenceID(ctx, "order-12345")

// List with filters
payments, err := client.Payments.List(ctx, yellowcard.ReceiveQuery{
    PerPage: 20,
    OrderBy: yellowcard.Desc,
    SortBy:  yellowcard.CreatedAt,
})

// Lifecycle actions
payment, err = client.Payments.Accept(ctx, payment.Id)
payment, err = client.Payments.Deny(ctx, payment.Id)
payment, err = client.Payments.Cancel(ctx, payment.Id)
payment, err = client.Payments.Refund(ctx, payment.Id)
```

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
payment, err := client.Payments.Get(ctx, "unknown-id")
switch {
case err == nil:
    fmt.Println(payment.Status)
case yellowcard.IsExpired(err), yellowcard.IsInvalidState(err):
    // the payment can no longer be changed
case yellowcard.IsValidation(err):
    // 400 or 422: fix the request
case yellowcard.IsNotFound(err):
    // 404: payment does not exist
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
