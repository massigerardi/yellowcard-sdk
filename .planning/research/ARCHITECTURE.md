# Architecture Research

**Domain:** Open-source Go client SDK for an HMAC-signed REST payments API (YellowCard B2B Payments, about 70 operations across 8 service groups)
**Researched:** 2026-11-28
**Confidence:** MEDIUM-HIGH overall. Go SDK structural patterns are HIGH: they come from first-party READMEs and pkg.go.dev pages of stripe-go v87, go-github v93, openai-go v3, twilio-go and aws-sdk-go-v2, cross-checked with long-standing knowledge of those codebases. YellowCard-specific transport details (signed path with query, webhook HMAC vs plain hash, list pagination shape) are LOW-MEDIUM and are flagged inline as things to verify in Phase 1.

> Confidence tagging note: the `classify-confidence` seam returns `LOW` for all `webfetch`/`websearch` sources. The SDK-pattern claims below come from the vendors' own repositories and match prior knowledge, so they are tagged HIGH where two independent sources agree. Anything that rests on a single doc page about YellowCard is tagged LOW or MEDIUM and must not be treated as authoritative.

---

## Verdict: what the SDK should adopt

| Question | Decision | Modelled on |
|----------|----------|-------------|
| Single package or sub-packages? | **Stay single package (`package yellowcard`).** About 70 operations is small. go-github keeps 1000+ operations and about 60 services in one flat package. Sub-packages pay off only once you have hundreds of resources across products (twilio-go, aws-sdk-go-v2) or code generation. | go-github, stripe-go (root `stripe` package holds all params and types) |
| Name collisions | **Stripe-style prefix convention:** `<Resource><Action>Params` for requests, a singular resource noun for responses, and type-prefixed enum constants. WaaS types get a `Custody` prefix. | stripe-go (`CustomerCreateParams`), openai-go (`ChatCompletionNewParams`) |
| Shared types | `types.go` holds `Decimal`, `Timestamp` and shared enums. A type is shared only if the spec uses the **same component schema**. Otherwise it gets a prefix (`SendRecipient`, `ReceiveRecipient`). | go-github `Timestamp`, stripe `form` |
| Webhook verification | **Standalone package-level functions plus an `http.Handler` helper**, not a `Client` method. Webhook *management* (CRUD) is `Client.Webhooks`. | stripe-go `webhook.ConstructEvent`, go-github `ValidatePayload`/`ParseWebHook` |
| Transport | One `httpClient.do` that signs **the bytes and path of the built `*http.Request`**. It enforces a response size limit, returns `*APIError` carrying the raw body, uses its own default `*http.Client` with a timeout, and sends a versioned User-Agent. `New` returns `(*Client, error)` after validating its inputs. | openai-go `*Error` (Request/Response/RawJSON), go-github `ErrorResponse` |
| Escape hatch | Exported `Client.Do(ctx, method, path, query, body, out)` for signed calls to endpoints the SDK does not cover yet (v0.x covers about half the API). | go-github `Client.Do`, stripe `rawrequest` |
| Tests | Offline `httptest` tests driven by **verbatim spec JSON fixtures in `testdata/`**. The test server **independently verifies the signature** on every request. Known-answer vectors cover signing and webhooks. Sandbox tests are black-box, sit behind `//go:build integration` and skip when `.env.test` is absent. | stripe-go (stripe-mock contract server), Go `testdata` convention |
| Examples | `examples/<service>/main.go`, sandbox-only by default. Credentials load through a tiny stdlib `internal/dotenv` shared with the integration tests. | twilio-go `advanced-examples/`, go-github `example/` |

---

## Standard Architecture

### System Overview

```
┌──────────────────────────────────────────────────────────────────────────┐
│ Caller code                                                              │
│   client, err := yellowcard.New(key, secret, yellowcard.WithSandbox())   │
│   send, err := client.Sends.Submit(ctx, yellowcard.SendSubmitParams{…})  │
│   http.Handle("/yc", yellowcard.WebhookHandler(resolver, onEvent))       │
└──────────────┬───────────────────────────────────────────┬───────────────┘
               │ outbound (signed requests)                 │ inbound (webhooks)
┌──────────────▼───────────────────────────────┐ ┌──────────▼───────────────┐
│ FACADE  yellowcard.go                         │ │ WEBHOOK RECEIVER          │
│  Client{Payments, ReferenceData, Sends,       │ │ webhook_verify.go         │
│         Receives, Fees, Webhooks, Vaults,     │ │  VerifyWebhookSignature   │
│         Transactions}  + Client.Do (raw)      │ │  ConstructWebhookEvent    │
│ options.go  WithSandbox/WithBaseURL/          │ │  WebhookHandler           │
│             WithHTTPClient/WithUserAgent      │ │  SecretResolver           │
├───────────────────────────────────────────────┤ │ (no network, no Client    │
│ SERVICES (one file each; only layer that      │ │  required)                │
│ knows paths, envelopes, params)               │ └──────────┬───────────────┘
│ payments.go  reference.go  sends.go           │            │
│ receives.go  fees.go  webhooks.go             │            │
│ vaults.go  transactions.go                    │            │
├──────────────┬────────────────────────────────┤            │
│ SHARED MODEL │ types.go: Decimal, Timestamp,  │◄───────────┘ (event payload
│              │ shared enums; query.go helpers │               types reuse model)
├──────────────▼────────────────────────────────┤
│ TRANSPORT  client.go  httpClient.do           │
│   build URL → marshal once → sign(req) →      │
│   send → LimitReader → decode | *APIError     │
│ auth.go    sign() pure function (KAT-tested)  │
│ errors.go  *APIError{raw body}, *ValidationErr│
│ version.go Version const → User-Agent         │
└──────────────┬────────────────────────────────┘
               ▼
        *http.Client (default: own instance, 30s timeout; or WithHTTPClient)
               ▼
   https://api.yellowcard.io  |  https://sandbox.api.yellowcard.io
```

### Component Responsibilities

| Component | Owns | Must NOT | Talks to |
|-----------|------|----------|----------|
| **Facade** (`yellowcard.go`, `options.go`, `version.go`) | Building config, validating inputs (keys non-empty, base URL https or loopback http, no query or fragment), wiring services, `Client.Do` | Know any API path. Hold mutable state after `New`. | Transport (constructs it), Services (injects `*httpClient`) |
| **Services** (8 files) | Paths (`url.PathEscape`'d segments), query encoding via each params type's `values()`, unexported response envelopes, `Validate()` calls before I/O, exported request and response types | Do HTTP directly. Sign. Retry. Log. | Transport (`do`), Shared model |
| **Shared model** (`types.go`, `query.go`) | `Decimal` (wraps the decimal lib, JSON number in and out, accepts quoted strings), `Timestamp` (Unix-ms in, accepts ISO-8601 as fallback), shared enums, redacted `String()`/`LogValue()` for PII-bearing types | Import services | Nothing (leaf) |
| **Transport** (`client.go`) | Request construction, single marshal, signing hook-in, headers (Content-Type, Accept, User-Agent, auth), response size cap, error decoding, decode-into-`out` | Know resource types. Swallow raw error bodies. | `auth.go`, `errors.go`, `*http.Client` |
| **Auth** (`auth.go`) | `sign(secret []byte, timestamp, method, signedPath string, body []byte) string`, a pure function with no clock and no I/O | Re-marshal the body. Read `time.Now` inside `sign` (the caller passes the timestamp). | Nothing (leaf); called by transport |
| **Errors** (`errors.go`) | `*APIError`, `*ValidationError`, predicates built on `errors.As` | Include the raw body or secrets in `Error()` | Nothing (leaf) |
| **Webhook receiver** (`webhook_verify.go`) | Signature verification (constant-time), event envelope parsing, typed event constants, `http.Handler` wrapper with a body size cap | Require a `*Client` or network access. Fail on unknown event types. | Shared model (`Timestamp`, event payload structs) |
| **Test harness** (`helpers_test.go`, `testdata/`) | Fixture loading, a signature-verifying `httptest` server, JSON-equality assertions | Use SDK structs to build response bodies (the round-trip anti-pattern) | Transport and Services, via unexported constructors |
| **Integration suite** (`*_integration_test.go`, `internal/dotenv`) | Black-box sandbox calls through the exported API, skipping when credentials are absent | Run during plain `go test ./...` | Public API only (`package yellowcard_test`) |
| **Examples** (`examples/<service>/main.go`) | One runnable, copy-pasteable program per service | Default to production. Print secrets. | Public API, `internal/dotenv` |

**Dependency direction (strict, no cycles):**
`Facade → Services → {Shared model, Transport}`; `Transport → {Auth, Errors}`; `Webhook receiver → Shared model`. Leaves: `Auth`, `Errors`, `Shared model`. Tests and examples sit outside the graph.

---

## Recommended Project Structure

```
yellowcard-sdk/
├── yellowcard.go            # Client, New (returns error), Client.Do, base URL consts
├── options.go               # Option, WithSandbox, WithBaseURL, WithHTTPClient, WithUserAgent
├── version.go               # const Version = "0.x.y" (feeds User-Agent; bumped at release)
├── client.go                # httpClient transport: do(), size limit, header set, error decode
├── auth.go                  # sign() pure; authHeaders(req, body, now)
├── errors.go                # APIError (+Body, RequestID), ValidationError, Is* predicates via errors.As
├── types.go                 # Decimal, Timestamp, shared enums (ChannelType, CustomerType...)
├── query.go                 # tiny helpers: setIfNotEmpty(url.Values,...), escaped path join
│
├── reference.go             # ReferenceDataService: rates, networks, channels, crypto channels,
│                            #   country config, account balances
├── payments.go              # PaymentsService: /business/payments (payouts)
├── sends.go                 # SendsService: /business/send lifecycle (Africa)
├── receives.go              # ReceivesService: /business/receive lifecycle (Africa) ← refactor of receive.go
├── fees.go                  # FeesService: fee config + send fee estimate
├── webhooks.go              # WebhooksService: registration CRUD (network)
├── webhook_verify.go        # VerifyWebhookSignature, ConstructWebhookEvent, WebhookHandler (no network)
├── vaults.go                # VaultsService: WaaS vaults, crypto config, deposit addresses
├── transactions.go          # TransactionsService: WaaS custody sends, fee estimate, list
│
├── *_test.go                # offline unit tests, package yellowcard (white-box), one per source file
├── helpers_test.go          # newTestClient, route table server, fixture(), assertJSONEqual, verifySig
├── example_test.go          # godoc ExampleXxx funcs (compile-only, no network)
├── *_integration_test.go    # //go:build integration; package yellowcard_test (black-box)
├── integration_helpers_test.go  # //go:build integration; sandboxClient(t), uniqueSequenceID(t)
│
├── testdata/
│   ├── fixtures/<service>/<operation>[_<case>].json   # verbatim spec response examples
│   ├── requests/<service>/<operation>[_<case>].json   # expected request bodies (golden)
│   ├── errors/<status>_<case>.json|.html              # error bodies incl. non-JSON gateway pages
│   ├── signing_vectors.json                           # known-answer signature vectors
│   └── webhook_vectors.json                           # known-answer webhook signatures
│
├── internal/
│   └── dotenv/dotenv.go     # ~40 lines stdlib .env parser; used by integration tests + examples
│
├── examples/
│   ├── referencedata/main.go
│   ├── payments/main.go
│   ├── sends/main.go
│   ├── receives/main.go
│   ├── fees/main.go
│   ├── webhooks/main.go     # registers a webhook + runs a local verifying handler
│   ├── vaults/main.go
│   └── transactions/main.go
│
├── .github/workflows/ci.yml           # vet, test -race, staticcheck, govulncheck, build examples
├── .github/workflows/integration.yml  # workflow_dispatch + secrets; go test -tags integration
├── AGENTS.md  README.md  CHANGELOG.md  CONTRIBUTING.md  LICENSE.md
└── go.mod                   # go 1.27; require <decimal lib>
```

### Structure Rationale

- **Flat root, one file per documentation section.** This mirrors the YellowCard docs, which is a PROJECT.md constraint. Integrators can find code by the doc section name. It also keeps the unexported transport private without having to export an `internal/transport` API, which sub-packages would force. (HIGH: go-github and stripe-go root packages both work this way.)
- **`reference.go` collects six lookup endpoints in one service.** This follows the PROJECT.md decision. It replaces `rates.go`, `networks.go` and `accounts.go`, and their tests migrate.
- **`webhook_verify.go` is separate from `webhooks.go`.** Verification is pure and has no network access. Management needs the network. Splitting them lets the verification requirement be built and reviewed with no sandbox dependency.
- **`testdata/` is new.** Go tooling ignores it and the convention is idiomatic. Fixtures become reviewable artefacts that can be traced to the spec, rather than inline literals built from SDK structs.
- **`internal/dotenv` is the only sub-package.** It stays internal so it never becomes public API. Examples can import it because they live in the same module. It avoids adding `godotenv` (the zero-extra-dependency policy).
- **Black-box integration tests (`package yellowcard_test`).** They prove the *exported* surface works, which is the thing users import. White-box unit tests keep access to `sign`, `do` and unexported envelopes.

---

## Architectural Patterns

### Pattern 1: Flat namespace with a strict naming grammar (collision avoidance)

**What:** One package, a deterministic naming scheme, and a single rule for when types are shared.
**When to use:** Always, for every new service. Write the grammar into `AGENTS.md` so factory builders apply it consistently.
**Trade-offs:** Names get longer (`CustodySendCreateParams`). In return there are zero collisions, names are greppable, and godoc groups them by prefix. stripe-go and openai-go both accept the same trade-off. (HIGH)

| Kind | Grammar | Examples |
|------|---------|----------|
| Service type / Client field | `<Section>Service` / `<Section>` | `SendsService` / `Client.Sends`; `ReferenceDataService` / `Client.ReferenceData` |
| Response resource | singular noun, prefixed only if ambiguous | `Payment`, `Send`, `Receive`, `Vault`, `Webhook`, `CustodySend`, `CustodyTransaction` |
| Request params | `<Resource><Action>Params` | `SendSubmitParams`, `ReceiveSubmitParams`, `PaymentCreateParams`, `SendListParams`, `CustodySendCreateParams`, `FeeEstimateParams`, `WebhookCreateParams` |
| List result (if envelope has metadata) | `<Resource>List` | `SendList{Sends []Send; …}` |
| Enum type + constants | `<Type>` + `<Type><Value>` | `SendStatus` / `SendStatusComplete`; `ChannelType` / `ChannelTypeBank`; `CustomerType` / `CustomerTypeRetail` (replaces bare `Retail`, `CreatedAt`, `Desc`) |
| Webhook events | `WebhookEventType` + `Event<Category><State>` | `EventSendComplete = "SEND.COMPLETE"`, `EventReceiveFailed`, `EventCustodyComplete` |
| Methods | docs verb, ctx first | `Submit`, `Get`, `GetBySequenceID`, `Accept`, `Deny`, `Cancel`, `Refund`, `List`, `FailPendingLiquidity`, `Estimate` |

**Specific collision rulings:**
- **Payments vs Sends.** YellowCard renamed `PAYMENT.*` to `SEND.*` in v2 webhook events, so the two may share underlying schemas. **Rule: share a Go type only when both operations `$ref` the same OpenAPI component schema.** The Phase 1 gap audit produces a schema map (operation → component) that settles this mechanically. If shared, name the type after the component. If not, use `Payment` and `Send` separately, plus `PaymentRecipient`/`SendRecipient` where they diverge. Never use a type alias (`type Send = Payment`) to paper over schemas that merely look similar, because aliases block later divergence.
- **Send (Africa payouts) vs custody "send" (WaaS Transactions).** All WaaS types carry the `Custody` prefix (`CustodySend`, `CustodyTransaction`, `CustodyFeeEstimate`, `CustodyTransactionStatus`). Keep `Client.Transactions` flat, as the docs section is named, and make its doc comment say "Wallets-as-a-Service custody transactions". Do **not** nest (`client.WaaS.Vaults`): nesting adds a level for two services, and go-github's flat 60-service `Client` shows flat scales.

### Pattern 2: Marshal once, sign the request that is actually sent

**What:** The transport builds the `*http.Request` first, then signs **exactly** `req.URL.EscapedPath()` (plus `"?" + req.URL.RawQuery` only if the spec says the query is signed) and **exactly** the body bytes it attaches. The method string comes from `req.Method`. The signer is a pure function. The timestamp comes from an injectable `now func() time.Time` on `httpClient`, set to `time.Now` in production.
**When to use:** Every request. This is the core-value invariant: if the path or bytes the signer sees differ from what goes on the wire, the result is a 401 that looks like a credentials problem.
**Trade-offs:** None worth mentioning. It removes the current bug class (the body is re-marshalled into a JSON string, and the signed path is built separately from the escaped path).

```go
func (c *httpClient) do(ctx context.Context, method, path string, q url.Values, in, out any) error {
	var body []byte
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil { return fmt.Errorf("yellowcard: marshal request: %w", err) }
		body = b
	}
	u := c.baseURL.JoinPath(path) // path segments already url.PathEscape'd by service
	if len(q) > 0 { u.RawQuery = q.Encode() }
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil { return fmt.Errorf("yellowcard: build request: %w", err) }
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if body != nil { req.Header.Set("Content-Type", "application/json") }
	ts := c.now().UTC().Format(time.RFC3339)
	signBody := body
	if method != http.MethodPost && method != http.MethodPut { signBody = nil } // spec: body hash only POST/PUT
	req.Header.Set("X-YC-Timestamp", ts)
	req.Header.Set("Authorization", "YcHmacV1 "+c.apiKey+":"+sign(c.secret, ts, method, signedPath(req.URL), signBody))

	resp, err := c.http.Do(req)
	if err != nil { return fmt.Errorf("yellowcard: %s %s: %w", method, path, err) }
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, c.maxResponseBytes+1))
	if err != nil { return fmt.Errorf("yellowcard: read response: %w", err) }
	if int64(len(raw)) > c.maxResponseBytes { return ErrResponseTooLarge }
	if resp.StatusCode >= 400 { return newAPIError(resp, raw) }
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("yellowcard: decode %s %s: %w", method, path, err)
		}
	}
	return nil
}
```

Things to verify in Phase 1 (LOW-MEDIUM confidence, must be confirmed against the sandbox with a known-answer vector):
1. Is the query string part of the signed path? The current code signs it, but this is not confirmed. `signedPath()` isolates the decision to one function.
2. Is the exact `X-YC-Timestamp` format ISO-8601 with seconds or with milliseconds, and how wide is the 5-minute skew window?
3. Does DELETE carry a body hash? The spec says POST/PUT only.

### Pattern 3: Errors that keep the evidence

**What:** `*APIError` carries `StatusCode`, `Code`, `Message` (parsed best-effort), `Body []byte` (raw and capped, so non-JSON gateway HTML survives), `RequestID` (if YellowCard returns a request-ID header, which needs verifying), and `Method`/`Path`, but **not** headers, which contain `Authorization`. `Error()` prints status, code, message and method/path. It never prints the body or secrets. Predicates use `errors.As` so wrapped errors match.
**When to use:** All non-2xx responses. Add `IsRateLimited` (429), `IsConflict` (409, for duplicate `sequenceId`) and `IsValidation` (local) alongside `IsNotFound`/`IsUnauthorized`.
**Trade-offs:** openai-go exposes the whole `*http.Request`/`*http.Response` and has to warn users that dumping them leaks credentials. Carrying only the raw body plus metadata is safer and enough for debugging. (HIGH for the pattern; the YellowCard error JSON shape is MEDIUM until fixtures are captured.)

```go
type APIError struct {
	StatusCode int
	Code       string `json:"code"`
	Message    string `json:"message"`
	RequestID  string // from response header if present
	Method     string
	Path       string
	Body       []byte // raw response body (bounded by maxErrorBodyBytes, e.g. 64 KiB)
}
func IsNotFound(err error) bool { var e *APIError; return errors.As(err, &e) && e.StatusCode == http.StatusNotFound }
```

### Pattern 4: Value types for money and time that own their JSON

**What:**
- `Decimal`: `type Decimal struct{ decimal.Decimal }` (embedding keeps arithmetic methods). `MarshalJSON` emits a JSON **number**. `UnmarshalJSON` accepts a number, a quoted string, or `null`. It exposes `IsZero()`, so request fields can use Go 1.24+'s **`json:",omitzero"`** tag to omit unset amounts without pointers.
- `Timestamp`: `type Timestamp struct{ time.Time }`. It decodes Unix-ms numbers (the documented format for `createdAt`, `updatedAt` and `executedAt`), numeric strings, and RFC 3339 strings, so one type survives endpoint inconsistency. It encodes as Unix-ms. `IsZero()` comes from `time.Time`, so `omitzero` works.
**When to use:** Every amount, rate, fee and timestamp field. Never use `float64`/`int` for money or `time.Time` for API timestamps.
**Trade-offs:** The wrapper costs a `.Decimal` hop for some operations. It buys two things. First, it avoids the library-hostile global `decimal.MarshalJSONWithoutQuotes`: a library must never flip a package-global in a dependency. Second, the decimal library choice stays swappable. (HIGH: Go 1.24 `omitzero` is in the release notes; the global-flag hazard is in shopspring's documented API.)

### Pattern 5: Params own their encoding and validation (no reflection)

**What:** Each `XxxParams` has an unexported `values() url.Values` method (for list and query params) and, where the spec marks fields required, `Validate() error` returning `errors.Join` of `*ValidationError`. The service method calls `Validate()` before any I/O.
**When to use:** All query-bearing and body-bearing operations.
**Trade-offs:** Slightly more code than a reflection-based `url` tag encoder (go-github uses `go-querystring`, which is an extra dependency). It is explicit, dependency-free and trivially testable. Validation stays limited to **spec-required fields and enum membership**. Country-specific business rules (the current Nigeria rule) are an anti-pattern because they drift from the server. Let the API reject those and surface its message.

### Pattern 6: Webhook verification as pure functions plus a handler adapter

**What it must accommodate (YellowCard specifics, MEDIUM confidence from docs.yellowcard.engineering):**
- Header `X-YC-Signature`: base64 of a SHA-256 over the request body, keyed with the **API secret of the key the original request was made with**. There is no separate webhook secret.
- The payload's `apiKey` field identifies which key signed it, so the receiver may need to look up one of several secrets.
- There is no timestamp header, so there is no built-in replay window. Deduplication is the integrator's job.
- Custody webhooks are delivered once, with no retries.
- Event families: `SEND.*`, `RECEIVE.*` (v2) and the legacy `PAYMENT.*`/`COLLECTION.*`, plus `CUSTODY.CREATED|PROCESSING|COMPLETE|FAILED`, and later `CRYPTO_SEND.*`, `CONVERT.*` and `VIBAN.*`.
- Unknown: whether it is HMAC-SHA256(secret, body) or SHA-256 over secret plus body. **Resolve with a captured sandbox delivery and lock it in `testdata/webhook_vectors.json`.**

**API shape (recommended):**

```go
// Pure, no network, no Client needed (receiver may be a different process).
func VerifyWebhookSignature(body []byte, signature string, secret []byte) error        // hmac.Equal, ErrWebhookSignature*
func ConstructWebhookEvent(body []byte, signature string, secrets SecretResolver) (*WebhookEvent, error)

// SecretResolver maps the payload's apiKey to its secret. StaticSecret covers the 1-key case.
type SecretResolver func(apiKeyID string) (secret []byte, ok bool)
func StaticSecret(apiKeyID string, secret []byte) SecretResolver

// http.Handler adapter: MaxBytesReader (1 MiB) → read → Construct → fn → 200 / 400 / 401 / 500.
func WebhookHandler(secrets SecretResolver, fn func(context.Context, *WebhookEvent) error) http.Handler

type WebhookEvent struct {
	ID         string
	SequenceID string
	Type       WebhookEventType // "SEND.COMPLETE" etc.
	Status     string
	ErrorCode  string
	SessionID  string
	ExecutedAt Timestamp
	APIKeyID   string          // public key id, safe to log
	Raw        json.RawMessage // full payload for fields the SDK doesn't model yet
}
func (e *WebhookEvent) Category() string                      // "SEND", "RECEIVE", "CUSTODY", ...
func (e *WebhookEvent) CustodyTransaction() (*CustodyTransaction, error) // decode Raw for CUSTODY.*
```

**Why standalone and not a `Client` method:** Webhook receivers are often separate deployments with no outbound client. Verification needs no transport. Both stripe-go (`webhook.ConstructEvent`) and go-github (`ValidatePayload`, `ParseWebHook`) are package-level for the same reason. openai-go's `client.Webhooks.Unwrap` exists because its secret is configured on the client, and YellowCard's multi-key resolution does not fit that model. (HIGH for the precedent.) Event switching is a `switch ev.Type { case yellowcard.EventSendComplete: … }` on typed string constants, plus typed accessors that decode `Raw` lazily. **Unknown event types are never an error**, for forward compatibility.

**Order of operations inside `ConstructWebhookEvent`:** (1) size-check the body, (2) minimally decode only `{"apiKey": "..."}` to select the secret, (3) verify the signature over the **raw bytes**, (4) only then fully decode. Never act on step (2) data beyond the secret lookup.

---

## Data Flow

### Outbound request flow

```
caller ── client.Sends.Submit(ctx, p) ──► SendsService.Submit
                                             │ p.Validate()  ──fail──► *ValidationError (joined), no I/O
                                             ▼
                                   s.client.do(ctx, POST, "/business/send", nil, p, &env)
                                             │ json.Marshal(p) once → body []byte
                                             │ build *http.Request (baseURL.JoinPath, RawQuery)
                                             │ ts := now(); sig := sign(secret, ts, method, signedPath(req.URL), bodyIfPOST/PUT)
                                             │ headers: X-YC-Timestamp, Authorization, UA, Accept, Content-Type
                                             ▼
                                        *http.Client.Do ──► YellowCard
                                             ▼
                              LimitReader(maxResponseBytes) → raw []byte
                         ┌───────────────────┴───────────────────┐
                     status ≥ 400                            status < 400
             newAPIError(resp, raw) ──► caller       json.Unmarshal(raw, &env) → unwrap envelope
                                                         (Decimal / Timestamp decode here)
                                                                     ▼
                                                             (*Send, nil) ──► caller
```

### Inbound webhook flow

```
YellowCard ── POST /your/path (X-YC-Signature, JSON body) ──► WebhookHandler
   MaxBytesReader(1 MiB) → raw body
   peek {"apiKey"} → SecretResolver(apiKeyID) ──miss──► 401
   VerifyWebhookSignature(raw, sig, secret) ──bad──► 401
   json.Unmarshal(raw, &WebhookEvent{Raw: raw})
   fn(ctx, ev) ──err──► 500 (YellowCard may retry; custody won't)
             └─ok──► 200
```

### State management

There is none beyond immutable configuration. `Client` and `httpClient` are fully built in `New` and never mutated, so they are safe for concurrent use. Per-call state lives in locals and `ctx`. No package-level mutable state (and no touching dependency globals such as `decimal.MarshalJSONWithoutQuotes`).

### Key data flows

1. **Reference data → write calls.** Channel IDs, network IDs, rates and country config from `ReferenceData` are inputs to `Payments`, `Sends` and `Receives`. This is a code dependency only through shared enums, but a **hard runtime dependency for integration tests**: integration tests for Sends and Receives first fetch a valid channel from the sandbox.
2. **Sends → Fees.** A fee estimate is computed for a send-shaped request, so `FeeEstimateParams` reuses send enums and amounts.
3. **Vaults → Transactions.** Custody sends need a vault ID or address from `Vaults`. The Transactions integration tests create or look up a vault first.
4. **All write services → Webhooks.** Webhook events reference `id`/`sequenceId` of sends, receives and custody transactions. The event envelope is generic. Typed accessors (`CustodyTransaction()`) depend on the WaaS types.

---

## Test Architecture

### Layer 1: Offline unit tests (default `go test ./...`)

- **Fixtures come from the spec, not from SDK structs.** Each operation gets `testdata/fixtures/<service>/<op>.json`, copied **verbatim** from the OpenAPI example or a captured sandbox response (secrets and PII scrubbed). The test asserts decoded fields against **literal expected values** (`want := "12.50"`, `want := time.UnixMilli(1732780800000)`). This is what catches wrong envelopes, ms-vs-time and int-vs-decimal bugs, which the current round-trip tests miss.
- **Request goldens.** `testdata/requests/<service>/<op>.json` holds the expected body. The handler asserts `assertJSONEqual(t, gotBody, golden)`, a semantic comparison after unmarshalling into `any`. This catches field-name typos and `omitzero` mistakes.
- **A signature-verifying test server.** `helpers_test.go` provides a route-table server:

```go
type route struct {
	method, path string
	query        url.Values // exact match
	reqGolden    string     // testdata/requests/... ("" = no body expected)
	status       int
	respFixture  string     // testdata/fixtures/...
}
func newTestClient(t *testing.T, routes ...route) *Client // t.Cleanup(srv.Close)
```

  On **every** request it re-computes the signature with an **independent test-only reference implementation** of the YcHmacV1 spec (`refSign`, written from the spec text, not calling `sign`) and fails if the headers differ. Every service test therefore exercises auth too. It also asserts `User-Agent` and the absence of `Content-Type` on GET.
- **Known-answer vectors.** `testdata/signing_vectors.json` holds `{secret, timestamp, method, path, body, expected}` entries, generated once with an external tool (`openssl dgst -sha256 -hmac … | base64`) and confirmed by a successful sandbox call. `auth_test.go` iterates the vectors. `webhook_vectors.json` does the same for webhook signatures. These never change unless the spec changes.
- **Transport edge cases** in `client_test.go`: an oversize response gives `ErrResponseTooLarge`; an HTML 502 gives `*APIError` with `Body` preserved; context cancellation; an escaped path segment (`"a/b"` becomes `a%2Fb` and the signature still matches); `New` rejecting a bad base URL.
- **Fuzz targets** (native `go test -fuzz`): `Decimal.UnmarshalJSON`, `Timestamp.UnmarshalJSON`, `ConstructWebhookEvent` (no panics, and no acceptance without a valid signature).
- **Godoc examples** in `example_test.go`: compile-only `ExampleSendsService_Submit` and similar functions, with no `// Output:` line, so they never touch the network.
- Use `t.Context()` (Go 1.24+), `t.Helper()` in helpers, and `t.Errorf` (never `t.Fatal`) inside handlers.

### Layer 2: Opt-in sandbox integration tests

- Files `<service>_integration_test.go` with `//go:build integration` and `package yellowcard_test`. Run with `go test -tags integration ./...`.
- **Both a build tag and an env check.** The tag keeps the files out of default builds and `go vet`. `sandboxClient(t)` loads `.env.test` through `internal/dotenv` (searching upward to the module root), then the process env. It calls `t.Skip` if `YC_API_KEY`/`YC_SECRET_KEY` are absent, so `-tags integration` without credentials still passes cleanly. It **hard-codes `WithSandbox()`** and refuses any production base URL.
- State-mutating tests (submit and accept sends, create vaults) are additionally gated by `YC_SANDBOX_WRITE=1`. Every created resource uses `uniqueSequenceID(t)` (`sdkit-<unixms>-<rand>`) to avoid duplicate-sequence conflicts across runs.
- Tests are ordered by dependency inside each file with `t.Run` subtests: create → get → get-by-sequence → list contains it → accept/deny.
- CI runs this only on `workflow_dispatch` or schedule with repository secrets, never on fork PRs.

### Layer 3: Examples as smoke tests

`go build ./...` and `go vet ./...` in CI compile every example. During the release phase, each example is run manually against the sandbox once.

---

## Examples Layout

- One `examples/<service>/main.go` per documentation section, `package main`, under 100 lines, showing the happy path plus error inspection (`errors.As(err, &apiErr)`).
- Credential loading: `_ = dotenv.Load(".env.test")` (from `internal/dotenv`; missing file is a no-op) followed by `os.Getenv("YC_API_KEY")`. Exit with a clear message if the key is empty. The one-line dotenv call is the only non-copyable line, and README says it can be replaced with `export` in the shell.
- Always `yellowcard.New(key, secret, yellowcard.WithSandbox())`. A `-prod` flag is deliberately **not** provided.
- Never print secrets or full PII-bearing structs. Print IDs and statuses.
- `examples/webhooks` both registers a webhook (management) and starts `http.ListenAndServe` with `WebhookHandler(StaticSecret(...), ...)`, demonstrating the verify path end to end.
- `.env.test.example` is committed with placeholder keys. `.env.test` stays gitignored.

---

## Suggested Build Order

Each step depends only on steps above it. Every service step ships **methods, types, fixture-driven unit tests, an integration test and its example together**. Do not defer examples or integration tests to the release phase, or the release becomes a scramble to find out which calls actually work.

```
1. FOUNDATIONS ─────────────────────────────────────────────────────────────
   1a Gap audit + schema map (op → component schema → Go type; shared-type rulings)
   1b errors.go   APIError{Body,RequestID,Method,Path}, errors.As predicates
   1c types.go    Decimal (+decimal dep), Timestamp, prefixed enums
   1d auth.go     pure sign([]byte body), signedPath(); KAT vectors in testdata
   1e client.go   marshal-once, sign-from-request, LimitReader, UA, version.go,
                  default http.Client{Timeout}, New() → (*Client, error) w/ URL validation,
                  correct SandboxBaseURL, exported Client.Do
   1f test harness helpers_test.go (route server + refSign), testdata layout
   1g internal/dotenv + integration harness + ONE sandbox smoke call (GET)
      ► gate: a signed GET succeeds against sandbox.api.yellowcard.io
          │
2. REFERENCE DATA (GET-only; proves query signing, envelopes, Decimal/Timestamp
   on real data; yields channel/network IDs that step 3's integration tests need)
          │
3. MONEY MOVEMENT (POST signing with body hash; validation; lifecycles)
   3a Receives  (refactor/replace audited receive.go WIP)
   3b Sends     (Africa lifecycle)
   3c Payments  (/business/payments; share types with 3b only per schema map)
      ► gate: a signed POST succeeds; a submit→get→accept/deny lifecycle passes
          │
4. FEES (reuses send enums/amount types from 3b)
          │
5. WEBHOOKS
   5a Verification core (pure: VerifyWebhookSignature, ConstructWebhookEvent,
      SecretResolver, WebhookHandler, SEND/RECEIVE event constants) — no sandbox
      dependency, can run in parallel with 2–4 once 1c exists
   5b Management CRUD (WebhooksService; network)
   5c Webhook KAT from a captured sandbox delivery (resolves HMAC-vs-hash)
          │
6. WALLETS AS A SERVICE
   6a Vaults (create/list/get, crypto config, deposit addresses)
   6b Transactions (custody sends, fee estimate, list) — needs vault IDs from 6a
   6c WebhookEvent.CustodyTransaction() accessor + CUSTODY.* constants (needs 6b types)
          │
7. RELEASE
   CI workflows (vet, -race, staticcheck, govulncheck, build examples; manual integration job),
   README coverage table generated from schema map, godoc pass, CHANGELOG, CONTRIBUTING,
   AGENTS.md naming grammar, Version bump, v0.1.0 tag
```

**Why this order:**
- **Signing is the single point of failure.** Steps 1d, 1e and 1g end in a real sandbox call, so every later service builds on verified auth. Today's tests pass while every real call would fail. The 1g gate makes that impossible to repeat.
- **GET before POST.** Reference data exercises signing without body hashing and validates the `Decimal`/`Timestamp` decoders against live data before money-moving types depend on them.
- **Receives first within step 3,** because there is already ~500 lines of WIP to audit and refactor, which surfaces the naming and type rulings that Sends and Payments then follow.
- **Webhook verification is decoupled.** It is pure and depends only on `types.go`, so the factory can build it in parallel. The custody accessor is explicitly deferred to 6c to avoid a forward dependency on WaaS types.
- **WaaS last among services.** It is an independent product surface, with custody types that nothing earlier needs, and an internal Vaults → Transactions dependency.

**Cross-requirement dependencies for the factory backlog (explicit):**
`1b,1c,1d → 1e → 1f → every service`; `1g → every integration test`; `2 → 3a/3b/3c integration tests`; `3b → 4`; `1c → 5a`; `6a → 6b → 6c`; `1a schema map → 3c shared-type decision`.

---

## Scaling Considerations

For an SDK, "scale" means API surface growth and the number of consumers, not traffic.

| Scale | Architecture adjustments |
|-------|--------------------------|
| v0.x: ~70 ops, 8 services | Flat package as described. No generator. |
| v1: ~150 ops (settlements, quotes, RFQ, sub-wallets, virtual accounts, travel rule...) | Still flat. Add services by the same grammar. Consider a small `go generate` check that the README coverage table matches the schema map. |
| 300+ ops or regional variants (Asia, LatAm, USD) | Regional variants become **params variants on the same service** (`SendSubmitParams` with region-specific optional fields, or `SendSubmitLatAmParams`), not new packages. Only if godoc becomes unusable, move WaaS to `waas/`, which requires an `internal/transport` with an exported-to-module API. Do not pre-build this. |

### Scaling priorities

1. **First to break: naming consistency** as more agents add services. Mitigate with the naming grammar in `AGENTS.md`, plus a reviewer-lens checklist item.
2. **Second: fixture drift** from the live API. Mitigate with integration tests that log unknown response fields: decode the raw body a second time with `DisallowUnknownFields` and `t.Log` the difference, without failing.

---

## Anti-Patterns

### Anti-Pattern 1: Round-trip tests (encode SDK struct → decode SDK struct)
**What people do:** `json.NewEncoder(w).Encode([]Network{...})` in the test handler.
**Why it's wrong:** The test agrees with whatever shape the SDK has, wrong or not. This is exactly why the current suite passes with a wrong envelope, wrong timestamp type and wrong amount types.
**Do this instead:** Use verbatim spec or sandbox JSON fixtures from `testdata/` with literal expected values.

### Anti-Pattern 2: Signing a reconstruction instead of the request
**What people do:** Pass a separately built path string or re-marshalled body to the signer.
**Why it's wrong:** Any escaping, query ordering or marshal difference produces a 401 that looks like a credentials problem.
**Do this instead:** Sign `req.URL` and the exact `[]byte` attached to `req.Body`. Back it with KAT vectors and a signature-verifying test server.

### Anti-Pattern 3: Using `http.DefaultClient` and no response cap
**What people do:** Default to the process-global client (no timeout) and `io.ReadAll` the response.
**Why it's wrong:** A hung connection blocks forever when the caller forgets a ctx deadline. A hostile or misconfigured upstream can exhaust memory. Mutating `DefaultClient` from an option also leaks across the process.
**Do this instead:** Use an SDK-owned `&http.Client{Timeout: 30 * time.Second}` default, `io.LimitReader` (default 10 MiB, `WithMaxResponseBytes` if needed), and `http.MaxBytesReader` in `WebhookHandler`.

### Anti-Pattern 4: Hidden retries, logging or caching
**What people do:** Add auto-retry like stripe-go and openai-go do.
**Why it's wrong here:** PROJECT.md scopes this out. Retrying a POST that moves money without a server-side idempotency key is dangerous. YellowCard's idempotency handle is the caller's `sequenceId`, so the caller must own retry policy.
**Do this instead:** Return typed errors (`IsRateLimited`, `IsConflict`) and document the `WithHTTPClient` RoundTripper approach for callers who want retries.

### Anti-Pattern 5: Sub-packages per service at this size
**What people do:** Use `yellowcard/sends`, `yellowcard/receives` and so on, like twilio-go.
**Why it's wrong:** Transport and shared types would have to become exported or `internal` cross-package API. Imports multiply for users. twilio and AWS do this because they are generated and cover hundreds of products, and neither applies here.
**Do this instead:** Flat package plus the naming grammar.

### Anti-Pattern 6: Business-rule validation that mirrors server logic
**What people do:** Encode per-country rules (Nigeria additional ID and similar) client-side.
**Why it's wrong:** These drift silently. Valid requests get rejected locally, and fixes need SDK releases.
**Do this instead:** Validate only spec-required fields and enum membership. Surface server validation errors through `*APIError.Message`/`Body`.

### Anti-Pattern 7: Leaking secrets and PII through formatting
**What people do:** Expose `Payment.ApiKey`, print `%+v` of `Recipient`, or include the request in errors.
**Why it's wrong:** Logs become a credential and PII sink (a PROJECT.md security constraint).
**Do this instead:** Make `Client`, `httpClient`, `Sender` and `Recipient` implement `String()`/`GoString()` and `slog.LogValuer` with redaction. `APIError` carries no request headers. Store secrets as `[]byte` and never in an exported field.

---

## Integration Points

### External services

| Service | Integration pattern | Notes |
|---------|---------------------|-------|
| YellowCard API (prod `api.yellowcard.io`, sandbox `sandbox.api.yellowcard.io`) | Signed JSON REST via `httpClient.do` | Timestamp skew window is 5 min (spec), so callers' clocks matter. Document NTP in the README. |
| YellowCard webhooks (inbound) | `WebhookHandler` / `ConstructWebhookEvent` | Production deliveries come from a static IP (allow-list advice for the README). There is no replay timestamp, so deduplicate on `id` + `event`. Custody events are delivered once only, so recommend periodic reconciliation through `Transactions.List`. |
| Decimal library (one runtime dep) | Wrapped by `yellowcard.Decimal` | Never set its package globals. The STACK researcher picks the library; this architecture isolates it behind the wrapper. |

### Internal boundaries

| Boundary | Communication | Notes |
|----------|---------------|-------|
| Facade ↔ Services | Facade injects one shared `*httpClient` pointer | Services are stateless and never construct transports |
| Services ↔ Transport | `do(ctx, method, escapedPath, url.Values, in, out)` | Services escape each path segment. Transport never re-escapes. |
| Transport ↔ Auth | `sign(secret, ts, method, signedPath, body)` | Pure. The clock is injected at the transport (`now`), so KAT tests need no time stubbing |
| Webhook receiver ↔ Shared model | Reuses `Timestamp`, event constants and WaaS types | No dependency on Transport or Client |
| Tests ↔ Library | White-box unit tests (`package yellowcard`). Black-box integration tests (`package yellowcard_test`) | Integration tests prove the exported surface |
| Examples / integration ↔ `internal/dotenv` | Direct import within the module | Never exported, stdlib-only |

---

## Sources

- stripe-go README (v87; `stripe.NewClient`, `sc.V1Customers`, `<Resource><Action>Params`, range-over-func list iterators, stripe-mock testing): https://github.com/stripe/stripe-go (fetched; seam tier LOW, matches prior knowledge, treated HIGH for structure)
- stripe-go `webhook` package (standalone `ConstructEvent`/`ValidatePayload`, `DefaultTolerance` 300s, sentinel errors, `GenerateTestSignedPayload`): https://pkg.go.dev/github.com/stripe/stripe-go/v83/webhook (fetched; HIGH)
- go-github package index (single flat `github` package with ~60 services; package-level `ValidatePayload`, `ValidateSignature`, `WebHookType`, `ParseWebHook`; `CheckResponse`; `Ptr`): https://pkg.go.dev/github.com/google/go-github/v76/github (fetched; HIGH)
- openai-go README (v3; `option`/`param` packages; resource-path type prefixes; selected resources moved to sub-packages to avoid collisions; `*openai.Error` with RawJSON/Dump warnings; no default timeout, 2 retries; `client.Webhooks.Unwrap`): https://github.com/openai/openai-go (fetched; HIGH for structure)
- twilio-go README (generated `rest/<product>/<version>` sub-packages; `client.RequestValidator`; `TwilioRestError`; List/Stream/Page): https://github.com/twilio/twilio-go (fetched; HIGH for structure)
- aws-sdk-go-v2 (per-service modules under `service/`, smithy middleware): prior knowledge, not re-fetched this session (MEDIUM; only used as a counter-example)
- YellowCard webhooks overview (signing key = partner API key secret; `apiKey` field identifies the signer; VIBAN events; `executedAt` Unix ms): https://docs.yellowcard.engineering/docs/webhooks (fetched; MEDIUM)
- YellowCard webhooks guide (`X-YC-Signature`, base64 SHA-256 of body with secret; `SEND.*`/`RECEIVE.*`/`CUSTODY.*` events; custody delivered once with no retry; standard payload fields): https://docs.yellowcard.engineering/docs/webhooks-api (fetched; MEDIUM. HMAC construction is ambiguous and must be verified)
- Project context: `.planning/PROJECT.md`, `.planning/codebase/{ARCHITECTURE,STRUCTURE,TESTING,CONCERNS,INTEGRATIONS}.md`
- Go 1.24 release notes (`omitzero` JSON tag honoring `IsZero()`, `testing.T.Context`): prior knowledge (HIGH)

---
*Architecture research for: Go SDK for the YellowCard B2B Payments API (v0.x milestone)*
*Researched: 2026-11-28*
