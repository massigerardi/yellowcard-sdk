package shared_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func redactTestCustomerDetails() shared.CustomerDetails {
	return shared.CustomerDetails{
		Name:                  "name-SENTINEL",
		Country:               "NG",
		Phone:                 "phone-SENTINEL",
		Address:               "address-SENTINEL",
		DOB:                   "dob-SENTINEL",
		Email:                 "email-SENTINEL",
		IDNumber:              "id-number-SENTINEL",
		IDType:                "NIN",
		AdditionalIDNumber:    "additional-id-number-SENTINEL",
		AdditionalIDType:      "BVN",
		BusinessName:          "business-name-SENTINEL",
		BusinessID:            "business-id-SENTINEL",
		Alias:                 "alias-SENTINEL",
		VerifiableCredentials: json.RawMessage(`{"credential":"vc-SENTINEL"}`),
	}
}

func redactTestFiatAccount() shared.FiatAccount {
	return shared.FiatAccount{
		AccountNumber:           "account-number-SENTINEL",
		AccountType:             shared.AccountTypeBank,
		NetworkID:               "network-visible",
		Country:                 "GH",
		AccountName:             "account-name-SENTINEL",
		PhoneNumber:             "phone-number-SENTINEL",
		FirstName:               "first-name-SENTINEL",
		LastName:                "last-name-SENTINEL",
		Email:                   "email-SENTINEL",
		Phone:                   "phone-SENTINEL",
		BusinessName:            "business-name-SENTINEL",
		BusinessID:              "business-id-SENTINEL",
		BusinessAddress:         "business-address-SENTINEL",
		DocumentReferenceNumber: "document-reference-SENTINEL",
		TaxID:                   "tax-id-SENTINEL",
		City:                    "city-SENTINEL",
		Address:                 "address-SENTINEL",
		State:                   "state-SENTINEL",
		PostalCode:              "postal-code-SENTINEL",
		Memo:                    "memo-SENTINEL",
		IDNumber:                "id-number-SENTINEL",
		Occupation:              "occupation-SENTINEL",
	}
}

func TestRedact_CustomerDetailsFormatters(t *testing.T) {
	testkit.AssertMasked(t, redactTestCustomerDetails(), "NG", "NIN", "BVN")
}

func TestRedact_CustomerDetailsEmptyFieldsShowEmpty(t *testing.T) {
	output := fmt.Sprintf("%v", shared.CustomerDetails{Country: "NG"})
	if strings.Contains(output, "[REDACTED]") {
		t.Errorf("%%v output of CustomerDetails with no personal field set contains [REDACTED]: %s", output)
	}
}

func TestRedact_FiatAccountFormatters(t *testing.T) {
	testkit.AssertMasked(t, redactTestFiatAccount(), "network-visible", "GH")
}

func TestRedact_PaymentFormatters(t *testing.T) {
	payment := shared.Payment{
		ID:                   "payment-visible",
		Country:              "NG",
		Sender:               redactTestCustomerDetails(),
		Destination:          redactTestFiatAccount(),
		SequenceID:           "sequence-visible",
		IdentificationNumber: "identification-number-SENTINEL",
		CUIT:                 "cuit-SENTINEL",
	}
	testkit.AssertMasked(t, payment, "payment-visible", "sequence-visible", "network-visible")
}

func TestRedact_CustodyTransactionFormatters(t *testing.T) {
	transaction := shared.CustodyTransaction{
		ID:             "custody-visible",
		Network:        "TRC20",
		TravelRuleData: map[string]any{"beneficiaryName": "beneficiary-SENTINEL"},
	}
	testkit.AssertMasked(t, transaction, "custody-visible", "TRC20")
	if transaction.TravelRuleData["beneficiaryName"] != "beneficiary-SENTINEL" {
		t.Error("formatting changed TravelRuleData")
	}
}
