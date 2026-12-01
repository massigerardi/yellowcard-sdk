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

// submitPaymentRoute serves the verbatim 201 southAfrica example of
// submit-send-africa, which the spec documents identically for payments.
var submitPaymentRoute = map[string]fakeRoute{
	"POST /business/payments": {status: http.StatusCreated, fixture: "spec/submit-send-africa.json"},
}

func TestPaymentsService_Submit(t *testing.T) {
	client, server := newFakeServer(t, submitPaymentRoute)

	payment, err := client.Payments.Submit(context.Background(), validPaymentSubmitParams())
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "7f3a8749-1fea-5c35-8c59-29ea8bccf7f9" || payment.SequenceID != "1578ee81-d593-4ed5-8727-2604b2403028-0006" || payment.Status != StatusCreated {
		t.Errorf("ID=%q SequenceID=%q Status=%q, want the fixture's 7f3a8749-1fea-5c35-8c59-29ea8bccf7f9, 1578ee81-d593-4ed5-8727-2604b2403028-0006 and created",
			payment.ID, payment.SequenceID, payment.Status)
	}

	requests := server.recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/payments" {
		t.Errorf("request = %s %s, want POST /business/payments", requests[0].Method, requests[0].RequestURI)
	}

	// The expected body is the hand-written sandboxPayoutBody map, with
	// localAmount as the json.Number UseNumber decodes.
	body := decodePayoutSubmitBody(t, requests[0].Body)
	expected := sandboxPayoutBody("sdk-offline-1", Network{ID: "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55", Code: NetworkCode{Value: "FIRSTBANK"}})
	expected["localAmount"] = json.Number("16000")
	if !reflect.DeepEqual(body, expected) {
		t.Errorf("body = %v, want %v", body, expected)
	}
	for _, key := range []string{"amount", "forceAccept", "channelId", "accountType", "cuit", "identificationNumber", "identificationType", "purposeOfRemittance"} {
		if _, ok := body[key]; ok {
			t.Errorf("body has key %q, want it absent", key)
		}
	}
}

func TestPaymentsService_Submit_SendsOptionalFields(t *testing.T) {
	client, server := newFakeServer(t, submitPaymentRoute)
	params := validPaymentSubmitParams()
	params.Amount, params.LocalAmount = &Amount{Decimal: decimal.NewFromInt(10)}, nil
	params.ForceAccept = true
	params.Sender.BusinessName, params.Sender.BusinessID = "Okafor Trading Ltd", "RC-1234567"
	if _, err := client.Payments.Submit(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodePayoutSubmitBody(t, server.recorded()[0].Body)
	sender, _ := body["sender"].(map[string]any)
	exact := []struct {
		name     string
		actual   any
		expected any
	}{
		{"amount", body["amount"], json.Number("10")},
		{"forceAccept", body["forceAccept"], true},
		{"sender.businessName", sender["businessName"], "Okafor Trading Ltd"},
		{"sender.businessId", sender["businessId"], "RC-1234567"},
	}
	for _, field := range exact {
		if field.actual != field.expected {
			t.Errorf("%s = %#v, want %#v", field.name, field.actual, field.expected)
		}
	}
}

func TestPaymentsService_Submit_InvalidNeverSent(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(params *PaymentSubmitParams)
		wantField string
	}{
		{"zero params", func(params *PaymentSubmitParams) { *params = PaymentSubmitParams{} }, "sequenceId"},
		{"channelType eft", func(params *PaymentSubmitParams) { params.ChannelType = ChannelTypeEFT }, "channelType"},
		{"destination.accountType wallet", func(params *PaymentSubmitParams) { params.Destination.AccountType = "wallet" }, "destination.accountType"},
		{"empty sequenceId", func(params *PaymentSubmitParams) { params.SequenceID = "" }, "sequenceId"},
		{"empty reason", func(params *PaymentSubmitParams) { params.Reason = "" }, "reason"},
		{"both amounts", func(params *PaymentSubmitParams) { params.Amount = &Amount{Decimal: decimal.NewFromInt(10)} }, "amount"},
		{"empty destination.networkId", func(params *PaymentSubmitParams) { params.Destination.NetworkID = "" }, "destination.networkId"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newFakeServer(t, submitPaymentRoute)
			params := validPaymentSubmitParams()
			tt.mutate(&params)

			payment, err := client.Payments.Submit(context.Background(), params)
			if payment != nil {
				t.Error("payment is not nil")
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

func TestPaymentsService_Submit_SendsDecimalAmountExactly(t *testing.T) {
	client, server := newFakeServer(t, submitPaymentRoute)
	params := validPaymentSubmitParams()
	params.LocalAmount = &Amount{Decimal: decimal.RequireFromString("1234.5678")}
	if _, err := client.Payments.Submit(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodePayoutSubmitBody(t, server.recorded()[0].Body)
	if body["localAmount"] != json.Number("1234.5678") {
		t.Errorf("localAmount = %#v, want json.Number(%q)", body["localAmount"], "1234.5678")
	}
}

func TestPaymentsService_Submit_OmitsUnsetCustomerType(t *testing.T) {
	client, server := newFakeServer(t, submitPaymentRoute)
	params := validPaymentSubmitParams()
	params.CustomerType = ""
	if _, err := client.Payments.Submit(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	body := decodePayoutSubmitBody(t, server.recorded()[0].Body)
	if _, ok := body["customerType"]; ok {
		t.Error("body has key customerType, want it absent")
	}
}

func TestPaymentsService_Submit_DoesNotDeduplicate(t *testing.T) {
	client, server := newFakeServer(t, submitPaymentRoute)
	params := validPaymentSubmitParams()
	for range 2 {
		if _, err := client.Payments.Submit(context.Background(), params); err != nil {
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

func TestPaymentsService_Submit_APIError(t *testing.T) {
	client, _ := newFakeServer(t, map[string]fakeRoute{"POST /business/payments": {status: http.StatusBadRequest}})

	payment, err := client.Payments.Submit(context.Background(), validPaymentSubmitParams())
	if payment != nil {
		t.Error("payment is not nil")
	}
	if !IsValidation(err) {
		t.Errorf("IsValidation(%v) = false, want true", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("errors.As(%v, *APIError) = false, want true", err)
	}
}

// TestSandboxSubmitPayment submits an NG bank payout to the sandbox (PAY-02).
// It changes state. It logs only the ID, sequence ID and status, never the
// sender.
func TestSandboxSubmitPayment(t *testing.T) {
	client := sandboxClient(t)
	requireSandboxWrite(t)

	params := sandboxPayoutSubmitParams(t, client)
	payment, err := client.Payments.Submit(t.Context(), params)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if payment.ID == "" || payment.SequenceID != params.SequenceID || payment.Status == "" {
		t.Errorf("ID=%q SequenceID=%q Status=%q, want a non-empty ID and Status and SequenceID %q",
			payment.ID, payment.SequenceID, payment.Status, params.SequenceID)
	}
	t.Logf("ID=%s SequenceID=%s Status=%s", payment.ID, payment.SequenceID, payment.Status)
}

// validPaymentSubmitParams returns a valid NG bank payout with the values of
// sandboxPayoutBody, the fixed sequence ID sdk-offline-1 and a fixed network.
func validPaymentSubmitParams() PaymentSubmitParams {
	return PaymentSubmitParams{
		SequenceID:   "sdk-offline-1",
		ChannelType:  ChannelTypeBank,
		Country:      "NG",
		Currency:     "NGN",
		LocalAmount:  &Amount{Decimal: decimal.NewFromInt(16000)},
		Reason:       "bills",
		CustomerType: CustomerTypeRetail,
		CustomerUID:  "sdk-test",
		Sender: PaymentSender{
			Name:               "Adaeze Okafor",
			Country:            "NG",
			Phone:              "+2348031234567",
			Address:            "14 Awolowo Road, Ikoyi, Lagos",
			DateOfBirth:        "05/14/1990",
			Email:              "adaeze.okafor@example.com",
			IDNumber:           "A01234567",
			IDType:             "PASSPORT",
			AdditionalIDType:   "BVN",
			AdditionalIDNumber: "22212345678",
		},
		Destination: PaymentDestination{
			AccountType:   AccountTypeBank,
			AccountName:   "Chidi Okonkwo",
			AccountNumber: sandbox.SuccessBankAccount,
			AccountBank:   "FIRSTBANK",
			NetworkID:     "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55",
		},
	}
}

// sandboxPayoutSubmitParams returns validPaymentSubmitParams with a fresh
// sequence ID and the destination network and bank code of an active NG bank
// network from the sandbox.
func sandboxPayoutSubmitParams(t *testing.T, client *Client) PaymentSubmitParams {
	t.Helper()
	network := sandboxPayoutNetwork(t, client)
	params := validPaymentSubmitParams()
	params.SequenceID = uniqueSequenceID(t)
	params.Destination.NetworkID = network.ID
	params.Destination.AccountBank = network.Code.Value
	return params
}

// decodePayoutSubmitBody decodes a recorded request body into a map, keeping
// numbers as json.Number so decimals are compared as text.
func decodePayoutSubmitBody(t *testing.T, body []byte) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var decoded map[string]any
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("decode body %s: %v", body, err)
	}
	return decoded
}
