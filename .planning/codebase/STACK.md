---
last_mapped_commit: f01d28a2caded7ebb25f9297d615807795537187
last_mapped_at: 2026-11-28
---
# Technology Stack

**Analysis Date:** 2026-11-28

## Languages

**Primary:**
- Go 1.22+ (declared in `go.mod` as `go 1.22`; README states "Requires Go 1.22 or later") - all library code in the root package `yellowcard` (`yellowcard.go`, `client.go`, `auth.go`, `options.go`, `payments.go`/`receive.go`, `rates.go`, `networks.go`, `accounts.go`, `errors.go`) and tests (`*_test.go`)

**Secondary:**
- Markdown - `README.md`, `CLAUDE.md`, `factory/backlog.md`
- HTML - `factory/dashboard.html` (factory tooling dashboard, not part of the SDK)

## Runtime

**Environment:**
- Go toolchain. Local development toolchain observed: `go1.27.3` (darwin/arm64, Homebrew at `/opt/homebrew/bin/go`). The module floor is 1.22; no toolchain directive is present in `go.mod`.
- Library only. No `main` package at the root; it is imported by consumers. The only executable is `examples/quickstart/main.go` (package `main`, run with `go run main.go` from `examples/quickstart`).

**Package Manager:**
- Go modules (`go` command)
- Module path: `github.com/massigerardi/yellowcard-sdk` (`go.mod`)
- Lockfile: `go.sum` is present but empty (0 lines). The module has no third-party `require` entries, so there is nothing to lock.

## Frameworks

**Core:**
- None. The SDK is built entirely on the Go standard library:
  - `net/http` - HTTP transport (`client.go`, `options.go`)
  - `crypto/hmac`, `crypto/sha256`, `encoding/base64` - request signing (`auth.go`)
  - `encoding/json` - request/response bodies and `APIError` decoding (`client.go`, `errors.go`)
  - `net/url` - query string building (`rates.go`, `receive.go`)
  - `time` - timestamps for signing and `time.Time` model fields (`rates.go`, `networks.go`, `receive.go`)
  - `context` - per-request cancellation on every service method

**Testing:**
- Standard `testing` package only. No assertion library, no mocking framework. Test files: `auth_test.go`, `client_test.go`, `accounts_test.go`, `networks_test.go`, `rates_test.go`, `receive_test.go`, `errors_test.go`.

**Build/Dev:**
- `go build ./...`, `go vet ./...`, `go test ./...` - the only build and check tooling documented (`CLAUDE.md`, `README.md`).
- No Makefile, no Taskfile, no Dockerfile, no CI workflow (`.github/` directory does not exist).
- No linter configuration (`.golangci.yml`, `.eslintrc*`, etc.) detected.
- IDE metadata: `.idea/` (GoLand/IntelliJ module files, git-ignored via `.idea` and `*.iml` in `.gitignore`).

## Key Dependencies

**Critical:**
- None external. `go.mod` has no `require` block.

**Infrastructure:**
- Go standard library only (see Frameworks above).

## Module and Release Mechanics

- Distributed via Git tags, not a registry. Consumers run `go get github.com/massigerardi/yellowcard-sdk@vX.Y.Z` (`README.md`, "Releasing a new version").
- Semantic versioning. Major versions >= 2 require a `/v2` module path suffix (currently not applied).
- Current branch in the working copy: `development`; main branch: `main`.

## Configuration

**Environment:**
- The SDK does not read environment variables. Credentials and environment selection are passed programmatically:
  - `yellowcard.New(apiKey, secretKey string, opts ...Option)` in `yellowcard.go`
  - `yellowcard.WithSandbox()` / `yellowcard.WithBaseURL(url)` / `yellowcard.WithHTTPClient(hc)` in `options.go`
- Defaults (`yellowcard.go`, `options.go`):
  - `DefaultBaseURL = "https://api.yellowcard.io"`
  - `SandboxBaseURL = "https://sandbox.yellowcard.io"`
  - HTTP client defaults to `http.DefaultClient` (no timeout set by the SDK)
- `.env` files: none present in the repository.
- Example credentials are literal placeholders (`"your-api-key"`, `"your-secret-key"`) in `examples/quickstart/main.go`.

**Build:**
- `go.mod` - module definition and Go version floor
- `go.sum` - empty
- No build-time configuration files beyond those above.

## Platform Requirements

**Development:**
- Go 1.22 or newer
- Network access to YellowCard API hosts for the example and any live tests (unit tests in this repo use stubbed `httptest`-style flows in `client_test.go`; no live credentials are required to run `go test ./...`)

**Production:**
- Not deployed by this repository. It is a library embedded in consumer services. Any Go runtime that supports the declared module version can run it.

---

*Stack analysis: 2026-11-28*
