# Phase 4: Payments & Sends - Pattern Map

**Mapped:** 2026-11-30
**Files analyzed:** 32 (new + modified, tests counted separately)
**Analogs found:** 31 / 32 (only the EXT-04 transport-failure tests lack a close analog)

All analogs below are git-tracked root-package files (verified with `git ls-files`). The `.planning/codebase/` map is stale: it describes `receive.go`, `payments.go`, `go 1.22` and `YC-*` headers that no longer exist. Use live code only.

## File Classification

| New/Modified File | Job | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|-----|------|-----------|----------------|---------------|
| `payment.go` (new) | PAY-01 | model | transform (JSON decode) | `collection.go` | exact |
| `payment_test.go` (new) | PAY-01 | test | decode fixture | `collection_test.go` + `collection_walk_test.go` | exact |
| `collection.go` (modify: D-03 rename) | PAY-01 | model | transform | itself | n/a |
| `collection_test.go`, `collection_walk_test.go` (modify) | PAY-01 | test | — | itself | n/a |
| `payouts.go` (new: paths, `payoutCore`, services, `postAction`) | PAY-01 | service core | request-response | `receives.go` | exact |
| `payouts_test.go` (new: wiring, action, sandbox helpers) | PAY-01 | test | request-response | `receives_test.go` | exact |
| `yellowcard.go` (modify: `Payments`, `Sends` fields) | PAY-01 | config/wiring | — | `yellowcard.go:34-63` | exact |
| `payment_submit_params.go` (+`_test`) | PAY-02 | model + validation | validation | `receives_submit.go:1-180` + `receives_submit_validate_test.go` | exact |
| `payments_submit.go` (+`_test`) | PAY-02 | service | request-response (POST JSON) | `receives_submit.go:212-237` + `receives_submit_test.go` | exact |
| `payments_lookup.go` (+`_test`) | PAY-03 | service | request-response (GET) | `receives_lookup.go` + `receives_lookup_test.go` | exact |
| `payments_accept_deny.go` (+`_test`) | PAY-04 | service | request-response (bodyless POST) | `receives_accept_deny.go` + `_test` | exact |
| `payments_fail.go` (+`_test`) | PAY-05 | service | bodyless POST + poll in sandbox test | `receives_cancel_refund.go` + `_test` | exact |
| `payments_list.go` (+`_test`, opt. `_sandbox_test`) | PAY-06 | service | request-response (GET + query) | `receives_list.go` + `receives_list_test.go` + `receives_list_sandbox_test.go` | exact |
| `sends_submit.go` / `sends_lookup.go` / `sends_actions.go` / `sends_list.go` (+`_test`) | SND-01..04 | service wrapper | request-response | the PAY twin (same phase) | exact |
| `recovery.go` (new: predicate) | EXT-04 | utility (error classifier) | — | `errors.go:69-116` (`IsNotFound`, `hasStatus`) | role-match |
| `recovery_test.go` (new) | EXT-04 | test | transport failure | `client_test.go` (non-fakeServer httptest), `errors_test.go` tables | partial |
| `client.go` (modify: D-17 marker error) | EXT-04 | transport | — | `client.go:85-113` | n/a |
| `examples/payments/main.go`, `examples/sends/main.go` | PAY-07, SND-05 | example program | request-response | `examples/receives/main.go` | exact |
| `testdata/spec/*-send*.json` fixtures | PAY-01..SND-04 | fixture | — | `testdata/spec/*-receive*.json` | exact |
| `README.md`, `CHANGELOG.md`, `docs/CONTRACT-DECISIONS.md` | all | docs | — | Receives sections / `[Unreleased]` entries | exact |

## Pattern Assignments

### `payouts.go` (service core, request-response) — PAY-01

**Analog:** `receives.go` (48 lines, read in full)

**Path constants** (receives.go:8-15) — copy comment + const shape:
```go
// Receive paths are exact constants: each trailing slash is kept or omitted
// as the reference page writes it (CD-17), and no path has a /v2 prefix
// (CD-20).
const (
	pathReceive           = "/business/receive"
	pathReceiveSequenceID = "/business/receive/sequence-id/"
	pathReceives          = "/business/receives/"
)
```
New: `pathPayments = "/business/payments"`, `pathPaymentsSequenceID = "/business/payments/sequence-id/"`, `pathPaymentsList = "/business/payments/"`, `pathSend = "/business/send"`, `pathSendSequenceID = "/business/send/sequence-id/"`, `pathSends = "/business/sends/"`. No collision with existing names (`pathReceive*` only).

**Service struct + godoc** (receives.go:17-21):
```go
// ReceivesService covers the Receives docs section: Africa collections
// (submit, look up, accept, deny, cancel, refund and list). ...
type ReceivesService struct{ client *httpClient }
```
New: `type payoutCore struct{ client *httpClient; basePath, sequenceIDPath, listPath string }`, `type PaymentsService struct{ core payoutCore }`, `type SendsService struct{ core payoutCore }` (named field, not embedded — RESEARCH Anti-Patterns).

**Bodyless action helper** (receives.go:34-48) — copy, swapping receiver and return type:
```go
func (s *ReceivesService) postReceiveAction(ctx context.Context, id, action string) (*Collection, error) {
	segment, err := pathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.post(ctx, pathReceive+"/"+segment+"/"+action, nil, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
```
**Reuse, do not redefine:** `pathSegment(field, value string)` lives in `receives.go:27-32`. A second `pathSegment` in `payouts.go` is a compile-time redeclaration error.

---

### `yellowcard.go` (wiring) — PAY-01

**Analog:** yellowcard.go:34-38 and 59-63:
```go
type Client struct {
	http          *httpClient
	ReferenceData *ReferenceDataService
	Receives      *ReceivesService
}
...
	hc := newHTTPClient(apiKey, secretKey, cfg)
	c := &Client{http: hc}
	c.ReferenceData = &ReferenceDataService{client: hc}
	c.Receives = &ReceivesService{client: hc}
	return c, nil
```
Add `Payments *PaymentsService` and `Sends *SendsService`; wire with `&PaymentsService{core: payoutCore{client: hc, basePath: pathPayments, sequenceIDPath: pathPaymentsSequenceID, listPath: pathPaymentsList}}` and the `pathSend*` equivalent. Keep gofmt struct alignment.

---

### `payment.go` (model, decode) — PAY-01

**Analog:** `collection.go` (163 lines)

**Type shape + godoc** (collection.go:1-57): single type, union of documented fields, `Amount` for money, `Timestamp` for times, `Status` for status (`// CD-10`), `ChannelType` open-set, `ErrorCode string` with doc block, all tags explicit camelCase, no `omitempty` on response fields. Comment form:
```go
// Collection is a receive (collection) as returned by every receive endpoint:
// submit, get, get by sequence ID, accept, deny, cancel, refund and each item
// of the list. It is the single type for all of them ...
type Collection struct {
	ID                    string                   `json:"id"`
	ChannelID             string                   `json:"channelId"`
	ChannelType           ChannelType              `json:"channelType"`
	...
	Recipient             CollectionRecipient      `json:"recipient"`
	Source                CollectionSource         `json:"source"`
	...
	MetaData              CollectionMetaData       `json:"metaData"`
```
`Payment` fields: the 41-field inventory in 04-RESEARCH.md §"Payment field inventory". `Sender` and `Destination` use the D-03 renamed shared types. `SettlementInfo` is a value `PaymentSettlementInfo` (21 fields; documented, unlike `Collection.SettlementInfo *ReceiveSettlementInfo` which is a pointer to the request type). **Never** model `apiKey`.

**Metadata type** (collection.go:142-148) is the one being renamed:
```go
type CollectionMetaData struct {
	IsHighVolume    bool `json:"isHighVolume"`
	MultisigEnabled bool `json:"multisigEnabled"`
}
```

---

### `collection.go` + Phase 3 tests (D-03 rename) — PAY-01

All references (grep, live tree): `collection.go:19,20,44,59,62,78,81,142,144`; `collection_test.go:218,219,222`; `CHANGELOG.md:23`. None in README.md, examples, docs. Rename and:
- Add `VerifiableCredentials json.RawMessage \`json:"verifiableCredentials"\`` to the shared recipient/sender type (copy doc comment from `ReceiveRecipient`, receives_submit.go:68-70). This makes the struct non-comparable: `collection_test.go:218` (`collection.Recipient == CollectionRecipient{}`) must become `reflect.ValueOf(collection.Recipient).IsZero()` (Pitfall 1).
- `collection_walk_test.go`: `collectionZeroExampleLeaves` (lines 13-21) and the hard-coded `if fieldPath == "SettlementInfo"` skip in `checkCollectionKeys` (line 55) need `Recipient.VerifiableCredentials` (the receive properties fixture has no such key). Recommended: parameterise `checkCollectionLeaves` / `checkCollectionKeys` with a `skip map[string]bool` argument so `payment_test.go` reuses them with its own allow-list (Pitfall 2). Walker excerpt (collection_walk_test.go:51-75):
```go
func checkCollectionKeys(t *testing.T, typ reflect.Type, object map[string]any, path string) {
	t.Helper()
	unmatched := maps.Clone(object)
	for i := range typ.NumField() {
		field := typ.Field(i)
		fieldPath := joinCollectionPath(path, field.Name)
		if fieldPath == "SettlementInfo" {
			continue
		}
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		...
```

**Name-collision check for the neutral names:** existing exported types with candidate-adjacent names: `CustomerType` (enums.go:72), `AccountType`, `ChannelType`, `Network`, `Channel`, `Account` (accounts.go). Do **not** pick `Account` or `AccountDetails`-style names that read as the `/business/account` resource; something like `PartyDetails` / `AccountDetails` / `PayoutMetaData` must be grepped before use. No existing `Payment*`, `Payout*`, `Send*`, `Sender`, `Destination` types (grep clean).

---

### `payment_test.go` (test, decode) — PAY-01

**Analog:** collection_test.go:20-41 (copy verbatim, swap type, fixture and allow-list):
```go
func TestCollection_DecodesEveryDocumentedProperty(t *testing.T) {
	raw, err := os.ReadFile("testdata/spec/get-receive-properties.json")
	...
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var collection Collection
	if err := decoder.Decode(&collection); err != nil {
		t.Fatal(err)
	}
	checkCollectionLeaves(t, reflect.ValueOf(collection), "")
	var object map[string]any
	...
	checkCollectionKeys(t, reflect.TypeFor[Collection](), object, "")
}
```
Also mirror `TestCollection_DecodesVerbatimExample` (line 43), `_DecodesZeroExampleFieldsAndOpenSets` (108), `_DecodesEmptyAndNullObjects` (202). Allow-list the 7 no-example + 6 `false`-example payment leaves (RESEARCH Pitfall 3). Test helper names must be unique in the package (`checkPaymentKeys` etc., or the parameterised collection walkers).

---

### `payouts_test.go` (test) — PAY-01

**Analog:** `receives_test.go` — `TestReceivesService_WiredOnClient` (14), `TestReceivesService_ActionSendsBodylessSignedPost` (27), `TestReceivesService_ActionRejectsUnsafeID` (69). The action test calls the unexported helper directly, since no public method exists yet.

**Sandbox body helper** (receives_test.go:139-166) — the model for `sandboxPayoutBody(sequenceID string, network Network) map[string]any`:
```go
func sandboxReceiveBody(sequenceID, recipientName string) map[string]any {
	return map[string]any{
		"sequenceId":   sequenceID,
		"channelType":  "bank",
		"country":      "NG",
		"currency":     "NGN",
		"localAmount":  80000,
		"customerType": "retail",
		"customerUID":  "sdk-test",
		"recipient": map[string]any{ "name": recipientName, ..., "idType": "BVN", ... },
		"source": map[string]any{
			"accountType":   "bank",
			"accountName":   recipientName,
			"accountNumber": sandbox.SuccessBankAccount,
		},
	}
}
```
Payout variant: `sender` (not `recipient`), `destination` with `accountBank` + `networkId`, `reason: "bills"`, `additionalIdType: "BVN"` (D-15), `localAmount: 16000`. Note `sandbox.SuccessMomoNumber` is a **function** (`SuccessMomoNumber(countryCode string) string`, sandbox/sandbox.go:26), `SuccessBankAccount` is a const (line 17).

---

### `payment_submit_params.go` (model + validation) — PAY-02

**Analog:** `receives_submit.go` (237 lines)

**Params struct + godoc** (receives_submit.go:11-46): copy the godoc paragraphs on SequenceID idempotency and "exactly one of Amount / LocalAmount, presence counts". Differences per RESEARCH Pattern 2: `Reason` required, `CustomerType` `omitempty`, `CustomerUID` `omitempty`.

**Validate composition** (receives_submit.go:107-119):
```go
func (p ReceiveSubmitParams) Validate() error {
	var violations []error
	violations = append(violations, p.requiredViolations()...)
	violations = append(violations, enumViolations("channelType", p.ChannelType, ChannelTypeBank, ChannelTypeMomo)...)
	violations = append(violations, enumViolations("customerType", p.CustomerType, CustomerTypeRetail, CustomerTypeInstitution)...)
	violations = append(violations, enumViolations("source.accountType", p.Source.AccountType, AccountTypeBank, AccountTypeMomo)...)
	violations = append(violations, p.amountViolations()...)
	...
	return errors.Join(violations...)
}
```
**Required-list helper** (receives_submit.go:121-138): table of `{field, value}` → `&ValidationError{Field: ..., Message: "is required"}`. Reuse the same shape for D-15 sender/destination checks with messages like `"is required when customerType is retail"` (cf. momo message at receives_submit.go:172).

**Reuse, do not copy:** `enumViolations[T ~string]` (receives_submit.go:143-155). Caveat for D-18: it reports `""` as `"is required"`, but payout `customerType` unset is **allowed**, so guard with `if p.CustomerType != ""` before calling it.

**amountViolations** (receives_submit.go:157-163) is a method on `ReceiveSubmitParams`; write a payout twin (receiver differs) rather than refactoring Phase 3 code.

**Tests:** `receives_submit_validate_test.go` (table of invalid params → expected field paths) using `hasValidationError` / `flattenErrors` (receives_submit_test.go:275-298) — reuse, do not redeclare.

---

### `payments_submit.go` (service, POST JSON) — PAY-02

**Analog:** receives_submit.go:212-237:
```go
// Submit creates a receive ... with POST /business/receive and returns the created collection.
// Submit calls params.Validate first and returns its error without sending a
// request. ... SequenceID is the caller's idempotency key: the SDK never generates or changes it,
// never deduplicates and never retries. After a timeout or a 5xx, look the receive up ...
// https://sandbox.api.yellowcard.io/business/receive
func (s *ReceivesService) Submit(ctx context.Context, params ReceiveSubmitParams) (*Collection, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.post(ctx, pathReceive, params, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
```
Split: `func (c payoutCore) submit(...)` holds the body above with `c.basePath`; `PaymentsService.Submit` is a one-line documented wrapper.

**Test analog:** receives_submit_test.go:22-56 (assert ID/SequenceID/Status from fixture, one recorded POST to exact URI, body decoded as `map[string]any` and `reflect.DeepEqual` to the sandbox body map with `json.Number`, absent optional keys). Also mirror `_InvalidNeverSent` (94), `_DoesNotDeduplicate` (164), `_APIError` (182), `TestSandboxSubmitReceive` (201).

---

### `payments_lookup.go` (service, GET) — PAY-03

**Analog:** receives_lookup.go (37 lines, full):
```go
func (s *ReceivesService) Get(ctx context.Context, id string) (*Collection, error) {
	segment, err := pathSegment("id", id)
	if err != nil {
		return nil, err
	}
	var collection Collection
	if err := s.client.get(ctx, pathReceive+"/"+segment, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}
// GetBySequenceID: pathSegment("sequenceId", sequenceID) then s.client.get(ctx, pathReceiveSequenceID+segment, ...)
```
**Tests:** receives_lookup_test.go — `_Get` (14), `_GetBySequenceID` (37), `_GetEscapesSegments` (54), `_GetRejectsUnsafeID` (77), `_GetNotFound` (120), helper `assertReceiveLookupGet` (144), sandbox test (190-235, excerpt above in RESEARCH Pattern 6: `NotFound` subtest logs `apiErr.StatusCode/Code`, `ByIDAndSequenceID` creates via `client.Do(t.Context(), http.MethodPost, "/business/receive", body, &created)`). Reuse `randomReceiveUUID(t)` (157); do not add a second UUID helper.

---

### `payments_accept_deny.go`, `payments_fail.go` (bodyless POST) — PAY-04, PAY-05

**Analog:** receives_accept_deny.go (27 lines):
```go
// Accept approves a receive awaiting approval ... sends a POST with no body (CD-2). An empty, "."
// or ".." id returns a *ValidationError and sends no request. A receive in the
// wrong state gives an error for which IsInvalidState is true ...
// https://sandbox.api.yellowcard.io/business/receive/{id}/accept
func (s *ReceivesService) Accept(ctx context.Context, id string) (*Collection, error) {
	return s.postReceiveAction(ctx, id, "accept")
}
```
Payout: `return s.core.postAction(ctx, id, "accept")` / `"deny"` / `"fail-pending-liquidity"`. Fail godoc: `400 PaymentInvalidState` on non-parked payout (probe).

**Test analog:** receives_accept_deny_test.go:10-38 (fake route `"POST " + wantURI`, fixture, assert ID+Status, exactly one recorded POST, `len(Body)==0`, no `Content-Type`). Same for `receives_cancel_refund_test.go` (249 lines, includes invalid-state fixture use). D-10 poll test is new; follow sandbox gating from `sandbox_test.go:17-51` and `t.Skip` when terminal/timeout.

---

### `payments_list.go` (GET + query) — PAY-06

**Analog:** receives_list.go:30-100. List method (lines 82-100):
```go
func (s *ReceivesService) List(ctx context.Context, params ReceiveListParams) ([]Collection, error) {
	path := pathReceives
	if query := params.values().Encode(); query != "" {
		path += "?" + query
	}
	var resp struct {
		Collections []Collection `json:"collections"`
	}
	if err := s.client.get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Collections, nil
}
```
Godoc to copy (CD-29, lines 76-81): "The server defaults to the last 24 hours: unless both StartDate and EndDate are set, the default window applies (CD-29). The SDK sends only the filters the caller sets and never fills in a default."
`PaymentListParams`: same 7 fields in same order as `ReceiveListParams` (lines 32-53) so `ReceiveListParams(p).values()` converts. Reuse `DateField`/`SortOrder` (lines 10-28); do not redeclare. Envelope key is `payments`.
**Tests:** receives_list_test.go:13-40 pattern (exact `RequestURI` `/business/payments/`); receives_list_sandbox_test.go for the dated sandbox list.

---

### `sends_*.go` (SND-01..04)

Public wrappers only, each `return s.core.<op>(...)`, godoc naming `/business/send...`. Test files copy the PAY twin tests with send URIs. SND-04 test must register only `"GET /business/sends/"` and assert `RequestURI == "/business/sends/"` and `"/business/sends/?..."` (Pitfall 7). Payments tests reuse the send-slug fixtures.

---

### `recovery.go` (error classifier) — EXT-04

**Analog:** errors.go:81-116:
```go
func IsNotFound(err error) bool { ... hasStatus(err, http.StatusNotFound) ... }
func hasStatus(err error, statuses ...int) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	...
}
func hasCode(err error, code string) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	...
}
```
Use `errors.AsType` (Go 1.26) as here. Predicate body: RESEARCH Pattern 4 (name suggestion `ShouldLookUpBeforeResubmit`; grep clean). Add the D-17 marker type check via `errors.AsType[*<marker>](err)`.

### `client.go` D-17 marker — EXT-04

Touch points (client.go:85-98 and 102-113):
```go
	respBody, err := readResponseBody(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return newAPIError(method, req.URL.EscapedPath(), resp.StatusCode, respBody)
	}
	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("yellowcard: decode response: %w", err)
		}
	}
```
Caution: `readResponseBody` runs **before** the status check, so a read/size error on a 4xx would also be wrapped if the marker is applied there. Apply the marker only when the status is 2xx (read body, then check status, or wrap conditionally). Keep the exact `yellowcard: decode response:` / `yellowcard: read response:` / `response body exceeds` texts — `client_test.go:69` (`TestClientDecodeResponse`) and `:239` (`TestClient_RejectsOversizedResponse`) assert them. Marker name must not collide: no `responseError` exists today (grep clean); avoid `ResponseError` vs `APIError` confusion in godoc.

### `recovery_test.go`

Partial analogs: `errors_test.go:130-165` (table of `&APIError{StatusCode, Code}` → predicate result) and `client_test.go` (direct `httptest.NewServer` transport tests without the fake server). Hijacking FIN/RST servers have no analog; use RESEARCH Pattern 4 probe cases.

---

### `examples/payments/main.go`, `examples/sends/main.go` — PAY-07, SND-05

**Analog:** examples/receives/main.go (lines 1-50 read): package doc with run instructions (`cp .env.test.example .env.test`, `go run ./examples/payments`), imports grouped stdlib / `shopspring/decimal` / internal (`yellowcard`, `internal/dotenv`, `sandbox`), `main()` as a sequence of one-thing steps (`showLocalValidation`, `submit…`, `get…`, `accept…`), `sandboxClient()` loading `.env.test` with `dotenv.Load` and ignoring `fs.ErrNotExist`. Payout example adds a network lookup via `client.ReferenceData.ListNetworks`. Never print a raw response (undocumented `apiKey`).

## Shared Patterns

### Path-segment safety
**Source:** receives.go:23-32 (`pathSegment`). **Apply to:** every ID/sequence-ID method. Field names `"id"` and `"sequenceId"`.

### Errors
**Source:** errors.go (`*APIError`, `*ValidationError`, `IsNotFound`, `IsInvalidState` via `codePaymentInvalidState` at errors.go:13). Never wrap an `*APIError` from a service method; `ValidationError{Field: <json dotted path>, Message: ...}`; `errors.Join` for all violations.

### Fake server tests
**Source:** fakeserver_test.go — `newFakeServer(t, map[string]fakeRoute{"METHOD /exact/uri": {status, fixture: "spec/<slug>.json"}})` (line 59), `server.recorded()` (131) giving `Method`, `RequestURI`, `Body`, `Header`; signature checked with `refSign` (141) automatically.

### Sandbox gating
**Source:** sandbox_test.go:17-51 — `sandboxClient(t)`, `requireSandboxWrite(t)` for mutations, `uniqueSequenceID(t)`; create-before-own-Submit via `client.Do(t.Context(), http.MethodPost, pathSend|pathPayments, sandboxPayoutBody(...), &created)`.

### Godoc
Every exported identifier: begins with its name, cites CDs, ends with the sandbox URL line (`// https://sandbox.api.yellowcard.io/business/payments/{id}`).

## Symbol-Collision Watchlist (single `yellowcard` package)

| Symbol | Status | Action |
|--------|--------|--------|
| `pathSegment` | exists receives.go:27 | reuse; never redeclare |
| `enumViolations` | exists receives_submit.go:143 | reuse; guard empty `customerType` (D-18) |
| `amountViolations`, `requiredViolations` | methods on `ReceiveSubmitParams` | method names may repeat on `PaymentSubmitParams` (different receiver) — fine |
| `DateField`, `SortOrder` + constants | receives_list.go:13-28 | reuse |
| `CollectionRecipient` / `CollectionSource` / `CollectionMetaData` | renamed in PAY-01 | grep chosen neutral names; must not clash with `Account`, `Network`, `Channel`, `CustomerType` |
| `hasValidationError`, `flattenErrors`, `randomReceiveUUID`, `uniqueSequenceID`, `sandboxClient` | test helpers | reuse; new helpers need unique names (`sandboxPayoutBody`, `sandboxPayoutNetwork`) |
| `checkCollectionLeaves` / `checkCollectionKeys` / `collectionZeroExampleLeaves` | collection_walk_test.go | parameterise, or add `checkPaymentKeys`-named twins |
| D-17 marker type | none exists | grep chosen name; keep unexported unless predicate test needs export |
| `Payment`, `PaymentsService`, `SendsService`, `payoutCore`, `PaymentSettlementInfo`, `PaymentSubmitParams`, `PaymentListParams`, `ShouldLookUpBeforeResubmit` | none exist | free |

## No Analog Found

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `recovery_test.go` transport cases (FIN/RST/timeout hijack servers) | test | transport failure | no existing hijacking tests; use RESEARCH Pattern 4 probe cases |

## Metadata

**Analog search scope:** repo root `*.go`, `examples/`, `sandbox/`, `testdata/spec/`, `CHANGELOG.md`
**Files scanned:** ~25
**Pattern extraction date:** 2026-11-30
