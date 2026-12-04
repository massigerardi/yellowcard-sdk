package payments

import (
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func redactTestSender() Sender {
	return Sender{
		Name:               "name-SENTINEL",
		Country:            "NG",
		Phone:              "phone-SENTINEL",
		Address:            "address-SENTINEL",
		DateOfBirth:        "dob-SENTINEL",
		Email:              "email-SENTINEL",
		IDNumber:           "id-number-SENTINEL",
		IDType:             "NIN",
		AdditionalIDType:   "BVN",
		AdditionalIDNumber: "additional-id-number-SENTINEL",
		BusinessName:       "business-name-SENTINEL",
		BusinessID:         "business-id-SENTINEL",
	}
}

func redactTestDestination() Destination {
	return Destination{
		AccountName:   "account-name-SENTINEL",
		AccountNumber: "account-number-SENTINEL",
		AccountType:   shared.AccountTypeBank,
		NetworkID:     "network-visible",
	}
}

func TestRedact_SenderFormatters(t *testing.T) {
	testkit.AssertMasked(t, redactTestSender(), "NG", "NIN", "BVN")
}

func TestRedact_DestinationFormatters(t *testing.T) {
	testkit.AssertMasked(t, redactTestDestination(), "network-visible")
}

func TestRedact_SubmitParamsFormatters(t *testing.T) {
	params := SubmitParams{
		SequenceID:  "sequence-visible",
		Country:     "NG",
		CustomerUID: "customer-visible",
		Sender:      redactTestSender(),
		Destination: redactTestDestination(),
	}
	testkit.AssertMasked(t, params, "sequence-visible", "customer-visible", "network-visible")
}
