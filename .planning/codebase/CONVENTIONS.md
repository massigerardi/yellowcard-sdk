---
last_mapped_commit: f01d28a2caded7ebb25f9297d615807795537187
last_mapped_at: 2026-11-28
---
<!-- refreshed: 2026-11-28 -->
# Coding Conventions

**Analysis Date:** 2026-11-28

## Naming Patterns

**Files:**
- Single flat package `yellowcard` in the repo root. One file per service/concern, lowercase, no underscores except the `_test.go` suffix: `client.go`, `auth.go`, `errors.go`, `options.go`, `rates.go`, `accounts.go`, `networks.go`, `receive.go`, `yellowcard.go`.
- Each source file has a matching test file: `client_test.go`, `auth_test.go`, `errors_test.go`, `rates_test.go`, `accounts_test.go`, `networks_test.go`, `receive_test.go`.
- The example program lives in `examples/quickstart/main.go` (its own `package main`).

**Functions:**
- Exported: PascalCase with doc comments: `New`, `WithSandbox`, `WithBaseURL`, `IsNotFound`, `IsUnauthorized`.
- Unexported helpers: camelCase: `newHTTPClient`, `defaultConfig`, `authHeaders`, `sign`, `asAPIError`, `isNigeria`, `hasValidationError` (test helper).
- Service methods are verb-named and take `ctx context.Context` as the first parameter: `List`, `Create`, `Get`, `GetBySequenceID`, `Accept`, `Deny`, `Cancel`, `Refund`, `Channels` (see `rates.go`, `receive.go`, `networks.go`).
- Test functions follow `Test<Type>_<Method>[_<Case>]`, e.g. `TestRatesService_List_RequiresCurrency`, `TestPaymentsService_Create_ValidationError`, `TestIsNotFound_nil`. Some older tests use `TestClient<Thing>` (`client_test.go`, `TestClientAPIError4xx`) and `TestSign`.

**Variables:**
- Short receiver names matching the type's role: `c` for `*httpClient`/`*config`, `s` for service receivers (`func (s *RatesService)`), `e` for errors, `r` for `ReceivePaymentRequest` value receivers (`func (r ReceivePaymentRequest) Validate`).
- Local response envelopes are declared inline with anonymous structs: `var resp struct { Rates []Rate \`json:"rates"\` }`.

**Types:**
- Domain structs are exported with PascalCase and JSON tags in camelCase: `Rate`, `Account`, `Payment`, `Recipient`, `ReceivePaymentRequest` (`rates.go`, `accounts.go`, `receive.go`).
- Internal transport struct is unexported: `httpClient` (`client.go`), `config` (`options.go`).
- Enum-like string types use named types plus typed constants: `CustomerType` (`Retail`, `Institution`), `ChannelType` (`Bank`, `Momo`), `SortRangeBy`, `OrderBy` (`receive.go`).
- IDs are spelled `Id` in struct fields (`RateId`, `ChannelId`, `SequenceId`, `CustomerUID` is the exception) but `ID` in `Channel.ID` (`networks.go`). Follow the surrounding struct's spelling; there is no single rule.

**Constants:**
- Base URLs as an exported `const` block in `yellowcard.go`: `DefaultBaseURL`, `SandboxBaseURL`.

## Code Style

**Formatting:**
- Standard `gofmt`. `gofmt -l .` reports no files; keep all code gofmt-clean (tabs for indentation, aligned struct tags).
- No formatter config file (no `.golangci.yml`, no Makefile) is present.

**Linting:**
- `go vet ./...` is the only static analysis in use (documented in `CLAUDE.md`). It passes on the current tree.
- No `golangci-lint` configuration is detected.

**Module:**
- Module path `github.com/massigerardi/yellowcard-sdk`, `go 1.22` (`go.mod`). Use language features available in Go 1.22 (for example `errors.Join` in `receive.go`, `any` alias in `client.go`).

## Import Organization

**Order:**
1. Standard library (single block, alphabetized): `bytes`, `context`, `encoding/json`, `fmt`, `io`, `net/http` (`client.go`).
2. Third-party/internal: none in the library package; only the example imports the SDK by its module path (`examples/quickstart/main.go`).

Separate groups with a blank line only when a second group exists. Standard library imports are a single block.

**Path Aliases:**
- None. Test files import `net/http/httptest` directly.

## Error Handling

**Transport and wrapping:**
- Wrap every lower-level error with a `yellowcard:` prefix and `%w`: `fmt.Errorf("yellowcard: marshal request: %w", err)`, `fmt.Errorf("yellowcard: http: %w", err)` (`client.go`). Keep this prefix for any new error message.
- API responses with status >= 400 are returned as `*APIError` directly (not wrapped), so callers can use `IsNotFound` / `IsUnauthorized` (`client.go`, `errors.go`).
- Response decode failures return `"yellowcard: decode response: %w"`.

**Client-side validation:**
- Request validation returns `*ValidationError{Field, Message}` (`errors.go`). Field names use the JSON dotted path (`recipient.name`, `source.accountType`).
- Aggregate all violations with `errors.Join` rather than returning on the first one (`ReceivePaymentRequest.Validate` in `receive.go`). Callers unwrap with `errors.As`.
- `PaymentsService.Create` validates before any network call (`receive.go`).

**Sentinel checks:**
- Use `IsNotFound(err)` / `IsUnauthorized(err)` rather than inspecting `StatusCode` in calling code. Both return false for `nil` and non-`*APIError` errors (`errors.go`).
- Note: `asAPIError` uses a direct type assertion, so it does not unwrap wrapped errors. Do not wrap an `*APIError` before returning it from a service method.

**Inconsistency to avoid copying:**
- `RatesService.List` returns a bare `fmt.Errorf("currency is required")` (`rates.go`) without the `yellowcard:` prefix and not as `*ValidationError`. Prefer the `*ValidationError` pattern from `receive.go` for new client-side checks.

**Pattern for service methods:**
```go
func (s *PaymentsService) Get(ctx context.Context, id string) (*Payment, error) {
	var p Payment
	if err := s.client.get(ctx, fmt.Sprintf("/business/receive/%s", id), &p); err != nil {
		return nil, err
	}
	return &p, nil
}
```
Return `nil` plus the error on failure; return the populated value pointer on success. `RatesService.List` and `AccountsService.List` return slices (`[]Rate`, `[]Account`) and unwrap an envelope (`resp.Rates`, `resp.Accounts`).

## Logging

**Framework:** None in the library. The SDK never logs. The example uses the standard `log` package with `log.Fatal(err)` (`examples/quickstart/main.go`).

**Rule:** Do not add logging to library code; return errors to the caller.

## Comments

**Doc comments:**
- Every exported identifier has a doc comment beginning with its name: `// Client is the entry point...`, `// Rate represents a currency exchange rate quote.`, `// List returns current exchange rates, optionally filtered.`
- Package doc with a usage example lives at the top of `yellowcard.go`.
- Endpoint references are given as URLs in the comment, often the sandbox form: `// https://sandbox.api.yellowcard.io/business/receive/{id}/accept` (`receive.go`). Follow this for new endpoints; note that the base URL differs from `DefaultBaseURL`.

**Inline comments:**
- Used to explain business rules in validation: `// Retail recipients in Nigeria must supply an additional ID.`, `// walletTag is only required for USDC payouts on the XLM network.` (`receive.go`).

## Function Design

**Size:** Service methods are short (3 to 10 lines). `ReceivePaymentRequest.Validate` is the long exception (about 80 lines) and is organized by section comments.

**Parameters:**
- `ctx context.Context` first, always.
- Optional filters use a dedicated params struct (`ReceiveQuery`) when there are several; a single string is passed directly (`List(ctx, currency string)`, `Channels(ctx, country string)`).
- Request bodies are passed by value (`ReceivePaymentRequest`).

**Return Values:**
- `(T, error)` for single entities (`*Payment`) and `([]T, error)` for lists.
- Pointer returns for `Payment` mutations; value returns for `Rate`, `Account`, `Network`, `Channel` lists.

**Options:**
- Functional options: `type Option func(*config)`, constructed by `WithXxx(...) Option` (`options.go`). Add new client settings this way; do not add positional parameters to `New`.

## Query Strings

- Two styles coexist. `url.Values` with `q.Encode()` is the preferred form (`rates.go`, `receive.go`). `networks.go` concatenates raw strings (`path += "?country=" + country`) without escaping. Use `url.Values` in new code.

## JSON and Structs

- Every wire struct carries explicit `json:"camelCase"` tags, including for nested structs. Do not rely on default field names.
- Use `time.Time` for timestamps (`CreatedAt`, `UpdatedAt`, `ExpiresAt`, `UpdatedAt` on `Rate`).
- Use `int` for money amounts in the payment types (`Amount`, `ConvertedAmount`, `ServiceFeeAmountUSD`) and `float64` for rates and balances (`Rate.Buy`, `Account.Available`).
- Optional request fields use `omitempty` only in query structs (`ReceiveQuery` uses `url:"...,omitempty"` tags). Request body structs do not use `omitempty`; zero values are sent.

## Module Design

**Exports:**
- Only the service types, their request/response structs, `Client`, options, and error types are exported. Transport (`httpClient`, `config`, `sign`, `authHeaders`) stays unexported.
- Each service struct has an unexported `client *httpClient` field and is constructed inside `New()` (`yellowcard.go`). Tests construct services directly with `&RatesService{client: newTestHTTPClient(srv)}`.

**Adding a new service (from `CLAUDE.md`):**
1. Create `<service>.go` in the root package with `type XxxService struct{ client *httpClient }`.
2. Add `Xxx *XxxService` to `Client` in `yellowcard.go`.
3. Wire it in `New()`: `c.Xxx = &XxxService{client: hc}`.
4. Add a `<service>_test.go` alongside it.

**Barrel Files:** Not applicable. There is a single package.

## Documentation Drift

- `CLAUDE.md` describes the auth headers as `YC-API-Key`, `YC-Signature`, `YC-Timestamp` (Unix milliseconds). The code in `auth.go` sends `Authorization: YcHmacV1 <apiKey>:<signature>` and `X-YC-Timestamp` (RFC3339). Treat `auth.go` and `client_test.go` as the source of truth, and update `CLAUDE.md` when changing auth.
- `CLAUDE.md` says `Accounts` is wired as a service; it is, but its path is `/business/account` (`accounts.go`).

---

*Convention analysis: 2026-11-28*
