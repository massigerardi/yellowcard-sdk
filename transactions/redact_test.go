package transactions

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func redactTestSenderDetails() CustodySenderDetails {
	return CustodySenderDetails{
		FirstName: "first-name-SENTINEL",
		LastName:  "last-name-SENTINEL",
		Country:   "NG",
		DOB:       "dob-SENTINEL",
		IDNumber:  "id-number-SENTINEL",
		IDType:    "PASSPORT",
	}
}

func TestRedact_CustodySenderDetailsFormatters(t *testing.T) {
	testkit.AssertMasked(t, redactTestSenderDetails(), "NG", "PASSPORT")
}

func TestRedact_CustodySendCreateParamsFormatters(t *testing.T) {
	senderDetails := redactTestSenderDetails()
	params := CustodySendCreateParams{
		Token:          "USDT_TRC20",
		Destination:    CustodyDestination{Type: shared.CustodyDestinationTypeExternal, Address: "address-visible"},
		VaultID:        "vault-visible",
		SequenceID:     "sequence-visible",
		CountryCode:    "NG",
		TravelRuleData: map[string]any{"beneficiaryName": "beneficiary-SENTINEL"},
		SenderDetails:  &senderDetails,
	}
	testkit.AssertMasked(t, params, "USDT_TRC20", "vault-visible", "sequence-visible", "address-visible", "PASSPORT")
	if params.TravelRuleData["beneficiaryName"] != "beneficiary-SENTINEL" {
		t.Error("formatting changed TravelRuleData")
	}
	if params.SenderDetails.FirstName != "first-name-SENTINEL" {
		t.Error("formatting changed SenderDetails")
	}
}

func TestRedact_CustodyTransactionPageFormatters(t *testing.T) {
	page := CustodyTransactionPage{
		Transactions: []shared.CustodyTransaction{
			{ID: "custody-visible", TravelRuleData: map[string]any{"beneficiaryName": "beneficiary-SENTINEL"}},
			{ID: "second-visible", TravelRuleData: map[string]any{"originatorName": "originator-SENTINEL"}},
		},
		Pagination: CustodyPagination{NextCursor: "cursor-visible"},
	}
	testkit.AssertMasked(t, page, "custody-visible", "second-visible", "cursor-visible")
}
