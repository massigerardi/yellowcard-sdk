package receives

import (
	"encoding/json"
	"testing"

	"github.com/massigerardi/yellowcard-sdk/internal/testkit"
	"github.com/massigerardi/yellowcard-sdk/shared"
)

func redactTestRecipient() Recipient {
	return Recipient{
		Name:                  "name-SENTINEL",
		Country:               "NG",
		Phone:                 "phone-SENTINEL",
		Email:                 "email-SENTINEL",
		Address:               "address-SENTINEL",
		DateOfBirth:           "dob-SENTINEL",
		IDType:                "NIN",
		IDNumber:              "id-number-SENTINEL",
		AdditionalIDType:      "BVN",
		AdditionalIDNumber:    "additional-id-number-SENTINEL",
		BusinessName:          "business-name-SENTINEL",
		BusinessID:            "business-id-SENTINEL",
		VerifiableCredentials: json.RawMessage(`{"credential":"vc-SENTINEL"}`),
	}
}

func redactTestSource() Source {
	return Source{
		AccountName:   "account-name-SENTINEL",
		AccountNumber: "account-number-SENTINEL",
		AccountType:   shared.AccountTypeMomo,
		NetworkID:     "network-visible",
	}
}

func redactTestTravelRuleData() CollectionTravelRuleData {
	return CollectionTravelRuleData{
		FirstName: "first-name-SENTINEL",
		LastName:  "last-name-SENTINEL",
		Purpose:   "purpose-visible",
	}
}

func TestRedact_RecipientFormatters(t *testing.T) {
	testkit.AssertMasked(t, redactTestRecipient(), "NG", "NIN", "BVN")
}

func TestRedact_SourceFormatters(t *testing.T) {
	testkit.AssertMasked(t, redactTestSource(), "network-visible")
}

func TestRedact_SubmitParamsFormatters(t *testing.T) {
	params := SubmitParams{
		SequenceID:       "sequence-visible",
		Country:          "NG",
		CustomerUID:      "customer-visible",
		Recipient:        redactTestRecipient(),
		Source:           redactTestSource(),
		DirectSettlement: new(false),
	}
	testkit.AssertMasked(t, params, "sequence-visible", "customer-visible", "network-visible")
}

func TestRedact_CollectionTravelRuleDataFormatters(t *testing.T) {
	testkit.AssertMasked(t, redactTestTravelRuleData(), "purpose-visible")
}

func TestRedact_CollectionFormatters(t *testing.T) {
	collection := Collection{
		ID:         "collection-visible",
		Country:    "NG",
		SequenceID: "sequence-visible",
		Recipient: shared.CustomerDetails{
			Name:                  "name-SENTINEL",
			Country:               "NG",
			Phone:                 "phone-SENTINEL",
			Address:               "address-SENTINEL",
			DOB:                   "dob-SENTINEL",
			Email:                 "email-SENTINEL",
			IDNumber:              "id-number-SENTINEL",
			AdditionalIDNumber:    "additional-id-number-SENTINEL",
			BusinessName:          "business-name-SENTINEL",
			BusinessID:            "business-id-SENTINEL",
			Alias:                 "alias-SENTINEL",
			VerifiableCredentials: json.RawMessage(`{"credential":"vc-SENTINEL"}`),
		},
		Source: shared.FiatAccount{
			AccountNumber: "account-number-SENTINEL",
			AccountName:   "account-name-SENTINEL",
			PhoneNumber:   "phone-number-SENTINEL",
			FirstName:     "first-name-SENTINEL",
			LastName:      "last-name-SENTINEL",
			NetworkID:     "network-visible",
		},
		TravelRuleData: redactTestTravelRuleData(),
	}
	testkit.AssertMasked(t, collection, "collection-visible", "sequence-visible", "network-visible", "purpose-visible")
}
