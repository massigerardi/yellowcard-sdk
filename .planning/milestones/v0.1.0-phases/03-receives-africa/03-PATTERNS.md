# Phase 3: Receives (Africa) - Pattern Map

**Mapped:** 2026-11-30
**Files analyzed:** 17 (new) + 4 modified
**Analogs found:** 17 / 17

## CRITICAL collision warning

`receive.go` (legacy WIP `PaymentsService`) already declares `pathReceive`, `pathReceives`, `pathReceiveAccept` etc. (receive.go:13-22) and `receive_test.go` declares `testPaymentAction`, `isAPIError`. New `receives.go` constants (`pathReceive`, `pathReceiveSequenceID`, `pathReceives`) WILL fail to compile in the same package. RCV-01 must either delete/rework `receive.go` + `receive_test.go` (per GAP-REPORT WIP verdicts) and remove `Payments` wiring for receives from `yellowcard.go:36,61`, or pick non-colliding names. Planner must assign this explicitly to RCV-01.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `collection.go` | model | transform (decode) | `channels.go` (Channel, open-set enums) / `countryconfig.go` | exact |
| `collection_test.go` | test | decode | `channels_test.go` (field tables) | exact |
| `receives.go` | service + helpers | request-response | `referencedata.go` + `countryconfig.go` | exact |
| `receives_test.go` | test | guard/escaping | `countryconfig_test.go:69-140`, `paths_test.go` | role-match |
| `receives_submit.go` | service method + params + Validate | request-response (POST body) | `countryconfig.go:39-80` (validate + errors.Join) | role-match |
| `receives_submit_test.go` | test | validation + fixture | `countryconfig_test.go:89-140`, `:185` sandbox | exact |
| `receives_lookup.go` (+test) | service | GET by id | `countryconfig.go:66-80` | exact |
| `receives_accept_deny.go` (+test) | service | bodyless POST | helper `postReceiveAction` in `receives.go`; old `receive_test.go:192-214` shape | role-match |
| `receives_cancel_refund.go` (+test) | service | bodyless POST | same as above | role-match |
| `receives_list.go` (+test) | service + query params | GET list | `channels.go:72-102`, `rates.go:30-56` | exact |
| `examples/receives/main.go` | example | sandbox | `examples/referencedata/main.go` | exact |
| `testdata/spec/*.json` (receive fixtures) | fixture | - | `testdata/spec/get-channels.json` | exact |
| `yellowcard.go` (modify) | wiring | - | lines 36-37, 61-62 | exact |
| `paths_test.go` (modify) | test | path table | `TestServicePaths_ReferenceData` | exact |
| `README.md`, `CHANGELOG.md`, `docs/CONTRACT-DECISIONS.md` (modify) | docs | - | existing Phase 2 entries | exact |

## Pattern Assignments

### `receives.go` (service struct, path constants, guard, action helper)

**Analog:** `referencedata.go` (whole file, 6 lines):
```go
// ReferenceDataService covers the Reference Data lookups of the Payments API
// docs section: rates, channels, networks, country config and balances. The
// SDK never caches them; every call sends a request.
type ReferenceDataService struct{ client *httpClient }
```
Path constants per file: `const pathChannels = "/business/channels"` (channels.go:8). Use RESEARCH.md Pattern 1 for `pathSegment` + `postReceiveAction`. Transport: `client.go:115-121` — `s.client.get(ctx, path, &out)`, `s.client.post(ctx, path, body, &out)`; pass `nil` body for bodyless action (CD-2).

### `collection.go` (model)

**Analog:** `channels.go:9-70`. Open-set enum pattern:
```go
// RampType is ... It is an open set: unknown values decode unchanged and are never
// normalized. Values come from reference/get-channels.md.
type RampType string

const (
	RampTypeDeposit  RampType = "deposit"
	RampTypeWithdraw RampType = "withdraw"
)
```
Struct pattern: aligned tags, `Amount` for money, `Timestamp` (timestamp.go:15) for time, initialisms `ID`, `USD`, `API`, short inline unit comments:
```go
	FeeUSD                  Amount         `json:"feeUSD"`          // fee in USD
	FeeLocal                Amount         `json:"feeLocal"`        // fee in the local currency
	CreatedAt               Timestamp      `json:"createdAt"`
```
Per D-18: `SettlementInfo ReceiveSettlementInfo` field reuses the request type from `receives_submit.go` (compile dependency: RCV-01 must define it or RCV-02 adds the field — planner decides; simplest is RCV-01 defines `ReceiveSettlementInfo` in `collection.go`).

### `collection_test.go`

**Analog:** `channels_test.go:12-80` — table of `{name, actual, expected}` per field type:
```go
	stringFields := []struct {
		name     string
		actual   string
		expected string
	}{
		{"ID", channel.ID, "05ec29bc-..."},
	}
	for _, field := range stringFields {
		if field.actual != field.expected {
			t.Errorf("%s = %q, want %q", field.name, field.actual, field.expected)
		}
	}
```
Literal-JSON open-set decode: `countryconfig_test.go:141` `TestCountryConfig_DecodesOpenSetValuesAndStringLimits`. `DisallowUnknownFields` is not used anywhere yet (new pattern from RESEARCH).

### `receives_submit.go`

**Analog:** `countryconfig.go:39-80`:
```go
// validate reports every missing required field as a *ValidationError.
func (p CountryConfigGetParams) validate() error {
	var violations []error
	if p.Country == "" {
		violations = append(violations, &ValidationError{Field: "country", Message: "is required"})
	}
	...
	return errors.Join(violations...)
}

func (s *ReferenceDataService) GetCountryConfig(ctx context.Context, params CountryConfigGetParams) (*CountryConfig, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	...
	var config CountryConfig
	if err := s.client.get(ctx, path, &config); err != nil {
		return nil, err
	}
	return &config, nil
}
```
Submit: exported `Validate()` (D), then `s.client.post(ctx, pathReceive, params, &collection)`. Field paths are JSON dotted (`recipient.name`) per errors.go:55-58. Never wrap `*APIError`.

### `receives_lookup.go`

Same shape as `GetCountryConfig` but path built with `pathSegment("id", id)` then `s.client.get(ctx, pathReceive+"/"+segment, &collection)`; `GetBySequenceID` uses `pathReceiveSequenceID+segment` with field `"sequenceId"`.

### `receives_accept_deny.go` / `receives_cancel_refund.go`

Three-line methods over `postReceiveAction`:
```go
// Accept ... https://sandbox.api.yellowcard.io/business/receive/{id}/accept
func (s *ReceivesService) Accept(ctx context.Context, id string) (*Collection, error) {
	return s.postReceiveAction(ctx, id, "accept")
}
```
Tests: rewrite old `receive_test.go:192-214` table helper on top of `newFakeServer` (assert `POST /business/receive/<id>/accept`, empty body, no Content-Type per CD-2 via `fakeRequest.Header`/`Body`).

### `receives_list.go`

**Analog:** `channels.go:72-102`:
```go
// values returns the non-empty filters as query parameters.
func (p ChannelListParams) values() url.Values {
	query := url.Values{}
	if p.Country != "" {
		query.Set("country", p.Country)
	}
	return query
}

func (s *ReferenceDataService) ListChannels(ctx context.Context, params ChannelListParams) ([]Channel, error) {
	path := pathChannels
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Channels []Channel `json:"channels"`
	}
	if err := s.client.get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Channels, nil
}
```
CD-29: only set dates the caller set. `pathReceives` keeps trailing slash.

### Tests (all `_test.go`)

**Fake server** (`fakeserver_test.go:26-71`): routes keyed `"METHOD /escaped/path"` with fixture under `testdata/`:
```go
	client, server := newFakeServer(t, map[string]fakeRoute{
		"GET /business/channels": {status: http.StatusOK, fixture: "spec/get-channels.json"},
	})
	...
	requests := server.recorded()
	if requests[0].Method != http.MethodGet || requests[0].RequestURI != "/business/channels" { ... }
```
**Validation-never-reaches-server** (`countryconfig_test.go:89-140`): table of params + `wantFields`, `errors.As(err, &validationErr)`, sorted fields via `countryConfigValidationFields` (unwraps `interface{ Unwrap() []error }`), then `len(server.recorded()) == 0`. Generalize/rename that helper (e.g. `validationFields`) rather than copying it.
**Sandbox** (`sandbox_test.go:17-51`, `countryconfig_test.go:185`): `client := sandboxClient(t)`; state-changing tests also call `requireSandboxWrite(t)`; use `uniqueSequenceID(t)`; `t.Context()`. Sandbox values from `sandbox/sandbox.go`.
**Paths** (`paths_test.go`): add a `TestServicePaths_Receives` table mirroring `TestServicePaths_ReferenceData`.

### `examples/receives/main.go`

**Analog:** `examples/referencedata/main.go:1-60` — package doc with run instructions, `sandboxClient()` loading `.env.test` via `internal/dotenv`, `yellowcard.New(apiKey, secretKey, yellowcard.WithSandbox())`, one `printXxx(ctx, client)` func per step, `log.Fatal(err)` on error. Never print secrets.

### `yellowcard.go` (modify)
Add `Receives *ReceivesService` next to `ReferenceData` (line 37) and `c.Receives = &ReceivesService{client: hc}` (line 62).

## Shared Patterns

- **Errors:** `*ValidationError{Field, Message}` + `errors.Join` (errors.go:55-66, countryconfig.go:48-57); `*APIError` returned unwrapped; predicates `IsNotFound`, `IsInvalidState`, `IsExpired` (errors.go:69-116).
- **Godoc:** every exported identifier, method doc ends with sandbox URL line (channels.go:86-89).
- **Open-set enums:** `type X string` + prefixed consts, doc says "open set ... never normalized" (channels.go:9-39).
- **Files < 300 lines**, gofmt-aligned tags.

## No Analog Found

| File/aspect | Reason |
|---|---|
| `pathSegment` dot-segment guard | No existing path-ID method in new-style code; use RESEARCH Pattern 1 |
| `DisallowUnknownFields` fixture decode | Not used yet; use RESEARCH.md |

## Metadata
**Analog search scope:** repo root `*.go`, `examples/`, `testdata/`
**Files scanned:** ~15
**Pattern extraction date:** 2026-11-30
