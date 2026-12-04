package sends

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/internal/payouttest"
	"github.com/massigerardi/yellowcard-sdk/internal/sandboxtest"
	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/internal/transport"
	"github.com/massigerardi/yellowcard-sdk/payments"
	"github.com/massigerardi/yellowcard-sdk/referencedata"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// sendSubmitRoute serves the verbatim 201 southAfrica example of
// submit-send-africa on the send path only, so a request to /business/sends
// or /business/payments fails at the fake server.
var sendSubmitRoute = map[string]fakeserver.Route{
	"POST /business/send": {Status: http.StatusCreated, Fixture: "spec/submit-send-africa.json"},
}

func TestSendsService_Submit(t *testing.T) {
	client, server := fakeserver.New(t, sendSubmitRoute)

	payment, err := NewService(client).Submit(context.Background(), validSubmitParams())
	if err != nil {
		t.Fatal(err)
	}

	if payment.ID != "7f3a8749-1fea-5c35-8c59-29ea8bccf7f9" || payment.SequenceID != "1578ee81-d593-4ed5-8727-2604b2403028-0006" || payment.Status != shared.StatusCreated {
		t.Errorf("ID=%q SequenceID=%q Status=%q, want the fixture's 7f3a8749-1fea-5c35-8c59-29ea8bccf7f9, 1578ee81-d593-4ed5-8727-2604b2403028-0006 and created",
			payment.ID, payment.SequenceID, payment.Status)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/send" {
		t.Errorf("request = %s %s, want POST /business/send", requests[0].Method, requests[0].RequestURI)
	}

	body := payouttest.DecodeSubmitBody(t, requests[0].Body)
	expected := payouttest.SandboxBody("sdk-offline-1", referencedata.Network{ID: "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55", Code: referencedata.NetworkCode{Value: "FIRSTBANK"}})
	expected["localAmount"] = json.Number("16000")
	if !reflect.DeepEqual(body, expected) {
		t.Errorf("body = %v, want %v", body, expected)
	}
}

func TestSendsService_Submit_InvalidNeverSent(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(params *payments.SubmitParams)
		wantField string
	}{
		{"zero params", func(params *payments.SubmitParams) { *params = payments.SubmitParams{} }, "sequenceId"},
		{"empty destination.networkId", func(params *payments.SubmitParams) { params.Destination.NetworkID = "" }, "destination.networkId"},
		{"customerType Retail", func(params *payments.SubmitParams) { params.CustomerType = "Retail" }, "customerType"},
		{"both amounts", func(params *payments.SubmitParams) { params.Amount = &shared.Amount{Decimal: decimal.NewFromInt(10)} }, "amount"},
		{"NG retail sender without additional ID (CD-58)", func(params *payments.SubmitParams) { params.Sender.AdditionalIDType = "" }, "sender.additionalIdType"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := fakeserver.New(t, sendSubmitRoute)
			params := validSubmitParams()
			tt.mutate(&params)

			payment, err := NewService(client).Submit(context.Background(), params)
			if payment != nil {
				t.Error("payment is not nil")
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("errors.As(%v, *ValidationError) = false, want true", err)
			}
			if !testkit.HasValidationError(err, tt.wantField) {
				t.Errorf("err = %v, want a *ValidationError for %q", err, tt.wantField)
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

func TestSendsService_Submit_DoesNotDeduplicate(t *testing.T) {
	client, server := fakeserver.New(t, sendSubmitRoute)
	params := validSubmitParams()
	for range 2 {
		if _, err := NewService(client).Submit(context.Background(), params); err != nil {
			t.Fatal(err)
		}
	}

	requests := server.Recorded()
	if len(requests) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(requests))
	}
	for _, request := range requests {
		if request.Method != http.MethodPost || request.RequestURI != "/business/send" {
			t.Errorf("request = %s %s, want POST /business/send", request.Method, request.RequestURI)
		}
	}
	if !bytes.Equal(requests[0].Body, requests[1].Body) {
		t.Errorf("bodies differ:\n%s\n%s", requests[0].Body, requests[1].Body)
	}
}

// TestSandboxSubmitSend submits an NG bank send to the sandbox (SND-01). It
// changes state. It logs only the ID, sequence ID and status, never the
// sender.
func TestSandboxSubmitSend(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	params := sandboxSubmitParams(t, client)
	payment, err := NewService(client).Submit(t.Context(), params)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if payment.ID == "" || payment.SequenceID != params.SequenceID || payment.Status == "" {
		t.Errorf("ID=%q SequenceID=%q Status=%q, want a non-empty ID and Status and SequenceID %q",
			payment.ID, payment.SequenceID, payment.Status, params.SequenceID)
	}
	t.Logf("ID=%s SequenceID=%s Status=%s", payment.ID, payment.SequenceID, payment.Status)
}

// validSubmitParams returns a valid NG bank payout with the values of
// payouttest.SandboxBody, the fixed sequence ID sdk-offline-1 and a fixed
// network. It is the same value as the payments tests' validSubmitParams: a
// shared helper would be a package that imports payments, and only sends may.
func validSubmitParams() payments.SubmitParams {
	return payments.SubmitParams{
		SequenceID:   "sdk-offline-1",
		ChannelType:  shared.ChannelTypeBank,
		Country:      "NG",
		Currency:     "NGN",
		LocalAmount:  &shared.Amount{Decimal: decimal.NewFromInt(16000)},
		Reason:       "bills",
		CustomerType: shared.CustomerTypeRetail,
		CustomerUID:  "sdk-test",
		Sender: payments.Sender{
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
		Destination: payments.Destination{
			AccountType:   shared.AccountTypeBank,
			AccountName:   "Chidi Okonkwo",
			AccountNumber: sandbox.SuccessBankAccount,
			AccountBank:   "FIRSTBANK",
			NetworkID:     "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55",
		},
	}
}

// sandboxSubmitParams returns validSubmitParams with a fresh sequence ID and
// the destination network and bank code of an active NG bank network from the
// sandbox.
func sandboxSubmitParams(t *testing.T, client *transport.Client) payments.SubmitParams {
	t.Helper()
	network := payouttest.SandboxNetwork(t, client)
	params := validSubmitParams()
	params.SequenceID = sandboxtest.UniqueSequenceID(t)
	params.Destination.NetworkID = network.ID
	params.Destination.AccountBank = network.Code.Value
	return params
}
