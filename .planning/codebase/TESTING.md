---
last_mapped_commit: f01d28a2caded7ebb25f9297d615807795537187
last_mapped_at: 2026-11-28
---
<!-- refreshed: 2026-11-28 -->
# Testing Patterns

**Analysis Date:** 2026-11-28

## Test Framework

**Runner:**
- Go's built-in `testing` package. No third-party test framework.
- Module: `github.com/massigerardi/yellowcard-sdk`, `go 1.22` (`go.mod`).
- Config: none. There is no `testing` config file, Makefile, or CI workflow in the repo.

**Assertion Library:**
- None. Assertions use `t.Fatal`, `t.Fatalf`, `t.Error`, `t.Errorf`, and `errors.As` / `errors.Is` from the standard library.

**Run Commands:**
```bash
go test ./...                    # Run all tests
go test -run TestName            # Run a single test (regex match on name)
go test -v ./...                 # Verbose output
go test -cover ./...             # Coverage summary (not enforced)
go test -coverprofile=c.out ./... && go tool cover -html=c.out   # Coverage report
go vet ./...                     # Static analysis, run alongside tests
```
`go test` and `go vet` both pass on the current tree.

## Test File Organization

**Location:**
- Co-located in the root package, next to the file under test. Tests are in `package yellowcard` (white-box), not `package yellowcard_test`, so they can construct unexported types such as `&RatesService{client: ...}` and call unexported helpers like `sign` and `httpClient.do`.
- `examples/quickstart/` has no tests.

**Naming:**
- File: `<source>_test.go` (`receive_test.go` for `receive.go`).
- Function: `Test<Type>_<Method>[_<Scenario>]` (`TestRatesService_List_Error`, `TestAccountsService_List_Empty`, `TestPaymentsService_Create_ValidationError`).
- Predicate-style names for error helpers: `TestIsNotFound_true`, `TestIsNotFound_false`, `TestIsNotFound_nil`, `TestIsNotFound_nonAPIError` (`errors_test.go`).
- `Test<Feature>_Validate_<Case>` for validation rules (`receive_test.go`): `_Valid`, `_MissingRequired`, `_BadCustomerType`, `_BadAccountType`, `_RetailRecipient`, `_NigeriaAdditionalID`, `_Institution`, `_ChannelTypeRequiresCountryCurrency`, `_DirectSettlement`.

**Structure:**
```
client.go            client_test.go     (httpClient transport: headers, decode, errors)
auth.go              auth_test.go       (sign determinism)
errors.go            errors_test.go     (Error(), IsNotFound, IsUnauthorized)
rates.go             rates_test.go
accounts.go          accounts_test.go
networks.go          networks_test.go
receive.go           receive_test.go    (service CRUD + Validate + Create-with-validation)
```

## Test Structure

**Suite Organization:**
Tests are flat top-level functions. There are no `Test...` suites or `t.Run` subtests in the current code; each scenario is its own function. Use `t.Run` only when you need table-driven cases that share setup.

Typical service test (`rates_test.go`):
```go
func TestRatesService_List(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/business/rates" {
			t.Errorf("path = %s, want /business/rates", r.URL.Path)
		}
		if r.URL.Query().Get("currency") != "USD" {
			t.Errorf("currency = %q, want \"USD\"", r.URL.Query().Get("currency"))
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rates": []Rate{{Code: "GHS", Buy: 12.5, Sell: 12.0}},
		})
	}))
	defer srv.Close()

	svc := &RatesService{client: newTestHTTPClient(srv)}
	rates, err := svc.List(context.Background(), "USD")
	if err != nil {
		t.Fatal(err)
	}
	if len(rates) != 1 {
		t.Fatalf("len = %d, want 1", len(rates))
	}
}
```

**Patterns:**
- **Setup:** Each test starts its own `httptest.NewServer` with an inline handler that asserts on the request (method, path, query, body) and writes the canned response. Construct the service directly with the test client.
- **Teardown:** `defer srv.Close()` immediately after the server is created.
- **Assertions:** Compare with `t.Errorf("Field = %v, want %v", got, want)` and use `t.Fatal`/`t.Fatalf` for preconditions (error is nil, length is correct) so later indexing does not panic. Message format is `<expr> = <got>, want <want>`; keep this style.
- **Error type checks:** `if !IsUnauthorized(err) { t.Errorf("expected IsUnauthorized, got: %v", err) }`, or `errors.As(err, &ve)` for `*ValidationError`.
- **Validation tests:** Build a valid baseline with a helper and mutate one field (`validReceiveRequest()` in `receive_test.go`), then assert with `hasValidationError(err, "field.name")`.

**Shared helpers:**
- `newTestHTTPClient(srv *httptest.Server) *httpClient` in `client_test.go`. Use it for every service test. It builds an `httpClient` with `test-api-key` / `test-secret` against `srv.URL`.
- `validReceiveRequest() ReceivePaymentRequest` and `samplePayment` in `receive_test.go`. Reuse them for any test that needs a request that passes `Validate`.
- `hasValidationError(err, field)` and `flattenErrors(err)` in `receive_test.go` walk `errors.Join` trees. Reuse rather than re-implementing.

## Mocking

**Framework:** None. There are no mock libraries and no interfaces for mocking. Mocking is done with `net/http/httptest` servers.

**Patterns:**
```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{"code": "UNAUTHORIZED", "message": "invalid key"})
}))
defer srv.Close()
svc := &RatesService{client: newTestHTTPClient(srv)}
_, err := svc.List(context.Background(), "USD")
if !IsUnauthorized(err) { /* ... */ }
```
- Error responses are simulated by writing a status code and a JSON body with `code` and `message`.
- Assert on request shape inside the handler: method, `r.URL.Path`, `r.URL.Query()`, and decoded body (`json.NewDecoder(r.Body).Decode(&body)`).

**What to Mock:**
- The HTTP boundary: use an `httptest` server for anything that goes through `httpClient.do`.

**What NOT to Mock:**
- Signing and header generation. `auth_test.go` and `client_test.go` exercise the real `sign` and `authHeaders` path. Do not stub `time.Now` or the signer.
- Validation. `Validate()` is pure; test it directly, and do not route validation tests through a server.

## Fixtures and Factories

**Test Data:**
- Inline literals in each test, or package-level values shared across the `receive_test.go` file (`samplePayment`).
- Factory-style helper for a valid request: `validReceiveRequest()`. Add new factories in the same test file that needs them, named `valid<Thing>()`.

**Location:**
- All fixtures live in the `_test.go` file that uses them. There is no `testdata/` directory.

## Coverage

**Requirements:** None enforced. There is no coverage threshold, no CI gate, and no coverage tooling configured.

**View Coverage:**
```bash
go test -cover ./...
```

## Test Types

**Unit Tests:**
- Pure functions: `sign`, `ReceivePaymentRequest.Validate`, `APIError.Error`, `IsNotFound`, `IsUnauthorized`, `isNigeria`.
- Service methods against `httptest` servers: request path/method/query and response decoding.

**Integration Tests:**
- None against the live YellowCard API. Do not add tests that hit `api.yellowcard.io` or `sandbox.yellowcard.io`; the tests must run offline with no credentials.

**E2E Tests:**
- Not used. `examples/quickstart/main.go` is a runnable sample with placeholder keys, not a test.

## Common Patterns

**Async Testing:**
- Not applicable. The SDK is synchronous. Use `context.Background()` in tests. Cancellation is not currently tested.

**Error Testing:**
```go
err := newTestHTTPClient(srv).do(context.Background(), http.MethodGet, "/test", nil, nil)
apiErr, ok := err.(*APIError)
if !ok {
	t.Fatalf("err type = %T, want *APIError", err)
}
if apiErr.StatusCode != http.StatusBadRequest {
	t.Errorf("StatusCode = %d, want 400", apiErr.StatusCode)
}
```
- For nil-safety of sentinel helpers, include explicit `nil` and non-`*APIError` cases (`errors.New("some error")`), as `errors_test.go` does.

**Validation-must-not-call-server:**
```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	t.Error("server must not be called for an invalid request")
}))
```
Use this pattern to prove client-side validation short-circuits the HTTP call (`TestPaymentsService_Create_ValidationError`).

## Gaps and Known Issues

- `auth_test.go` only checks that `sign` is deterministic and secret-sensitive. It does not compare against a known-good HMAC vector, and it does not check that `authHeaders` produces a header that the API accepts. Add a fixed-timestamp vector test before changing the signing scheme.
- `rates_test.go` (`TestRatesService_List_RequiresCurrency`) creates an `httptest.Server` and never closes it. Add `defer srv.Close()`.
- `TestClientNoErrorOn2xx` in `client_test.go` checks only the absence of an error; it does not assert the response is returned or decoded.
- `receive_test.go` calls `t.Fatalf` from inside an HTTP handler goroutine (`TestPaymentsService_Create`). `t.Fatal` must run on the test goroutine. Prefer `t.Errorf` inside handlers.
- Several handler tests ignore the `json.Encoder`/`Write` error. Acceptable in tests, but do not copy it into code under test.
- Tests do not use `t.Parallel()` or `t.Helper()`. Add `t.Helper()` to new helper functions such as `hasValidationError`.
- Test coverage of error paths is uneven: `networks_test.go` covers `TestNetworksService_Error`; `receive_test.go` covers `Create_Error` and `Get_NotFound`; there are no error-path tests for `PaymentsService.List`, `Accept`, `Deny`, `Cancel`, `Refund`, or `GetBySequenceID` beyond their happy-path tests.

## Guidance for New Tests

1. Put the test in `<source>_test.go` in package `yellowcard`.
2. Use `newTestHTTPClient(srv)` and construct the service struct directly.
3. Assert request method, path, and query inside the handler with `t.Errorf`.
4. Assert response fields with `t.Errorf("Field = %v, want %v", ...)` and guard preconditions with `t.Fatal`.
5. Always `defer srv.Close()`.
6. For error cases, check with `IsNotFound` / `IsUnauthorized` / `errors.As` rather than comparing error strings.
7. Keep tests offline. Run `go test ./...` and `go vet ./...` before committing.

---

*Testing analysis: 2026-11-28*
