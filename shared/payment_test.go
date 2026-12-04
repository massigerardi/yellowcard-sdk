package shared_test

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/receives"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// paymentNoExampleKeys are the Payment fields whose property has no example
// in the payout response schema, so testdata/spec/get-send-properties.json
// leaves them out. A flipped json tag on one of them is not caught offline
// until a sandbox-recorded fixture carries it.
var paymentNoExampleKeys = map[string]bool{
	"Sender.VerifiableCredentials":         true,
	"SettlementInfo.SenderAddresses":       true,
	"SettlementInfo.TransactionHashes":     true,
	"SettlementInfo.RefundTransactionHash": true,
	"SettlementInfo.LnInvoice":             true,
	"SettlementInfo.RefundWalletTag":       true,
	"GeneratedDocumentID":                  true,
}

// paymentZeroExampleLeaves are the Payment leaves that
// TestPayment_DecodesEveryDocumentedProperty allows to stay zero: the
// paymentNoExampleKeys and the leaves whose spec example is false.
var paymentZeroExampleLeaves = map[string]bool{
	"Sender.VerifiableCredentials":         true,
	"SettlementInfo.SenderAddresses":       true,
	"SettlementInfo.TransactionHashes":     true,
	"SettlementInfo.RefundTransactionHash": true,
	"SettlementInfo.LnInvoice":             true,
	"SettlementInfo.RefundWalletTag":       true,
	"GeneratedDocumentID":                  true,
	"ForceAccept":                          true,
	"DirectSettlement":                     true,
	"FiatSettlement":                       true,
	"DocumentRequired":                     true,
	"MetaData.IsHighVolume":                true,
	"MetaData.MultisigEnabled":             true,
}

// TestPayment_DecodesEveryDocumentedProperty decodes
// testdata/spec/get-send-properties.json, one object assembled from the
// per-property example value of every property of the 200 schema on
// reference/get-send.md, nested as the schema nests them. Unknown fields are
// rejected, every leaf must be non-zero and the fixture keys must equal the
// json tags exactly, so a spec key with no field and a field with no spec key
// both fail.
func TestPayment_DecodesEveryDocumentedProperty(t *testing.T) {
	raw, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-send-properties.json"))
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var payment shared.Payment
	if err := decoder.Decode(&payment); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedLeaves(t, reflect.ValueOf(payment), "", paymentZeroExampleLeaves)

	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[shared.Payment](), object, "", paymentNoExampleKeys)
}

func TestPayment_DecodesVerbatimExample(t *testing.T) {
	raw, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-send.json"))
	if err != nil {
		t.Fatal(err)
	}
	var payment shared.Payment
	if err := json.Unmarshal(raw, &payment); err != nil {
		t.Fatal(err)
	}

	stringFields := []struct {
		name     string
		actual   string
		expected string
	}{
		{"ID", payment.ID, "ba7d68a4-9fab-51f7-b56c-985d335bd709"},
		{"Currency", payment.Currency, "NGN"},
		{"Country", payment.Country, "NG"},
		{"SequenceID", payment.SequenceID, "INV-2026-00042"},
		{"Destination.AccountNumber", payment.Destination.AccountNumber, "0123456789"},
		{"Destination.AccountBank", payment.Destination.AccountBank, "FIRSTBANK"},
	}
	for _, field := range stringFields {
		if field.actual != field.expected {
			t.Errorf("%s = %q, want %q", field.name, field.actual, field.expected)
		}
	}
	if payment.Destination.AccountType != shared.AccountTypeBank {
		t.Errorf("Destination.AccountType = %q, want %q", payment.Destination.AccountType, shared.AccountTypeBank)
	}

	amounts := []struct {
		name     string
		actual   shared.Amount
		expected string
	}{
		{"Amount", payment.Amount, "100"},
		{"ConvertedAmount", payment.ConvertedAmount, "160000"},
		{"Rate", payment.Rate, "1600"},
		{"ServiceFeeAmountUSD", payment.ServiceFeeAmountUSD, "1.5"},
	}
	for _, field := range amounts {
		if !field.actual.Equal(decimal.RequireFromString(field.expected)) {
			t.Errorf("%s = %s, want %s", field.name, field.actual, field.expected)
		}
	}

	if payment.Status != shared.StatusComplete {
		t.Errorf("Status = %q, want %q", payment.Status, shared.StatusComplete)
	}
	wantCreatedAt := time.Date(2026, 4, 12, 9, 15, 30, 0, time.UTC)
	if !payment.CreatedAt.Equal(wantCreatedAt) {
		t.Errorf("CreatedAt = %s, want %s", payment.CreatedAt, wantCreatedAt)
	}
}

func TestPayment_DecodesZeroExampleFieldsAndOpenSets(t *testing.T) {
	raw := `{
		"forceAccept": true,
		"directSettlement": true,
		"fiatSettlement": true,
		"documentRequired": true,
		"metaData": {"isHighVolume": true, "multisigEnabled": true},
		"status": "brand_new_status",
		"channelType": "satellite",
		"destination": {"accountType": "wallet"},
		"amount": "50.25",
		"settlementInfo": {"cryptoAmount": 3.9016285699999997},
		"sender": {"verifiableCredentials": {"type":"tbdex"}}
	}`
	var payment shared.Payment
	if err := json.Unmarshal([]byte(raw), &payment); err != nil {
		t.Fatal(err)
	}

	flags := []struct {
		name   string
		actual bool
	}{
		{"ForceAccept", payment.ForceAccept},
		{"DirectSettlement", payment.DirectSettlement},
		{"FiatSettlement", payment.FiatSettlement},
		{"DocumentRequired", payment.DocumentRequired},
		{"MetaData.IsHighVolume", payment.MetaData.IsHighVolume},
		{"MetaData.MultisigEnabled", payment.MetaData.MultisigEnabled},
	}
	for _, flag := range flags {
		if !flag.actual {
			t.Errorf("%s = false, want true", flag.name)
		}
	}
	if payment.Status != "brand_new_status" {
		t.Errorf("Status = %q, want %q", payment.Status, "brand_new_status")
	}
	if payment.ChannelType != "satellite" {
		t.Errorf("ChannelType = %q, want %q", payment.ChannelType, "satellite")
	}
	if payment.Destination.AccountType != "wallet" {
		t.Errorf("Destination.AccountType = %q, want %q", payment.Destination.AccountType, "wallet")
	}
	if payment.Amount.String() != "50.25" {
		t.Errorf("Amount = %s, want 50.25", payment.Amount)
	}
	if cryptoAmount := payment.SettlementInfo.CryptoAmount.String(); cryptoAmount != "3.9016285699999997" {
		t.Errorf("SettlementInfo.CryptoAmount = %s, want 3.9016285699999997", cryptoAmount)
	}
	if credentials := string(payment.Sender.VerifiableCredentials); credentials != `{"type":"tbdex"}` {
		t.Errorf("Sender.VerifiableCredentials = %s, want {\"type\":\"tbdex\"}", credentials)
	}
}

func TestPayment_DecodesEmptyAndNullObjects(t *testing.T) {
	inputs := map[string]string{
		"empty": `{}`,
		"nulls": `{"sender": null, "destination": null, "settlementInfo": null, "metaData": null,
			"amount": null, "createdAt": null}`,
	}
	for name, raw := range inputs {
		t.Run(name, func(t *testing.T) {
			var payment shared.Payment
			if err := json.Unmarshal([]byte(raw), &payment); err != nil {
				t.Fatal(err)
			}
			zeroChecks := []struct {
				name string
				zero bool
			}{
				{"Sender", reflect.ValueOf(payment.Sender).IsZero()},
				{"Destination", reflect.ValueOf(payment.Destination).IsZero()},
				{"SettlementInfo", reflect.ValueOf(payment.SettlementInfo).IsZero()},
				{"MetaData", reflect.ValueOf(payment.MetaData).IsZero()},
				{"Amount", payment.Amount.IsZero()},
				{"CreatedAt", payment.CreatedAt.IsZero()},
			}
			for _, check := range zeroChecks {
				if !check.zero {
					t.Errorf("%s is not zero", check.name)
				}
			}
		})
	}
}

func TestPayment_HasNoAPIKeyField(t *testing.T) {
	checkNoAPIKeyTag(t, reflect.TypeFor[shared.Payment](), "Payment")

	decoder := json.NewDecoder(strings.NewReader(`{"id":"x","apiKey":"k"}`))
	decoder.DisallowUnknownFields()
	var payment shared.Payment
	if err := decoder.Decode(&payment); err == nil {
		t.Error("decoding a payload with apiKey succeeded, want an unknown-field error")
	}
}

// checkNoAPIKeyTag fails the test for every field of typ, or of a struct
// nested in it, whose json key is apiKey.
func checkNoAPIKeyTag(t *testing.T, typ reflect.Type, path string) {
	t.Helper()
	for i := range typ.NumField() {
		field := typ.Field(i)
		fieldPath := testkit.JoinFieldPath(path, field.Name)
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if strings.EqualFold(key, "apiKey") {
			t.Errorf("%s is tagged %q", fieldPath, key)
		}
		if !testkit.IsDocumentedLeafType(field.Type) {
			checkNoAPIKeyTag(t, field.Type, fieldPath)
		}
	}
}

func TestPayment_SharesDetailTypesWithCollection(t *testing.T) {
	paymentType := reflect.TypeFor[shared.Payment]()
	collectionType := reflect.TypeFor[receives.Collection]()
	pairs := []struct {
		paymentField    string
		collectionField string
	}{
		{"Sender", "Recipient"},
		{"Destination", "Source"},
		{"MetaData", "MetaData"},
	}
	for _, pair := range pairs {
		paymentField, _ := paymentType.FieldByName(pair.paymentField)
		collectionField, _ := collectionType.FieldByName(pair.collectionField)
		if paymentField.Type != collectionField.Type {
			t.Errorf("Payment.%s is %s, Collection.%s is %s, want the same type",
				pair.paymentField, paymentField.Type, pair.collectionField, collectionField.Type)
		}
	}
	if field, _ := paymentType.FieldByName("MetaData"); field.Type != reflect.TypeFor[shared.FiatMetaData]() {
		t.Errorf("Payment.MetaData is %s, want FiatMetaData", field.Type)
	}
}
