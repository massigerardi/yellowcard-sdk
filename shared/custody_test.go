package shared_test

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func TestCustodyEnum_UnknownValuesDecode(t *testing.T) {
	var got struct {
		Status          shared.CustodyStatus          `json:"status"`
		DestinationType shared.CustodyDestinationType `json:"destinationType"`
	}
	raw := []byte(`{"status":"brand_new_status","destinationType":"LIGHTNING"}`)
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got.Status != "brand_new_status" {
		t.Errorf("Status = %q, want %q", got.Status, "brand_new_status")
	}
	if got.DestinationType != "LIGHTNING" {
		t.Errorf("DestinationType = %q, want %q", got.DestinationType, "LIGHTNING")
	}
}

// TestCustodyTransaction_DecodesTravelRuleData decodes the spec custody
// webhook payload, the only fixture with a travelRuleData example. It also
// compares the json tag with the fixture key exactly, since encoding/json
// matches keys case-insensitively.
func TestCustodyTransaction_DecodesTravelRuleData(t *testing.T) {
	raw, err := os.ReadFile(testkit.Path(t, "testdata", "spec", "webhooks-api-custody-complete.json"))
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	field, _ := reflect.TypeFor[shared.CustodyTransaction]().FieldByName("TravelRuleData")
	if _, ok := object[field.Tag.Get("json")]; !ok {
		t.Errorf("fixture has no key %q", field.Tag.Get("json"))
	}

	var transaction shared.CustodyTransaction
	if err := json.Unmarshal(raw, &transaction); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	want := map[string]any{"beneficiaryName": "Jane Doe", "beneficiaryCountry": "NG"}
	if len(transaction.TravelRuleData) != len(want) {
		t.Errorf("TravelRuleData = %v, want %v", transaction.TravelRuleData, want)
	}
	for key, value := range want {
		if transaction.TravelRuleData[key] != value {
			t.Errorf("TravelRuleData[%q] = %v, want %v", key, transaction.TravelRuleData[key], value)
		}
	}
}

// TestCustodyTransaction_NetworkFee decodes inline networkFee values: the
// sandbox sends "" on custody receives, which leaves NetworkFee nil like null
// and an absent key (CD-54), while sends carry decimal strings.
func TestCustodyTransaction_NetworkFee(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"empty string", `{"id":"a","networkFee":""}`, ""},
		{"null", `{"id":"a","networkFee":null}`, ""},
		{"absent", `{"id":"a"}`, ""},
		{"zero string", `{"id":"a","networkFee":"0.00"}`, "0"},
		{"decimal string", `{"id":"a","networkFee":"0.000053859"}`, "0.000053859"},
		{"number", `{"id":"a","networkFee":1.2}`, "1.2"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var transaction shared.CustodyTransaction
			if err := json.Unmarshal([]byte(testCase.raw), &transaction); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if transaction.ID != "a" {
				t.Errorf("ID = %q, want %q", transaction.ID, "a")
			}
			if testCase.want == "" {
				if transaction.NetworkFee != nil {
					t.Errorf("NetworkFee = %s, want nil", transaction.NetworkFee)
				}
				return
			}
			if transaction.NetworkFee == nil || transaction.NetworkFee.String() != testCase.want {
				t.Errorf("NetworkFee = %v, want %s", transaction.NetworkFee, testCase.want)
			}
		})
	}
}

// TestCustodyTransaction_InvalidAmountsFail checks that only networkFee
// accepts "" (CD-54): an invalid networkFee and an empty amount still fail
// the decode (CD-9).
func TestCustodyTransaction_InvalidAmountsFail(t *testing.T) {
	for _, raw := range []string{`{"networkFee":"abc"}`, `{"networkFee":" "}`, `{"amount":""}`} {
		var transaction shared.CustodyTransaction
		if err := json.Unmarshal([]byte(raw), &transaction); err == nil {
			t.Errorf("Unmarshal(%s) = nil error, want an error", raw)
		}
	}
}

// TestCustodyTransaction_GroupedAmount decodes inline amount values: the
// sandbox sends a comma-grouped amount such as "5,490.00", which decodes
// without the commas (CD-55), while plain numbers and decimal strings decode
// as before (CD-9).
func TestCustodyTransaction_GroupedAmount(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"grouped sandbox value", `{"id":"a","amount":"5,490.00"}`, "5490"},
		{"grouped twice", `{"id":"a","amount":"1,234,567.891"}`, "1234567.891"},
		{"grouped without fraction", `{"id":"a","amount":"1,000"}`, "1000"},
		{"grouped negative", `{"id":"a","amount":"-5,490.00"}`, "-5490"},
		{"number", `{"id":"a","amount":250.5}`, "250.5"},
		{"decimal string", `{"id":"a","amount":"250.5"}`, "250.5"},
		{"null", `{"id":"a","amount":null}`, "0"},
		{"absent", `{"id":"a"}`, "0"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var transaction shared.CustodyTransaction
			if err := json.Unmarshal([]byte(testCase.raw), &transaction); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if transaction.ID != "a" {
				t.Errorf("ID = %q, want %q", transaction.ID, "a")
			}
			if transaction.Amount.String() != testCase.want {
				t.Errorf("Amount = %s, want %s", transaction.Amount, testCase.want)
			}
		})
	}
}

// TestCustodyTransaction_MalformedAmountsFail checks that only well-formed
// comma grouping is accepted (CD-55): malformed grouping, a decimal comma, ""
// and a non-decimal amount still fail the decode with a yellowcard: error.
func TestCustodyTransaction_MalformedAmountsFail(t *testing.T) {
	for _, amount := range []string{
		`"5,49"`, `"5,4900.00"`, `",490.00"`, `"5,490,"`, `"5,,490"`, `"5490,00"`, `""`, `"abc"`,
	} {
		raw := `{"amount":` + amount + `}`
		var transaction shared.CustodyTransaction
		err := json.Unmarshal([]byte(raw), &transaction)
		if err == nil {
			t.Errorf("Unmarshal(%s) = nil error, want an error", raw)
			continue
		}
		if !strings.HasPrefix(err.Error(), "yellowcard:") {
			t.Errorf("Unmarshal(%s) error = %q, want a yellowcard: prefix", raw, err)
		}
	}
}
