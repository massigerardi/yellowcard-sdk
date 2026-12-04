---
last_mapped_commit: f01d28a2caded7ebb25f9297d615807795537187
last_mapped_at: 2026-11-28
---
<!-- refreshed: 2026-11-28 -->
# Architecture

**Analysis Date:** 2026-11-28

## System Overview

```text
┌─────────────────────────────────────────────────────────────┐
│                  Public API (package yellowcard)             │
│  `yellowcard.go` Client + New()   `options.go` Option funcs  │
├──────────────┬──────────────┬───────────────┬───────────────┤
│  Payments    │    Rates     │   Networks    │   Accounts    │
│ `receive.go` │  `rates.go`  │ `networks.go` │ `accounts.go` │
└──────┬───────┴──────┬───────┴───────┬───────┴───────┬───────┘
       │              │               │               │
       └──────────────┴───────┬───────┴───────────────┘
                              ▼
┌─────────────────────────────────────────────────────────────┐
│             Shared HTTP transport (`httpClient`)             │
│  `client.go`: do(), get/post/put/delete, JSON, error decode  │
│  `auth.go`: request signing (authHeaders / sign)             │
│  `errors.go`: *APIError, *ValidationError, IsNotFound/...    │
└──────────────────────────────┬──────────────────────────────┘
                               ▼
┌─────────────────────────────────────────────────────────────┐
│   net/http (http.Client from config)  →  YellowCard REST API │
│   https://api.yellowcard.io  |  https://sandbox.yellowcard.io│
└─────────────────────────────────────────────────────────────┘
```

## Pattern Overview

**Overall:** Single-package Go client library (flat layout), composition of thin per-resource service structs over one shared HTTP transport. No internal sub-packages, no goroutines owned by the library, no background work.

**Key Characteristics:**
- One importable package, `github.com/massigerardi/yellowcard-sdk` (`package yellowcard`), declared in `go.mod` (`go 1.22`). Everything lives in the repo root.
- Construction via functional options: `New(apiKey, secretKey string, opts ...Option) *Client` in `yellowcard.go`, with `Option func(*config)` defined in `options.go`.
- Every service is a struct holding a single unexported `*httpClient` field (`client *httpClient`). Services are the only layer that knows API paths and request/response shapes.
- All services share one `*httpClient` instance created in `New()`, so credentials, base URL, and the `*http.Client` are configured once.
- Client is safe to share across goroutines as long as the caller does not mutate the returned service structs; the library itself holds no mutable package-level state.
- Context-first API: every network-bound method takes `ctx context.Context` as its first parameter and passes it to `http.NewRequestWithContext`.
- Errors are returned, not panicked. API errors are typed (`*APIError`), local validation errors are typed (`*ValidationError`), and other failures are wrapped with a `yellowcard:` prefix via `fmt.Errorf("...: %w", err)`.

## Layers

**Public facade (`Client`):**
- Purpose: Single entry point; wires configuration and exposes resource services as exported fields.
- Location: `yellowcard.go`
- Contains: `Client` struct, `New()` constructor, `DefaultBaseURL` and `SandboxBaseURL` constants.
- Depends on: `options.go` (config and Option), `client.go` (`newHTTPClient`), every service type.
- Used by: Library consumers (see `examples/quickstart/main.go`).

**Configuration:**
- Purpose: Collect base URL and HTTP client before building the transport.
- Location: `options.go`
- Contains: unexported `config` struct, `defaultConfig()` (base URL `DefaultBaseURL`, `http.DefaultClient`), `WithBaseURL`, `WithSandbox`, `WithHTTPClient`.
- Depends on: `net/http`.
- Used by: `New()` only.

**Transport (`httpClient`):**
- Purpose: Build, sign, send, and decode every API call. This is the only place HTTP is performed.
- Location: `client.go`
- Contains: `httpClient` struct (`apiKey`, `secretKey`, `baseURL`, `http`), `do()`, and the `get`/`post`/`put`/`delete` wrappers.
- Depends on: `auth.go` (`authHeaders`), `errors.go` (`APIError`).
- Used by: All four service types.

**Authentication:**
- Purpose: Produce the per-request signature headers.
- Location: `auth.go`
- Contains: `sign(secretKey, method, path, date string, body interface{}) string` (HMAC-SHA256, base64) and `authHeaders(apiKey, secretKey, method, path, body string) map[string]string`.
- Depends on: `crypto/hmac`, `crypto/sha256`, `encoding/base64`, `time`.
- Used by: `httpClient.do()` only.

**Resource services (domain layer):**
- Purpose: Map each API resource to Go methods and types.
- Location: `receive.go` (Payments), `rates.go` (Rates), `networks.go` (Networks and Channels), `accounts.go` (Accounts).
- Contains: service struct, resource structs (`Payment`, `Recipient`, `ReceivePaymentRequest`, `Rate`, `Network`, `Channel`, `Account`), query types (`ReceiveQuery`), and the endpoint paths.
- Depends on: `httpClient` (via `s.client`), `errors.go` (`ValidationError` for `ReceivePaymentRequest.Validate`).
- Used by: `Client` fields (`Payments`, `Rates`, `Networks`, `Accounts`) and external callers.

**Errors:**
- Purpose: Typed error values and sentinel-style predicates.
- Location: `errors.go`
- Contains: `APIError` (status code, `code`, `message`), `ValidationError` (field, message), `IsNotFound`, `IsUnauthorized`, `asAPIError`.
- Depends on: `fmt`.
- Used by: `client.go` (builds `APIError` on status >= 400), `receive.go` (builds `ValidationError`).

## Data Flow

### Primary Request Path (authenticated JSON call)

1. Caller invokes a service method, e.g. `client.Rates.List(ctx, "USD")` (`rates.go`).
2. The service builds the path (and query string via `net/url.Values`) and calls a helper such as `s.client.get(ctx, path, &resp)` (`client.go`).
3. `httpClient.do()` marshals the body with `json.Marshal` when non-nil and keeps the raw JSON string (`client.go`).
4. `do()` creates the request with `http.NewRequestWithContext(ctx, method, c.baseURL+path, body)`, sets `Content-Type` and `Accept` to `application/json`, and merges headers from `authHeaders(...)` (`auth.go`).
5. `c.http.Do(req)` sends the request; the response body is read fully with `io.ReadAll`.
6. Status `>= 400`: body is best-effort unmarshalled into `APIError` and returned (`client.go`). Callers test with `yellowcard.IsNotFound(err)` / `IsUnauthorized(err)`.
7. Status `< 400`: non-empty body is unmarshalled into `out` and the service returns a typed value (`rates.go` unwraps the `rates` envelope and returns `[]Rate`).

### Validated Write Path (receive payment creation)

1. `client.Payments.Create(ctx, req)` (`receive.go`) calls `req.Validate()` first.
2. `Validate()` accumulates every violation as a `*ValidationError` and returns `errors.Join(errs...)`. No network I/O happens on failure.
3. On success, `s.client.post(ctx, "/business/receive", req, &p)` performs the POST through the shared transport.

### State Management

- The library holds no session state. Credentials and base URL are fixed in `httpClient` at construction time.
- Per-call state lives only in local variables and the caller's `context.Context` (cancellation and deadlines).
- Timestamps are generated per request inside `authHeaders` (`time.Now().UTC()`), not cached.

## Key Abstractions

**`httpClient`:**
- Purpose: Shared authenticated transport for all services.
- Examples: `client.go`
- Pattern: Private struct, one instance per `Client`, injected into services by pointer.

**Service structs (`PaymentsService`, `RatesService`, `NetworksService`, `AccountsService`):**
- Purpose: Resource-scoped method sets.
- Examples: `receive.go`, `rates.go`, `networks.go`, `accounts.go`
- Pattern: `type XxxService struct{ client *httpClient }` with exported methods taking `ctx` first. Each file declares its own request/response types.

**Functional options:**
- Purpose: Optional configuration without breaking the `New` signature.
- Examples: `options.go` (`WithBaseURL`, `WithSandbox`, `WithHTTPClient`)
- Pattern: `type Option func(*config)`; `New` applies options in order over `defaultConfig()`.

**Typed enums as string types:**
- Purpose: Constrained values for request fields.
- Examples: `CustomerType`, `ChannelType`, `SortRangeBy`, `OrderBy` and their constants in `receive.go` (`Retail`, `Institution`, `Bank`, `Momo`, `CreatedAt`, `UpdatedAt`, `Desc`, `Asc`).
- Pattern: `type X string` with `const` members. Note `ReceivePaymentRequest.CustomerType` and `ChannelType` are plain `string` fields, so the typed constants are only used by `Validate()` and `ReceiveQuery`.

## Entry Points

**Library import (primary):**
- Location: `yellowcard.go`
- Triggers: Consumer code calls `yellowcard.New(apiKey, secretKey, opts...)`.
- Responsibilities: Builds the client graph and returns `*Client`.

**Quickstart example (not a library entry point):**
- Location: `examples/quickstart/main.go`
- Triggers: `go run ./examples/quickstart` by a developer.
- Responsibilities: Demonstrates `Rates.List`, `Networks.Channels`, and other calls against the sandbox.

There is no `main` package at the root, no server, no CLI, and no `init()` side effects in the library.

## Architectural Constraints

- **Threading:** No internal goroutines or locks. Concurrency is the caller's responsibility; the shared `*http.Client` is safe for concurrent use.
- **Global state:** None in library code. `http.DefaultClient` is used when no `WithHTTPClient` option is given (`options.go`), which is process-global shared state owned by `net/http`.
- **Circular imports:** None. Dependency direction is strictly `yellowcard.go` → services → `client.go` → `auth.go` / `errors.go`.
- **Single package:** All types share one namespace, so every new resource type must have a unique exported name (e.g. `Channel` vs `Channels` method on `NetworksService`).
- **Test layout:** Tests are in the same package (`package yellowcard`, e.g. `client_test.go`, `receive_test.go`), so they can exercise unexported `httpClient`, `sign`, and `authHeaders`.

## Anti-Patterns

### Hand-built query strings in services

**What happens:** `networks.go` (`List`, `Channels`) and `rates.go` (`List`) concatenate the country/currency value directly: `path += "?country=" + country`, while `receive.go` `List` uses `url.Values` and `Encode()`.
**Why it's wrong:** Unescaped values can corrupt the query string if a caller passes `&`, `#`, or spaces.
**Do this instead:** Build query strings with `url.Values{}` and `q.Encode()`, as `receive.go` `PaymentsService.List` and `rates.go` do for `currency` in the same file. Apply the same pattern to new endpoints.

### Unescaped path segments

**What happens:** `receive.go` interpolates IDs directly with `fmt.Sprintf("/business/receive/%s", id)` and `GetBySequenceID` interpolates `sequenceID`.
**Why it's wrong:** An ID containing `/`, `?`, or `#` changes the target route.
**Do this instead:** Wrap user-supplied path segments in `url.PathEscape(id)` before formatting.

### Signing body as a JSON-encoded string

**What happens:** `client.go` `do()` passes `rawBody` (a `string`) into `authHeaders`, which passes it as `interface{}` to `sign`. `sign` then calls `json.Marshal(body)` again, so the hashed value is the JSON encoding of the body string, not the raw body bytes. When there is no body, `rawBody` is `""` and is still non-nil as `interface{}`, so the empty-string encoding is hashed.
**Why it's wrong:** Signature correctness depends on the exact bytes YellowCard expects. Any mismatch yields 401s that look like credential errors.
**Do this instead:** Verify against the YellowCard signing spec before changing anything. If the spec hashes the raw body bytes, pass `[]byte` through `sign` and hash those bytes directly. Cover the change with `auth_test.go`.

### Auth headers differ from CLAUDE.md

**What happens:** `auth.go` emits `X-YC-Timestamp` (RFC3339 string) and `Authorization: YcHmacV1 <apiKey>:<sig>`. The project `CLAUDE.md` describes `YC-API-Key`, `YC-Signature`, and `YC-Timestamp` headers with Unix-millisecond timestamps and says `payments.go` exists. Neither is true of the current code.
**Why it's wrong:** Docs and code disagree, and a reader following `CLAUDE.md` will edit the wrong place.
**Do this instead:** Treat `auth.go` as the source of truth for headers and update `CLAUDE.md` when the scheme is confirmed. Payments code lives in `receive.go`, not `payments.go`.

## Error Handling

**Strategy:** Return errors to the caller; never panic. Transport and decode errors are wrapped with a `yellowcard:` prefix; API errors keep their type.

**Patterns:**
- HTTP status `>= 400` produces `*APIError` (`client.go`). The JSON body decode error is discarded (`_ = json.Unmarshal`), so the status code is always preserved.
- Use `yellowcard.IsNotFound(err)` and `yellowcard.IsUnauthorized(err)` rather than type-asserting `*APIError` directly (`errors.go`). Note `asAPIError` uses a direct type assertion, so errors wrapped with `%w` are not matched.
- `ReceivePaymentRequest.Validate()` returns `errors.Join` of `*ValidationError`, so callers can use `errors.As` to inspect individual fields.
- `RatesService.List` returns a plain `fmt.Errorf("currency is required")` for missing input rather than a `ValidationError`.

## Cross-Cutting Concerns

**Logging:** None. The library does not log; callers observe errors only.
**Validation:** Local, per-request-type, only for `ReceivePaymentRequest` (`receive.go` `Validate`). Other services do not validate input.
**Authentication:** HMAC-style request signing applied to every request in `httpClient.do()` via `authHeaders` (`auth.go`). Credentials are held in memory on `httpClient`.
**Timeouts and retries:** Controlled only by the caller through `ctx` and `WithHTTPClient`. The library does not retry.

---

*Architecture analysis: 2026-11-28*
