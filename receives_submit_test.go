package yellowcard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/ambulando/yellowcard-sdk/sandbox"
)

// submitReceiveRoute serves the verbatim 201 example of submit-receive-africa.
var submitReceiveRoute = map[string]fakeRoute{
	"POST /business/receive": {status: http.StatusCreated, fixture: "spec/submit-receive-africa.json"},
}

func TestReceivesService_Submit(t *testing.T) {
	client, server := newFakeServer(t, submitReceiveRoute)

	collection, err := client.Receives.Submit(context.Background(), validReceiveSubmitParams())
	if err != nil {
		t.Fatal(err)
	}

	if collection.ID != "1239227d-f33a-4d7a-8520-0a0cf41988fb" || collection.SequenceID != "PAYIN-2026-00088" || collection.Status != StatusPending {
		t.Errorf("ID=%q SequenceID=%q Status=%q, want the fixture's 1239227d-f33a-4d7a-8520-0a0cf41988fb, PAYIN-2026-00088 and pending",
			collection.ID, collection.SequenceID, collection.Status)
	}

	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/receive" {
		t.Errorf("request = %s %s, want POST /business/receive", requests[0].Method, requests[0].RequestURI)
	}

	// The expected body is the hand-written sandboxReceiveBody map, with
	// localAmount as the json.Number UseNumber decodes.
	body := decodeReceiveSubmitBody(t, requests[0].Body)
	expected := sandboxReceiveBody("sdk-offline-1", "Adaeze Okafor")
	expected["localAmount"] = json.Number("80000")
	if !reflect.DeepEqual(body, expected) {
		t.Errorf("body = %v, want %v", body, expected)
	}
	for _, key := range []string{"channelId", "amount", "redirectUrl", "directSettlement", "settlementInfo", "walletId", "forceAccept", "reason"} {
		if _, ok := body[key]; ok {
			t.Errorf("body has key %q, want it absent", key)
		}
	}
}

func TestReceivesService_Submit_SendsOptionalFields(t *testing.T) {
	client, server := newFakeServer(t, submitReceiveRoute)
	params := validReceiveSubmitParams()
	params.Amount, params.LocalAmount = &Amount{Decimal: decimal.NewFromInt(50)}, nil
	params.ForceAccept = true
	params.WalletID = "swallet_abc123xyz"
	params.DirectSettlement = new(true)
	params.SettlementInfo = &ReceiveSettlementInfo{WalletAddress: sandbox.SuccessAddressTron, CryptoCurrency: "USDT", CryptoNetwork: "TRC20"}
	params.RedirectURL = "https://example.com/return"
	params.Recipient.BusinessName, params.Recipient.BusinessID = "Okafor Trading Ltd", "RC-1234567"
	params.Recipient.VerifiableCredentials = json.RawMessage(`{"format":"jwt"}`)
	params.Source.NetworkID = "20823163-f55c-4fa5-8cdb-d59c5289a137"
	if _, err := client.Receives.Submit(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	// Every optional key must appear under its exact name in its parent object.
	body := decodeReceiveSubmitBody(t, server.recorded()[0].Body)
	for parent, keys := range map[string][]string{
		"":               {"amount", "forceAccept", "walletId", "directSettlement", "settlementInfo", "redirectUrl"},
		"recipient":      {"businessName", "businessId", "verifiableCredentials"},
		"source":         {"networkId"},
		"settlementInfo": {"walletAddress", "cryptoCurrency", "cryptoNetwork"},
	} {
		object, _ := body[parent].(map[string]any)
		if parent == "" {
			object = body
		}
		for _, key := range keys {
			if _, ok := object[key]; !ok {
				t.Errorf("body %q has no key %q: %v", parent, key, body)
			}
		}
	}
}

func TestReceivesService_Submit_InvalidNeverSent(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(params *ReceiveSubmitParams)
		wantField string
	}{
		{"zero params", func(params *ReceiveSubmitParams) { *params = ReceiveSubmitParams{} }, "sequenceId"},
		{"channelType eft", func(params *ReceiveSubmitParams) { params.ChannelType = ChannelTypeEFT }, "channelType"},
		{"customerType Retail", func(params *ReceiveSubmitParams) { params.CustomerType = "Retail" }, "customerType"},
		{"source.accountType wallet", func(params *ReceiveSubmitParams) { params.Source.AccountType = "wallet" }, "source.accountType"},
		{"empty sequenceId", func(params *ReceiveSubmitParams) { params.SequenceID = "" }, "sequenceId"},
		{"both amounts", func(params *ReceiveSubmitParams) { params.Amount = &Amount{Decimal: decimal.NewFromInt(50)} }, "amount"},
		{"momo without network", func(params *ReceiveSubmitParams) { params.Source.AccountType = AccountTypeMomo }, "source.networkId"},
		{"redirectUrl without scheme", func(params *ReceiveSubmitParams) { params.RedirectURL = "example.com/return" }, "redirectUrl"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newFakeServer(t, submitReceiveRoute)
			params := validReceiveSubmitParams()
			tt.mutate(&params)

			collection, err := client.Receives.Submit(context.Background(), params)
			if collection != nil {
				t.Errorf("collection = %+v, want nil", collection)
			}
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
			}
			if !hasValidationError(err, tt.wantField) {
				t.Errorf("err = %v, want a *ValidationError for %q", err, tt.wantField)
			}
			if requests := server.recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

func TestReceivesService_Submit_SendsExplicitFalseDirectSettlement(t *testing.T) {
	client, server := newFakeServer(t, submitReceiveRoute)
	params := validReceiveSubmitParams()
	params.DirectSettlement = new(false)
	if _, err := client.Receives.Submit(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodeReceiveSubmitBody(t, server.recorded()[0].Body)
	if value, ok := body["directSettlement"]; !ok || value != false {
		t.Errorf("directSettlement = %v (present %t), want false", value, ok)
	}
	if _, ok := body["settlementInfo"]; ok {
		t.Error("body has key settlementInfo, want it absent")
	}
}

func TestReceivesService_Submit_SendsDecimalAmountExactly(t *testing.T) {
	client, server := newFakeServer(t, submitReceiveRoute)
	params := validReceiveSubmitParams()
	params.LocalAmount = &Amount{Decimal: decimal.RequireFromString("1234.5678")}
	if _, err := client.Receives.Submit(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodeReceiveSubmitBody(t, server.recorded()[0].Body)
	if body["localAmount"] != json.Number("1234.5678") {
		t.Errorf("localAmount = %#v, want json.Number(%q)", body["localAmount"], "1234.5678")
	}
}

func TestReceivesService_Submit_DoesNotDeduplicate(t *testing.T) {
	client, server := newFakeServer(t, submitReceiveRoute)
	params := validReceiveSubmitParams()
	for range 2 {
		if _, err := client.Receives.Submit(context.Background(), params); err != nil {
			t.Fatal(err)
		}
	}

	requests := server.recorded()
	if len(requests) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(requests))
	}
	if !bytes.Equal(requests[0].Body, requests[1].Body) {
		t.Errorf("bodies differ:\n%s\n%s", requests[0].Body, requests[1].Body)
	}
}

func TestReceivesService_Submit_APIError(t *testing.T) {
	client, _ := newFakeServer(t, map[string]fakeRoute{"POST /business/receive": {status: http.StatusBadRequest}})

	collection, err := client.Receives.Submit(context.Background(), validReceiveSubmitParams())
	if collection != nil {
		t.Errorf("collection = %+v, want nil", collection)
	}
	if !IsValidation(err) {
		t.Errorf("IsValidation(%v) = false, want true", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
}

// TestSandboxSubmitReceive submits an NG bank receive to the sandbox without
// and with a redirectUrl that carries a query string (RCV-02). It changes
// state. It logs only the ID, sequence ID and status, never the payer.
func TestSandboxSubmitReceive(t *testing.T) {
	client := sandboxClient(t)
	requireSandboxWrite(t)

	redirectURLs := map[string]string{"WithoutRedirectURL": "", "WithRedirectURLQuery": "https://example.com/return?a=1&b=2"}
	for name, redirectURL := range redirectURLs {
		t.Run(name, func(t *testing.T) {
			params := sandboxReceiveSubmitParams(t, "Ada Okafor")
			params.RedirectURL = redirectURL
			collection, err := client.Receives.Submit(t.Context(), params)
			if err != nil {
				t.Fatalf("Submit: %v", err)
			}
			if collection.ID == "" || collection.SequenceID != params.SequenceID {
				t.Errorf("ID=%q SequenceID=%q, want a non-empty ID and SequenceID %q", collection.ID, collection.SequenceID, params.SequenceID)
			}
			t.Logf("ID=%s SequenceID=%s Status=%s", collection.ID, collection.SequenceID, collection.Status)
		})
	}
}

// validReceiveSubmitParams returns a valid NG bank receive with the values of
// sandboxReceiveBody and the fixed sequence ID sdk-offline-1.
func validReceiveSubmitParams() ReceiveSubmitParams {
	return ReceiveSubmitParams{
		SequenceID:   "sdk-offline-1",
		ChannelType:  ChannelTypeBank,
		Country:      "NG",
		Currency:     "NGN",
		LocalAmount:  &Amount{Decimal: decimal.NewFromInt(80000)},
		CustomerType: CustomerTypeRetail,
		CustomerUID:  "sdk-test",
		Recipient: ReceiveRecipient{
			Name:               "Adaeze Okafor",
			Country:            "NG",
			Phone:              "+2348031234567",
			Email:              "adaeze.okafor@example.com",
			Address:            "14 Awolowo Road, Ikoyi, Lagos",
			DateOfBirth:        "05/14/1990",
			IDType:             "BVN",
			IDNumber:           "22212345678",
			AdditionalIDType:   "PASSPORT",
			AdditionalIDNumber: "A01234567",
		},
		Source: ReceiveSource{AccountType: AccountTypeBank, AccountName: "Adaeze Okafor", AccountNumber: sandbox.SuccessBankAccount},
	}
}

// sandboxReceiveSubmitParams returns validReceiveSubmitParams with a fresh
// sequence ID and recipientName as the payer and source account name.
func sandboxReceiveSubmitParams(t *testing.T, recipientName string) ReceiveSubmitParams {
	t.Helper()
	params := validReceiveSubmitParams()
	params.SequenceID = uniqueSequenceID(t)
	params.Recipient.Name = recipientName
	params.Source.AccountName = recipientName
	return params
}

// decodeReceiveSubmitBody decodes a recorded request body into a map, keeping
// numbers as json.Number so decimals are compared as text.
func decodeReceiveSubmitBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var decoded map[string]any
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("decode body %s: %v", body, err)
	}
	return decoded
}

// hasValidationError reports whether err (or any error joined into it) is a
// *ValidationError for the given field.
func hasValidationError(err error, field string) bool {
	for _, e := range flattenErrors(err) {
		var validationErr *ValidationError
		if errors.As(e, &validationErr) && validationErr.Field == field {
			return true
		}
	}
	return false
}

// flattenErrors returns the leaf errors of err, unwrapping every errors.Join.
func flattenErrors(err error) []error {
	if err == nil {
		return nil
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var leaves []error
		for _, e := range joined.Unwrap() {
			leaves = append(leaves, flattenErrors(e)...)
		}
		return leaves
	}
	return []error{err}
}
