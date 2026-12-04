# Stack Research

**Domain:** Open-source Go API client SDK (YellowCard B2B Payments: payouts, Africa sends/receives, fees, webhooks, WaaS vaults/transactions)
**Researched:** 2026-11-28
**Confidence:** HIGH overall. Toolchain, library versions and JSON behavior were verified by running code on the local go1.27.3 toolchain and querying proxy.golang.org and the GitHub API. YellowCard's webhook algorithm is MEDIUM (the docs are ambiguous, see below).

> Scope: this covers only what the milestone adds on top of the existing stdlib-only SDK (see `.planning/codebase/STACK.md`). It does not re-describe `net/http`, `crypto/hmac` and the like.

> Confidence method: the GSD `classify-confidence` seam rates `webfetch`/`websearch` sources as LOW by default. Claims marked **HIGH** here were also checked against a primary source: they were executed on the installed Go 1.27.3 toolchain (`go doc`, `go run`, `go test`), or read from proxy.golang.org, `go.dev/dl`, the GitHub releases API, or the upstream CHANGELOG/source file. Claims backed only by documentation prose are marked MEDIUM or LOW.

---

## Recommended Stack

### Core Technologies

| Technology | Version | Purpose | Why Recommended | Confidence |
|------------|---------|---------|-----------------|------------|
| Go | `go 1.27.0` directive in `go.mod`; build and CI with the latest 1.27.x (currently **go1.27.4**; the dev machine has 1.27.3) | Language/toolchain floor | Matches the recorded decision. Go 1.27 (released 2026-08-19) brings `encoding/json` backed by the v2 engine (much faster unmarshal), a stdlib `uuid` package, `errors.AsType` (1.26), `testing/synctest` (GA in 1.25), `httptest.NewTestServer` (1.27) and `T.Context()` (1.24). Do **not** add a `toolchain` line: it does nothing for consumers of a library and only adds noise. | HIGH |
| `github.com/shopspring/decimal` | **v1.6.0** (2026-10-18) | Money and crypto amounts | Arbitrary precision (`big.Int` coefficient), so any amount the API sends round-trips without loss, including 18-decimal token amounts in Vaults/Transactions. Immutable value type whose zero value is 0. MIT licence, **zero transitive dependencies**, `go 1.10` floor. It is the de facto Go decimal type, so integrators very likely already use it. Maintenance resumed in Oct 2026 with v1.5.0 (2026-10-05) and v1.6.0, which fixed a DoS (`MaxDecodeExponent`), the `omitzero` bug and data races, and added CI on Go 1.26/1.27. Its slowness doesn't matter here: an SDK does almost no arithmetic. | HIGH |
| `encoding/json` (v1 API, v2-backed in 1.27) | stdlib | Wire encoding | Keep the v1 API. In 1.27 it runs on the v2 engine (behavior preserved, unmarshal "significantly faster"), so the SDK gets the speedup for free. The v1 API ignores unknown fields by default, which is the forward-compatible behavior an SDK wants when YellowCard adds response fields. Custom `MarshalJSON`/`UnmarshalJSON` methods work identically under v1 and v2 (verified). | HIGH |
| `uuid` | stdlib (new in 1.27) | Client-generated `sequenceId` / idempotency keys | `uuid.New()`, `uuid.NewV4()`, `uuid.NewV7()`, `uuid.Parse`. Removes any temptation to add `google/uuid`. Use `NewV7` if you want time-ordered IDs that are easier to grep in sandbox logs. | HIGH (verified with `go doc uuid`) |
| `crypto/hmac` + `crypto/sha256` + `encoding/base64` | stdlib | `YcHmacV1` request signing, incoming webhook verification | Compare with `hmac.Equal`, which is constant-time. No third-party crypto is needed. | HIGH |

### Supporting Libraries

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| *(none at runtime besides shopspring/decimal)* | n/a | | The project rule is stdlib plus one decimal library. Everything below is either stdlib or dev tooling that never enters `go.mod`. |
| `testing/synctest` | stdlib (GA 1.25; `synctest.Sleep` 1.27) | Deterministic tests for signing and timestamps | Inside `synctest.Test` the clock starts at **2000-01-01T00:00:00Z** (verified: `UnixMilli() == 946684800000`). That gives byte-exact golden `X-YC-Timestamp` and signature values without adding a clock-injection seam to the public API. |
| `net/http/httptest.NewTestServer` | stdlib (1.27) | In-memory fake network server for offline tests | Use with `synctest` for timeout and cancellation tests. `httptest.NewServer` is still fine for plain request/response contract tests. |
| `errors.AsType[E]` | stdlib (1.26) | Typed error matching | Implement `IsNotFound`/`IsUnauthorized` with `errors.AsType[*APIError](err)`. This fixes the wrapped-error defect noted in CONCERNS.md in one line. |
| `iter` (`iter.Seq2[T, error]`) | stdlib (1.23) | Auto-pagination helper | Only for list endpoints that actually paginate. See the pagination pattern below. |

### Development Tools

| Tool | Version | Purpose | Notes | Confidence |
|------|---------|---------|-------|------------|
| golangci-lint | **v2.15.0** (2026-10-16); Go 1.27 support since v2.13.0 | Lint and format | Requires v2 config (`version: "2"`). Install as a **binary** (CI action or Homebrew), never as a `go.mod` `tool` dependency (see What NOT to Use). | HIGH |
| `golangci/golangci-lint-action` | **v9** (v9.3.0) | CI lint | Requires a prior `actions/setup-go` step. Pin `version: v2.15`. | HIGH |
| govulncheck | `golang.org/x/vuln` **v1.10.0** (2026-11-17) | Vulnerability scan (stdlib and deps) | Through `golang/govulncheck-action@v1` (v1.1.0). It flags stdlib CVEs too, which is why CI must use the latest patch release and not `1.27.0`. | HIGH |
| `actions/checkout` | **v7** (v7.0.1) | CI | | HIGH |
| `actions/setup-go` | **v7** (v7.1.0) | CI | Use `go-version: '1.27.x'` with `check-latest: true`. | HIGH (version) / MEDIUM (version-file resolution semantics) |
| Dependabot | GitHub-native | Bumps for `gomod` (decimal) and `github-actions` | Weekly. It is the only way action majors stay current without manual work. | HIGH |
| `go mod tidy -diff` | stdlib (1.23+) | CI check that `go.mod`/`go.sum` are tidy | Exits non-zero when changes are needed. | HIGH |
| `go vet` | stdlib | Already used | In 1.27 the printf analyzer flags `fmt.Errorf("%w", p)` where `p` is `*E` and `E` (not `*E`) implements error. That is relevant to `*APIError`/`*ValidationError` wrapping. `go test` now also runs `stdversion`. | HIGH |
| `gh release create` | GitHub CLI | Publish GitHub Release notes from the CHANGELOG section | Libraries do not need goreleaser. | HIGH |

---

## Key Patterns (prescriptive)

### 1. Money: an SDK-owned `Amount` type that wraps `decimal.Decimal`

**Problem verified locally:** `decimal.Decimal` **marshals as a JSON string** (`"plain":"0.1"`) unless the *global* `decimal.MarshalJSONWithoutQuotes` is set. The YellowCard spec types amounts as JSON `number`. A library must never set that global: it is process-wide, it changes every decimal in the integrator's program, and the README says changing it at runtime is a data race. Unmarshalling is lenient (it accepts `12.34` and `"12.34"`), so responses are not the problem. Requests are.

**Recommendation (HIGH):** use one exported type for every money field, in requests and responses alike. This follows the pattern shopspring's own README recommends ("How do I control the JSON format of one field?"):

```go
// Amount is an exact decimal amount. It marshals as a JSON number.
type Amount struct{ decimal.Decimal }

func (a Amount) MarshalJSON() ([]byte, error) { return []byte(a.String()), nil }
// UnmarshalJSON is promoted from *decimal.Decimal and accepts numbers and strings.
```

This was verified on go1.27.3 with v1 and v2 `encoding/json`. It produces `{"amount":12.345678901234567890123}`, keeps 23 significant digits, decodes `"1e-18"` correctly, and ignores the global flag. Provide constructors (`NewAmount(string) (Amount, error)`, `AmountFromDecimal(decimal.Decimal) Amount`). Keep optional amounts as `*Amount` with `omitempty`.

- **Do not use `omitzero` on `Amount` fields.** `Decimal` has an `IsZero()` method that gets promoted, so `omitzero` drops a legitimate `0` amount (observed in the experiment). The golangci `modernize` linter's `omitzero` analyzer will *suggest* exactly this change. Disable that analyzer (see config below).
- **Tests:** never compare `Amount`/`Decimal` with `==` or `reflect.DeepEqual`. The struct holds a `*big.Int`, and `2.5` and `2.50` differ internally. Use `.Equal()`, or `Normalize()` (new in v1.6.0) before deep comparison.
- **Wire caveat (MEDIUM):** YellowCard's backend probably parses JSON numbers as float64, so exactness is guaranteed on the Go side only. Sandbox tests should send amounts with more than 2 decimal places to see how the API rounds or rejects them.

### 2. Millisecond Unix timestamps: an SDK-owned `Timestamp` type

The `format:unixmilli` struct tag from the jsonv2 experiment was **removed** before 1.27 GA (verified: `unsupported 'format' tag option`). Use a named type:

```go
type Timestamp struct{ time.Time }

func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() { return []byte("null"), nil }
	return strconv.AppendInt(nil, t.UnixMilli(), 10), nil
}
func (t *Timestamp) UnmarshalJSON(b []byte) error // accept: null, 1732800000123, "1732800000123", and RFC 3339 strings
```

- Decode into `time.UnixMilli(ms).UTC()`. Verified round-trip under v1 and v2.
- Accepting RFC 3339 strings too is defensive (MEDIUM). The spec's auth header uses ISO-8601 and some objects may too. One tolerant type is cheaper than per-field surprises. The Phase 1 gap audit should confirm per endpoint.
- The `X-YC-Timestamp` **header** is ISO-8601, not milliseconds. Format it as `t.UTC().Format("2006-01-02T15:04:05.000Z07:00")`, which matches JS `toISOString()`, and keep it separate from the body `Timestamp` type.

### 3. Webhook signature verification

YellowCard's guide says the signature is in the **`X-YC-Signature`** header: a "base64 encoded sha256 hash of the request body using the secretkey of the apiKey". The payload carries an `apiKey` field naming the signing key. No timestamp or replay protection is documented. Whether this is HMAC-SHA256 is very likely but **not stated outright** (MEDIUM). The first sandbox webhook test must confirm it.

```go
func VerifyWebhookSignature(rawBody []byte, signature string, secret []byte) error {
	got, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if err != nil { return ErrInvalidSignature }
	mac := hmac.New(sha256.New, secret)
	mac.Write(rawBody)
	if !hmac.Equal(mac.Sum(nil), got) { return ErrInvalidSignature }
	return nil
}
```

- **Verify raw bytes before any JSON decoding.** Re-serialized JSON never matches.
- Compare **decoded MAC bytes** with `hmac.Equal`. Never compare base64 strings with `==` (timing leak), and never lowercase or normalize them.
- Support **key rotation**: offer a verifier that takes several secrets, or a `func(apiKey string) ([]byte, bool)` lookup. Peek only at `apiKey` from the unverified body, verify, then fully unmarshal.
- Provide a size-limited reader helper (`http.MaxBytesReader`, for example 1 MiB) and leave the HTTP handler to the integrator. A thin SDK ships pure functions plus an optional `ParseWebhookEvent`.
- Make an optional freshness check on `executedAt` (milliseconds) an explicit option, never a default. The docs don't guarantee it is signed.

### 4. Opt-in sandbox integration tests

**Gating: an explicit env var plus `t.Skip`, no build tags (HIGH).**

| Approach | Verdict |
|----------|---------|
| `//go:build sandbox` | Rejected. Files behind tags are invisible to `go vet ./...`, gopls and default golangci-lint runs, so sandbox tests rot until someone remembers `-tags`. |
| Credentials present means run | Rejected. A developer with `.env.test` on disk would hit the network on every `go test ./...`, which breaks the "stays offline" constraint. |
| **`YC_SANDBOX=1` opt-in plus credentials from env or `.env.test`, otherwise `t.Skip`** | **Chosen.** Always compiled, vetted and linted. Never touches the network unless asked. |

- Put the tests in `sandbox_test.go` (package `yellowcard_test`, so they exercise only the public API), behind one helper `sandboxClient(t) *yellowcard.Client`. It skips unless `YC_SANDBOX=1`, loads `.env.test` from the module root, and skips with a clear message when `YC_API_KEY`/`YC_SECRET_KEY` are missing. Use `t.Context()` for every call.
- Run with **`YC_SANDBOX=1 go test -count=1 -run Sandbox ./...`**. `-count=1` is mandatory. The Go test cache tracks env vars and files a test reads, but not remote sandbox state, so a cached PASS would hide a broken contract.
- **`.env.test` loader: about 25 lines of stdlib in a `_test.go` file, not `joho/godotenv`.** godotenv's last release was v1.5.1 in Feb 2023. Even as a test-only import it would add a `require` to the library's `go.mod` and appear in every consumer's module graph, which contradicts the one-dependency rule. The parser: `bufio.Scanner`, skip blank lines and `#` lines, `strings.Cut(line, "=")`, trim surrounding quotes, and never override variables already set in the environment, so CI secrets win.
- Commit a `.env.test.example`. Add `.env.test` (and `.env*` except the example) to `.gitignore`.
- CI: a **separate** `sandbox.yml` workflow on `workflow_dispatch` plus a nightly `schedule`, with credentials from repository secrets. **Never** run it on `pull_request`: fork PRs get no secrets, and running untrusted PR code with secrets is the classic `pull_request_target` exploit.

### 5. Pagination: return a page object, add an `All` iterator only where the API pages

Lesson from stripe-go v85.0.0 (2026-03-25, verified in their CHANGELOG): they *reverted* `List` methods that returned a bare `iter.Seq2` to returning a struct with `.All(ctx)`, `.Data()`, `.Meta()` and `.Err()`. That was a breaking change, made because a bare iterator hides page metadata and makes manual paging awkward. For this SDK (HIGH on the pattern, LOW on applicability until endpoints are audited):

- `List(ctx, params) (*XxxList, error)` returns one page with its metadata.
- Add `All(ctx, params) iter.Seq2[Xxx, error]` **only** for endpoints the spec shows to be cursor- or page-based. If YellowCard list endpoints are date-range filtered without cursors (verify per endpoint in Phase 1), skip iterators completely. Don't invent pagination.

### 6. Go 1.25–1.27 features: what to use and what to ignore

| Feature | Release | Use in SDK? |
|---------|---------|-------------|
| `encoding/json` backed by v2 engine | 1.27 (GA) | **Yes, implicitly.** Keep importing `encoding/json`. |
| `encoding/json/v2` / `jsontext` direct import | 1.27 (GA) | **No, not in v0.x.** It became GA only in 1.27, with last-minute renames and removals (`inline` became `embed`; `format` and `unknown` options and `SkipFunc` removed). It rejects duplicate names by default. It gains nothing for a thin SDK. Revisit for v1. |
| `GOEXPERIMENT=nojsonv2` | 1.27 | Not needed. It is an opt-out slated for removal. |
| `uuid` package | 1.27 | **Yes**, for `sequenceId` helpers. |
| Generic methods | 1.27 | Not needed. Avoid them in exported API: interface methods can't be generic, so they would hurt mockability. |
| `net/http` drains unread `Response.Body` on close (up to a limit) | 1.27 | Still `defer resp.Body.Close()`. Still cap reads with `io.LimitReader(resp.Body, max+1)` and error when exceeded (security constraint). |
| `errors.AsType` | 1.26 | **Yes** (`IsNotFound`, `IsUnauthorized`). |
| `new(expr)` | 1.26 | **Yes**, for optional pointer fields in examples and tests (`Note: new("x")`). It removes the need for `yellowcard.String()`/`Ptr()` helpers. |
| `go fix` modernizers | 1.26/1.27 | Run `go fix ./...` once after bumping `go.mod` to 1.27. |
| `testing/synctest` | 1.25 GA | **Yes** (golden signatures, timeouts). |
| `T.Attr`, `T.Output` | 1.25 | Optional. |
| `go.mod` `ignore` directive | 1.25 | Optional: `ignore ./factory` keeps tooling dirs out of `./...` if Go files ever land there. |
| `T.Context()`, `B.Loop`, `omitzero` tag | 1.24 | `T.Context()` yes. `omitzero` yes for optional *struct* fields like `Timestamp`, **never** for `Amount`. |
| `iter.Seq2` | 1.23 | Only as described in pattern 5. |

---

## Installation

```bash
# go.mod: raise the floor (Go 1.27)
go mod edit -go=1.27.0

# The one runtime dependency
go get github.com/shopspring/decimal@v1.6.0
go mod tidy

# After the go.mod bump, apply modernizers once
go fix ./...

# Dev tooling: binaries only, NOT go.mod tool deps
brew install golangci-lint            # or: curl install script pinned to v2.15.0
go install golang.org/x/vuln/cmd/govulncheck@v1.10.0
```

### `.golangci.yml` (v2)

```yaml
version: "2"
run:
  timeout: 5m
linters:
  default: standard            # errcheck, govet, ineffassign, staticcheck, unused
  enable:
    - bodyclose                # HTTP SDK: every resp.Body closed
    - noctx                    # no requests without context
    - errorlint                # %w and errors.Is/As/AsType correctness
    - errname                  # ErrXxx / XxxError naming
    - gosec                    # crypto/secret hygiene
    - musttag                  # every marshalled struct has json tags
    - usestdlibvars            # http.MethodPost, http.StatusOK
    - modernize                # keep code on Go 1.27 idioms
    - godoclint                # "full godoc" release requirement
    - revive
    - misspell
    - unconvert
    - unparam
    - nolintlint
    - perfsprint
  settings:
    govet:
      enable-all: true
      disable: [fieldalignment, shadow]
    errcheck:
      check-type-assertions: true
    godoclint:
      default: basic
      enable: [require-doc]    # every exported symbol documented
    modernize:
      disable: [omitzero]      # would silently drop zero Amounts
    revive:
      rules:
        - name: exported
        - name: package-comments
  exclusions:
    presets: [std-error-handling, common-false-positives]   # NOT "comments": it hides missing-doc findings
    rules:
      - path: _test\.go
        linters: [gosec, noctx, bodyclose, godoclint, unparam]
      - path: ^examples/
        linters: [godoclint]
formatters:
  enable: [gofmt, goimports]   # not gofumpt: contributors' `go fmt` must produce a clean tree
  settings:
    goimports:
      local-prefixes: [github.com/massigerardi/yellowcard-sdk]
```

Do not enable `canonicalheader`. It would flag YellowCard's `X-YC-*` header names, and Go canonicalizes header keys anyway.

### CI (`.github/workflows/ci.yml`) shape

```yaml
on: { push: { branches: [main] }, pull_request: {} }
permissions: { contents: read }
jobs:
  test:
    runs-on: ubuntu-latest
    strategy: { matrix: { go: ['1.27.x', 'stable'] } }   # 'stable' starts catching 1.28 in Feb 2027
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: { go-version: ${{ matrix.go }}, check-latest: true }
      - run: go mod tidy -diff
      - run: go vet ./...
      - run: go test -race -shuffle=on -count=1 -coverprofile=cover.out ./...
      - run: go build ./examples/...
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: { go-version: '1.27.x' }
      - uses: golangci/golangci-lint-action@v9
        with: { version: v2.15 }
  vuln:
    runs-on: ubuntu-latest
    steps:
      - uses: golang/govulncheck-action@v1
        with: { go-version-input: '1.27.x' }
```

- Use a **single OS** (ubuntu). This is pure Go plus `net/http` with no cgo and no filesystem paths in the library, so a macOS/Windows matrix spends minutes and finds nothing. Add Windows only if golden files with line endings show up.
- **No older-Go matrix rows.** With `go 1.27.0` in `go.mod`, Go 1.26 either refuses to build or auto-downloads 1.27, so a 1.26 row tests nothing. (Go 1.26.x is still supported upstream until Feb 2027. This is the cost of the 1.27 floor decision, see Alternatives.)
- Coverage: keep `cover.out` as an artifact. Codecov (`codecov/codecov-action@v7`) is optional polish, not a requirement.

### Release and versioning

1. Keep `CHANGELOG.md` in **Keep a Changelog 1.1.0** format (`## [Unreleased]`, then `### Added/Changed/Deprecated/Removed/Fixed/Security`). Each factory job adds its line under `[Unreleased]` in the same PR, so the 4-lens review covers the changelog entry too.
2. Release: move `[Unreleased]` to `## [0.1.0] - YYYY-MM-DD`, commit, then `git tag -a v0.1.0 -m "v0.1.0"` and `git push origin v0.1.0`.
3. Warm the proxy and pkg.go.dev: `GOPROXY=proxy.golang.org go list -m github.com/massigerardi/yellowcard-sdk@v0.1.0`. pkg.go.dev shows docs only if it detects a licence. `LICENSE.md` (MIT) is already present and detectable.
4. `gh release create v0.1.0 --notes-file <(extracted section)`.
5. To pull a bad tag, use a `retract v0.x.y` directive in `go.mod` and tag a fix. **Never** move or delete a pushed tag: the proxy and sumdb cache it forever.
6. No goreleaser. It builds and ships binaries, and a library has none.

---

## Alternatives Considered

| Recommended | Alternative | When to Use Alternative |
|-------------|-------------|-------------------------|
| shopspring/decimal v1.6.0 | **govalues/decimal** v0.1.36 | Never for this SDK. It is capped at **19 significant digits** (integer plus fraction), so `12.123456789012345678` (an ETH-style 18-decimal amount) loses precision. The API is pre-1.0 and there has been no release since Jan 2025. Fine for fiat-only apps that need speed. |
| shopspring/decimal | **quagmt/udecimal** v1.13.0 | Actively maintained and fast, but capped at **19 decimal places** with *silent truncation*. An SDK that passes server values through must be lossless. |
| shopspring/decimal | **cockroachdb/apd/v3** v3.2.3 | Only if you need a General Decimal Arithmetic `Context` (traps, exact rounding modes). Its mutable `big.Int`-style API (`ctx.Add(&z, &x, &y)`) is hostile as an SDK field type, and its `go.mod` requires `lib/pq`, which then enters consumers' module graphs. |
| shopspring/decimal | **ericlagergren/decimal** | No. No tagged releases (only a pseudo-version) and last commit Apr 2024. |
| shopspring/decimal | **alpacahq/alpacadecimal** v0.0.9 | No. A niche, pre-1.0 performance fork. Speed is irrelevant here. |
| `Amount` wrapper | Bare `decimal.Decimal` fields | Only if sandbox tests prove YellowCard **accepts string-encoded amounts**. Then the wrapper could go, but it would still guard against integrators flipping the global flag. Keep the wrapper. |
| Go 1.27 floor | `go 1.26.0` floor | If reach matters more than 1.27 conveniences: 1.26 is still supported upstream until 1.28 ships (Feb 2027). With a 1.26 floor you lose only stdlib `uuid` (use `crypto/rand` and a 10-line v4 formatter) and the 1.27 `encoding/json` speedup, which happens anyway for consumers who build with 1.27. Worth reconsidering before the first public tag. |
| Env-var gating | `//go:build sandbox` tag | If integration tests ever need heavy test-only dependencies that must stay out of normal builds. Not the case here. |
| Hand-maintained Keep a Changelog | `googleapis/release-please-action@v5` | Once there are multiple maintainers and strict Conventional Commits. The repo already uses `feat:`/`chore:`/`docs:` prefixes, so the move is cheap later. |
| gofmt + goimports | gofumpt (v0.12 via golangci formatters) | If maintainers want stricter formatting and accept that contributors must run golangci-lint `fmt`, not `go fmt`. |

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| Setting `decimal.MarshalJSONWithoutQuotes` (or any shopspring global) from the SDK | Process-wide: it silently changes every decimal in the integrator's app, and it is a data race if set at runtime | `Amount` wrapper with its own `MarshalJSON` |
| `float64` for money, or `int` (current code) | float64 loses precision. `int` can't hold `10.50`. | `Amount` |
| `encoding/json/v2` imports in v0.x | GA only since 1.27, with options renamed or removed during the experiment. Stricter defaults (duplicate names, invalid UTF-8) can reject odd but valid-in-practice server payloads. | `encoding/json` (v2-backed already) |
| `json:",format:unixmilli"` | Removed before 1.27 GA. It errors at runtime. | `Timestamp` type |
| `omitzero` on `Amount` | Drops genuine zero amounts | No omit tag (required) or `*Amount` + `omitempty` (optional) |
| `==` / `reflect.DeepEqual` on decimals in tests | Internal `*big.Int` and exponent differ for equal values | `.Equal()` / `Normalize()` |
| `joho/godotenv` | Stagnant (v1.5.1, 2023), and it adds a `go.mod` require that reaches every consumer | 25-line stdlib parser in `_test.go` |
| `testify`, `gomock`, `go-cmp` | Same reason: test-only requires still land in `go.mod` and consumers' graphs. The existing tests already use plain `testing`. | stdlib `testing`, table tests, `httptest`, `synctest` |
| `go get -tool` / `tool` directive for golangci-lint or govulncheck | The main `go.mod` of a **library** would gain hundreds of requires that take part in consumers' MVS and can force-upgrade their dependencies | Binaries via CI actions or Homebrew. Use a separate `tools/go.mod` only if pinning is essential. |
| `google/uuid` | Redundant since 1.27 | stdlib `uuid` |
| Comparing webhook signatures with `==` or `strings.EqualFold` | Timing side channel and false accepts | Base64-decode, then `hmac.Equal` |
| Decoding the webhook JSON before verifying | Re-encoding changes bytes, and you would act on unauthenticated data | Verify raw body first |
| goreleaser for this repo | Ships binaries. A library has none. | Annotated git tag, proxy warm-up, `gh release` |
| `http.DefaultClient` as the SDK default | No timeout, and it is shared global state | Default `&http.Client{Timeout: 30 * time.Second}`, overridable via `WithHTTPClient` |
| Running sandbox tests on `pull_request` / `pull_request_target` | Secrets are unavailable on forks, and `pull_request_target` runs untrusted code with secrets | `workflow_dispatch` + `schedule` |

## Stack Patterns by Variant

**If YellowCard accepts JSON-string amounts (sandbox finding):**
- Keep `Amount` anyway. Its `MarshalJSON` stays authoritative, so the wire format can't drift with integrator globals.

**If a list endpoint is cursor- or page-based:**
- `List` returns a page struct, and `All` returns `iter.Seq2[T, error]` that stops on the first error.

**If webhook verification turns out to be plain `sha256(secret + body)` and not HMAC (sandbox finding):**
- Keep the same exported `VerifyWebhookSignature` signature and swap only the internal digest. Comparison stays `hmac.Equal` (it works on any byte slices) or `subtle.ConstantTimeCompare`.

**If integration tests need parallelism:**
- Keep sandbox tests serial by default (no `t.Parallel()`). Sandbox rate limits are undocumented, and shared state such as balances makes parallel runs flaky.

## Version Compatibility

| Package A | Compatible With | Notes |
|-----------|-----------------|-------|
| shopspring/decimal v1.6.0 | Go ≥1.10 (CI-tested on 1.26, 1.27) | v1.5.0 behavior change: `MaxDecodeExponent` (10,000) rejects absurd exponents, which is good for untrusted API input. v1.6.0: `%#v` prints `decimal.New(...)`. |
| golangci-lint v2.15.0 | Go 1.27 (since v2.13.0) | Must be built with Go ≥ the module's `go` directive. The prebuilt binaries from the action satisfy this. |
| golangci-lint-action v9 | golangci-lint ≥ v2.1.0, node24 runner | Needs `actions/setup-go` first. |
| govulncheck-action v1.1.0 | `go-version-input`, `go-version-file`, `check-latest` (default true) | Defaults to `stable`. Set `1.27.x` explicitly. |
| `encoding/json` (Go 1.27) | v1 `MarshalJSON`/`UnmarshalJSON` methods | Verified that `Amount`/`Timestamp` behave identically under v1 and v2 APIs. Error *text* differs from Go ≤1.26, so tests must not assert on JSON error strings. |
| `go 1.27.0` module | Consumers on Go ≤1.26 | They auto-download the 1.27 toolchain (default `GOTOOLCHAIN=auto`) or fail under `GOTOOLCHAIN=local`. State this in the README. |

## Sources

- Local toolchain go1.27.3: `go doc encoding/json/v2`, `go doc uuid`, `go doc errors.AsType`, `go doc testing.T.Context`, `go doc net/http/httptest.NewTestServer`. An executed experiment covered the `Amount`/`Timestamp` JSON round-trip under v1 and v2, removal of the `format` tag, `omitzero` dropping zero decimals, and the synctest epoch. **HIGH**
- https://go.dev/doc/go1.27, https://go.dev/doc/go1.26, https://go.dev/doc/go1.25: release notes (json v2 GA and removed options, uuid, httptest.NewTestServer, net/http body draining, vet printf change, go fix modernizers, errors.AsType, new(expr), synctest GA, `ignore` directive). Seam tier LOW (webfetch). Cross-checked locally, so **HIGH**.
- https://go.dev/dl/?mode=json and https://go.dev/doc/devel/release: current go1.27.4 / go1.26.11, go1.27.0 released 2026-08-19. **HIGH**
- proxy.golang.org `@latest`/`@v/list`/`.mod`: shopspring v1.6.0 (2026-10-18, go 1.10), govalues v0.1.36 (2025-01-18), apd/v3 v3.2.3 (requires lib/pq), ericlagergren pseudo-version (2024-04), udecimal v1.13.0, godotenv v1.5.1 (2023-02), golangci-lint/v2 v2.15.0, x/vuln v1.10.0. **HIGH**
- https://raw.githubusercontent.com/shopspring/decimal/master/CHANGELOG.md, README.md and encoding.go: v1.5/v1.6 changes, global settings table, the "control JSON format of one field" pattern, lenient `UnmarshalJSON`. **HIGH**
- govalues and udecimal READMEs: 19-digit limits. **HIGH**
- GitHub releases API: golangci-lint-action v9.3.0, setup-go v7.1.0, checkout v7.0.1, govulncheck-action v1.1.0, release-please-action v5.0.0, codecov-action v7.1.1. **HIGH**
- golangci-lint CHANGELOG and `.golangci.reference.yml`: go1.27 support in v2.13.0, linter names, `modernize` analyzers (including `omitzero`), `godoclint` rules, exclusion presets. **HIGH**
- https://golangci-lint.run/docs/configuration/file/ and the golangci-lint-action README: v2 config shape and action usage. MEDIUM (webfetch), consistent with the reference file.
- https://docs.yellowcard.engineering/docs/webhooks and /docs/webhooks-api: `X-YC-Signature`, "base64 encoded sha256 hash of the request body using the secretkey", `apiKey` in payload, no replay protection, IP allow-listing. **MEDIUM**: HMAC not stated explicitly, so confirm in the sandbox.
- stripe-go CHANGELOG v85.0.0 (2026-03-25): reverted bare `iter.Seq2` List returns to a struct with `.All(ctx)`. **HIGH** (primary source).
- Research-store caching (`gsd_run query research-store put`) was not populated this run. Digests live in this file.

---
*Stack research for: Go API client SDK (YellowCard B2B Payments)*
*Researched: 2026-11-28*
