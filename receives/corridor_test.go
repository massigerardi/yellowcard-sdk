package receives

import (
	"testing"

	"github.com/ambulando/yellowcard-sdk/internal/testkit"
	"github.com/ambulando/yellowcard-sdk/sandbox"
	"github.com/ambulando/yellowcard-sdk/shared"
)

// TestReceiveSubmitParams_Validate_Corridor covers the Africa corridor rules
// of reference/submit-receive-africa.md (CD-58): the Nigerian retail payer's
// additional ID, the ZA and CI redirectUrl, and the momo leading +.
func TestReceiveSubmitParams_Validate_Corridor(t *testing.T) {
	withoutAdditionalID := func(params *SubmitParams) {
		params.Recipient.AdditionalIDType = ""
		params.Recipient.AdditionalIDNumber = ""
	}
	momoSource := func(accountNumber string) func(params *SubmitParams) {
		return func(params *SubmitParams) {
			params.ChannelType = shared.ChannelTypeMomo
			params.Source = Source{AccountType: shared.AccountTypeMomo, AccountNumber: accountNumber, NetworkID: "20823163-f55c-4fa5-8cdb-d59c5289a137"}
		}
	}

	tests := []struct {
		name      string
		mutate    func(params *SubmitParams)
		wantField string // empty means valid
	}{
		{"submit-receive-africa Nigeria: retail without recipient.additionalIdType", func(params *SubmitParams) { params.Recipient.AdditionalIDType = "" }, "recipient.additionalIdType"},
		{"submit-receive-africa Nigeria: retail without recipient.additionalIdNumber", func(params *SubmitParams) { params.Recipient.AdditionalIDNumber = "" }, "recipient.additionalIdNumber"},
		{"submit-receive-africa Nigeria: GH retail without additional ID", func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.Recipient.Country = "GH"
		}, ""},
		{"submit-receive-africa Nigeria: NG institution without additional ID", func(params *SubmitParams) {
			withoutAdditionalID(params)
			params.CustomerType = shared.CustomerTypeInstitution
		}, ""},
		{"submit-receive-africa South Africa: ZA without redirectUrl", func(params *SubmitParams) { params.Country = "ZA" }, "redirectUrl"},
		{"submit-receive-africa Côte d'Ivoire: CI without redirectUrl", func(params *SubmitParams) { params.Country = "CI" }, "redirectUrl"},
		{"submit-receive-africa South Africa: ZA momo without redirectUrl", func(params *SubmitParams) {
			momoSource(sandbox.SuccessMomoNumber("27"))(params)
			params.Country = "ZA"
		}, "redirectUrl"},
		{"submit-receive-africa South Africa: ZA with redirectUrl", func(params *SubmitParams) {
			params.Country = "ZA"
			params.RedirectURL = "https://example.com/return"
		}, ""},
		{"submit-receive-africa South Africa: ZA with redirectUrl without scheme", func(params *SubmitParams) {
			params.Country = "ZA"
			params.RedirectURL = "example.com/return"
		}, "redirectUrl"},
		{"submit-receive-africa South Africa: lower-case za without redirectUrl", func(params *SubmitParams) { params.Country = "za" }, ""},
		{"submit-receive-africa: NG without redirectUrl", func(params *SubmitParams) {}, ""},
		{"submit-receive-africa momo: number without leading +", momoSource("2348031234567"), "source.accountNumber"},
		{"submit-receive-africa momo: sandbox number with leading +", momoSource(sandbox.SuccessMomoNumber("234")), ""},
		{"submit-receive-africa momo: empty number", momoSource(""), "source.accountNumber"},
		{"submit-receive-africa momo: bank source number without leading +", func(params *SubmitParams) { params.Source.AccountNumber = "2348031234567" }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := validSubmitParams()
			tt.mutate(&params)

			err := params.Validate()
			if tt.wantField == "" {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}
			if violations := testkit.FlattenErrors(err); len(violations) != 1 {
				t.Errorf("Validate() returned %d violations, want 1: %v", len(violations), err)
			}
			if !testkit.HasValidationError(err, tt.wantField) {
				t.Errorf("Validate() = %v, want a *ValidationError for %q", err, tt.wantField)
			}
		})
	}
}

// TestReceiveSubmitParams_Validate_CorridorBothMissing checks that an NG
// retail payer with neither additional ID field gets one violation for each
// (reference/submit-receive-africa.md Nigeria, CD-58).
func TestReceiveSubmitParams_Validate_CorridorBothMissing(t *testing.T) {
	params := validSubmitParams()
	params.Recipient.AdditionalIDType = ""
	params.Recipient.AdditionalIDNumber = ""

	err := params.Validate()
	if violations := testkit.FlattenErrors(err); len(violations) != 2 {
		t.Errorf("Validate() returned %d violations, want 2: %v", len(violations), err)
	}
	for _, field := range []string{"recipient.additionalIdType", "recipient.additionalIdNumber"} {
		if !testkit.HasValidationError(err, field) {
			t.Errorf("Validate() = %v, want a *ValidationError for %q", err, field)
		}
	}
}
