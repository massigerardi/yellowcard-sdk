# Phase 1: Audit & Foundations - Pattern Map

**Mapped:** 2026-11-28
**Files analyzed:** 36 new or modified files
**Analogs found:** 27 / 36 (the rest have no analog in this repo. Use the RESEARCH.md patterns for them.)

All analog paths below are git-tracked (checked with `git ls-files`). Line numbers refer to `main` at `de42824`.

**Read this first: these analogs are often defective.** Many of the existing files are the code this phase replaces (see `.planning/codebase/CONCERNS.md` and RESEARCH.md §Summary). Each excerpt below is labelled one of three ways:
- **COPY**: a convention to keep (doc comments, `yellowcard:` error prefix, `ctx` first, service shape).
- **REPLACE**: a defect to remove. The excerpt shows what must change.
- **AVOID**: never imitate it. This mainly covers round-trip tests (AGENTS.md testing rule 1).

## File Classification

| New/Modified File | Req | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|---|
| `docs/GAP-REPORT.md` | AUD-01 | doc | — | none (spec via MCP / `reference/<slug>.md`) | no analog |
| `docs/CONTRACT-DECISIONS.md` | AUD-02 (FND-10 fills sandbox column) | doc | — | RESEARCH.md §Contract Decision Seed List (table) | partial |
| `go.mod`, `go.sum` | FND-01 | config | — | `go.mod` (`go 1.22`, no require) | exact (modify) |
| `amount.go` | FND-01 (type only), FND-05 (MarshalJSON) | model / shared type | transform (JSON) | `errors.go` (small type + method + godoc) | role-partial |
| `amount_test.go`, `timestamp_test.go` | FND-05 | test | transform | `errors_test.go` (table-free unit tests) | role-match |
| `timestamp.go` | FND-05 | model / shared type | transform (JSON) | `errors.go` | role-partial |
| `auth.go` | FND-02 | utility (pure signer) | transform | `auth.go` (rewrite) | exact (REPLACE) |
| `auth_test.go` | FND-02 | test (KAT) | file-I/O (reads testdata) | `auth_test.go` (replaced, not adapted) | exact (REPLACE) |
| `testdata/signing/vectors.json`, `testdata/signing/generate.sh` | FND-02 | fixture | — | none | no analog |
| `client.go` | FND-02/03/04 (`do()` hunks), FND-11 maybe | transport | request-response | `client.go` (rewrite in place) | exact (REPLACE) |
| `client_test.go` | FND-03 | test | request-response | `client_test.go` | exact (modify) |
| `yellowcard.go` | FND-03 (`New` error, sandbox const), FND-10 (`Client.Do`) | entry point | request-response | `yellowcard.go` | exact (modify) |
| `options.go` | FND-03 | config (functional options) | — | `options.go` | exact (modify) |
| `examples/quickstart/main.go` | FND-03, FND-06 | example | request-response | itself | exact (modify) |
| `errors.go` | FND-04 | model (errors) | — | `errors.go`, WIP `ValidationError` | exact (REPLACE/extend) |
| `errors_test.go` | FND-04 | test | — | `errors_test.go` | exact (modify) |
| `enums.go`, `enums_test.go` | FND-06 | model (open-set enums) | transform | `receive.go:56-73` | role-match (move + rename) |
| `receive.go`, `receive_test.go` | FND-06 (delete dup types), FND-07 (paths) | service | request-response | `rates.go` (url.Values) | exact (modify) |
| `rates.go`, `networks.go`, `accounts.go` (+ tests) | FND-07 | service | request-response | `rates.go:28-33` | exact (modify) |
| `fakeserver_test.go` (+ optional `refsign_test.go`) | FND-08 | test harness | request-response | `client_test.go:13-41` (httptest) | partial |
| `testdata/spec/get-account.json` | FND-08 | fixture | — | none | no analog |
| `AGENTS.md` (testing pattern + D-06 Code style) | FND-08 | doc | — | `AGENTS.md` §Testing rules (lines 87-104) | exact (append) |
| `internal/dotenv/dotenv.go`, `dotenv_test.go` | FND-09 | utility | file-I/O | none (first `internal/` package) | no analog |
| `sandbox_test.go` | FND-09, FND-10 (gate tests) | test helper | request-response | none | no analog (RESEARCH Pattern 8) |
| `.env.test.example` | FND-09 | config | — | `.gitignore:6-7` already allows it | no analog |
| `client_do_test.go` | FND-10 | test | request-response | `client_test.go:64-79` | role-match |
| `CHANGELOG.md` | FND-10 only (D-19) | doc | — | none | no analog |
| `redact.go` (or in `client.go`), `redact_test.go` | FND-11 | utility | — | none | no analog (RESEARCH Pattern 10) |

## Pattern Assignments

### `go.mod` (FND-01)

**Analog:** `go.mod` (whole file is 3 lines: `module github.com/ambulando/yellowcard-sdk` / `go 1.22`).
- Run `go mod edit -go=1.26`. Do not add a `toolchain` line.
- Pitfall 1: `go mod tidy` drops `shopspring/decimal` until a package imports it. FND-01 therefore also creates `amount.go` holding only `type Amount struct{ decimal.Decimal }` and its godoc.
- Acceptance: `go mod tidy -diff` prints nothing, and `go list -m all` lists only the module and decimal v1.6.0.

---

### `auth.go` (FND-02, utility, pure transform)

**Analog:** `auth.go` (REPLACE the whole file).

**Defects to remove** (lines 14-26, 28-35):
```go
func sign(secretKey, method, path, date string, body interface{}) string {
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(date))
	h.Write([]byte(path))
	h.Write([]byte(method))
	if body != nil {                        // a string "" is non-nil, so GET is hashed too
		bodyJSON, _ := json.Marshal(body)   // re-encodes the already-encoded string; error ignored
		...
func authHeaders(apiKey, secretKey, method, path, body string) map[string]string {
	date := time.Now().UTC().Format(time.RFC3339)   // second precision; target is .000Z
```
**COPY:** the import grouping and the stdlib primitives (`crypto/hmac`, `crypto/sha256`, `encoding/base64`). Use the header names `X-YC-Timestamp` and `Authorization: YcHmacV1 <key>:<sig>` (line 33, `fmt.Sprintf("YcHmacV1 %s:%s", apiKey, signature)`).
**Target:** RESEARCH Pattern 1. The new signature is `sign(secretKey, timestamp, method, path string, body []byte) string`, plus `hasSignedBody` returning `(POST||PUT) && len(body) > 0`. `authHeaders` goes away. The transport computes the timestamp once and sets the headers.

### `auth_test.go` + `testdata/signing/*` (FND-02, test KAT)

**Analog:** `auth_test.go:8-27` (AVOID). It only checks determinism and encodes the wrong signature. Delete it and replace it with a test that reads `testdata/signing/vectors.json`. Use the 4 vectors in RESEARCH §Code Examples (secret `kat-secret-0123456789`, timestamp `2026-01-02T03:04:05.678Z`). `generate.sh` records the openssl commands that produced them.
**COPY the test naming convention:** `Test<Thing>_<Case>`, e.g. `TestSign_KnownAnswerVectors`.

---

### `client.go` (FND-02 signing hunk, FND-03 client/UA/size cap/non-2xx, FND-04 error branch)

**Analog:** `client.go` (rewrite `do()` in place, keep the wrappers).

**COPY: struct and wrappers** (lines 12-17, 79-93). Keep `get/post/put/delete` unchanged:
```go
func (c *httpClient) get(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodGet, path, nil, out)
}
```
**COPY: error-wrapping convention** (lines 38, 46, 56, 62, 73):
```go
return fmt.Errorf("yellowcard: marshal request: %w", err)
return fmt.Errorf("yellowcard: build request: %w", err)
return fmt.Errorf("yellowcard: http: %w", err)
return fmt.Errorf("yellowcard: read response: %w", err)
return fmt.Errorf("yellowcard: decode response: %w", err)
```
**REPLACE (FND-02):** lines 31-42 and 48-52. The marshalled bytes are turned into a `string`. `Content-Type` is always set. The *unescaped, query-bearing* `path` argument is signed:
```go
req.Header.Set("Content-Type", "application/json")          // only when body != nil
for k, v := range authHeaders(c.apiKey, c.secretKey, method, path, rawBody) {   // sign req.URL.EscapedPath() + bodyBytes instead
```
**REPLACE (FND-03):** line 60 `io.ReadAll(resp.Body)` becomes `io.LimitReader(resp.Body, maxResponseBytes+1)`, with an error when the cap is exceeded (CD-18). Line 65 `>= 400` becomes `< 200 || >= 300` (CD-7, Pitfall 5).
**REPLACE (FND-04):** lines 65-69 (`_ = json.Unmarshal(respBody, apiErr)` lets the body overwrite `StatusCode` and swallows the error) become `return newAPIError(method, req.URL.EscapedPath(), resp.StatusCode, respBody)` (RESEARCH Pattern 3).
**Keep:** lines 71-75 decode only when `out != nil && len(respBody) > 0`.
**Target flow:** RESEARCH §System Architecture Diagram, steps 1-8.

### `client_test.go` (FND-03)

**Analog:** `client_test.go`.
**MUST update** (Pitfall 11) lines 13-19. They construct the internals directly, so they break when `newHTTPClient`/`config` change:
```go
func newTestHTTPClient(srv *httptest.Server) *httpClient {
	return newHTTPClient("test-api-key", "test-secret", &config{
		baseURL:    srv.URL,
		httpClient: http.DefaultClient,
	})
}
```
Other service tests also use this helper (`&RatesService{client: newTestHTTPClient(srv)}`, `rates_test.go:27`), so keep the name and change only its body. One option is to build it through `New(..., WithBaseURL(srv.URL))` and return `client.http`.
**COPY: assertion style** (lines 95-107). Use explicit `t.Errorf("Field = %q, want %q")` with no assertion library. Switch the type assertion `err.(*APIError)` to `errors.AsType[*APIError](err)`.
**REPLACE:** line 31 expects RFC3339. The new format is `.000Z`; parse it with layout `2006-01-02T15:04:05.000Z`. Lines 40 and 61 contain `_ = ...do(...)`. Handle that error (D-04).
**Add (FND-03):** a 301 test (the redirect is not followed and comes back as `*APIError{StatusCode:301}`), an over-cap body test, a test that the User-Agent header is present, `New` rejection tests (http non-loopback, a base path per D-16, a nil HTTP client), and a test that the caller's `CheckRedirect` stays nil.

---

### `yellowcard.go` (FND-03 `New`, FND-10 `Client.Do`)

**Analog:** `yellowcard.go`.
**REPLACE:** line 12 `SandboxBaseURL = "https://sandbox.yellowcard.io"` becomes `"https://sandbox.api.yellowcard.io"`. Line 6 of the package doc shows `client := yellowcard.New(...)` and must show the error return.
**COPY: wiring** (lines 25-37). Keep the shape and add the error return:
```go
func New(apiKey, secretKey string, opts ...Option) *Client {
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}
	hc := newHTTPClient(apiKey, secretKey, cfg)
	c := &Client{http: hc}
	c.Payments = &PaymentsService{client: hc}
	...
```
**Target:** RESEARCH Pattern 2 (`validateBaseURL`: https, or http on `localhost`/`127.0.0.1`/`::1`; strip a single trailing `/`; reject any other path per D-16/CD-5; copy `*http.Client` and set `CheckRedirect = refuseRedirect`). If the file approaches 300 lines, move `validateBaseURL` into `options.go`.
**FND-10:** add `func (c *Client) Do(ctx, method, path string, body, out any) error` (RESEARCH Pattern 9). The check that `path` starts with `/` is load-bearing (Pitfall 3). Its target is `c.http.do`, the existing `http` field on line 17.

### `options.go` (FND-03)

**Analog:** `options.go`.
**COPY: option shape** (lines 17-33):
```go
// Option configures the client.
type Option func(*config)

// WithBaseURL overrides the API base URL.
func WithBaseURL(url string) Option {
	return func(c *config) { c.baseURL = url }
}
```
**REPLACE:** lines 10-15. `httpClient: http.DefaultClient` becomes `&http.Client{Timeout: defaultTimeout}` (30s). Update the godoc on `WithHTTPClient` (line 30) to say the SDK copies the client and refuses redirects (Pitfall 9).

### `examples/quickstart/main.go` (FND-03, FND-06)

**Analog:** itself. Lines 12-16 change to `client, err := yellowcard.New(...)` with `if err != nil { log.Fatal(err) }`, the same style as lines 22-24. Line 45 changes `yellowcard.Retail` to `yellowcard.CustomerTypeRetail` (FND-06). Line 65 `yellowcard.Desc` stays (Pitfall 7).

---

### `errors.go` (FND-04)

**Analog:** `errors.go` + WIP `errors.go` (`git show wip/pre-planning:errors.go`, lines 28-38).
**COPY: godoc and Error() style** (lines 5, 12-14, 16-17):
```go
// IsNotFound reports whether the error is a 404 from the API.
func IsNotFound(err error) bool {
```
**REPLACE:** lines 6-10 (JSON tags on `APIError` let the body overwrite fields) and lines 28-37, `asAPIError`, a direct type assertion that does not unwrap:
```go
if e, ok := err.(*APIError); ok {
```
**Target:** RESEARCH Pattern 3. The FND-04 fields are `StatusCode, Code, Message, RawBody, Method, Path` (D-11). Decode the body into a private envelope DTO with an explicit error branch. Write the 6 predicates over `errors.AsType`: status-based `IsUnauthorized` 401, `IsForbidden` 403, `IsNotFound` 404, `IsValidation` 400/422 (D-10), and code-based `IsExpired` = `PaymentExpired`, `IsInvalidState` = `PaymentInvalidState`. `IsValidation`'s godoc carries the overlap note from D-18. `Error()` never prints `RawBody`.
**ValidationError (D-15):** write it fresh in the same shape as the WIP version:
```go
// ValidationError reports that a request failed client-side validation before
// it was ever sent to the API. ...
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("yellowcard: %s %s", e.Field, e.Message)
}
```

### `errors_test.go` (FND-04)

**Analog:** `errors_test.go`. **COPY** the naming `TestIsNotFound_true/_false/_nil/_nonAPIError` (lines 23-45) and the `strings.Contains` checks on `Error()` (lines 9-21). **Add** a `_wrapped` case per predicate (`fmt.Errorf("x: %w", apiErr)` and `errors.Join`), a check that `Error()` does not contain `RawBody`, and a check that a body containing a `StatusCode` key cannot override the HTTP status (CD-16).

---

### `amount.go` / `timestamp.go` (FND-01 / FND-05)

**Analog:** `errors.go` (a small exported type, godoc that starts with the type name, one method per behaviour). There is no JSON-marshaler analog in the repo.
**Target:** RESEARCH Pattern 4. `type Amount struct{ decimal.Decimal }` overrides only `MarshalJSON` (emits a number). Never touch `decimal.MarshalJSONWithoutQuotes`. `type Timestamp struct{ time.Time }` gets an `UnmarshalJSON` that handles null, a number (ms), quoted digits (ms), and RFC3339Nano. Import grouping is stdlib, then a blank line, then `github.com/shopspring/decimal` (D-05).
**Tests:** decode literal JSON bytes such as `[]byte(`{"a":100.50}`)` into the types. Never encode-then-decode (rule 1). Cover `""` and `"abc"` as errors (Pitfall 10).

### `enums.go` (FND-06)

**Analog:** `receive.go:56-73` (MOVE + RENAME):
```go
type ChannelType string

type CustomerType string
...
const (
	Retail      CustomerType = "retail"
	Institution CustomerType = "institution"
	Bank        ChannelType  = "bank"
	Momo        CustomerType = "momo"      // wrong type
	CreatedAt   SortRangeBy  = "createdAt"
	...
```
**Action:** delete `ChannelType`/`CustomerType` and their four constants from `receive.go`. Declare them in `enums.go` with type-prefixed names (`CustomerTypeRetail`, `ChannelTypeMomo`, ...) next to `Status`, `EventType` (type only, constants in WHK-03), and `AccountType`. Leave `SortRangeBy`/`OrderBy` and their constants in `receive.go`. Copy constant values verbatim from the spec. Add one godoc paragraph on the explicit-false `*bool` + `omitempty` + `new(false)` pattern (D-09, CD-14).
**Field note:** `receive.go:85-86` uses `CustomerType CustomerType` and `ChannelType ChannelType`. Those keep compiling because the type names stay the same.

---

### `rates.go`, `networks.go`, `accounts.go`, `receive.go` (FND-07, service request-response)

**Analog (COPY):** `rates.go:28-33`, the preferred query style:
```go
q := url.Values{}
q.Set("currency", currency)
path := "/business/rates"
if len(q) > 0 {
	path += "?" + q.Encode()
}
```
**COPY: service shape** (`accounts.go:15-24`): an inline anonymous envelope struct, `ctx` first, and the `*APIError` returned unwrapped:
```go
func (s *AccountsService) List(ctx context.Context) ([]Account, error) {
	var resp struct {
		Accounts []Account `json:"accounts"`
	}
	if err := s.client.get(ctx, "/business/account", &resp); err != nil {
		return nil, err
	}
	return resp.Accounts, nil
}
```
**REPLACE:**
- `networks.go:39-42` and `51-54` build the query by unescaped concatenation (`path += "?country=" + country`). Use `url.Values`.
- `receive.go` (lines 115, 126, 136, 146, 155) has `fmt.Sprintf("/business/receive/%s/...", id)` with no escaping. Use `fmt.Sprintf(pathX, url.PathEscape(id))`.
- `receive.go:165` `"/v2/business/receive/sequence-id/%s"` drops the `/v2`.
- `receive.go:195` `"/business/receive"` (list) becomes `"/business/receives/"`, with the trailing slash.
- Inline path literals become unexported `const pathXxx` (RESEARCH Pattern 6).
- Leave envelopes and types alone (that work belongs to Phase 2/3). `rates.go:26` `fmt.Errorf("currency is required")` is out of FND-07 scope.

**Tests:** assert the exact `r.URL.EscapedPath()` (or `r.RequestURI`) for an ID containing `/`, a space, and `?`. Rule 2 requires an exact match. The existing tests in `rates_test.go:19-24` and elsewhere are **AVOID** (they encode `[]Rate{...}`, which is a round trip). Do not extend them. Add new path assertions instead.

---

### `fakeserver_test.go` (FND-08, test harness)

**Analog (partial):** `client_test.go:21-37`, the `httptest.NewServer(http.HandlerFunc(...))` with `t.Errorf` inside the handler:
```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "YcHmacV1 test-api-key:") {
		t.Errorf("Authorization = %q, want prefix \"YcHmacV1 test-api-key:\"", auth)
	}
	...
}))
defer srv.Close()
```
**Target:** RESEARCH Pattern 7. Use an exact `map["METHOD /escaped/path"]fakeRoute` (never `http.ServeMux`). Serve fixtures verbatim from `testdata/spec/`. `refSign` is written from the docs text and reads the path from `r.RequestURI` up to `?`. A mismatch returns 401 plus `t.Errorf`, and an unknown route returns 404 plus `t.Errorf`. Record requests so tests can assert bodies via `map[string]any`. Build the client with `New(..., WithBaseURL(srv.URL))`. Use `t.Cleanup(srv.Close)` instead of `defer` because a helper returns the server.

### `AGENTS.md` (FND-08 + D-06)

**Analog:** `AGENTS.md` §Testing rules (lines 87-104) use numbered bold-lead bullets. Append a "Fake server and fixtures" subsection (the `testdata/` layout, how to add a route) and a new `## Code style` section listing D-01..D-05. Name `mac.Write` and `defer resp.Body.Close()` as accepted exceptions to D-04 (Pitfall 12).

---

### `internal/dotenv`, `sandbox_test.go`, `.env.test.example` (FND-09)

**No analog.** Use RESEARCH Pattern 8 verbatim: `Load(path) error` where `os.LookupEnv` wins, blank lines and `#` are skipped, and a missing file returns wrapped `fs.ErrNotExist`. `sandboxClient(t)`, `requireSandboxWrite(t)`, and `uniqueSequenceID(t)` (via `crypto/rand.Text()`) skip with clear messages. Test names contain `Sandbox`. Dotenv tests use `t.TempDir()` + `t.Setenv` only. **Never read `.env.test`.** `.gitignore:6-7` (`.env*`, `!.env.test.example`) already permits the example file. Its contents are `YC_API_KEY=` and `YC_SECRET_KEY=`.

### `client_do_test.go` + sandbox gate tests (FND-10)

**Analog:** `client_test.go:64-79` (decode into a local struct, `t.Fatal` on err), switched to the FND-08 fake server. Cover: a path without a leading `/` is rejected *before any request*, with the server hit 0 times; `.evil.com/x` and `@evil.com/x` are rejected; the query is present on the wire but not signed (the refSign path excludes it). Gate tests: `TestSandboxClientDoGetAccount` (decode into `map[string]any`, assert the `accounts` key) and a `GET /business/channels?country=NG` subtest (D-17).

### `CHANGELOG.md` (FND-10 only, D-19)

No analog. Use a Keep a Changelog 1.1.0 skeleton with one consolidated `[Unreleased]` Foundations entry.

### `redact.go` / `redact_test.go` (FND-11)

**No analog.** Use RESEARCH Pattern 10: value-receiver `String()` and `GoString()` on `httpClient`. Tests assert the secret is absent from `%v`, `%+v`, `%#v`, `%s`, `slog.TextHandler`, and `slog.JSONHandler`, for both `Client` and `httpClient`. The leaking struct is `client.go:12-17` (`apiKey`, `secretKey` fields).

---

## Shared Patterns

### Error wrapping
**Source:** `client.go:38,46,56,62,73`. **Apply to:** every new non-API error. Use the `fmt.Errorf("yellowcard: <action>: %w", err)` form. `*APIError` is returned unwrapped from services (`accounts.go:20-22`).

### Godoc
**Source:** `errors.go:5,16,22`, `options.go:17,20,25,30`, and endpoint URL comments in `receive.go` (e.g. `// https://sandbox.api.yellowcard.io/business/receive/{id}/accept`). **Apply to:** every exported identifier. The comment starts with the identifier's name. Cite `CD-xx` where a contract decision drives behaviour.

### Service shape
**Source:** `accounts.go:6,15-24`, `yellowcard.go:30-35`. **Apply to:** the FND-07 migrations. Keep `type XxxService struct{ client *httpClient }`, `ctx` first, an anonymous response envelope, and a path constant plus `url.PathEscape`/`url.Values`.

### Test style
**Source:** `client_test.go`, `errors_test.go`. **Apply to:** all new tests. Same package, stdlib `testing` only, `httptest`, `t.Errorf("X = %v, want %v")`, and names like `Test<Type>_<Method>_<Case>`. **Never** encode SDK structs as server responses (rule 1). Never use `_ =` on errors (D-04).

### Import grouping
**Source:** `examples/quickstart/main.go:3-9` (stdlib block, blank line, module import). **Apply to:** `amount.go` (decimal) and `sandbox_test.go` (`internal/dotenv`).

### Contract-decision citations
**Apply to:** all FND jobs. They cite `CD-xx` from `docs/CONTRACT-DECISIONS.md` (written by AUD-02) and do not edit that file. Only FND-10 updates the sandbox-verified column.

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| `docs/GAP-REPORT.md` | doc | — | Hand-written from the MCP spec (D-08). Fallback is `docs.yellowcard.engineering/reference/<slug>.md` |
| `testdata/signing/*` | fixture | — | No `testdata/` exists yet |
| `testdata/spec/get-account.json` | fixture | — | Verbatim spec example |
| `internal/dotenv/*` | utility | file-I/O | First `internal/` package |
| `sandbox_test.go` | test helper | request-response | No sandbox tests exist |
| `.env.test.example` | config | — | New |
| `CHANGELOG.md` | doc | — | New (D-19) |
| `redact.go`, `redact_test.go` | utility | — | No Stringer types exist |
| `amount.go`/`timestamp.go` JSON methods | model | transform | No custom (Un)MarshalJSON in the repo |

## Metadata

**Analog search scope:** repo root `*.go`, `examples/`, `AGENTS.md`, `go.mod`, `.gitignore`, WIP branch `errors.go`
**Files scanned:** 20
**Pattern extraction date:** 2026-11-28
