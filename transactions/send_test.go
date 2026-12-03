package transactions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/ambulando/yellowcard-sdk/internal/fakeserver"
	"github.com/ambulando/yellowcard-sdk/internal/sandboxtest"
	"github.com/ambulando/yellowcard-sdk/internal/testkit"
	"github.com/ambulando/yellowcard-sdk/shared"
)

var createSendRoute = map[string]fakeserver.Route{
	"POST /business/sends": {Status: http.StatusCreated, Fixture: "spec/create-send.json"},
}

func TestTransactionsService_CreateSend(t *testing.T) {
	client, server := fakeserver.New(t, createSendRoute)

	transaction, err := NewService(client).CreateSend(context.Background(), validInternalParams())
	if err != nil {
		t.Fatal(err)
	}

	body := recordedCreateBody(t, server)
	if len(body) != 5 {
		t.Errorf("body = %v, want exactly token, amount, destination, vaultId and sequenceId", body)
	}
	assertBodyValue(t, body, "token", "USDT_TRC20")
	assertBodyValue(t, body, "amount", 250.5)
	assertBodyValue(t, body, "vaultId", "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45")
	assertBodyValue(t, body, "sequenceId", "send-2026-000123")
	destination := bodyObject(t, body, "destination")
	if len(destination) != 2 {
		t.Errorf("destination = %v, want exactly type and vaultId", destination)
	}
	assertBodyValue(t, destination, "type", "INTERNAL")
	assertBodyValue(t, destination, "vaultId", "0d4f2a1c-9b3e-4c8d-a1e6-7b3e5c9a2f14")

	assertSpecTransaction(t, transaction)
}

func TestTransactionsService_CreateSend_External(t *testing.T) {
	client, server := fakeserver.New(t, createSendRoute)

	if _, err := NewService(client).CreateSend(context.Background(), validExternalParams()); err != nil {
		t.Fatal(err)
	}

	body := recordedCreateBody(t, server)
	assertBodyValue(t, body, "countryCode", "NG")
	assertBodyValue(t, body, "endUserId", "end-user-4471")
	travelRuleData := bodyObject(t, body, "travelRuleData")
	assertBodyValue(t, travelRuleData, "beneficiaryName", "Jane Doe")
	destination := bodyObject(t, body, "destination")
	assertBodyValue(t, destination, "type", "EXTERNAL")
	assertBodyValue(t, destination, "address", "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E")
	assertBodyValue(t, destination, "destinationTag", "1290478")
	senderDetails := bodyObject(t, body, "senderDetails")
	assertBodyValue(t, senderDetails, "firstName", "Adaeze")
	assertBodyValue(t, senderDetails, "lastName", "Okafor")
	assertBodyValue(t, senderDetails, "country", "NG")
	assertBodyValue(t, senderDetails, "dob", "1990-01-01")
	assertBodyValue(t, senderDetails, "idNumber", "A12345678")
	assertBodyValue(t, senderDetails, "idType", "PASSPORT")
}

func TestTransactionsService_CreateSend_USDBalance(t *testing.T) {
	client, server := fakeserver.New(t, createSendRoute)

	if _, err := NewService(client).CreateSend(context.Background(), validUSDBalanceParams()); err != nil {
		t.Fatal(err)
	}

	body := recordedCreateBody(t, server)
	assertBodyValue(t, bodyObject(t, body, "destination"), "type", "USD_BALANCE")
	senderDetails := bodyObject(t, body, "senderDetails")
	assertBodyValue(t, senderDetails, "firstName", "Adaeze")
	assertBodyValue(t, senderDetails, "lastName", "Okafor")
	assertBodyValue(t, senderDetails, "country", "NG")
}

// TestTransactionsService_CreateSend_JSONTagsMatchSpec compares the fixture's
// keys with the CustodyTransaction json tags exactly, since encoding/json
// matches keys case-insensitively. The spec gives error and travelRuleData no
// example; shared/custody_test.go covers travelRuleData.
func TestTransactionsService_CreateSend_JSONTagsMatchSpec(t *testing.T) {
	data, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "create-send.json"))
	if err != nil {
		t.Fatal(err)
	}
	var transaction map[string]any
	if err := json.Unmarshal(data, &transaction); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[shared.CustodyTransaction](), transaction, "",
		map[string]bool{"Error": true, "TravelRuleData": true})
}

func TestTransactionsService_CreateSend_Validation(t *testing.T) {
	cases := []struct {
		name       string
		params     CustodySendCreateParams
		wantFields []string
	}{
		{"empty params", CustodySendCreateParams{}, []string{"token", "vaultId", "sequenceId", "amount", "destination.type"}},
		{"unknown destination type", withChange(validInternalParams(), func(params *CustodySendCreateParams) { params.Destination.Type = "internal" }), []string{"destination.type"}},
		{"zero amount", withChange(validInternalParams(), func(params *CustodySendCreateParams) { params.Amount = shared.Amount{} }), []string{"amount"}},
		{"negative amount", withChange(validInternalParams(), func(params *CustodySendCreateParams) { params.Amount = amount("-1") }), []string{"amount"}},
		{"internal without vault", withChange(validInternalParams(), func(params *CustodySendCreateParams) { params.Destination.VaultID = "" }), []string{"destination.vaultId"}},
		{"external without address", withChange(validExternalParams(), func(params *CustodySendCreateParams) { params.Destination.Address = "" }), []string{"destination.address"}},
		{"external without country code", withChange(validExternalParams(), func(params *CustodySendCreateParams) { params.CountryCode = "" }), []string{"countryCode"}},
		{"external without travel rule data", withChange(validExternalParams(), func(params *CustodySendCreateParams) { params.TravelRuleData = map[string]any{} }), []string{"travelRuleData"}},
		{"external without sender", withChange(validExternalParams(), func(params *CustodySendCreateParams) { params.SenderDetails = nil }), []string{"senderDetails"}},
		{"usd balance without sender", withChange(validUSDBalanceParams(), func(params *CustodySendCreateParams) { params.SenderDetails = nil }), []string{"senderDetails"}},
		{"sender without first name", withChange(validInternalParams(), func(params *CustodySendCreateParams) {
			params.SenderDetails = &CustodySenderDetails{LastName: "Okafor", Country: "NG"}
		}), []string{"senderDetails.firstName"}},
		{"sender without last name", withChange(validExternalParams(), func(params *CustodySendCreateParams) { params.SenderDetails.LastName = "" }), []string{"senderDetails.lastName"}},
		{"sender without country", withChange(validUSDBalanceParams(), func(params *CustodySendCreateParams) { params.SenderDetails.Country = "" }), []string{"senderDetails.country"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			client, server := fakeserver.New(t, createSendRoute)

			transaction, err := NewService(client).CreateSend(context.Background(), testCase.params)
			if transaction != nil {
				t.Errorf("transaction = %+v, want nil", transaction)
			}
			var fields []string
			for _, violation := range testkit.FlattenErrors(err) {
				var validationErr *shared.ValidationError
				if !errors.As(violation, &validationErr) {
					t.Fatalf("errors.As(%v, *ValidationError) = false, want true", violation)
				}
				fields = append(fields, validationErr.Field)
			}
			slices.Sort(fields)
			slices.Sort(testCase.wantFields)
			if !slices.Equal(fields, testCase.wantFields) {
				t.Errorf("fields = %v, want %v", fields, testCase.wantFields)
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

func TestTransactionsService_CreateSend_ValidParams(t *testing.T) {
	for name, params := range map[string]CustodySendCreateParams{
		"INTERNAL":    validInternalParams(),
		"EXTERNAL":    validExternalParams(),
		"USD_BALANCE": validUSDBalanceParams(),
	} {
		if err := params.validate(); err != nil {
			t.Errorf("%s: validate() = %v, want nil", name, err)
		}
	}
}

func TestTransactionsService_CreateSend_APIError(t *testing.T) {
	client, _ := fakeserver.New(t, map[string]fakeserver.Route{
		"POST /business/sends": {Status: http.StatusUnauthorized},
	})

	transaction, err := NewService(client).CreateSend(context.Background(), validInternalParams())
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
	var apiErr *shared.APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
	if transaction != nil {
		t.Errorf("transaction = %+v, want nil", transaction)
	}
}

// TestSandboxCreateCustodySend sends a small INTERNAL send between the first
// two listed vaults. Only the INTERNAL destination is sandbox-tested (CD-39).
// The sandbox cannot create vaults (CD-53), so the test skips when fewer than
// two are listed.
func TestSandboxCreateCustodySend(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	var listed struct {
		Vaults []struct {
			ID string `json:"id"`
		} `json:"vaults"`
	}
	if err := client.Get(t.Context(), "/business/vaults", &listed); err != nil {
		t.Fatalf("list vaults: %s", sandboxtest.ErrorSummary(err))
	}
	if len(listed.Vaults) < 2 {
		t.Skipf("sandbox test: the sandbox account lists %d vaults, and an INTERNAL send needs two; the sandbox cannot create vaults (CD-53)", len(listed.Vaults))
	}

	sequenceID := sandboxtest.UniqueSequenceID(t)
	transaction, err := NewService(client).CreateSend(t.Context(), CustodySendCreateParams{
		Token:       "USDT_TRC20",
		Amount:      amount("1"),
		Destination: CustodyDestination{Type: shared.CustodyDestinationTypeInternal, VaultID: listed.Vaults[1].ID},
		VaultID:     listed.Vaults[0].ID,
		SequenceID:  sequenceID,
		EndUserID:   sandboxtest.RandomReceiveUUID(t),
	})
	if err != nil {
		t.Fatalf("CreateSend: %s", sandboxtest.ErrorSummary(err))
	}
	t.Logf("CreateSend: ID=%s Status=%s", transaction.ID, transaction.Status)

	if transaction.ID == "" {
		t.Error("ID is empty")
	}
	if transaction.SequenceID != sequenceID {
		t.Errorf("SequenceID = %q, want %q", transaction.SequenceID, sequenceID)
	}
	if transaction.DestinationType != shared.CustodyDestinationTypeInternal {
		t.Errorf("DestinationType = %q, want %q", transaction.DestinationType, shared.CustodyDestinationTypeInternal)
	}
	if transaction.Status == "" {
		t.Error("Status is empty")
	}
}

// assertSpecTransaction checks every field of the create-send.json fixture
// against its spec example.
func assertSpecTransaction(t *testing.T, transaction *shared.CustodyTransaction) {
	t.Helper()
	stringFields := []struct{ name, got, want string }{
		{"ID", transaction.ID, "c9a1e4f2-3b7d-4a6c-9e21-8f5b0c2d1a34"},
		{"SequenceID", transaction.SequenceID, "send-2026-000123"},
		{"PartnerID", transaction.PartnerID, "00e9b0ed-5391-4cbe-a372-ae30836519f3"},
		{"EndUserID", transaction.EndUserID, "end-user-4471"},
		{"Token", transaction.Token, "USDT_TRC20"},
		{"Currency", transaction.Currency, "USDT"},
		{"Network", transaction.Network, "TRC20"},
		{"Type", transaction.Type, "send"},
		{"DestinationType", string(transaction.DestinationType), "EXTERNAL"},
		{"Status", string(transaction.Status), "complete"},
		{"ExternalID", transaction.ExternalID, "a1b2c3d4-0000-1111-2222-333344445555"},
		{"TransactionHash", transaction.TransactionHash, "3c9e5a2f8b7d6a5f0c3e2d1b8a9f7e6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1a09"},
		{"DestinationAddress", transaction.DestinationAddress, "0x742d35Cc6634C0532925a3b844Bc454e4438f44e"},
		{"DestinationTag", transaction.DestinationTag, "1290478"},
		{"DestinationVaultID", transaction.DestinationVaultID, "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45"},
		{"SourceAddress", transaction.SourceAddress, "TXFBqBbqJommqZf7BV8mxC6Dp5eGqx7c9E"},
		{"SourceVaultID", transaction.SourceVaultID, "7b3e5c9a-2f14-4c8d-a1e6-9b0d3f2a1c45"},
		{"CountryCode", transaction.CountryCode, "NG"},
	}
	for _, field := range stringFields {
		if field.got != field.want {
			t.Errorf("%s = %q, want %q", field.name, field.got, field.want)
		}
	}
	if !transaction.Amount.Equal(decimal.RequireFromString("250.5")) {
		t.Errorf("Amount = %s, want 250.5", transaction.Amount)
	}
	if !transaction.NetworkFee.Equal(decimal.RequireFromString("1.2")) {
		t.Errorf("NetworkFee = %s, want 1.2", transaction.NetworkFee)
	}
	if want := time.Date(2026, 4, 12, 11, 0, 0, 0, time.UTC); !transaction.CreatedAt.Equal(want) {
		t.Errorf("CreatedAt = %s, want %s", transaction.CreatedAt, want)
	}
	if want := time.Date(2026, 4, 12, 11, 1, 12, 0, time.UTC); !transaction.UpdatedAt.Equal(want) {
		t.Errorf("UpdatedAt = %s, want %s", transaction.UpdatedAt, want)
	}
}
