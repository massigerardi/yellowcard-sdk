package receives

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/fakeserver"
	"github.com/massigerardi/yellowcard-sdk/sandbox"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestReceivesService_ActionSendsBodylessSignedPost(t *testing.T) {
	const wantURI = "/business/receive/a%2Fb%20c%3Fd/accept"
	client, server := fakeserver.New(t, map[string]fakeserver.Route{
		"POST " + wantURI: {Status: http.StatusOK, Fixture: "spec/get-receive.json"},
	})

	collection, err := NewService(client).postReceiveAction(context.Background(), "a/b c?d", "accept")
	if err != nil {
		t.Fatal(err)
	}

	if collection.ID != "1239227d-f33a-4d7a-8520-0a0cf41988fb" {
		t.Errorf("ID = %q, want %q", collection.ID, "1239227d-f33a-4d7a-8520-0a0cf41988fb")
	}
	if collection.Status != shared.StatusPending {
		t.Errorf("Status = %q, want %q", collection.Status, shared.StatusPending)
	}
	if collection.Reference != "TX-NGN-001" {
		t.Errorf("Reference = %q, want %q", collection.Reference, "TX-NGN-001")
	}
	if collection.BankInfo.Name != "First Bank of Nigeria" {
		t.Errorf("BankInfo.Name = %q, want %q", collection.BankInfo.Name, "First Bank of Nigeria")
	}
	if !collection.Amount.Equal(decimal.NewFromInt(50)) {
		t.Errorf("Amount = %s, want 50", collection.Amount)
	}

	requests := server.Recorded()
	if len(requests) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(requests))
	}
	if requests[0].Method != http.MethodPost || requests[0].RequestURI != wantURI {
		t.Errorf("request = %s %s, want POST %s", requests[0].Method, requests[0].RequestURI, wantURI)
	}
	if len(requests[0].Body) != 0 {
		t.Errorf("body = %q, want empty", requests[0].Body)
	}
	if contentType := requests[0].Header.Get("Content-Type"); contentType != "" {
		t.Errorf("Content-Type = %q, want none", contentType)
	}
}

func TestReceivesService_ActionRejectsUnsafeID(t *testing.T) {
	for _, id := range []string{"", ".", ".."} {
		t.Run(id, func(t *testing.T) {
			client, server := fakeserver.New(t, map[string]fakeserver.Route{})

			collection, err := NewService(client).postReceiveAction(context.Background(), id, "accept")
			if collection != nil {
				t.Errorf("collection = %+v, want nil", collection)
			}
			var validationErr *shared.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("err = %v, want *ValidationError", err)
			}
			if validationErr.Field != "id" {
				t.Errorf("Field = %q, want %q", validationErr.Field, "id")
			}
			if requests := server.Recorded(); len(requests) != 0 {
				t.Errorf("recorded %d requests, want 0", len(requests))
			}
		})
	}
}

// sandboxReceiveBody returns the JSON body of an NG bank receive for sandbox
// tests that create a receive with Client.Do instead of Submit: the lookup
// (RCV-03) and list (RCV-06) sandbox tests. The recipient KYC values are
// copied from the nigeriaBankTransfer request example on
// reference/submit-receive-africa.md, and the source account number comes
// from the sandbox package. It sends no channelId (CD-30) and no redirectUrl.
func sandboxReceiveBody(sequenceID, recipientName string) map[string]any {
	return map[string]any{
		"sequenceId":   sequenceID,
		"channelType":  "bank",
		"country":      "NG",
		"currency":     "NGN",
		"localAmount":  80000,
		"customerType": "retail",
		"customerUID":  "sdk-test",
		"recipient": map[string]any{
			"name":               recipientName,
			"country":            "NG",
			"phone":              "+2348031234567",
			"email":              "adaeze.okafor@example.com",
			"address":            "14 Awolowo Road, Ikoyi, Lagos",
			"dob":                "05/14/1990",
			"idType":             "BVN",
			"idNumber":           "22212345678",
			"additionalIdType":   "PASSPORT",
			"additionalIdNumber": "A01234567",
		},
		"source": map[string]any{
			"accountType":   "bank",
			"accountName":   recipientName,
			"accountNumber": sandbox.SuccessBankAccount,
		},
	}
}
