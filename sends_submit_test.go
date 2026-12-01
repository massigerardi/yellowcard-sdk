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
)

// sendSubmitRoute serves the verbatim 201 southAfrica example of
// submit-send-africa on the send path only, so a request to /business/sends
// or /business/payments fails at the fake server.
var sendSubmitRoute = map[string]fakeRoute{
	"POST /business/send": {status: http.StatusCreated, fixture: "spec/submit-send-africa.json"},
}

func TestSendsService_Submit(t *testing.T) {
	client, server := newFakeServer(t, sendSubmitRoute)

	payment, err := client.Sends.Submit(context.Background(), validPaymentSubmitParams())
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
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != "/business/send" {
		t.Errorf("request = %s %s, want POST /business/send", requests[0].Method, requests[0].RequestURI)
	}

	body := decodePayoutSubmitBody(t, requests[0].Body)
	expected := sandboxPayoutBody("sdk-offline-1", Network{ID: "018f2c9a-3b7e-7c21-a9d4-2f6b1e8c0a55", Code: NetworkCode{Value: "FIRSTBANK"}})
	expected["localAmount"] = json.Number("16000")
	if !reflect.DeepEqual(body, expected) {
		t.Errorf("body = %v, want %v", body, expected)
	}
}

func TestSendsService_Submit_InvalidNeverSent(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(params *PaymentSubmitParams)
		wantField string
	}{
		{"zero params", func(params *PaymentSubmitParams) { *params = PaymentSubmitParams{} }, "sequenceId"},
		{"empty destination.networkId", func(params *PaymentSubmitParams) { params.Destination.NetworkID = "" }, "destination.networkId"},
		{"customerType Retail", func(params *PaymentSubmitParams) { params.CustomerType = "Retail" }, "customerType"},
		{"both amounts", func(params *PaymentSubmitParams) { params.Amount = &Amount{Decimal: decimal.NewFromInt(10)} }, "amount"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, server := newFakeServer(t, sendSubmitRoute)
			params := validPaymentSubmitParams()
			tt.mutate(&params)

			payment, err := client.Sends.Submit(context.Background(), params)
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

func TestSendsService_Submit_DoesNotDeduplicate(t *testing.T) {
	client, server := newFakeServer(t, sendSubmitRoute)
	params := validPaymentSubmitParams()
	for range 2 {
		if _, err := client.Sends.Submit(context.Background(), params); err != nil {
			t.Fatal(err)
		}
	}

	requests := server.recorded()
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
	client := sandboxClient(t)
	requireSandboxWrite(t)

	params := sandboxPayoutSubmitParams(t, client)
	payment, err := client.Sends.Submit(t.Context(), params)
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if payment.ID == "" || payment.SequenceID != params.SequenceID || payment.Status == "" {
		t.Errorf("ID=%q SequenceID=%q Status=%q, want a non-empty ID and Status and SequenceID %q",
			payment.ID, payment.SequenceID, payment.Status, params.SequenceID)
	}
	t.Logf("ID=%s SequenceID=%s Status=%s", payment.ID, payment.SequenceID, payment.Status)
}
