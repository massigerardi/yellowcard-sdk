package webhooks

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestWebhookEvent_CustodyTransaction(t *testing.T) {
	event, err := ParseWebhookEvent(readWebhookFixture(t, "webhooks-api-custody-complete.json"))
	if err != nil {
		t.Fatalf("ParseWebhookEvent = %v, want nil", err)
	}
	transaction, err := event.CustodyTransaction()
	if err != nil {
		t.Fatalf("CustodyTransaction = %v, want nil", err)
	}
	stringFields := []struct {
		name      string
		got, want string
	}{
		{"ID", transaction.ID, "b3f1c0e2-7d4a-4f1b-9a2e-5c8d1f0e7a44"},
		{"SequenceID", transaction.SequenceID, "partner-ref-001"},
		{"PartnerID", transaction.PartnerID, "5c8a1f0e-9d2b-4c3a-8e7f-1a2b3c4d5e6f"},
		{"EndUserID", transaction.EndUserID, "customer-8821"},
		{"Token", transaction.Token, "USDT_TRC20"},
		{"Currency", transaction.Currency, "USDT"},
		{"Network", transaction.Network, "TRC20"},
		{"Type", transaction.Type, "send"},
		{"ExternalID", transaction.ExternalID, "9e227e1d-89a5-5a51-8cc6-5403f333a8d5"},
		{"TransactionHash", transaction.TransactionHash, "3f9b2c8e1d7a45f0b6c3a9e2d8f1b4c7a0e5d2f8b1c6a3e9d4f7b0c2a5e8d1f6"},
		{"SourceVaultID", transaction.SourceVaultID, "a1c4e7f0-2b5d-48a9-9c1e-6f3b8d2a7e40"},
		{"SourceAddress", transaction.SourceAddress, "TXkH9pQm3vL7bN2sR8dY4cF6gJ1wA5zE0t"},
		{"DestinationAddress", transaction.DestinationAddress, "TJb4mV7nQ2xK9pR3sD6yH1cG8fL5wZ0aB7"},
		{"CountryCode", transaction.CountryCode, "NG"},
	}
	for _, field := range stringFields {
		if field.got != field.want {
			t.Errorf("%s = %q, want %q", field.name, field.got, field.want)
		}
	}
	if transaction.DestinationType != shared.CustodyDestinationTypeExternal {
		t.Errorf("DestinationType = %q, want %q", transaction.DestinationType, shared.CustodyDestinationTypeExternal)
	}
	if transaction.Status != shared.CustodyStatusComplete {
		t.Errorf("Status = %q, want %q", transaction.Status, shared.CustodyStatusComplete)
	}
	if !transaction.Amount.Equal(decimal.RequireFromString("250")) {
		t.Errorf("Amount = %s, want 250", transaction.Amount)
	}
	if transaction.NetworkFee == nil || !transaction.NetworkFee.Equal(decimal.RequireFromString("1.1")) {
		t.Errorf("NetworkFee = %v, want 1.1", transaction.NetworkFee)
	}
	if want := time.Date(2026, 9, 9, 9, 15, 2, 311000000, time.UTC); !transaction.CreatedAt.Equal(want) {
		t.Errorf("CreatedAt = %s, want %s", transaction.CreatedAt, want)
	}
	if want := time.Date(2026, 9, 9, 9, 17, 44, 902000000, time.UTC); !transaction.UpdatedAt.Equal(want) {
		t.Errorf("UpdatedAt = %s, want %s", transaction.UpdatedAt, want)
	}
	wantTravelRuleData := map[string]any{"beneficiaryName": "Jane Doe", "beneficiaryCountry": "NG"}
	if !reflect.DeepEqual(transaction.TravelRuleData, wantTravelRuleData) {
		t.Errorf("TravelRuleData = %v, want %v", transaction.TravelRuleData, wantTravelRuleData)
	}
}

func TestWebhookEvent_CustodyTransaction_NotCustodyEvent(t *testing.T) {
	for _, fixture := range []string{"webhooks-api-receive-failed.json", "webhooks-viban-pending.json"} {
		t.Run(fixture, func(t *testing.T) {
			event, err := ParseWebhookEvent(readWebhookFixture(t, fixture))
			if err != nil {
				t.Fatalf("ParseWebhookEvent = %v, want nil", err)
			}
			transaction, err := event.CustodyTransaction()
			if transaction != nil {
				t.Errorf("transaction = %+v, want nil", transaction)
			}
			if err == nil {
				t.Fatal("CustodyTransaction = nil error, want an error")
			}
			if !strings.HasPrefix(err.Error(), "yellowcard:") {
				t.Errorf("error %q does not start with yellowcard:", err.Error())
			}
		})
	}
}

func TestWebhookEvent_CustodyTransaction_DecodeError(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{"empty raw", ""},
		{"invalid amount", `{"amount":""}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := &WebhookEvent{Event: shared.EventTypeCustodyFailed, Raw: []byte(test.raw)}
			transaction, err := event.CustodyTransaction()
			if transaction != nil {
				t.Errorf("transaction = %+v, want nil", transaction)
			}
			if err == nil {
				t.Fatal("CustodyTransaction = nil error, want an error")
			}
			if !strings.HasPrefix(err.Error(), "yellowcard:") {
				t.Errorf("error %q does not start with yellowcard:", err.Error())
			}
			if errors.Unwrap(err) == nil {
				t.Errorf("errors.Unwrap(%v) = nil, want the decode error", err)
			}
		})
	}
}

func TestWebhookEvent_CustodyTransaction_UnknownCustodyState(t *testing.T) {
	event := &WebhookEvent{
		Event: shared.EventType("CUSTODY.REVERSED"),
		Raw:   []byte(`{"id":"x","status":"reversed"}`),
	}
	transaction, err := event.CustodyTransaction()
	if err != nil {
		t.Fatalf("CustodyTransaction = %v, want nil", err)
	}
	if transaction.ID != "x" {
		t.Errorf("ID = %q, want %q", transaction.ID, "x")
	}
	if transaction.Status != shared.CustodyStatus("reversed") {
		t.Errorf("Status = %q, want %q", transaction.Status, "reversed")
	}
}
