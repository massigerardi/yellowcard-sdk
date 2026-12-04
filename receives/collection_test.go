package receives

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

// collectionZeroExampleLeaves are the Collection leaves that
// TestCollection_DecodesEveryDocumentedProperty allows to stay zero: those
// whose spec example is false or 0, SettlementInfo, which no receive response
// schema documents (D-18), and Recipient.VerifiableCredentials, which the
// receive schema does not document either.
var collectionZeroExampleLeaves = map[string]bool{
	"RefundRetry":                     true,
	"ForceAccept":                     true,
	"DirectSettlement":                true,
	"FiatSettlement":                  true,
	"MetaData.IsHighVolume":           true,
	"MetaData.MultisigEnabled":        true,
	"SettlementInfo":                  true,
	"Recipient.VerifiableCredentials": true,
}

// collectionUndocumentedKeys are the Collection fields that
// TestCollection_DecodesEveryDocumentedProperty does not expect in the
// fixture: the receive schema documents neither SettlementInfo (D-18) nor
// Recipient.VerifiableCredentials, which CustomerDetails carries for payouts.
var collectionUndocumentedKeys = map[string]bool{
	"SettlementInfo":                  true,
	"Recipient.VerifiableCredentials": true,
}

// TestCollection_DecodesEveryDocumentedProperty decodes
// testdata/spec/get-receive-properties.json, one object assembled from the
// per-property example value of every property of the 200 schema on
// reference/get-receive.md, nested as the schema nests them. The shared
// verbatim response example has only 14 top-level keys, so it cannot prove
// coverage. Unknown fields are rejected and every leaf must be non-zero, so a
// spec key with no field and a field with no spec key both fail. Because
// encoding/json matches keys case-insensitively, the fixture keys are also
// compared with the json tags exactly.
func TestCollection_DecodesEveryDocumentedProperty(t *testing.T) {
	raw, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-receive-properties.json"))
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var collection Collection
	if err := decoder.Decode(&collection); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedLeaves(t, reflect.ValueOf(collection), "", collectionZeroExampleLeaves)

	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		t.Fatal(err)
	}
	testkit.CheckDocumentedKeys(t, reflect.TypeFor[Collection](), object, "", collectionUndocumentedKeys)
}

func TestCollection_DecodesVerbatimExample(t *testing.T) {
	raw, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "get-receive.json"))
	if err != nil {
		t.Fatal(err)
	}
	var collection Collection
	if err := json.Unmarshal(raw, &collection); err != nil {
		t.Fatal(err)
	}

	stringFields := []struct {
		name     string
		actual   string
		expected string
	}{
		{"ID", collection.ID, "1239227d-f33a-4d7a-8520-0a0cf41988fb"},
		{"ChannelID", collection.ChannelID, "05ec29bc-a6c0-4045-8ef1-8701fa991d12"},
		{"PartnerID", collection.PartnerID, "00e9b0ed-5391-4cbe-a372-ae30836519f3"},
		{"Currency", collection.Currency, "NGN"},
		{"Country", collection.Country, "NG"},
		{"SequenceID", collection.SequenceID, "PAYIN-2026-00088"},
		{"BankInfo.Name", collection.BankInfo.Name, "First Bank of Nigeria"},
		{"BankInfo.AccountNumber", collection.BankInfo.AccountNumber, "3012345678"},
		{"BankInfo.AccountName", collection.BankInfo.AccountName, "Yellow Card Financial"},
		{"Reference", collection.Reference, "TX-NGN-001"},
	}
	for _, field := range stringFields {
		if field.actual != field.expected {
			t.Errorf("%s = %q, want %q", field.name, field.actual, field.expected)
		}
	}

	amounts := []struct {
		name     string
		actual   shared.Amount
		expected int64
	}{
		{"Amount", collection.Amount, 50},
		{"ConvertedAmount", collection.ConvertedAmount, 80000},
		{"Rate", collection.Rate, 1600},
	}
	for _, field := range amounts {
		if !field.actual.Equal(decimal.NewFromInt(field.expected)) {
			t.Errorf("%s = %s, want %d", field.name, field.actual, field.expected)
		}
	}

	if collection.Status != shared.StatusPending {
		t.Errorf("Status = %q, want %q", collection.Status, shared.StatusPending)
	}
	timestamps := []struct {
		name     string
		actual   shared.Timestamp
		expected time.Time
	}{
		{"CreatedAt", collection.CreatedAt, time.Date(2026, 4, 12, 10, 2, 11, 0, time.UTC)},
		{"UpdatedAt", collection.UpdatedAt, time.Date(2026, 4, 12, 10, 4, 47, 0, time.UTC)},
	}
	for _, field := range timestamps {
		if !field.actual.Equal(field.expected) {
			t.Errorf("%s = %s, want %s", field.name, field.actual, field.expected)
		}
	}
}

func TestCollection_DecodesZeroExampleFieldsAndOpenSets(t *testing.T) {
	raw := `{
		"refundRetry": 2,
		"forceAccept": true,
		"directSettlement": true,
		"fiatSettlement": true,
		"metaData": {"isHighVolume": true, "multisigEnabled": true},
		"settlementInfo": {"cryptoCurrency": "USDT", "cryptoNetwork": "TRC20"},
		"status": "brand_new_status",
		"channelType": "satellite",
		"source": {"accountType": "wallet"},
		"amount": "50.25"
	}`
	var collection Collection
	if err := json.Unmarshal([]byte(raw), &collection); err != nil {
		t.Fatal(err)
	}

	if collection.RefundRetry != 2 {
		t.Errorf("RefundRetry = %d, want 2", collection.RefundRetry)
	}
	flags := []struct {
		name   string
		actual bool
	}{
		{"ForceAccept", collection.ForceAccept},
		{"DirectSettlement", collection.DirectSettlement},
		{"FiatSettlement", collection.FiatSettlement},
		{"MetaData.IsHighVolume", collection.MetaData.IsHighVolume},
		{"MetaData.MultisigEnabled", collection.MetaData.MultisigEnabled},
	}
	for _, flag := range flags {
		if !flag.actual {
			t.Errorf("%s = false, want true", flag.name)
		}
	}
	if collection.SettlementInfo == nil || collection.SettlementInfo.CryptoCurrency != "USDT" {
		t.Errorf("SettlementInfo = %+v, want CryptoCurrency USDT", collection.SettlementInfo)
	}
	if collection.Status != "brand_new_status" {
		t.Errorf("Status = %q, want %q", collection.Status, "brand_new_status")
	}
	if collection.ChannelType != "satellite" {
		t.Errorf("ChannelType = %q, want %q", collection.ChannelType, "satellite")
	}
	if collection.Source.AccountType != "wallet" {
		t.Errorf("Source.AccountType = %q, want %q", collection.Source.AccountType, "wallet")
	}
	if !collection.Amount.Equal(decimal.RequireFromString("50.25")) {
		t.Errorf("Amount = %s, want 50.25", collection.Amount)
	}
}

func TestCollection_DecodesSettlementInfo(t *testing.T) {
	raw := `{"settlementInfo": {
		"walletAddress": "TWalletAddress123",
		"cryptoCurrency": "USDT",
		"cryptoNetwork": "TRC20",
		"cryptoAmount": 10.5,
		"internalVault": true,
		"destinationVaultId": "vault-1"
	}}`
	var collection Collection
	if err := json.Unmarshal([]byte(raw), &collection); err != nil {
		t.Fatal(err)
	}

	info := collection.SettlementInfo
	if info == nil {
		t.Fatal("SettlementInfo is nil")
	}
	stringFields := []struct {
		name     string
		actual   string
		expected string
	}{
		{"WalletAddress", info.WalletAddress, "TWalletAddress123"},
		{"CryptoCurrency", info.CryptoCurrency, "USDT"},
		{"CryptoNetwork", info.CryptoNetwork, "TRC20"},
		{"DestinationVaultID", info.DestinationVaultID, "vault-1"},
	}
	for _, field := range stringFields {
		if field.actual != field.expected {
			t.Errorf("%s = %q, want %q", field.name, field.actual, field.expected)
		}
	}
	if info.CryptoAmount == nil || !info.CryptoAmount.Equal(decimal.RequireFromString("10.5")) {
		t.Errorf("CryptoAmount = %v, want 10.5", info.CryptoAmount)
	}
	if !info.InternalVault {
		t.Error("InternalVault = false, want true")
	}
}

func TestCollection_DecodesEmptyAndNullObjects(t *testing.T) {
	inputs := map[string]string{
		"empty": `{}`,
		"nulls": `{"recipient": null, "source": null, "bankInfo": null, "travelRuleData": null,
			"metaData": null, "settlementInfo": null, "amount": null, "createdAt": null}`,
	}
	for name, raw := range inputs {
		t.Run(name, func(t *testing.T) {
			var collection Collection
			if err := json.Unmarshal([]byte(raw), &collection); err != nil {
				t.Fatal(err)
			}
			zeroChecks := []struct {
				name string
				zero bool
			}{
				{"Recipient", reflect.ValueOf(collection.Recipient).IsZero()},
				{"Source", reflect.ValueOf(collection.Source).IsZero()},
				{"BankInfo", collection.BankInfo == CollectionBankInfo{}},
				{"TravelRuleData", collection.TravelRuleData == CollectionTravelRuleData{}},
				{"MetaData", reflect.ValueOf(collection.MetaData).IsZero()},
				{"Amount", collection.Amount.IsZero()},
				{"CreatedAt", collection.CreatedAt.IsZero()},
			}
			for _, check := range zeroChecks {
				if !check.zero {
					t.Errorf("%s is not zero", check.name)
				}
			}
			if collection.SettlementInfo != nil {
				t.Errorf("SettlementInfo = %+v, want nil", collection.SettlementInfo)
			}
		})
	}
}
